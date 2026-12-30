package main

import (
	"fmt"
	"slices"
)

type patrolMuster struct {
	SecondDelay                                                float64
	Site, After, Prize, Tip, Name, Question, Clue, Call, Start string
	Level                                                      int
	Foes                                                       []string
}

func (f *fieldSession) checkMuster(d patrolMuster) error {
	if d.SecondDelay < 0 || d.SecondDelay > 6 || d.Level < 16 || len(d.Foes) != 2 || d.Foes[0] == d.Foes[1] || f.place(d.Site).Kind != "toll" || f.material(d.Prize).ID == "" || slices.Contains([]string{d.After, d.Tip, d.Name, d.Question, d.Clue, d.Call, d.Start}, "") {
		return fmt.Errorf("invalid patrol muster %q", d.Site)
	}
	if d.Level > len(f.rules.Levels) {
		return nil
	}
	here := f.place(d.Site)
	for _, id := range d.Foes {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level <= d.Level && p.Opener != nil && p.dist(here.point) < 22
		}) {
			return fmt.Errorf("missing muster patrol %q", id)
		}
	}
	return nil
}

func (f *fieldSession) musterAt(site string) *patrolMuster {
	if site == "" {
		return nil
	}
	for _, d := range []*patrolMuster{&f.secondToll.coal.Yard.Muster, &f.secondToll.shoals.Muster} {
		if d.Site == site && f.activeLevel() >= d.Level && f.Progress.Size == 3 && f.done(d.After) && f.Marks["muster:"+site] == 0 {
			return d
		}
	}
	return nil
}

func (f *fieldSession) musterCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := f.musterAt(site)
	if d == nil {
		return nil
	}
	c.Quest, c.Question, c.Clue = d.Name, d.Question, d.Clue
	for _, id := range d.Foes {
		e := f.foe(id)
		if e == nil || e.Chasing || e.HP != e.MaxHP || f.Hunting[id] > 0 || f.Contract.owns(id) {
			c.Clue = "Both patrols must be back on duty. " + f.patrolReturn(id)
			add("muster-later", "Leave")
			return c
		}
	}
	if slices.Contains(f.Progress.HP[:], 0) {
		c.Clue = "Get everyone back on their feet first."
	} else {
		add("muster", d.Call)
	}
	add("muster-later", "Leave")
	return c
}

func (f *fieldSession) beginMuster(site string) {
	d := f.musterAt(site)
	if d == nil {
		return
	}
	f.rider = ""
	f.Scouting = ""
	f.Target = d.Foes[0]
	f.path = nil
	f.pending, f.engaging = "", ""
	for _, id := range d.Foes {
		e := f.foe(id)
		e.Chasing, e.Muster, e.Timer = true, site, 1.25
		if id == d.Foes[1] && d.SecondDelay > 0 {
			e.Timer = d.SecondDelay
		}
	}
	f.Progress.Message = d.Start
	f.dirty = true
}

func (f *fieldSession) delayedMusterPatrol(e *foeState) bool {
	d := f.musterAt(e.Muster)
	return d != nil && d.SecondDelay > 0 && e.ID == d.Foes[1]
}

func (f *fieldSession) musterDrop(e *foeState, p *lootPile) {
	if e.ID == yardWick && e.Muster == yardPrefix+"drum" {
		f.questItem(drumWick, 1)
		return
	}
	if e.Muster == worksCistern {
		f.haulDrop(e)
		return
	}
	d := f.musterAt(e.Muster)
	if d == nil || !slices.Contains(d.Foes, e.ID) {
		return
	}
	for i := range f.Foes {
		other := &f.Foes[i]
		if other != e && other.Muster == e.Muster && other.HP == 0 && slices.Contains(d.Foes, other.ID) {
			f.questItem("muster:"+e.Muster, 1)
			p.Items = append(p.Items, f.lootMaterial(d.Prize, 2))
			f.Progress.Message += " • " + f.material(d.Prize).Name + " ×2"
			e.Muster, other.Muster = "", ""
			return
		}
	}
}
