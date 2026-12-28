package main

import (
	"fmt"
	"slices"
)

const (
	yardFirst      = 8
	yardPrint      = 9
	yardScreen     = 10
	yardTar        = 11
	yardStall      = 12
	tallowMask     = "shelf:panes"
	tallowNets     = "shelf:nets"
	tallowTrade    = "shelf:barter"
	tallowFinished = "shelf_yard"
)

type tallowOffer struct{ Item, Gift, Line string }
type tallowYard struct {
	Night, Panes, Nets    []string
	Hunt, Dial, Pay, Need string
	Loss, Rate            int
	Offers                []tallowOffer
}

func (f *fieldSession) checkTallow() error {
	d := &f.secondToll.shelf
	a := d.Yard
	if len(d.Jobs[yardFirst].Reverse) != 2 || len(d.Jobs[yardTar].Reverse) != 1 || len(d.Jobs[yardScreen].Steps[0].Choices) != 3 || len(a.Offers) != 2 || f.place("shelf_tallow").Kind != "rest" || a.Loss < 1 || a.Loss >= d.Jobs[yardTar].Quest.Gold || a.Rate < 1 || slices.Contains([]string{a.Hunt, a.Dial, a.Pay, a.Need}, "") {
		return fmt.Errorf("incomplete Tallow Yard")
	}
	for _, pair := range [][]string{a.Night, a.Panes, a.Nets} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing Tallow Yard terms")
		}
	}
	for _, o := range a.Offers {
		item, gift := f.material(o.Item), f.material(o.Gift)
		if o.Line == "" || item.ID == "" || gift.ID == "" || item.Value*a.Rate <= gift.Value {
			return fmt.Errorf("bad barter at Tallow Yard")
		}
	}
	return nil
}

func (f *fieldSession) yardPanes() int {
	mask := f.Marks[tallowMask]
	if f.Marks[shelfNight] == 1 {
		mask ^= 2
	}
	return mask
}

func (f *fieldSession) tallowStep(i, n int) riverStep {
	d := &f.secondToll.shelf
	j := d.Jobs[i]
	s := j.Steps[n]
	switch {
	case i == yardFirst && f.Marks[shelfNight] == 2:
		return j.Reverse[n]
	case i == yardScreen && n == 0:
		bits := f.yardPanes()
		b := d.Yard
		s.Line = fmt.Sprintf(b.Dial, b.Panes[bits&1], b.Panes[bits>>1&1], b.Panes[bits>>2&1]) + " · " + s.Line
	case i == yardTar && n == 1 && f.Marks[tallowNets] == 2:
		return j.Reverse[0]
	}
	return s
}

func (f *fieldSession) yardDetails(i int, q *questDef) {
	a := &f.secondToll.shelf.Yard
	switch i {
	case yardFirst:
		q.Description += " " + a.Night[f.shoalIndex(shelfNight)]
	case yardTar:
		if f.Marks[tallowNets] == 2 {
			q.Gold -= a.Loss
		}
		if f.progress(*q) >= q.Goal {
			q.Coda = a.Nets[f.shoalIndex(tallowNets)]
			q.ReadyLine += " " + q.Coda
		}
	case yardStall:
		if f.Marks[tallowTrade] != 0 {
			q.Benefit = a.Offers[f.shoalIndex(tallowTrade)].Line
			q.Coda = q.Benefit
		}
	}
}

func (f *fieldSession) tallowHunter() bool {
	return f.rules.Tracking.Hunter != "" && f.hero(f.Lineup[f.Leader]).ClassID == f.rules.Tracking.Hunter
}

func (f *fieldSession) tallowPull(k int, s riverStep) bool {
	mask := f.Marks[tallowMask] ^ [3]int{3, 2, 6}[k]
	if mask == 0 {
		delete(f.Marks, tallowMask)
	} else {
		f.Marks[tallowMask] = mask
	}
	if f.yardPanes() == 7 {
		delete(f.Marks, tallowMask)
		return true
	}
	f.dirty = true
	f.Progress.Message = f.tallowStep(yardScreen, 0).Line
	f.detourHost = s.Site
	return false
}

func (f *fieldSession) tallowStore(site string, c *councilCard, add func(string, string)) bool {
	if site != shelfPrefix+"tray" || !f.done(tallowFinished) {
		return false
	}
	d := &f.secondToll.shelf
	a := &d.Yard
	offer := a.Offers[f.shoalIndex(tallowTrade)]
	spare := max(0, f.count(offer.Item)-f.ingredientClaims().needed(offer.Item))
	c.Quest, c.Clue = d.Jobs[yardStall].Quest.Name, offer.Line
	if spare < a.Rate {
		c.Clue += " " + fmt.Sprintf(a.Need, spare, a.Rate)
		add("leave", d.Leave)
	} else {
		add(fmt.Sprintf("barter:%s:%d", offer.Item, spare), fmt.Sprintf(a.Pay, a.Rate, f.material(offer.Item).Name, f.material(offer.Gift).Name))
	}
	return true
}

func (f *fieldSession) tallowBarter() {
	a := &f.secondToll.shelf.Yard
	offer := a.Offers[f.shoalIndex(tallowTrade)]
	if f.count(offer.Item)-f.ingredientClaims().needed(offer.Item) >= a.Rate && f.take(offer.Item, a.Rate) {
		f.give(offer.Gift, 1)
		f.Progress.Message = fmt.Sprintf(a.Pay, a.Rate, f.material(offer.Item).Name, f.material(offer.Gift).Name)
	}
}
