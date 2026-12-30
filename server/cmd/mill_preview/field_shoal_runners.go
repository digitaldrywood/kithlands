package main

import (
	"fmt"
	"slices"
)

const (
	lampRoad     = "shoal:runners"
	wickWatch    = "shoal:lamp-watch"
	lampEast     = 1
	lampSaved    = 2
	lampCleared  = 3
	lampRunner   = "shoal_wick"
	lampKeeper   = "shoal_tongs"
	lampFugitive = "shoal_fugitive"
)

type lampRunners struct {
	Offer, Flash, Fight, Challenge, Lost, East, Saved, Clear, Lead, Freight, Escort string
}

func lampRunnerBit(id string) int {
	switch id {
	case lampRunner:
		return 1
	case lampKeeper:
		return 2
	case lampFugitive:
		return 4
	}
	return 0
}

func (f *fieldSession) checkLampRunners() error {
	d := &f.secondToll.shoals
	h := d.Runners
	if slices.Contains([]string{h.Offer, h.Flash, h.Fight, h.Challenge, h.Lost, h.East, h.Saved, h.Clear, h.Lead, h.Freight, h.Escort}, "") {
		return fmt.Errorf("incomplete lamp rescue")
	}
	seen := 0
	for _, p := range f.world.Patrols {
		bit := lampRunnerBit(p.ID)
		if bit == 0 {
			continue
		}
		site, level := d.Jobs[8].Steps[1].Site, 17
		if p.ID == lampFugitive {
			site, level = d.Jobs[9].Steps[0].Site, 18
		}
		a := f.place(site).point
		if p.Level != level || !p.OwnPace || p.PacePhase <= 0 || p.Opener == nil || p.FollowUp == nil || p.dist(a) > musterRadius || !f.mesh.clear(p.point, a) {
			return fmt.Errorf("invalid lamp runner %s", p.ID)
		}
		seen |= bit
	}
	if seen != 7 {
		return fmt.Errorf("missing lamp runners")
	}
	return nil
}

func (f *fieldSession) flashLamp(site string) {
	d := &f.secondToll.shoals
	if site != d.Jobs[8].Steps[1].Site || !f.near(f.place(site)) || f.inBattle() || f.departed() || f.Marks[lampRoad] != 0 || f.Marks[wickWatch] != 0 {
		return
	}
	f.rider = ""
	f.Marks[wickWatch] = 3
	for _, id := range []string{lampRunner, lampKeeper} {
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Muster = site
			e.Chasing = true
		}
	}
	f.Target = lampRunner
	f.Progress.Message = d.Runners.Fight
	f.dirty = true
}

func (f *fieldSession) checkLampWatch() {
	d := &f.secondToll.shoals
	if len(d.Jobs) < 10 {
		return
	}
	if f.Marks[lampRoad] == lampEast {
		if f.Marks[wickWatch] == 0 && f.Marks["accepted:shoal_post"] != 0 && !f.done("shoal_post") && f.progress(d.Jobs[9].Quest) == 0 {
			f.Marks[wickWatch] = 4
			f.revivePatrol(lampFugitive)
			f.dirty = true
		}
		return
	}
	for _, id := range []string{lampRunner, lampKeeper} {
		if f.Marks[wickWatch]&lampRunnerBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			delete(f.Marks, wickWatch)
			f.prepareLightship()
			f.Progress.Message = d.Runners.Lost
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) lampDown(bit int) {
	mask := f.Marks[wickWatch]
	if mask&bit == 0 {
		return
	}
	f.dirty = true
	if left := mask &^ bit; left != 0 {
		f.Marks[wickWatch] = left
		return
	}
	delete(f.Marks, wickWatch)
	d := &f.secondToll.shoals
	if bit == 4 {
		f.Marks[lampRoad] = lampCleared
		f.Progress.Message = d.Runners.Clear
		return
	}
	f.Marks[lampRoad] = lampSaved
	f.Progress.Message = d.Runners.Saved
}

func (f *fieldSession) lampFlag(s riverStep) riverStep {
	h := f.secondToll.shoals.Runners
	switch f.Marks[lampRoad] {
	case lampEast:
		s.Task = h.East
	case lampCleared:
		s.Task = h.Clear
	case lampSaved:
		s.Line = h.Lead
		s.Choices[1] = h.Freight
		if len(s.Choices) > 2 {
			s.Choices[2] = h.Escort
			s.Line += " " + f.tidePilotCue() + "."
		}
	}
	return s
}
