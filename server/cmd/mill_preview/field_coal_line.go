package main

import (
	"fmt"
	"slices"
	"strings"
)

const shiftPaid = "coal:passenger"

type shiftStop struct{ Site, After string }
type shiftLine struct {
	Price, Packed, Units                                   int
	Item, Lead, Offer, Terms, Quote, Hire, Supply, Receipt string
	Open, Route, Locked, Busy, Wait, Arrival               string
	Stops                                                  []shiftStop
	open                                                   bool
}

func (f *fieldSession) checkShiftLine() error {
	d := &f.secondToll.coal.ShiftLine
	if d.Units < 1 || d.Packed < 1 || d.Price <= d.Packed || f.material(d.Item).ID == "" || slices.Contains([]string{d.Lead, d.Offer, d.Terms, d.Quote, d.Hire, d.Supply, d.Receipt, d.Open, d.Route, d.Locked, d.Busy, d.Wait, d.Arrival}, "") {
		return fmt.Errorf("invalid passenger line terms")
	}
	expected := []shiftStop{{coalHome, "coal_water"}, {coalScales, "coal_water"}, {yardPrefix + "fitter", "coal_smoke"}, {sowPrefix + "basin", "coal_pitch"}, {sowDoor, sowFinish}}
	if !slices.Equal(d.Stops, expected) {
		return fmt.Errorf("invalid passenger line stops")
	}
	if len(f.rules.Levels) >= 20 {
		for _, stop := range d.Stops {
			site := f.place(stop.Site)
			if site.Kind != "toll" || !f.inCoal(site.point) || f.inChoir(site.point) {
				return fmt.Errorf("invalid passenger stop %s", stop.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) shiftStops() []string {
	if len(f.rules.Levels) < 20 || f.Marks[shiftPaid] == 0 || !f.done("coal_water") || f.inChoir(f.anchor()) || !f.inCoal(f.anchor()) {
		return nil
	}
	var ids []string
	for _, s := range f.secondToll.coal.ShiftLine.Stops {
		if f.done(s.After) {
			ids = append(ids, s.Site)
		}
	}
	return ids
}

func (f *fieldSession) shiftHold() string {
	d := &f.secondToll.coal
	if f.nightRolling() {
		return d.Night.Busy
	}
	if f.Afterlife != nil || f.inBattle() || f.engaging != "" || f.gathering != "" || f.channeling(f.Leader) {
		return d.ShiftLine.Wait
	}
	if f.Contract != nil || f.Marks["toll:walking"] > 0 || f.coalRemaining() > 0 || f.Marks[pressureRoute] == pressureWalk || f.Marks[pressureRoute] == pressureBurst {
		return d.ShiftLine.Busy
	}
	if phase := f.Marks[cartPhase]; phase >= cartRolling && phase <= cartMissed {
		return d.ShiftLine.Busy
	}
	if run, _ := f.activeFellow(); run != nil {
		return d.ShiftLine.Busy
	}
	if _, ok := f.patientEscort(); ok {
		return d.ShiftLine.Busy
	}
	if j, n := f.currentFlock(); j != nil && j.Quest.ID == "coal_call" && n > 0 {
		return d.ShiftLine.Busy
	}
	if _, n := f.sowCurrent(); n > 0 {
		return d.ShiftLine.Busy
	}
	if d.relief != nil && f.Marks["accepted:"+coalCradleQuest] > 0 && !f.done(coalCradleQuest) && f.progress(d.relief.Cradle) == 3 {
		return d.ShiftLine.Busy
	}
	for _, j := range d.Yard.Jobs {
		q := j.Quest
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) {
			if n := f.progress(q); n > 0 && n < q.Goal {
				return d.ShiftLine.Busy
			}
		}
	}
	return ""
}

func (f *fieldSession) shiftCardAt(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	base := f.coalTaskCard(site, c, add)
	if len(f.rules.Levels) < 20 || !f.done("coal_water") {
		return base
	}
	d := &f.secondToll.coal.ShiftLine
	paid := f.Marks[shiftPaid] > 0
	if !paid && site.ID == coalHome {
		c.Clue += " " + d.Lead
		return c
	}
	if !paid && site.ID != coalScales || paid && !slices.ContainsFunc(d.Stops, func(s shiftStop) bool { return s.Site == site.ID && f.done(s.After) }) {
		return base
	}
	if base != nil && (!d.open || f.detourHost != site.ID) {
		label := d.Offer
		if paid {
			label = d.Open
		}
		add("line:open", label)
		if i := len(c.Replies) - 1; i > 0 && strings.HasSuffix(c.Replies[i-1].ID, ":leave") {
			c.Replies[i-1], c.Replies[i] = c.Replies[i], c.Replies[i-1]
		}
		return c
	}
	c.Replies = nil
	c.Question, c.Clue = d.Open, d.Route
	if !paid {
		spare := max(0, f.count(d.Item)-f.ingredientClaims().needed(d.Item))
		name := f.material(d.Item).Name
		c.Question = d.Offer
		c.Clue = d.Terms + "\n" + fmt.Sprintf(d.Quote, f.Gold, spare, name, d.Price, d.Units, name, d.Packed)
		if f.Gold >= d.Price {
			add("line:hire", fmt.Sprintf(d.Hire, d.Price))
		}
		if f.Gold >= d.Packed && spare >= d.Units {
			add("line:supply", fmt.Sprintf(d.Supply, d.Units, name, d.Packed))
		}
	} else if wait := f.shiftHold(); wait != "" {
		c.Clue = wait
	} else {
		for _, stop := range d.Stops {
			if stop.Site == site.ID {
				continue
			}
			name := f.place(stop.Site).Name
			if !f.done(stop.After) {
				c.Clue += " " + fmt.Sprintf(d.Locked, name, f.shiftJobName(stop.After))
				break
			}
			add("line:ride:"+stop.Site, name)
		}
	}
	add("leave", f.secondToll.coal.Leave)
	return c
}

func (f *fieldSession) shiftJobName(id string) string {
	d := &f.secondToll.coal
	for _, j := range d.Yard.Jobs {
		if j.Quest.ID == id {
			return j.Quest.Name
		}
	}
	for _, j := range d.Sounding.Jobs {
		if j.Quest.ID == id {
			return j.Quest.Name
		}
	}
	return ""
}

func (f *fieldSession) shiftReply(site, action string) {
	d := &f.secondToll.coal.ShiftLine
	if len(f.rules.Levels) < 20 || !f.done("coal_water") || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if action == "open" {
		d.open = true
		f.detourHost = site
		return
	}
	if to, ok := strings.CutPrefix(action, "ride:"); ok {
		open := f.shiftStops()
		if site == to || !slices.Contains(open, site) || !slices.Contains(open, to) || f.shiftHold() != "" {
			return
		}
		target := f.place(to)
		f.resetActions()
		f.warpInFormation(target.point)
		f.Progress.Message = fmt.Sprintf(d.Arrival, target.Name)
		return
	}
	if site != coalScales || !d.open || f.Marks[shiftPaid] != 0 {
		return
	}
	switch action {
	case "hire":
		if f.Gold < d.Price {
			return
		}
		f.Gold -= d.Price
	case "supply":
		if f.Gold < d.Packed || f.count(d.Item)-f.ingredientClaims().needed(d.Item) < d.Units || !f.take(d.Item, d.Units) {
			return
		}
		f.Gold -= d.Packed
	default:
		return
	}
	f.questItem(shiftPaid, 1)
	f.dirty = true
	f.Progress.Message = d.Receipt
	f.chestReceipt(f.place(site), d.Receipt)
}
