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
	Night, Panes, Nets            []string
	Outward, Cart, Launch, Tracks string
	Hunt, Dial, Pay, Need         string
	Loss, Rate                    int
	Offers                        []tallowOffer
}

func (f *fieldSession) checkTallow() error {
	d := &f.secondToll.shelf
	a := d.Yard
	if len(d.Jobs[yardFirst].Reverse) != 2 || len(d.Jobs[yardTar].Reverse) != 1 || len(d.Jobs[yardScreen].Steps[0].Choices) != 3 || len(a.Offers) != 2 || f.place("shelf_tallow").Kind != "rest" || a.Loss < 1 || a.Loss >= d.Jobs[yardTar].Quest.Gold || a.Rate < 1 || slices.Contains([]string{a.Hunt, a.Dial, a.Pay, a.Need, a.Outward, a.Cart, a.Launch, a.Tracks}, "") {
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
		tracks := f.secondToll.shelf.Jobs[yardPrint].Quest
		if f.activeLevel() < tracks.Level && f.progress(*q) >= q.Goal && !f.done(q.ID) && !f.done("wood_rings") && f.Progress.XP+f.questXP(q.Level, q.XP) < f.nextLevelXP() {
			q.ReadyLine += " " + fmt.Sprintf(a.Outward, tracks.Level)
		}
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

func (f *fieldSession) shelfOffer(site string) (tallowOffer, int, string) {
	d := &f.secondToll.shelf
	switch {
	case site == sieveKiln && f.done(sieveQuest):
		b := &f.secondToll.basin
		return b.Sieve.Offers[f.shoalIndex(sieveMethod)], 1, b.Jobs[basinSieve].Quest.Name
	case site == combBench && f.done(combQuest):
		b := &f.secondToll.basin
		k := f.shoalIndex(combCut)
		return b.Comb.Offers[k], b.Comb.Rates[k], b.Jobs[basinComb].Quest.Name
	case site == shelfPrefix+"stall" && f.done(shelfDividend):
		return d.Nets.Offers[f.shoalIndex(netTrade)], 1, d.Jobs[netShares].Quest.Name
	case site == shelfPrefix+"tray" && f.done(tallowFinished):
		return d.Yard.Offers[f.shoalIndex(tallowTrade)], d.Yard.Rate, d.Jobs[yardStall].Quest.Name
	case site == shelfPrefix+"board" && f.done(mereFinish):
		return d.Mere.Offers[f.shoalIndex(mereTrade)], 1, d.Jobs[mereRace].Quest.Name
	}
	return tallowOffer{}, 0, ""
}

func (f *fieldSession) shelfStore(site string, c *councilCard, add func(string, string)) bool {
	offer, rate, title := f.shelfOffer(site)
	if rate == 0 {
		return false
	}
	d := &f.secondToll.shelf
	a := &d.Yard
	spare := max(0, f.count(offer.Item)-f.ingredientClaims().needed(offer.Item))
	c.Quest, c.Clue = title, offer.Line
	if spare < rate {
		c.Clue += " " + fmt.Sprintf(a.Need, spare, rate)
		leave := d.Leave
		if site == sieveKiln {
			leave = f.secondToll.basin.Leave
		}
		add("leave", leave)
	} else {
		add(fmt.Sprintf("barter:%s:%d", offer.Item, spare), fmt.Sprintf(a.Pay, rate, f.material(offer.Item).Name, f.material(offer.Gift).Name))
	}
	return true
}

func (f *fieldSession) shelfBarter(site string) {
	a := &f.secondToll.shelf.Yard
	offer, rate, _ := f.shelfOffer(site)
	if rate == 0 {
		return
	}
	if f.count(offer.Item)-f.ingredientClaims().needed(offer.Item) >= rate && f.take(offer.Item, rate) {
		f.give(offer.Gift, 1)
		f.Progress.Message = fmt.Sprintf(a.Pay, rate, f.material(offer.Item).Name, f.material(offer.Gift).Name)
	}
}

func (f *fieldSession) tallowHandoff(v *fieldFrame) {
	if len(f.rules.Levels) <= 20 || v.Level < 20 || len(f.Recent) == 0 || v.HideObjective || v.Pinned != "" {
		return
	}
	pos := f.anchor()
	if !f.inShelf(pos) && !f.inWood(pos) && !f.wild.Reach.inside(pos) {
		return
	}
	d := &f.secondToll.shelf
	w, s := f.secondToll.wood.Jobs, d.Jobs
	wick, tracks := s[yardFirst].Quest, s[yardPrint].Quest
	if v.Level > tracks.Level {
		return
	}
	choose := func(from *questDef, options ...*questDef) bool {
		if f.Recent[0].Name != from.Name {
			return false
		}
		for _, to := range options {
			if !f.chainHandoff(v, *from, *to) {
				continue
			}
			for i := range v.Quests {
				q := &v.Quests[i]
				if q.ID != to.ID || q.Local {
					continue
				}
				switch to.NPC {
				case w[0].Quest.NPC:
					q.PartyGuide = d.Yard.Cart
				case s[0].Quest.NPC:
					q.PartyGuide = d.Yard.Launch
				case wick.NPC:
					q.PartyGuide = d.Yard.Tracks
				}
				break
			}
			return true
		}
		return false
	}
	rings, sills, grate := &w[0].Quest, &w[1].Quest, &w[2].Quest
	if choose(&s[2].Quest, &wick) || choose(&wick, &tracks, rings, sills, grate) || choose(rings, sills) || choose(sills, grate) {
		return
	}
	stile, skep, tokens := &w[8].Quest, &w[13].Quest, &w[woodTokens].Quest
	for _, from := range []*questDef{grate, stile, skep, tokens} {
		if choose(from, &s[0].Quest, &wick, &tracks) || v.Level < tracks.Level && choose(from, stile, skep, tokens) {
			return
		}
	}
}
