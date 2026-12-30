package main

import (
	"fmt"
	"slices"
)

const (
	lampThief   = "shelf_wickthief"
	chainDog    = "shelf_chainhound"
	chainTender = "shelf_chainwatch"
	scarfActive = "shelf:watchmen"
	scarfRest   = "shelf:slack"
	scarfVane   = shelfPrefix + "vane"
	lampBit     = 1
	dogBit      = 2
	tenderBit   = 4
	wirePair    = dogBit | tenderBit
)

type shelfChain struct {
	Bait, Choice, Slow, Fast, Feed, Short, Warning, Thief                       string
	Split, Pair, Single, Dog, Reset, Cancel, Pause, Call, Ride, Return, Blocked string
}

func (w shelfChain) check(f *fieldSession) error {
	if f.material(w.Bait).Use != "Eat" || slices.Contains([]string{w.Choice, w.Slow, w.Fast, w.Feed, w.Short, w.Warning, w.Thief, w.Split, w.Pair, w.Single, w.Dog, w.Reset, w.Cancel, w.Pause, w.Call, w.Ride, w.Return, w.Blocked}, "") {
		return fmt.Errorf("invalid chain watch")
	}
	for _, id := range []string{lampThief, chainDog, chainTender} {
		at := scarfVane
		if id == lampThief {
			at = shelfPrefix + "buoy"
		}
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == 20 && p.dist(f.place(at).point) < 5 && p.Opener != nil && (id == lampThief || p.Group == "scarf" && p.AssistRange >= 6)
		}) {
			return fmt.Errorf("missing watch at %s", at)
		}
	}
	return nil
}

func watchBit(id string) int {
	switch id {
	case lampThief:
		return lampBit
	case chainDog:
		return dogBit
	case chainTender:
		return tenderBit
	}
	return 0
}

func (f *fieldSession) chainCall(mask int) {
	if mask&wirePair != 0 {
		f.holdLaunch()
	}
	f.Marks[scarfActive] = mask
	for _, id := range []string{lampThief, chainDog, chainTender} {
		if mask&watchBit(id) != 0 {
			f.revivePatrol(id)
		}
	}
	f.dirty = true
}

func (f *fieldSession) chainDrop(id string) {
	if bit := watchBit(id); bit&f.Marks[scarfActive] != 0 {
		f.Marks[scarfActive] &^= bit
		f.dirty = true
	}
}

func (f *fieldSession) chainHint(i, n int) string {
	w := &f.secondToll.shelf.Haven.Watch
	if i == havenSound && n == 1 && f.Marks[scarfActive] == lampBit {
		return w.Thief
	}
	if i != havenRun || n != 2 {
		return ""
	}
	switch f.Marks[scarfActive] {
	case wirePair:
		return w.Pair
	case tenderBit:
		return w.Single
	case dogBit:
		if f.Marks[scarfRest] == 0 {
			return w.Dog
		}
		return w.Split
	}
	if f.Marks[scarfRest] != 0 {
		return w.Pause
	}
	return ""
}

func (f *fieldSession) canBaitDog() bool {
	id := f.secondToll.shelf.Haven.Watch.Bait
	if f.count(id) < 1 {
		return false
	}
	_, risk := f.supplyRisk("", map[string]int{id: 1})
	return risk == ""
}

func (f *fieldSession) chainWork(i, n, k int) bool {
	if f.chainHint(i, n) != "" {
		return false
	}
	switch {
	case i == havenSound && n == 0:
		f.chainCall(lampBit)
	case i == havenRun && n == 0:
		if k == 0 {
			f.Marks[scarfRest] = 1
			return true
		}
		mask := wirePair
		if k == 2 {
			w := &f.secondToll.shelf.Haven.Watch
			if !f.canBaitDog() || !f.take(w.Bait, 1) {
				f.Progress.Message = w.Short
				return false
			}
			mask = tenderBit
		}
		f.chainCall(mask)
		f.questItem(f.secondToll.shelf.Jobs[i].Quest.Event, 2)
		f.Progress.Message = f.chainHint(i, 2)
		return false
	case i == havenRun && n == 1 && f.Marks[scarfRest] == 1:
		f.Marks[scarfRest] = 2
		f.chainCall(dogBit)
	}
	return true
}

func (f *fieldSession) chainResetAt(site string) bool {
	return f.Marks[scarfActive] == wirePair && site == f.havenStep(havenRun, 0).Site && !f.inBattle()
}

func (f *fieldSession) skiffAt(site string) bool {
	if len(f.secondToll.shelf.Jobs) <= havenFinal || f.inBattle() {
		return false
	}
	for _, i := range []int{havenSound, havenRun, havenFinal} {
		q := f.secondToll.shelf.Jobs[i].Quest
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) == q.Goal && site == f.havenStep(i, q.Goal-1).Site {
			return true
		}
	}
	return false
}

func (f *fieldSession) chainCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shelf
	w := &d.Haven.Watch
	switch {
	case f.skiffAt(site):
		c.Clue = w.Return
		add("skiff", w.Ride)
	case f.chainResetAt(site):
		c.Clue = w.Reset
		add("slack", w.Cancel)
	case site == scarfVane && f.Marks[scarfRest] == 2 && f.Marks[scarfActive] == 0:
		c.Clue = w.Pause
		add("draw", w.Call)
	default:
		return false
	}
	add("leave", d.Leave)
	return true
}

func (f *fieldSession) chainReply(site, verb string) bool {
	switch verb {
	case "slack":
		if f.chainResetAt(site) {
			delete(f.Marks, scarfActive)
			f.Marks[scarfRest] = 1
			f.prepareSaltCeasefire()
			f.questItem(f.secondToll.shelf.Jobs[havenRun].Quest.Event, -1)
			f.Progress.Message = f.havenStep(havenRun, 1).Task
		}
	case "draw":
		if site == scarfVane && f.Marks[scarfRest] == 2 && f.Marks[scarfActive] == 0 {
			delete(f.Marks, scarfRest)
			f.chainCall(tenderBit)
			f.Progress.Message = f.chainHint(havenRun, 2)
		}
	default:
		return false
	}
	return true
}
