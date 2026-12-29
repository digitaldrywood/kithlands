package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	fuelHunt    = "clinker_watch"
	tallyHalf   = "charcoal:half"
	tallySeal   = "charcoal:sealed"
	tallyChoice = "charcoal:route"
	tallySupper = "charcoal:fed"
	fuelForge   = 1
	fuelHospice = 2
)

type charcoalSlip struct {
	West, East string
	Seals      []string
	Correct    int
}

type charcoalTallies struct {
	Hint, First, Other, Seal, Wrong, Who, Closed                 string
	Forge, ForgeLine, Meal, MealLine, Dish, Supper, Taken, Route string
	Discount                                                     int
	Sites                                                        []string
	Slips                                                        []charcoalSlip
}

func (f *fieldSession) checkTallies() error {
	d := &f.secondToll.cargo.Tallies
	if len(d.Sites) != 2 || d.Sites[0] == d.Sites[1] || len(d.Slips) == 0 || d.Discount <= 0 || d.Discount >= f.secondToll.cargo.Forge.Price || f.material(d.Dish).Use != "Eat" || slices.Contains([]string{d.Hint, d.First, d.Seal, d.Wrong, d.Who, d.Closed, d.Meal, d.MealLine, d.Supper, d.Taken, d.Route}, "") || strings.Count(d.Other, "%s") != 1 || strings.Count(d.Forge, "%d") != 1 || strings.Count(d.ForgeLine, "%d") != 1 {
		return fmt.Errorf("invalid charcoal terms")
	}
	for _, id := range d.Sites {
		if !strings.HasPrefix(id, cargoPrefix) || f.place(id).Kind != "toll" {
			return fmt.Errorf("invalid charcoal stop %s", id)
		}
	}
	for _, s := range d.Slips {
		if s.West == "" || s.East == "" || len(s.Seals) != 3 || slices.Contains(s.Seals, "") || s.Correct < 0 || s.Correct >= len(s.Seals) {
			return fmt.Errorf("invalid wagon seal")
		}
	}
	return nil
}

func (f *fieldSession) fuelOffer() bool {
	return f.done("load_valve") && f.Marks[fuelHunt] != 0 && !f.done(fuelHunt) && f.Marks[tallyChoice] == 0
}

func (f *fieldSession) fuelPrice() int {
	d := &f.secondToll.cargo
	if f.done(fuelHunt) && f.Marks[tallyChoice] == fuelForge {
		return d.Forge.Price - d.Tallies.Discount
	}
	return d.Forge.Price
}

func (f *fieldSession) tallyNote() string {
	d := &f.secondToll.cargo
	switch f.Marks[tallyChoice] {
	case fuelForge:
		if f.Marks[cargoOrder] != 0 {
			return d.Tallies.Closed
		}
		return fmt.Sprintf(d.Tallies.ForgeLine, d.Forge.Price-d.Tallies.Discount)
	case fuelHospice:
		if f.Marks[tallySupper] != 0 {
			return d.Tallies.Taken
		}
		return d.Tallies.MealLine
	}
	return d.Tallies.Hint
}

func (f *fieldSession) charcoalTerms(r wildRegion) (wildHunt, int) {
	h := r.Hunt
	n := f.Marks["hunt:"+h.Host]
	if h.Host != fuelHunt || !f.done("load_valve") {
		return h, n
	}
	if f.Marks[tallyChoice] == 0 {
		if !f.done(h.Host) {
			h.Story += " " + f.tallyNote()
		}
		return h, n
	}
	h.Story = f.tallyNote()
	h.Finish += " " + h.Story
	counts := f.huntCounts(h)
	for i, t := range h.Targets {
		if counts[i] < t.Count {
			h.XP += killXP(f.activeLevel(), r.Level, f.rules.Foes[t.Kind].XP)
		}
	}
	h.Goal = 2
	return h, 2
}

func (f *fieldSession) tallySite(h wildHunt, i int) bool {
	for _, t := range h.Targets {
		if i >= len(t.Grounds) || f.Marks["sweep:"+t.Grounds[i]] == 0 {
			return false
		}
	}
	return true
}

func (f *fieldSession) fuelJournal(row *journalEntry, h wildHunt) {
	d := &f.secondToll.cargo.Tallies
	if f.Marks[tallyChoice] != 0 {
		row.Progress = d.Route
		return
	}
	if !f.fuelOffer() || f.Marks[tallyHalf] == 0 {
		return
	}
	i := 2 - f.Marks[tallyHalf]
	if i < 0 || i >= len(d.Sites) {
		return
	}
	slip := d.Slips[uint64(f.Seed)%uint64(len(d.Slips))]
	if i == 1 {
		row.Description = slip.West + " " + row.Description
	} else {
		row.Description = slip.East + " " + row.Description
	}
	if row.Ready {
		return
	}
	site := f.place(d.Sites[i])
	for _, t := range h.Targets {
		if f.Marks["sweep:"+t.Grounds[i]] == 0 {
			site = f.place(t.Grounds[i] + "_ground")
			break
		}
	}
	row.Action, row.Label, row.Objective = "use:"+site.ID, site.Name, fmt.Sprintf(d.Other, site.Name)
	if f.Marks[tallySeal] != 0 {
		row.Objective = d.Who
	}
}

func (f *fieldSession) tallyCard(i int, c *councilCard, add func(string, string)) *councilCard {
	if !f.fuelOffer() || f.Marks[tallyHalf] == i+1 {
		return nil
	}
	d := &f.secondToll.cargo.Tallies
	for _, r := range f.wild.Regions {
		if r.Hunt.Host == fuelHunt {
			if !f.tallySite(r.Hunt, i) {
				return nil
			}
			c.Quest = r.Hunt.Title
		}
	}
	s := d.Slips[uint64(f.Seed)%uint64(len(d.Slips))]
	switch {
	case f.Marks[tallyHalf] == 0:
		c.Question = []string{s.West, s.East}[i]
		c.Clue = fmt.Sprintf(d.Other, f.place(d.Sites[1-i]).Name)
		add("copy", d.First)
	case f.Marks[tallySeal] == 0:
		c.Question, c.Clue = d.Seal, s.West+" "+s.East
		if f.Marks["charcoal:wrong"] != 0 {
			c.Question = d.Wrong
		}
		for k, label := range s.Seals {
			add(fmt.Sprintf("seal:%d", k), label)
		}
	default:
		c.Question = d.Who
		if f.Marks[cargoOrder] == 0 {
			add("forge", fmt.Sprintf(d.Forge, d.Discount))
		} else {
			c.Clue = d.Closed
		}
		add("meal", d.Meal)
	}
	return c
}

func (f *fieldSession) tallyReply(i int, verb string) {
	d := &f.secondToll.cargo.Tallies
	s := d.Slips[uint64(f.Seed)%uint64(len(d.Slips))]
	switch verb {
	case "copy":
		f.questItem(tallyHalf, i+1)
		f.Progress.Message = fmt.Sprintf(d.Other, f.place(d.Sites[1-i]).Name)
	case "forge", "meal":
		dest := fuelHospice
		if verb == "forge" {
			dest = fuelForge
		}
		f.questItem(tallyChoice, dest)
		f.Progress.Message = f.tallyNote()
	default:
		if verb != fmt.Sprintf("seal:%d", s.Correct) {
			f.Marks["charcoal:wrong"] = 1
			f.Progress.Message = d.Wrong
			f.dirty = true
			return
		}
		f.questItem(tallySeal, 1)
		return
	}
	f.detourHost = ""
}

func (f *fieldSession) tallySupperReady(site string) bool {
	return f.Marks[tallyChoice] == fuelHospice && f.done(fuelHunt) && f.Marks[tallySupper] == 0 && site == f.secondToll.cargo.Jobs[2].Step.Site
}
