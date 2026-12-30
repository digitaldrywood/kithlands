package main

import (
	"fmt"
	"slices"
)

const (
	lighterMark  = "basin:lighter"
	lighterPole  = "basin_poler"
	lighterSling = "basin_slinger"
	lighterBoth  = 3
	lighterWon   = 4
	lighterHold  = 8
	lighterPlan  = 16
)

type basinLighter struct {
	Leak, BreakAway                             float64
	Warn, Risk, Load, Fight, Ready, Away, Split string
	Check, Help, Feed, Rest, Back, Second       string
}

func (f *fieldSession) checkLighter() error {
	d := &f.secondToll.basin
	j := d.Jobs[basinTow]
	a := d.Tow.Lighter
	if a.Leak <= d.Tow.Leak[1] || a.BreakAway < 12 || slices.Contains([]string{a.Warn, a.Risk, a.Load, a.Fight, a.Ready, a.Away, a.Split, a.Check, a.Help, a.Feed, a.Rest, a.Back, a.Second}, "") {
		return fmt.Errorf("incomplete lighter instructions")
	}
	store := f.place(j.Steps[0].Site)
	for _, id := range []string{lighterPole, lighterSling} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Group == "basin_lighter" && p.OwnPace && p.AssistRange >= 10 && p.Level == j.Quest.Level && p.dist(store.point) < 5 && f.mesh.clear(p.point, store.point)
		}) {
			return fmt.Errorf("invalid Pole Reach guard %s", id)
		}
	}
	return nil
}

func lighterBit(id string) int {
	switch id {
	case lighterPole:
		return 1
	case lighterSling:
		return 2
	}
	return 0
}

func (f *fieldSession) lighterDrop(id string) bool {
	bit := lighterBit(id)
	if bit == 0 {
		return false
	}
	remaining := f.Marks[lighterMark]
	if remaining&bit != 0 {
		remaining &^= bit
		if remaining == lighterHold {
			f.Progress.Message = f.secondToll.basin.Tow.Lighter.Rest
		} else if remaining == 0 {
			remaining = lighterWon
			f.Progress.Message = f.secondToll.basin.Tow.Lighter.Ready
		}
		f.Marks[lighterMark] = remaining
		f.dirty = true
	}
	return true
}

func (f *fieldSession) checkLighterLine() {
	d := &f.secondToll.basin
	a := d.Tow.Lighter
	if f.anchor().dist(f.place(d.Jobs[basinTow].Steps[0].Site).point) >= a.BreakAway {
		f.abandonLighter()
		f.Progress.Message = a.Away
	}
}

func (f *fieldSession) abandonLighter() {
	if f.Marks[lighterMark]&lighterBoth == 0 {
		return
	}
	delete(f.Marks, lighterMark)
	f.prepareSaltCeasefire()
	f.dirty = true
}

func (f *fieldSession) lighterMeal() string {
	if !f.done(sieveQuest) || f.Marks[sieveMethod] < 1 {
		return ""
	}
	return f.secondToll.basin.Sieve.Offers[f.shoalIndex(sieveMethod)].Gift
}

func (f *fieldSession) lighterCard(c *councilCard, add func(string, string)) {
	r := &f.secondToll.basin.Tow.Lighter
	c.Clue = r.Help
	if food := f.lighterMeal(); food != "" && f.count(food) > f.ingredientClaims().needed(food) {
		add("feed:"+food, fmt.Sprintf(r.Feed, f.material(food).Name))
	}
	add("fight", r.Risk)
	add("skiff", r.Back)
}

func (f *fieldSession) boardLighter(verb string) bool {
	switch f.Marks[lighterMark] {
	case lighterPlan:
		switch food := f.lighterMeal(); {
		case verb == "fight":
			f.Marks[lighterMark] = lighterBoth
			f.revivePatrol(lighterSling)
		case food != "" && verb == "feed:"+food && f.count(food) > f.ingredientClaims().needed(food) && f.take(food, 1):
			f.Marks[lighterMark] = lighterHold | lighterBit(lighterPole)
		default:
			return false
		}
		f.revivePatrol(lighterPole)
	case lighterHold:
		if verb != "sling" {
			return false
		}
		f.Marks[lighterMark] = lighterBit(lighterSling)
		f.revivePatrol(lighterSling)
	default:
		return false
	}
	return true
}
