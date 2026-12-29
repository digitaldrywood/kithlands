package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const kitchenRoute = "coal:runner"

type kitchenRunner struct {
	Price, Packed, Seconds                                                       int
	Item, Lead, Terms, Hire, Donate, Poor, Receipt, Wait, Meal, Served, Finished string
	Menu                                                                         []string
	Stops                                                                        []struct{ Site, Line string }
}

func (d *kitchenRunner) check(f *fieldSession) error {
	if len(f.secondToll.coal.Choir.Jobs) == 0 {
		return nil
	}
	if d.Price <= d.Packed || d.Packed <= 0 || d.Seconds <= 0 || f.material(d.Item).Use != "Eat" || len(d.Stops) != 3 || len(d.Menu) != 2 || d.Menu[0] == d.Menu[1] || slices.Contains([]string{d.Lead, d.Terms, d.Hire, d.Donate, d.Poor, d.Receipt, d.Wait, d.Meal, d.Served, d.Finished}, "") {
		return fmt.Errorf("invalid Shift kitchen route")
	}
	for _, id := range d.Menu {
		r, ok := f.economy.Provisions[id]
		if !ok || r.Profession != "Cooking" || f.economy.Effects[r.Output].Duration <= float64(d.Seconds) {
			return fmt.Errorf("unknown kitchen provision %q", id)
		}
	}
	for i, s := range d.Stops {
		at := f.place(s.Site)
		if s.Line == "" || at.Kind != "toll" || !f.inCoal(at.point) || d.stop(s.Site) != i {
			return fmt.Errorf("invalid kitchen stop %s", s.Site)
		}
	}
	return nil
}

func (d *kitchenRunner) stop(site string) int {
	for i, s := range d.Stops {
		if s.Site == site {
			return i
		}
	}
	return -1
}

func (f *fieldSession) kitchenOpen() bool {
	return len(f.secondToll.coal.Choir.Jobs) > 0 && f.done("coal_water") && !f.done("coal_lift") && f.Marks[kitchenRoute] == 0
}

func (f *fieldSession) kitchenWait() string {
	var meal string
	due := f.Elapsed
	for _, r := range f.economy.Recipes {
		if end := f.Buffs[r.Output]; r.Profession == "Cooking" && end > due {
			meal, due = r.Output, end
		}
	}
	for _, s := range f.rules.Supplies {
		if end := f.Buffs[s.Buff]; s.Buff != "" && end > due {
			meal, due = s.Buff, end
		}
	}
	if meal == "" {
		return ""
	}
	return fmt.Sprintf(f.secondToll.coal.Spill.Runner.Wait, meal, int(math.Ceil(due-f.Elapsed)))
}

func (f *fieldSession) kitchenStock() bool {
	d := &f.secondToll.coal.Spill.Runner
	if f.count(d.Item) < len(d.Stops) {
		return false
	}
	_, risk := f.supplyRisk("", map[string]int{d.Item: len(d.Stops)})
	return risk == ""
}

func (f *fieldSession) offerRunner(c *councilCard, add func(string, string)) {
	d := &f.secondToll.coal.Spill.Runner
	if !f.kitchenOpen() {
		return
	}
	c.Clue += " " + fmt.Sprintf(d.Terms, d.Seconds)
	if wait := f.kitchenWait(); wait != "" {
		c.Clue += " " + wait
		return
	}
	stock := f.kitchenStock()
	if f.Gold >= d.Price {
		add("basket:hire", fmt.Sprintf(d.Hire, d.Price))
	}
	if stock && f.Gold >= d.Packed {
		add("basket:pack", fmt.Sprintf(d.Donate, d.Packed, len(d.Stops), f.material(d.Item).Name))
	} else if f.Gold < d.Price {
		c.Clue += " " + d.Poor
	}
}

func (f *fieldSession) coalCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	base := f.coalWorkCard(site, c, add)
	if f.Marks[kitchenRoute] == 0 {
		return base
	}
	d := &f.secondToll.coal.Spill.Runner
	i := d.stop(site.ID)
	if i < 0 || f.Marks[kitchenRoute]&(2<<i) != 0 {
		return base
	}
	if base == nil {
		c.Question, c.Clue = site.Name, ""
		add("leave", f.secondToll.coal.Spill.Leave)
	}
	c.Clue += " " + d.Stops[i].Line
	if wait := f.kitchenWait(); wait != "" {
		c.Clue += " " + wait
		return c
	}
	for _, id := range d.Menu {
		r := f.economy.Provisions[id]
		b := f.economy.Effects[r.Output]
		stats := gearStats{b.Power, b.Armor, b.Mana}
		add("basket:"+id, fmt.Sprintf(d.Meal, r.Name, stats.label(), d.Seconds))
	}
	return c
}

func (f *fieldSession) kitchenReply(site, order string) {
	d := &f.secondToll.coal.Spill.Runner
	if f.inBattle() || !f.near(f.place(site)) || f.kitchenWait() != "" {
		return
	}
	if site == coalStall && f.kitchenOpen() {
		switch order {
		case "hire":
			if f.Gold < d.Price {
				return
			}
			f.Gold -= d.Price
		case "pack":
			if f.Gold < d.Packed || !f.kitchenStock() || !f.take(d.Item, len(d.Stops)) {
				return
			}
			f.Gold -= d.Packed
		default:
			return
		}
		f.questItem(kitchenRoute, 1)
		f.Progress.Message = d.Receipt
		return
	}
	i := d.stop(site)
	if i < 0 || f.Marks[kitchenRoute] == 0 || f.Marks[kitchenRoute]&(2<<i) != 0 || !slices.Contains(d.Menu, order) {
		return
	}
	r := f.economy.Provisions[order]
	if f.Buffs == nil {
		f.Buffs = make(map[string]float64)
	}
	f.Buffs[r.Output] = f.Elapsed + float64(d.Seconds)
	f.questItem(kitchenRoute, 2<<i)
	var left []string
	for k, s := range d.Stops {
		if f.Marks[kitchenRoute]&(2<<k) == 0 {
			left = append(left, f.place(s.Site).Name)
		}
	}
	f.Progress.Message = fmt.Sprintf(d.Served, r.Name, d.Seconds)
	if len(left) > 0 {
		f.Progress.Message += " " + strings.Join(left, ", ")
	} else {
		f.Progress.Message += " " + d.Finished
	}
	f.detourHost = site
}
