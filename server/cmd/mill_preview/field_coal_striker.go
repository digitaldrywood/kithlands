package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	strikerFlask = "choir:delivery"
	strikerWave  = "choir:scavengers"
	strikerFelt  = "choir:felt"
	strikerQuiet = "choir:quiet"
	strikerSite  = choirPrefix + "bell"
	oilWick      = "choir_wick"
	oilPot       = "choir_firepot"
	wickBit      = 1
	potBit       = 2
	wrapDrum     = 1
	coverCrew    = 2
)

type strikerCrew struct {
	Send, Sent, Delivered                                   string
	Water, Ring, Wet, Empty, Alone, Together, Last, Retreat string
	Saved, Offer, Both, Wrapped, Ferra, Later               string
	Choices, Report, Parcel                                 [2]string
}

func strikerBit(id string) int {
	switch id {
	case oilWick:
		return wickBit
	case oilPot:
		return potBit
	}
	return 0
}

func (d *strikerCrew) check(f *fieldSession) error {
	if strings.Count(d.Send, "%d") != 1 || d.Sent == "" || d.Delivered == "" || f.material(d.Water).Use != "Drink" || strings.Count(d.Wet, "%d") != 1 || slices.Contains([]string{d.Ring, d.Empty, d.Alone, d.Together, d.Last, d.Retreat, d.Saved, d.Offer, d.Both, d.Wrapped, d.Ferra, d.Later}, "") || slices.Contains(d.Choices[:], "") || slices.Contains(d.Report[:], "") || slices.Contains(d.Parcel[:], "") {
		return fmt.Errorf("invalid striker crew")
	}
	bell := f.place(strikerSite)
	found := 0
	for _, p := range f.world.Patrols {
		if bit := strikerBit(p.ID); bit != 0 {
			if p.Level != 19 || p.Opener == nil || !f.inChoir(p.point) || !f.mesh.clear(bell.point, p.point) || bell.dist(p.point)+interactionReach > pursuitRange {
				return fmt.Errorf("unreachable striker guard %s", p.ID)
			}
			found |= bit
		}
	}
	if found != wickBit|potBit {
		return fmt.Errorf("missing striker guards")
	}
	return nil
}

func (f *fieldSession) spareFlask() int {
	water := f.secondToll.coal.Choir.Crew.Water
	return f.count(water) - f.ingredientClaims().needed(water)
}

func (f *fieldSession) dispatchFlask(verb string) {
	d := &f.secondToll.coal.Choir.Crew
	if f.Marks[strikerFlask] != 0 || verb != fmt.Sprintf("dispatch:%d", f.count(d.Water)) || f.spareFlask() < 1 || !f.take(d.Water, 1) {
		return
	}
	f.questItem(strikerFlask, 1)
	f.Progress.Message = d.Sent
}

func (f *fieldSession) strikerStep(s riverStep) riverStep {
	d := &f.secondToll.coal.Choir.Crew
	switch f.Marks[strikerWave] {
	case wickBit:
		s.Task, s.Choices = d.Alone, nil
	case potBit:
		s.Task, s.Choices = d.Last, nil
	case wickBit | potBit:
		s.Task, s.Choices = d.Together, nil
	case 0:
		if f.Marks[strikerQuiet] > 0 {
			s.Task, s.Line, s.Choices = d.Saved, d.Offer, d.Choices[:]
			if f.ferraReady() {
				s.Line += " " + d.Ferra
			}
		} else {
			wet := fmt.Sprintf(d.Wet, f.count(d.Water))
			if f.Marks[strikerFlask] == 1 {
				wet = d.Delivered
			}
			s.Choices = []string{s.Choices[0], d.Ring, wet}
		}
	}
	return s
}

func (f *fieldSession) ringRepair(verb string) bool {
	d := &f.secondToll.coal.Choir.Crew
	if f.Marks[strikerWave] != 0 || f.inBattle() || !f.near(f.place(strikerSite)) {
		return false
	}
	if f.Marks[strikerQuiet] > 0 {
		switch verb {
		case "felt:0":
			f.Marks[strikerFelt] = wrapDrum
		case "felt:1":
			f.Marks[strikerFelt] = coverCrew
		default:
			return false
		}
		delete(f.Marks, strikerQuiet)
		return true
	}
	switch verb {
	case "3:0":
		f.Marks[strikerQuiet] = 2
		return true
	case "3:1":
		f.Marks[strikerWave] = wickBit | potBit
	case "3:2":
		if f.Marks[strikerFlask] == 1 {
			f.questItem(strikerFlask, 1)
		} else if f.spareFlask() < 1 || !f.take(d.Water, 1) {
			f.Progress.Message = d.Empty
			return false
		}
		f.Marks[strikerWave] = wickBit
	default:
		return false
	}
	if f.Marks[strikerWave]&potBit != 0 {
		f.callScavenger(oilPot)
	}
	f.callScavenger(oilWick)
	f.dirty = true
	f.Progress.Message = f.choirStep(2, 3).Task
	return false
}

func (f *fieldSession) callScavenger(id string) {
	f.revivePatrol(id)
	if e := f.foe(id); e != nil {
		e.Chasing = true
		e.Muster = strikerSite
		f.Target = id
	}
}

func (f *fieldSession) scavengerDown(bit int) {
	wave := f.Marks[strikerWave]
	if wave&bit == 0 {
		return
	}
	wave &^= bit
	if bit == potBit {
		f.Marks[strikerQuiet] = 1
	}
	if wave == 0 && f.Marks[strikerQuiet] == 0 {
		wave = potBit
		f.callScavenger(oilPot)
	}
	if wave == 0 {
		delete(f.Marks, strikerWave)
	} else {
		f.Marks[strikerWave] = wave
		if wave == wickBit {
			f.Target = oilWick
		} else {
			f.Target = oilPot
		}
	}
	f.dirty = true
	f.Progress.Message = f.choirStep(2, 3).Task
}

func (f *fieldSession) checkScavengers() {
	for _, id := range [...]string{oilWick, oilPot} {
		if f.Marks[strikerWave]&strikerBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			delete(f.Marks, strikerWave)
			delete(f.Marks, strikerQuiet)
			f.prepareSow()
			f.dirty = true
			f.Progress.Message = f.secondToll.coal.Choir.Crew.Retreat
			return
		}
	}
}

func (f *fieldSession) extraFelt() bool {
	return f.Marks[ferraCaught] == 1 || f.Marks[strikerFelt] == coverCrew
}
