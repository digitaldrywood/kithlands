package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	pigletWire    = "sow:snare"
	pigletTrapped = 1
	pigletQuiet   = 2
	pigletCoil    = 3
	leafBlank     = "sow:leaf"
	leafWhistle   = 1
	leafReed      = 2
	graftHound    = "sow_mole"
	leafCalled    = "sow:called"
	leafMounted   = "choir:reed"
	leafAnswered  = "choir:answered"
)

type windfallSnare struct {
	Task, Pitch, Fight, Defend, Retry, Retreat, Brace string
	Choices                                           [3]string
	Report                                            [2]string
	Seconds                                           int
}

type singingLeaf struct {
	Snare                                                windfallSnare
	East, Report, Calls, Lines, Paths                    [2]string
	West, Guard, Lure, Listen, Miss, Clear, Back, Direct string
	Offer, Fit, High, Lead, Again, Thanks                string
}

func (d *singingLeaf) check(f *fieldSession) error {
	r := d.Snare
	if r.Seconds <= 0 || strings.Count(r.Choices[2], "%d") != 1 || slices.Contains([]string{r.Task, r.Pitch, r.Fight, r.Defend, r.Retry, r.Retreat, r.Brace, r.Report[0], r.Report[1]}, "") || slices.Contains(r.Choices[:], "") {
		return fmt.Errorf("incomplete windfall snare")
	}
	if len(f.secondToll.coal.Sounding.Jobs[0].Steps[0].Choices) != 2 || slices.Contains([]string{d.West, d.Guard, d.Lure, d.Listen, d.Miss, d.Clear, d.Back, d.Direct, d.Offer, d.Fit, d.High, d.Lead, d.Again, d.Thanks}, "") {
		return fmt.Errorf("invalid listening bowl")
	}
	for _, pair := range [][2]string{d.East, d.Report, d.Calls, d.Lines, d.Paths} {
		if pair[0] == "" || pair[1] == "" || pair[0] == pair[1] {
			return fmt.Errorf("missing copper leaf alternatives")
		}
	}
	if len(f.rules.Levels) >= 18 && !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == graftHound }) {
		return fmt.Errorf("missing graft hound")
	}
	return nil
}

func (f *fieldSession) leafReading() int { return int((f.Seed >> 4) & 1) }

func (f *fieldSession) leafPitch(s riverStep, n int) riverStep {
	d := &f.secondToll.coal.Sounding
	i := f.leafReading()
	switch n {
	case 1:
		s.Line += " " + d.Leaf.East[i]
	case 2:
		s.Line += " " + d.Leaf.West
	case 3:
		s.Line += " " + d.Tone[i]
		s.Correct = i
	}
	return s
}

func (f *fieldSession) leafGate() string {
	l := &f.secondToll.coal.Sounding.Leaf
	if k := f.Marks[leafBlank]; k == leafWhistle || k == leafReed {
		return l.Paths[k-1]
	}
	return l.Guard
}

func (f *fieldSession) leafLane(s riverStep, n int) riverStep {
	d := &f.secondToll.coal.Sounding
	l := &d.Leaf
	switch n {
	case 1:
		s.Task = l.Listen
		s.Line = d.Tone[f.leafReading()] + " " + l.Lure
		s.Retry = l.Miss
		s.Choices = []string{l.Direct, l.Calls[0], l.Calls[1]}
	case 2:
		if f.Marks[leafCalled] == 1 {
			s.Task = l.Clear
		}
	}
	return s
}

func (f *fieldSession) callGraftHound(site, verb string) bool {
	l := &f.secondToll.coal.Sounding.Leaf
	if verb == "1:0" {
		delete(f.Marks, "retry:"+site)
		return true
	}
	if verb != "1:1" && verb != "1:2" || f.inBattle() || f.foe(graftHound) == nil {
		return false
	}
	if verb != fmt.Sprintf("1:%d", f.leafReading()+1) {
		f.Marks["retry:"+site] = 1
		f.dirty = true
		f.Progress.Message = l.Miss
		f.detourHost = site
		return false
	}
	delete(f.Marks, "retry:"+site)
	f.Marks[leafCalled] = 1
	f.prepareSow()
	return true
}

func (f *fieldSession) returnGraftHound() {
	if f.Marks[leafCalled] == 1 {
		delete(f.Marks, leafCalled)
		f.revivePatrol(graftHound)
	}
}

func (f *fieldSession) snareStep(site string) riverStep {
	d := &f.secondToll.coal.Sounding
	r := &d.Leaf.Snare
	if f.Marks[graftPack] != 0 {
		return riverStep{Site: site, Task: r.Defend, Line: r.Fight}
	}
	choices := r.Choices
	choices[2] = fmt.Sprintf(choices[2], r.Seconds)
	return riverStep{Site: site, Task: r.Task, Line: d.Tone[f.leafReading()] + " " + r.Pitch, Retry: r.Retry, Choices: choices[:], Correct: 1 - f.leafReading()}
}

func (f *fieldSession) freePiglet(outcome int) {
	f.Marks[pigletWire] = outcome
	f.dirty = true
	d := &f.secondToll.coal.Sounding
	f.Progress.Message = d.Leaf.Snare.Report[outcome-pigletQuiet]
}

func (f *fieldSession) snareReply(s riverStep, verb string) {
	if f.inBattle() || f.Marks[graftPack] != 0 || !f.near(f.place(s.Site)) {
		return
	}
	retry := "retry:" + s.Site
	switch verb {
	case "3:2":
		delete(f.Marks, retry)
		f.callGraftPack(s.Site, graftBit(graftFoes[2]), f.secondToll.coal.Sounding.Leaf.Snare.Fight)
	case "3:0", "3:1":
		if verb != fmt.Sprintf("3:%d", s.Correct) {
			f.Marks[retry] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			f.detourHost = s.Site
			return
		}
		delete(f.Marks, retry)
		f.freePiglet(pigletQuiet)
	}
}

func (f *fieldSession) leafValve(s riverStep, n int) riverStep {
	d := &f.secondToll.coal
	l := &d.Sounding.Leaf
	switch n {
	case 1:
		s.Line += " " + l.Offer
		s.Choices = append(slices.Clip(s.Choices), l.Fit)
	case 2:
		if f.Marks[leafMounted] == 1 && f.choirTime() > 0 {
			s.Site = d.Choir.Jobs[2].Steps[0].Site
			s.Task = l.High
			s.Line = l.Lead
			s.Choices = l.Lines[:]
			s.Correct = 1 - int(f.Seed&1)
			s.Retry = l.Again
		}
	}
	return s
}
