package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	inletWatch  = "choir:watch"
	inletPrimed = "choir:primed"
	inletCaller = "choir_caller"
	inletRunner = "choir_runner"
	inletHound  = "choir_hound"
)

type inletRule struct {
	Item, Offer, Need, First, Flank, Final, Rinse string
	Percent                                       int
}

func inletBit(id string) int {
	switch id {
	case inletCaller:
		return 1
	case inletRunner:
		return 2
	case inletHound:
		return 4
	}
	return 0
}

func (d *inletRule) check(f *fieldSession) error {
	if d.Percent <= 0 || d.Percent > 100 || f.material(d.Item).ID == "" || slices.Contains([]string{d.First, d.Flank, d.Final, d.Need}, "") || strings.Count(d.Offer, "%d") != 1 || strings.Count(d.Rinse, "%d") != 1 {
		return fmt.Errorf("invalid inlet defense")
	}
	job := f.secondToll.coal.Choir.Jobs[0]
	gauge := f.place(job.Steps[1].Site)
	found := 0
	for _, p := range f.world.Patrols {
		if bit := inletBit(p.ID); bit != 0 {
			if p.Level != job.Quest.Level || p.Opener == nil || !f.inChoir(p.point) || !f.mesh.clear(gauge.point, p.point) || gauge.dist(p.point)+interactionReach > pursuitRange {
				return fmt.Errorf("unreachable inlet wave %s", p.ID)
			}
			found |= bit
		}
	}
	if found != 7 {
		return fmt.Errorf("missing inlet wave")
	}
	return nil
}

func (f *fieldSession) inletCue() string {
	d := &f.secondToll.coal.Choir.Lamps.Inlet
	if f.Marks[shuntFit] == splitFlank {
		switch f.Marks[inletWatch] {
		case inletBit(inletHound):
			return f.secondToll.coal.Choir.Shunt.Pen
		case inletBit(inletRunner):
			return f.secondToll.coal.Choir.Shunt.Runner
		}
	}
	switch f.Marks[inletWatch] {
	case inletBit(inletCaller):
		return d.First
	case 0:
		return ""
	default:
		return d.Flank
	}
}

func (f *fieldSession) callInlet(id string) {
	f.revivePatrol(id)
	if e := f.foe(id); e != nil {
		e.Chasing = true
		e.Muster = f.secondToll.coal.Choir.Jobs[0].Steps[1].Site
		f.Target = id
	}
}

func (f *fieldSession) startInlet(prime bool) {
	d := &f.secondToll.coal.Choir.Lamps.Inlet
	if prime {
		if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" || !f.take(d.Item, 1) {
			f.Progress.Message = d.Need
			return
		}
		f.Marks[inletPrimed] = 1
		f.Marks[bridgeAlarm] = bridgeWet
	} else {
		f.Marks[bridgeAlarm] = bridgeDry
	}
	f.Marks[inletWatch] = inletBit(inletCaller)
	f.changeLamps(lampDefend, 0)
	f.callInlet(inletCaller)
}

func (f *fieldSession) holdingInlet() bool {
	wave := f.Marks[inletWatch]
	if wave == 0 {
		e := f.foe(lampLeech)
		return e != nil && e.Chasing
	}
	for _, id := range [...]string{inletCaller, inletRunner, inletHound} {
		if wave&inletBit(id) != 0 {
			if e := f.foe(id); e == nil || !e.Chasing {
				return false
			}
		}
	}
	return true
}

func (f *fieldSession) clearInlet(id string) {
	wave := f.Marks[inletWatch]
	if f.Marks[lampPhase] != lampDefend || wave&inletBit(id) == 0 {
		return
	}
	f.dirty = true
	wave &^= inletBit(id)
	if f.Marks[shuntFit] == splitFlank && (id == inletCaller || id == inletHound) {
		next := inletHound
		if id == inletHound {
			next = inletRunner
		}
		f.Marks[inletWatch] = inletBit(next)
		f.callInlet(next)
		f.Progress.Message = f.lampCue()
		return
	}
	if id == inletCaller {
		f.Marks[inletWatch] = inletBit(inletRunner) | inletBit(inletHound)
		f.callInlet(inletHound)
		f.callInlet(inletRunner)
		f.Progress.Message = f.lampCue()
		return
	}
	if wave != 0 {
		f.Marks[inletWatch] = wave
		if f.Target == "" {
			f.Target = inletRunner
			if wave == inletBit(inletHound) {
				f.Target = inletHound
			}
		}
		return
	}
	delete(f.Marks, inletWatch)
	d := &f.secondToll.coal.Choir.Lamps.Inlet
	f.callInlet(lampLeech)
	f.Progress.Message = d.Final
	if f.Marks[inletPrimed] != 0 {
		delete(f.Marks, inletPrimed)
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			f.restoreHealth(f.Leader, i, (d.Percent*f.member(f.Progress, i).MaxHP+50)/100, true, "")
			f.Mana[i] = min(fieldMaxMana, f.Mana[i]+fieldMaxMana*float64(d.Percent)/100)
		}
		f.Progress.Message = fmt.Sprintf(d.Rinse, d.Percent)
	}
}
