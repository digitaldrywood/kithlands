package main

import (
	"fmt"
	"slices"
)

const (
	grateWave   = "choir:grate"
	grateResult = "choir:fitters"
	grateWon    = 1
	grateCrawl  = 2
	grateWedge  = 16
)

type grateRescue struct {
	Item, Offer, Lift, Wedge, Need, Hold, Second, Return, Clear, Relay, Signal, Low string
	Outcome                                                                         []string
}

var grateCrew = [...]string{"choir_east_hound", "choir_east_mite", "choir_west_hound", "choir_west_mite"}

func grateBit(id string) int {
	if i := slices.Index(grateCrew[:], id); i >= 0 {
		return 1 << i
	}
	return 0
}

func (d *grateRescue) check(f *fieldSession) error {
	if f.material(d.Item).ID == "" || len(d.Outcome) != 2 || slices.Contains(d.Outcome, "") || slices.Contains([]string{d.Offer, d.Lift, d.Wedge, d.Need, d.Hold, d.Second, d.Return, d.Clear, d.Relay, d.Signal, d.Low}, "") {
		return fmt.Errorf("invalid foot valve rescue")
	}
	seen := 0
	j := f.secondToll.coal.Choir.Jobs[1]
	if len(j.Steps) < 3 || len(j.Reverse) < 2 {
		return fmt.Errorf("missing foot valve")
	}
	for _, p := range f.world.Patrols {
		if bit := grateBit(p.ID); bit != 0 {
			s := j.Steps[1]
			if bit > 2 {
				s = j.Reverse[1]
			}
			pt := f.place(s.Site).point
			if p.Level != j.Quest.Level || p.Opener == nil || !f.inChoir(p.point) || !f.mesh.clear(pt, p.point) || pt.dist(p.point)+interactionReach > pursuitRange {
				return fmt.Errorf("invalid grate patrol %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != grateWedge-1 {
		return fmt.Errorf("missing grate patrols")
	}
	return nil
}

func (f *fieldSession) grateStep(s *riverStep) {
	d := &f.secondToll.coal.Choir.Grate
	s.Line += " " + d.Offer
	if f.Marks[grateWave] != 0 {
		s.Task = d.Hold
		s.Choices = nil
	}
}

func (f *fieldSession) openGrate(verb string) {
	d := &f.secondToll.coal.Choir.Grate
	start := 2 * f.choirSupply()
	wave := 3 << start
	switch verb {
	case "grate:wedge":
		if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" || !f.take(d.Item, 1) {
			f.Progress.Message = d.Need
			return
		}
		wave = (1 << start) | grateWedge
	case "grate:lift":
	default:
		return
	}
	f.Marks[grateWave] = wave
	f.dirty = true
	f.callGrate()
	f.Progress.Message = d.Hold
}

func (f *fieldSession) callGrate() {
	site := f.choirStep(1, 1).Site
	for i, id := range grateCrew {
		if f.Marks[grateWave]&(1<<i) == 0 {
			continue
		}
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Muster = site
			e.Chasing = true
			f.Target = id
		}
	}
}

func (f *fieldSession) grateDefeat(bit int) {
	wave := f.Marks[grateWave]
	if wave&bit == 0 {
		return
	}
	d := &f.secondToll.coal.Choir
	f.dirty = true
	wave &^= bit
	if wave == grateWedge {
		f.Marks[grateWave] = bit << 1
		f.callGrate()
		f.Progress.Message = d.Grate.Second
	} else if wave != 0 {
		f.Marks[grateWave] = wave
	} else {
		delete(f.Marks, grateWave)
		q := d.Jobs[1].Quest
		if f.Marks["accepted:"+q.ID] != 0 && f.progress(q) == 1 {
			f.Marks[grateResult] = grateWon
			f.questItem(q.Event, 1)
			f.Progress.Message = d.Grate.Clear
		}
	}
}

func (f *fieldSession) checkGrate() {
	wave := f.Marks[grateWave]
	for i, id := range grateCrew {
		if wave&(1<<i) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			delete(f.Marks, grateWave)
			f.prepareSow()
			f.dirty = true
			f.Progress.Message = f.secondToll.coal.Choir.Grate.Return
			return
		}
	}
}
