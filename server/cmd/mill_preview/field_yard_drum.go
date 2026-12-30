package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	yardShift  = "yard:drum"
	drumWick   = "yard:driven"
	drumCalled = 1
	drumBaited = 2
)

type yardDrum struct {
	Price                                                                        int
	Share, Kitchen, Carry                                                        string
	Buy, Short, Alone                                                            string
	Rail, Bait                                                                   point
	Crossing, Home, Warning, Guide, Ring, Feed, Start, Clear, Back, Stock, Press string
}

func (d *yardDrum) check(f *fieldSession) error {
	yard := &f.secondToll.coal.Yard
	if strings.Count(d.Share, "%d") != 2 || d.Kitchen == "" || d.Carry == "" || d.Price <= 0 || strings.Count(d.Buy, "%d") != 1 || strings.Count(d.Warning, "%d") != 1 || d.Short == "" || d.Alone == "" {
		return fmt.Errorf("invalid pay drum bait")
	}
	if len(yard.Jobs[3].Steps) == 0 || f.material(yard.Pay[0]).Use != "Eat" || slices.Contains([]string{d.Crossing, d.Home, d.Warning, d.Guide, d.Feed, d.Clear, d.Back, d.Stock, d.Press}, "") || strings.Count(d.Ring, "%s") != 1 || strings.Count(d.Start, "%s") != 1 {
		return fmt.Errorf("incomplete pay drum")
	}
	station := f.place(yard.Jobs[3].Steps[0].Site)
	if d.Rail.dist(station.point) < 8 || d.Rail.dist(station.point) > 18 || !f.mesh.clear(d.Rail, station.point) || !f.mesh.clear(d.Bait, d.Bait) {
		return fmt.Errorf("unreachable pay drum patrol")
	}
	return nil
}

func (f *fieldSession) hoistReturn(q questDef) string {
	if f.Marks[yardShift] != 0 {
		d := &f.secondToll.coal.Yard.Drum
		switch q.ID {
		case "coal_reflector":
			return d.Crossing
		case "coal_lift":
			return d.Home
		}
	}
	return q.ReturnNote
}

func (f *fieldSession) drumReady() bool {
	return f.Marks[yardShift] == drumCalled && !f.secondToll.coal.Yard.Signal.armed(f)
}

func (f *fieldSession) drumStock(site string) bool {
	if f.Marks[yardShift] == 0 || f.done("coal_lift") {
		return false
	}
	d := &f.secondToll.coal.Yard
	return site == d.Jobs[3].Steps[0].Site && f.progress(d.Jobs[3].Quest) == 1 && f.Marks["accepted:coal_lift"] > 0
}

func (f *fieldSession) shiftChewer(state int) {
	f.Marks[yardShift] = state
	if e := f.foe(yardChewer); e != nil && !e.Chasing && !f.Contract.owns(e.ID) {
		e.Returning = true
	}
	f.dirty = true
}

func (f *fieldSession) drumGuard(id string) *foeState {
	if e := f.foe(id); e != nil && !e.Chasing && e.Muster == "" && !f.Contract.owns(id) && !f.wardedPatrol(e) {
		return e
	}
	return nil
}

func (f *fieldSession) drumBait() bool {
	item := f.secondToll.coal.Yard.Pay[0]
	return f.drumGuard(yardChewer) != nil && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) drumCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.coal.Yard.Drum
	names := []string{}
	for _, id := range []string{yardWick, yardChewer} {
		if e := f.drumGuard(id); e != nil {
			names = append(names, e.Name)
		}
	}
	if len(names) == 0 {
		add("0:0", d.Clear)
		return
	}
	add("0:0", fmt.Sprintf(d.Ring, strings.Join(names, " + ")))
	if f.drumGuard(yardChewer) == nil {
		return
	}
	switch {
	case f.drumBait():
		add("lure", d.Feed)
	case f.Gold >= d.Price:
		add("buy-lure", fmt.Sprintf(d.Buy, d.Price))
	default:
		c.Question = d.Short
	}
}

func (f *fieldSession) ringDrum(site, verb, event string) {
	if !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	yard := &f.secondToll.coal.Yard
	switch verb {
	case "lure":
		if !f.drumBait() || !f.take(yard.Pay[0], 1) {
			return
		}
		f.shiftChewer(drumBaited)
	case "buy-lure":
		if f.Gold < yard.Drum.Price || f.drumGuard(yardChewer) == nil || f.drumBait() {
			return
		}
		f.Gold -= yard.Drum.Price
		f.shiftChewer(drumBaited)
	case "0:0":
	default:
		return
	}
	f.questItem(event, 1)
	names := []string{}
	for _, id := range []string{yardWick, yardChewer} {
		if e := f.drumGuard(id); e != nil {
			e.Chasing, e.Muster, e.Timer = true, site, 1.25
			if len(names) == 0 {
				f.Target = id
			}
			names = append(names, e.Name)
		}
	}
	f.Progress.Message = f.hoistStep(&yard.Jobs[3], 1).Task
	if len(names) > 0 {
		f.rider = ""
		f.Progress.Message = fmt.Sprintf(yard.Drum.Start, strings.Join(names, " + "))
	}
}

func (f *fieldSession) yardPortions() (int, int, bool) {
	if f.Marks[roadSupper] != 1 || f.Progress.Size < 2 || !f.upperKitchen() || !f.onUpperRoad() || f.inBattle() || f.departed() || f.supply.Cast != "" || f.engaging != "" {
		return 0, 0, false
	}
	s := f.secondToll.dive.Supper
	hungry, health, mana := 0, 0, 0.
	for i := range f.Progress.Size {
		hp, mp := f.Progress.HP[i], f.Mana[i]
		if hp <= 0 {
			continue
		}
		maximum := f.member(f.Progress, i).MaxHP
		if hp*100 <= s.Threshold*maximum || mp <= float64(s.Threshold) {
			hungry++
		}
		health += min(max(0, maximum-hp), f.afterWound(i, (maximum*s.Recover+50)/100))
		mana += min(float64(fieldMaxMana)-mp, float64(s.Recover))
	}
	return health, int(math.Round(mana)), hungry >= 2
}

func (f *fieldSession) offerYardSupper(add func(string, string)) {
	if hp, mp, ok := f.yardPortions(); ok {
		add("serve:"+f.supperTicket(), fmt.Sprintf(f.secondToll.coal.Yard.Drum.Share, hp, mp))
	}
}
