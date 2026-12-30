package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	ferraCaught   = "choir:catch"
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

type sidingCatch struct {
	Offset, Radius       float64
	Name, Pitch, Clear   string
	Choice, Task, Report [2]string
}

type cartDiversion struct {
	Ferra                                                                                  sidingCatch
	Seconds                                                                                int
	Choice, Risk, Direct, Ring, Return, Miss, Back, Fight, Defend, Lost, Fitted, Recovered string
	Lure, Task                                                                             [2]string
}

func (d *cartDiversion) check(f *fieldSession) error {
	start := f.place(cartStart)
	a := d.Ferra
	if strings.Count(a.Pitch, "%d") != 1 || a.Offset <= a.Radius+interactionReach || a.Offset+a.Radius > musterRadius || a.Radius < foeMeleeReach || slices.Contains([]string{a.Name, a.Pitch, a.Clear, a.Choice[0], a.Choice[1], a.Task[0], a.Task[1], a.Report[0], a.Report[1]}, "") {
		return fmt.Errorf("invalid siding catch")
	}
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

func (f *fieldSession) signalSeconds() int {
	d := &f.secondToll.coal
	seconds := d.Choir.Trolley.Signal.Seconds
	if f.Marks[pigletWire] == pigletCoil {
		seconds += d.Sounding.Leaf.Snare.Seconds
	}
	return seconds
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
		s.Line = fmt.Sprintf(d.Back, f.signalSeconds())
		s.Choices = []string{d.Ring}
	case cartQuiet:
		s.Task = fmt.Sprintf(d.Return, max(0, int(math.Ceil((float64(f.Marks[cartUntil])-f.Elapsed*1000)/1000))))
		s.Choices = nil
	case cartDefend:
		s.Task = d.Defend
		if f.ferraChase() {
			s.Task = d.Ferra.Task[k]
		}
		s.Choices = nil
	default:
		s.Task = d.Choice
		if f.Marks[cartSignal] == cartRetry {
			s.Task = d.Miss
		}
		s.Choices = []string{d.Lure[k], d.Fight}
		pitch := d.Risk
		if f.ferraReady() {
			pitch = d.Ferra.Pitch
			s.Choices = append(s.Choices, d.Ferra.Choice[k])
		}
		s.Line = fmt.Sprintf(pitch, f.signalSeconds())
		if f.Marks[pigletWire] == pigletCoil {
			s.Line += " " + f.secondToll.coal.Sounding.Leaf.Snare.Brace
		}
		if f.wideShoe() {
			s.Line += " " + d.Direct
		} else {
			s.Line += " " + d.Fitted
		}
	}
	return s
}

func (f *fieldSession) signalReply(verb string) {
	switch f.Marks[cartSignal] {
	case cartChoose, cartRetry:
		switch verb {
		case "divert:0":
			f.Marks[cartSignal] = cartRing
		case "divert:1", "divert:2":
			if verb == "divert:2" && !f.ferraReady() {
				return
			}
			f.Marks[cartSignal] = cartDefend
			f.revivePatrol(cartThief)
			if e := f.foe(cartThief); e != nil {
				if verb == "divert:2" {
					e.Muster = cartStart
				}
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
		f.Marks[cartUntil] = int(math.Ceil(f.Elapsed*1000)) + 1000*f.signalSeconds()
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
			if e.Muster == cartStart {
				at := f.ferraCatch()
				r := d.Signal.Ferra.Radius
				if e.dist(at) <= r && f.anchor().dist(at) <= r {
					delete(f.Marks, cartSignal)
					f.questItem(ferraCaught, 1)
					f.prepareSow()
					f.Progress.Message = d.Signal.Ferra.Clear
				}
			}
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

func (f *fieldSession) ferraReady() bool {
	return f.Marks[coalPicker] == 2 && f.done("coal_brake") && f.bottlesSent() && f.done("coal_lift") && !f.extraFelt() && f.Marks[bottlePaid] == 0
}

func (f *fieldSession) ferraChase() bool {
	if f.Marks[cartSignal] != cartDefend {
		return false
	}
	e := f.foe(cartThief)
	return e != nil && e.Muster == cartStart
}

func (f *fieldSession) ferraCatch() point {
	at := f.place(cartStart).point
	at.X += float64(2*f.shoalIndex(choirRoof)-1) * f.secondToll.coal.Choir.Trolley.Signal.Ferra.Offset
	return at
}
