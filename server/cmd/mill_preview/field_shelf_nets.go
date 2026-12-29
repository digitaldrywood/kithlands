package main

import (
	"fmt"
	"slices"
)

const (
	netBowls      = 26
	netCreel      = 27
	netShares     = 28
	netBait       = "shelf:bait"
	netTrade      = "shelf:shares"
	netRaider     = "shelf_raider"
	shelfDividend = "shelf_dividend"
)

type shelfNetsDef struct {
	Night, Stores, Current, Results []string
	Guard, Give, Cord               string
	Offers                          []tallowOffer
}

func (f *fieldSession) checkNets() error {
	d := &f.secondToll.shelf
	a := &d.Nets
	for _, pair := range [][]string{a.Night, a.Stores, a.Current, a.Results} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing net row terms")
		}
	}
	if len(a.Offers) != 2 || a.Guard == "" || a.Give == "" || len(d.Jobs[netCreel].Reverse) != 1 || len(d.Jobs[netShares].Reverse) != 1 {
		return fmt.Errorf("incomplete net row")
	}
	for _, deal := range a.Offers {
		if m, g := f.material(deal.Item), f.material(deal.Gift); m.ID == "" || g.ID == "" || deal.Line == "" || m.ID != a.Cord || m.Value <= g.Value {
			return fmt.Errorf("bad net row barter")
		}
	}
	for _, step := range []riverStep{d.Jobs[netBowls].Steps[2], d.Jobs[netCreel].Steps[1], d.Jobs[netShares].Steps[0]} {
		if len(step.Choices) != 2 {
			return fmt.Errorf("missing net row decision")
		}
	}
	site := f.place(d.Jobs[netCreel].Steps[2].Site)
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == netRaider && p.Level == 20 && p.dist(site.point) < 3 }) {
		return fmt.Errorf("missing creel guard")
	}
	return nil
}

func (f *fieldSession) netDetails(i int, q *questDef) {
	a := &f.secondToll.shelf.Nets
	if i == netBowls {
		q.Description += " " + a.Night[f.shoalIndex(shelfNight)]
	}
	if i == netShares && f.progress(*q) >= q.Goal {
		k := f.shoalIndex(netTrade)
		q.Coda, q.Benefit = a.Results[k], a.Offers[k].Line
		q.ReadyLine += " " + q.Coda
	}
}

func (f *fieldSession) netStep(i, n int) riverStep {
	d := &f.secondToll.shelf
	j := d.Jobs[i]
	s := j.Steps[n]
	side := f.shoalIndex(shelfNight)
	switch {
	case i == netBowls && n > 0:
		s.Line += " " + d.Nets.Stores[side]
		if n == 2 {
			s.Correct = side
		}
	case i == netCreel && n == 1:
		s.Correct = side ^ f.shelfLight()
		s.Line += " " + d.Nets.Current[s.Correct]
	case i == netCreel && n == 2 && f.Marks[netBait] == 2, i == netShares && n == 1 && f.Marks[netTrade] == 2:
		return j.Reverse[0]
	}
	return s
}

func (f *fieldSession) creelSafe() bool {
	return f.Marks[netBait] == 2 || slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == netRaider && e.HP == 0 })
}

func (f *fieldSession) netCard(n int, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shelf
	if n == 0 {
		if spare := f.mereSpare(); spare > 0 {
			add(fmt.Sprintf("bait:%d", spare), d.Nets.Give)
		}
	}
	if n == 2 && !f.creelSafe() {
		c.Clue = d.Nets.Guard
		add("leave", d.Leave)
		return true
	}
	return false
}
