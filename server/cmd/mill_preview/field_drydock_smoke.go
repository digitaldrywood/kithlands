package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	smokeRack   = "drydock:rack"
	smokeDamp   = "drydock:damp"
	smokeOrder  = "drydock:meal"
	smokeServed = "drydock:served"
)

type smokeLesson struct {
	Name, Trade, Item, Start, Learn, Short, Full, Offer, Order, Pack, Ready string
	Meals, Racks, Tide, Retry                                               []string
}

func (s smokeLesson) check(f *fieldSession, d *drydockFishery) error {
	if _, ok := f.school.Secondary[s.Trade]; !ok || f.material(s.Item).ID == "" || slices.Contains([]string{s.Name, s.Start, s.Learn, s.Short, s.Full, s.Offer, s.Order, s.Pack, s.Ready}, "") {
		return fmt.Errorf("missing smokehouse apprentice lesson at %s", d.Smokehouse)
	}
	for _, pair := range [][]string{s.Meals, s.Racks, s.Tide, s.Retry} {
		if len(pair) != 2 || pair[0] == pair[1] || slices.Contains(pair, "") {
			return fmt.Errorf("invalid smokehouse options")
		}
	}
	for _, id := range s.Meals {
		if f.economy.Provisions[id].Profession != s.Trade {
			return fmt.Errorf("invalid crew meal %s", id)
		}
	}
	return nil
}

func (f *fieldSession) smokeNeeds(s smokeLesson) string {
	switch {
	case !f.hasProfession(s.Trade):
		return s.Learn
	case f.count(s.Item) == 0:
		return s.Short
	case f.PackedMeal != "":
		return fmt.Sprintf(s.Full, f.economy.Provisions[f.PackedMeal].Name)
	}
	return ""
}

func (f *fieldSession) smokeMeal(id string) string {
	r := f.economy.Provisions[id]
	e := f.economy.Effects[r.Output]
	return fmt.Sprintf("%s · %s · %.0fs", r.Name, gearStats{e.Power, e.Armor, e.Mana}.label(), f.boonDuration(r.Profession, e))
}

func (f *fieldSession) smokeCard(d *drydockFishery, site string, c *councilCard, add func(string, string)) *councilCard {
	if site == d.Smokehouse && f.done(d.Quest.After) {
		f.provisionCard(f.place(site), d.Provisions, c, add)
		defer f.craneMenu(d, c, add)
	} else if site != d.Line || !f.done(d.Quest.ID) || f.Marks[smokeServed] > 0 {
		return nil
	}
	if !f.done(d.Quest.ID) || f.Marks[smokeServed] > 0 {
		return c
	}
	s := d.Smoking
	order := f.Marks[smokeOrder]
	fish := f.material(s.Item).Name
	if site == d.Smokehouse {
		if need := f.smokeNeeds(s); need != "" {
			c.Clue = need
		} else if order > 0 {
			id := s.Meals[f.shoalIndex(smokeOrder)]
			c.Clue = fmt.Sprintf(s.Ready, f.smokeMeal(id))
			add("smoke:"+id, fmt.Sprintf(s.Pack, fish, f.economy.Provisions[id].Name))
		} else {
			c.Clue = s.Start
		}
		return c
	}
	c.Quest, c.Question = s.Name, fmt.Sprintf("%s · %d", s.Trade, f.secondarySkill(s.Trade))
	if need := f.smokeNeeds(s); need != "" {
		c.Clue = need
		add("leave", f.secondToll.shoals.Leave)
	} else if f.Marks[smokeRack] == 0 {
		tide := f.Seed & 1
		c.Clue = s.Tide[tide]
		if f.Marks[smokeDamp] > 0 {
			c.Clue = s.Retry[tide]
		}
		for i, label := range s.Racks {
			add(fmt.Sprintf("rack:%d", i), label)
		}
	} else {
		c.Clue = s.Offer
		if order > 0 {
			c.Clue = fmt.Sprintf(s.Order, fish, f.economy.Provisions[s.Meals[f.shoalIndex(smokeOrder)]].Name)
		}
		for _, id := range s.Meals {
			add("order:"+id, f.smokeMeal(id))
		}
	}
	return c
}

func (f *fieldSession) smokeReply(d *drydockFishery, site, verb string) {
	if site == d.Smokehouse && f.done(d.Quest.After) && !strings.HasPrefix(verb, "smoke:") {
		if verb == "crane" {
			f.serveCrane(d)
			return
		}
		f.buyProvisions(site, verb)
		return
	}
	s := d.Smoking
	if !f.done(d.Quest.ID) || f.Marks[smokeServed] > 0 || f.smokeNeeds(s) != "" || f.inBattle() {
		return
	}
	if site == d.Line {
		if f.Marks[smokeRack] == 0 {
			tide := f.Seed & 1
			switch verb {
			case fmt.Sprintf("rack:%d", tide):
				f.questItem(smokeRack, 1)
				delete(f.Marks, smokeDamp)
			case fmt.Sprintf("rack:%d", 1-tide):
				f.Marks[smokeDamp] = 1
			default:
				return
			}
			f.detourHost = site
			f.dirty = true
			return
		}
		for i, id := range s.Meals {
			if verb == "order:"+id {
				f.Marks[smokeOrder] = i + 1
				f.Progress.Message = fmt.Sprintf(s.Order, f.material(s.Item).Name, f.economy.Provisions[id].Name)
				f.dirty = true
			}
		}
		return
	}
	id := s.Meals[f.shoalIndex(smokeOrder)]
	if site == d.Smokehouse && f.Marks[smokeRack] > 0 && f.Marks[smokeOrder] > 0 && verb == "smoke:"+id && f.take(s.Item, 1) {
		f.questItem(smokeServed, 1)
		f.keepBatch(f.economy.Provisions[id])
		f.practiceSecondary(fieldRecipe{Profession: s.Trade, Level: 1})
		f.dirty = true
	}
}
