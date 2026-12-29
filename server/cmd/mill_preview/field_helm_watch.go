package main

import (
	"fmt"
	"slices"
)

const (
	helmWatch = "tidal:helmwatch"
	watchWon  = "tidal:watchwon"
)

const (
	watchCalled = iota + 1
	watchHound
	watchGap
	watchSling
	watchFinal
)

type helmChallenge struct {
	Deck                [2]point
	Cue                 [5]string
	Reset, Paid, Record string
}

func (w helmChallenge) check(f *fieldSession) error {
	j := f.secondToll.shoals.Jobs[16]
	if len(j.Steps) != 2 || len(j.Steps[0].Choices) != 2 || j.Steps[0].Correct != 0 || slices.Contains(w.Cue[:], "") || w.Reset == "" || w.Paid == "" || w.Record == "" {
		return fmt.Errorf("invalid helm challenge")
	}
	wheel := f.place(j.Steps[1].Site)
	for _, at := range w.Deck {
		if at.dist(wheel.point) > 7 || f.shoalIsland(at) != 4 {
			return fmt.Errorf("watch cannot reach helm")
		}
	}
	return nil
}

func (f *fieldSession) helmGuard() string {
	switch f.Marks[helmWatch] {
	case watchHound:
		return westMastiff
	case watchSling:
		return eastSlinger
	}
	return ""
}

func (f *fieldSession) watchHint() string {
	stage := f.Marks[helmWatch]
	if stage < watchCalled || stage > watchFinal {
		return ""
	}
	return f.secondToll.shoals.Lightship.Watch.Cue[stage-watchCalled]
}

func (f *fieldSession) resetHelmWatch() {
	if f.Marks[helmWatch] == 0 {
		return
	}
	delete(f.Marks, helmWatch)
	delete(f.Marks, lightActive)
	delete(f.Marks, f.secondToll.shoals.Jobs[16].Quest.Event)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == lightCaptain || lightGuardBit(e.ID) != 0 {
			e.disengage()
			e.HP, e.Returning = 0, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
	f.Progress.Message = f.secondToll.shoals.Lightship.Watch.Reset
	f.dirty = true
}

func (f *fieldSession) callHelmGuard(stage int) {
	f.Marks[helmWatch] = stage
	id := f.helmGuard()
	f.revivePatrol(id)
	i, e := f.liveFoe(id)
	if e == nil {
		f.resetHelmWatch()
		return
	}
	e.point = f.currentPatrol(i).point
	e.Chasing = true
	e.Timer = 1.25
	f.Progress.Message = f.watchHint()
	f.dirty = true
}

func (f *fieldSession) advanceHelmWatch() {
	stage := f.Marks[helmWatch]
	if stage == 0 {
		return
	}
	e := f.foe(lightCaptain)
	if e == nil || f.Marks[lightActive] != haulCrew || stage < watchCalled || stage > watchFinal || !f.inShoals(f.anchor()) {
		f.resetHelmWatch()
		return
	}
	if stage == watchCalled {
		if e.Chasing {
			f.callHelmGuard(watchHound)
		}
		return
	}
	if !e.Chasing {
		f.resetHelmWatch()
		return
	}
	if id := f.helmGuard(); id != "" {
		if guard := f.foe(id); guard == nil || !guard.Chasing {
			f.resetHelmWatch()
		}
		return
	}
	if stage == watchGap && e.HP <= f.helmThreshold(e) {
		f.callHelmGuard(watchSling)
	}
}

func (f *fieldSession) helmThreshold(e *foeState) int {
	return int(float64(e.MaxHP) * f.secondToll.shoals.Lightship.Phases[1].Threshold / 100)
}

func (f *fieldSession) helmDamage(e *foeState, damage int) int {
	switch f.Marks[helmWatch] {
	case watchCalled, watchHound, watchSling:
		return 0
	case watchGap:
		floor := f.helmThreshold(e)
		return min(damage, max(0, e.HP-floor))
	}
	return damage
}

func (f *fieldSession) dropHelmGuard(e *foeState) bool {
	if lightGuardBit(e.ID) == 0 || f.helmGuard() != e.ID {
		return false
	}
	f.Marks[helmWatch]++
	e.Respawn = 0
	f.Progress.Message = f.watchHint()
	f.dirty = true
	return true
}
