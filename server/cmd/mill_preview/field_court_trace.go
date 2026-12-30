package main

import (
	"fmt"
	"slices"
)

const (
	courtStain = "salt:pressInk"
	cutterID   = "dive_bailiff"
	cageID     = "dive_watch"
	inkID      = "dive_spill"
)

type courtTrace struct {
	Item, Lead, Marked, Route, Clean, Wash, Short, Washed, Brace, Stacked string
	Reach                                                                 float64
	Echo                                                                  patrolStrike
}

func (d *courtTrace) check(f *fieldSession) error {
	if f.material(d.Item).ID == "" || slices.Contains([]string{d.Lead, d.Marked, d.Route, d.Clean, d.Wash, d.Short, d.Washed, d.Brace, d.Stacked, d.Echo.Name, d.Echo.Warning}, "") || d.Reach <= 0 || d.Reach > pursuitRange || d.Echo.Windup < 2 || d.Echo.Radius <= 0 || d.Echo.Impact <= 0 {
		return fmt.Errorf("invalid Customs ink trail")
	}
	return nil
}

func (f *fieldSession) traceWing(id string) bool {
	if f.Marks["cleared:"+id] != 0 {
		return false
	}
	j, _, s := f.currentDive()
	return j != nil && s.Enemy == id && j.Quest.ID != diveFinal
}

func (f *fieldSession) pressSpill(e *foeState, exposed int) bool {
	if !f.traceWing(e.ID) {
		return false
	}
	d := &f.secondToll.dive.Trace
	stained := f.Marks[courtStain] != 0
	if e.ID != inkID && exposed > 0 && !stained {
		f.Marks[courtStain] = 1
		f.Progress.Message = d.Marked
		f.dirty = true
	}
	if e.ID == cutterID || e.ID == inkID && f.Marks[diveRinse] != 0 {
		return false
	}
	if !stained && (e.ID != inkID || exposed < 2) {
		return false
	}
	far := -1
	for i := range f.Progress.Size {
		if f.insideImpact(i, e.point, d.Reach) && (far < 0 || e.dist(f.Members[i]) > e.dist(f.Members[far])) {
			far = i
		}
	}
	if far < 0 {
		return false
	}
	f.markCast(e, d.Echo.Name, d.Echo.Windup, d.Echo.Radius, f.Members[far])
	return true
}

func (f *fieldSession) washStain(site string) bool {
	d := &f.secondToll.dive
	return site == d.Stops[1] && f.Marks[courtStain] != 0 && !f.done("salt_wash")
}

func (f *fieldSession) haveWashWater() bool {
	id := f.secondToll.dive.Trace.Item
	if f.count(id) == 0 {
		return false
	}
	_, risk := f.supplyRisk("", map[string]int{id: 1})
	return risk == ""
}

func (f *fieldSession) wipePressInk(site string) {
	if !f.washStain(site) || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	d := &f.secondToll.dive.Trace
	if !f.haveWashWater() || !f.take(d.Item, 1) {
		f.Progress.Message = d.Short
		return
	}
	delete(f.Marks, courtStain)
	f.Progress.Message = d.Washed
	f.dirty = true
}
