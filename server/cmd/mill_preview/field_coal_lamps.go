package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	lampPhase = "choir:lamps"
	lampUntil = "choir:pressure"
	lampMiss  = "choir:miss"
	lampCrew  = "choir:crew"
	lampLeech = "choir_leech"
)

const (
	lampChoice = iota + 1
	lampFirst
	lampSecond
	lampReturn
	lampDefend
	lampRetest
)

const (
	crewAbove = iota + 1
	crewBelow
)

type lampRule struct {
	Inlet                                                                                               inletRule
	Blue, Red                                                                                           point
	Radius, Brake                                                                                       float64
	Cross, Back, Extra                                                                                  int
	Prompt, Risk, Evacuate, Whistle, Stop, Run, Retry, Hold, Return, Lost, Clear, Retest, Valve, Fitted string
	Plates, First, Second, Receipt                                                                      [2]string
}

type lampView struct {
	Phase    int     `json:"phase"`
	Plate    int     `json:"plate"`
	Seconds  float64 `json:"seconds"`
	Duration int     `json:"duration"`
	Radius   float64 `json:"radius"`
	Blue     point   `json:"blue"`
	Red      point   `json:"red"`
	Cue      string  `json:"cue"`
}

func (d *lampRule) check(f *fieldSession) error {
	if err := d.Inlet.check(f); err != nil {
		return err
	}
	choir := &f.secondToll.coal.Choir
	a := f.place(choir.Jobs[0].Steps[1].Site)
	cart := &choir.Trolley
	if d.Cross <= 0 || d.Back <= 0 || d.Extra <= 0 || d.Brake <= 0 || cart.Stripe+cart.Wide+d.Brake >= cart.Dock || cart.Stripe-cart.Wide-d.Brake <= cart.Reset || d.Radius <= 0 || d.Blue.X >= d.Red.X || d.Blue.dist(d.Red) <= 2*d.Radius || !f.mesh.clear(d.Blue, d.Red) {
		return fmt.Errorf("invalid bellows")
	}
	for i, p := range []point{d.Blue, d.Red} {
		if !f.inChoir(p) || !f.mesh.clear(a.point, p) || p.dist(a.point) <= interactionReach+d.Radius || d.Plates[i] == "" || d.First[i] == "" || d.Second[i] == "" || d.Receipt[i] == "" {
			return fmt.Errorf("unreachable bellows plate %d", i)
		}
	}
	if slices.Contains([]string{d.Prompt, d.Risk, d.Evacuate, d.Whistle, d.Stop, d.Run, d.Retry, d.Hold, d.Return, d.Lost, d.Clear, d.Retest, d.Valve, d.Fitted}, "") {
		return fmt.Errorf("missing bellows instructions")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == lampLeech && p.Level == choir.Jobs[0].Quest.Level && p.Opener != nil && p.dist(a.point)+interactionReach <= p.Opener.Reach && f.mesh.clear(p.point, a.point)
	}) {
		return fmt.Errorf("missing bellows guard")
	}
	return nil
}

func (f *fieldSession) lampView() *lampView {
	phase := f.Marks[lampPhase]
	if phase < lampChoice || phase > lampRetest || f.Marks[hoodTest] > 0 && !f.workingBellows() || !f.inChoir(f.anchor()) {
		return nil
	}
	d := &f.secondToll.coal.Choir.Lamps
	v := &lampView{Phase: phase, Blue: d.Blue, Red: d.Red, Radius: d.Radius, Cue: f.lampCue()}
	switch phase {
	case lampFirst:
		v.Plate = f.choirSupply() + 1
	case lampSecond:
		v.Plate = 2 - f.choirSupply()
		v.Duration = d.Cross
	case lampReturn:
		v.Duration = f.returnSeconds()
	}
	if v.Duration > 0 {
		v.Seconds = math.Max(0, float64(f.Marks[lampUntil])*.001-f.Elapsed)
	}
	return v
}

func (f *fieldSession) lampCue() string {
	d := &f.secondToll.coal.Choir.Lamps
	switch f.Marks[lampPhase] {
	case lampChoice:
		switch f.Marks[lampMiss] {
		case lampDefend:
			return d.Lost
		case lampSecond, lampReturn:
			return d.Retry
		}
	case lampFirst:
		return fmt.Sprintf(d.First[f.choirSupply()], d.Cross)
	case lampSecond:
		return d.Second[1-f.choirSupply()]
	case lampReturn:
		if f.Marks[shuntFit] == returnCatch {
			return fmt.Sprintf(f.secondToll.coal.Choir.Shunt.Return, f.returnSeconds())
		}
		return d.Return
	case lampDefend:
		if cue := f.inletCue(); cue != "" {
			return cue
		}
		return d.Hold
	case lampRetest:
		return d.Retest
	}
	return d.Prompt
}

func (f *fieldSession) workingBellows() bool {
	phase := f.Marks[lampPhase]
	return phase >= lampFirst && phase <= lampDefend
}

func (f *fieldSession) lampCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.coal.Choir.Lamps
	c.Question, c.Clue = f.lampCue(), fmt.Sprintf(d.Risk, d.Extra)
	if f.Marks[lampPhase] == lampDefend {
		return
	}
	if f.workingBellows() {
		c.Clue = fmt.Sprintf(d.Run, d.Cross, f.returnSeconds())
		add("air:stop", d.Stop)
		return
	}
	switch f.Marks[shuntFit] {
	case returnCatch:
		c.Clue = fmt.Sprintf(f.secondToll.coal.Choir.Shunt.Return, f.returnSeconds()) + " " + c.Clue
	case splitFlank:
		c.Clue = f.secondToll.coal.Choir.Shunt.Pen + " " + c.Clue
	}
	add("air:0", d.Evacuate)
	add("air:1", d.Whistle)
	if f.count(d.Inlet.Item) > 0 {
		add("air:prime", fmt.Sprintf(d.Inlet.Offer, d.Inlet.Percent))
	} else {
		c.Clue += " " + d.Inlet.Need
	}
}

func (f *fieldSession) lampReply(verb string) {
	switch {
	case verb == "air:stop" && f.workingBellows() && f.Marks[lampPhase] != lampDefend:
		f.changeLamps(lampChoice, 0)
	case f.Marks[lampPhase] != lampChoice:
		return
	case verb == "air:0":
		f.changeLamps(lampFirst, 0)
	case verb == "air:1" || verb == "air:prime":
		f.startInlet(verb == "air:prime")
	}
}

func (f *fieldSession) changeLamps(phase, seconds int) {
	f.Marks[lampPhase] = phase
	if phase != lampChoice {
		delete(f.Marks, lampMiss)
	}
	delete(f.Marks, lampUntil)
	if seconds > 0 {
		f.Marks[lampUntil] = int(math.Ceil(f.Elapsed*1000)) + seconds*1000
	}
	f.dirty = true
	f.Progress.Message = f.lampCue()
}

func (f *fieldSession) finishLamps(crew int) {
	f.Marks[lampCrew] = crew
	f.changeLamps(lampRetest, 0)
	f.Progress.Message = f.secondToll.coal.Choir.Lamps.Clear
}

func (f *fieldSession) advanceLamps() {
	phase := f.Marks[lampPhase]
	choir := &f.secondToll.coal.Choir
	d := &choir.Lamps
	lost := f.departed() || !f.inChoir(f.anchor())
	if phase == lampDefend {
		lost = lost || !f.holdingInlet()
	}
	if lost || (phase == lampSecond || phase == lampReturn) && f.Elapsed*1000 >= float64(f.Marks[lampUntil]) {
		f.Marks[lampMiss] = phase
		f.changeLamps(lampChoice, 0)
		if phase == lampDefend {
			delete(f.Marks, inletWatch)
			delete(f.Marks, inletPrimed)
			delete(f.Marks, bridgeAlarm)
			f.prepareSow()
		}
		return
	}
	switch phase {
	case lampFirst, lampSecond:
		index := f.choirSupply()
		if phase == lampSecond {
			index = 1 - index
		}
		if f.anchor().dist([2]point{d.Blue, d.Red}[index]) <= d.Radius {
			if phase == lampFirst {
				f.changeLamps(lampSecond, d.Cross)
			} else {
				f.changeLamps(lampReturn, f.returnSeconds())
			}
		}
	case lampReturn:
		if f.anchor().dist(f.place(choir.Jobs[0].Steps[1].Site).point) <= d.Radius {
			f.finishLamps(crewAbove)
		}
	}
}

func (f *fieldSession) chordSeconds() int {
	d := &f.secondToll.coal.Choir
	if f.Marks[lampCrew] == crewAbove {
		return d.Seconds + d.Lamps.Extra
	}
	return d.Seconds
}
