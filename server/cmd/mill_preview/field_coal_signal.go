package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	cartThief     = "choir_chain"
	cartSignal    = "choir:signal"
	cartUntil     = "choir:quiet"
	cartRecovered = 2
)

const (
	cartChoose = iota + 1
	cartRing
	cartQuiet
	cartRetry
	cartDefend
)

type cartDiversion struct {
	Seconds                                                                                int
	Choice, Risk, Direct, Ring, Return, Miss, Back, Fight, Defend, Lost, Fitted, Recovered string
	Lure, Task                                                                             [2]string
}

func (d *cartDiversion) check(f *fieldSession) error {
	start := f.place(cartStart)
	if d.Seconds <= 0 || slices.Contains([]string{d.Choice, d.Risk, d.Direct, d.Ring, d.Return, d.Miss, d.Back, d.Fight, d.Defend, d.Lost, d.Fitted, d.Recovered, d.Lure[0], d.Lure[1], d.Task[0], d.Task[1]}, "") {
		return fmt.Errorf("missing slate diversion")
	}
	if len(f.rules.Levels) < f.secondToll.coal.Choir.Jobs[4].Quest.Level {
		return nil
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == cartThief && p.Level == f.secondToll.coal.Choir.Jobs[4].Quest.Level && p.Opener != nil && p.dist(start.point)+interactionReach <= p.Opener.Reach && f.mesh.clear(p.point, start.point)
	}) {
		return fmt.Errorf("missing slate guard")
	}
	return nil
}

func (f *fieldSession) signalStep(s riverStep) riverStep {
	d := &f.secondToll.coal.Choir.Trolley.Signal
	k := f.shoalIndex(choirRoof)
	s.Site = cartStart
	s.Retry = ""
	switch f.Marks[cartSignal] {
	case cartRing:
		s.Site = []string{hoodEast, hoodWest}[k]
		s.Task = d.Task[k]
		s.Line = fmt.Sprintf(d.Back, d.Seconds)
		s.Choices = []string{d.Ring}
	case cartQuiet:
		s.Task = fmt.Sprintf(d.Return, max(0, int(math.Ceil((float64(f.Marks[cartUntil])-f.Elapsed*1000)/1000))))
		s.Choices = nil
	case cartDefend:
		s.Task = d.Defend
		s.Choices = nil
	default:
		s.Task = d.Choice
		if f.Marks[cartSignal] == cartRetry {
			s.Task = d.Miss
		}
		s.Line = fmt.Sprintf(d.Risk, d.Seconds)
		if f.wideShoe() {
			s.Line += " " + d.Direct
		} else {
			s.Line += " " + d.Fitted
		}
		s.Choices = []string{d.Lure[k], d.Fight}
	}
	return s
}

func (f *fieldSession) signalReply(verb string) {
	d := &f.secondToll.coal.Choir.Trolley.Signal
	switch f.Marks[cartSignal] {
	case cartChoose, cartRetry:
		switch verb {
		case "divert:0":
			f.Marks[cartSignal] = cartRing
		case "divert:1":
			f.Marks[cartSignal] = cartDefend
			f.revivePatrol(cartThief)
			if e := f.foe(cartThief); e != nil {
				e.Chasing = true
				f.Target = cartThief
			}
		default:
			return
		}
	case cartRing:
		if verb != "divert:ring" {
			return
		}
		f.Marks[cartSignal] = cartQuiet
		f.Marks[cartUntil] = int(math.Ceil(f.Elapsed*1000)) + 1000*d.Seconds
	default:
		return
	}
	f.dirty = true
	f.Progress.Message = f.choirStep(4, 1).Task
}

func (f *fieldSession) advanceSignal() {
	d := &f.secondToll.coal.Choir.Trolley
	switch f.Marks[cartSignal] {
	case cartDefend:
		e := f.foe(cartThief)
		if e != nil && !f.departed() && f.inChoir(f.anchor()) && e.Chasing {
			return
		}
		f.Marks[cartSignal] = cartChoose
		f.prepareSow()
		f.Progress.Message = d.Signal.Lost
	case cartQuiet:
		if f.departed() || f.Elapsed*1000 >= float64(f.Marks[cartUntil]) {
			f.Marks[cartSignal] = cartRetry
			f.Progress.Message = d.Signal.Miss
		} else if f.near(f.place(cartStart)) {
			delete(f.Marks, cartSignal)
			f.Progress.Message = d.Start
		} else {
			return
		}
		delete(f.Marks, cartUntil)
	default:
		return
	}
	f.dirty = true
}
