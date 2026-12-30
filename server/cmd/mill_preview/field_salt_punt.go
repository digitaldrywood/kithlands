package main

import (
	"fmt"
	"slices"
)

const (
	puntWork = "salt:punt-work"
	puntPaid = "salt:punt-help"
	puntMiss = "salt:punt-miss"
)

type saltPunt struct {
	Promise, Charter                                  string
	Routes                                            [2]string
	Offer, Lead, Hooks, Cross, Arms, Caught, Answer   [2]string
	Soundings, Lesson, Study, Miss, Pull, Slack, Back string
}

func (p saltPunt) check() error {
	for _, pair := range [][2]string{p.Routes, p.Offer, p.Lead, p.Hooks, p.Cross, p.Arms, p.Caught, p.Answer} {
		if pair[0] == "" || pair[1] == "" || pair[0] == pair[1] {
			return fmt.Errorf("missing salt punt choice")
		}
	}
	if slices.Contains([]string{p.Promise, p.Charter, p.Soundings, p.Lesson, p.Study, p.Miss, p.Pull, p.Slack, p.Back}, "") {
		return fmt.Errorf("incomplete sluice charter")
	}
	return nil
}

func (f *fieldSession) bellNeedsLine() bool {
	return !f.done(saltBell) && f.Marks[saltCable] < cableSalvaged && f.Marks["customs:"+saltBell] == 0
}

func (f *fieldSession) saltCharter() int {
	n := f.Marks[noonCharter]
	if n < 1 || n > 2 || !f.done(f.secondToll.hearing.Noon.Jobs[3].ID) {
		return 0
	}
	return n
}

func (f *fieldSession) puntStage() int {
	n := f.Marks[puntWork]
	if n == 1 && f.saltCharter() == 1 || (n == 2 || n == 3) && f.saltCharter() == 2 {
		return n
	}
	return 0
}

func (f *fieldSession) recoveredBellLine(ordinary string) string {
	if k := f.Marks[puntPaid]; k > 0 && k == f.saltCharter() {
		return f.secondToll.salt.Punt.Caught[k-1]
	}
	return ordinary
}

func (f *fieldSession) puntGuide(q *questDef) {
	k := f.saltCharter()
	if k == 0 {
		return
	}
	p := &f.secondToll.salt.Punt
	if f.Marks[puntPaid] == k {
		q.Coda = p.Answer[k-1]
		q.ReadyLine += " " + q.Coda
	} else if f.progress(*q) == 0 && f.Marks[saltCable] == cableChoose {
		q.Benefit += " " + p.Lead[k-1]
	}
}

func (f *fieldSession) puntPlan(s riverStep) riverStep {
	d := &f.secondToll.salt
	p := &d.Punt
	switch stage := f.puntStage(); stage {
	case 1:
		s.Task = p.Study
		s.Line = p.Lesson + " " + p.Soundings + " " + d.Depths[f.saltDepth()].Reach
		if f.Marks[puntMiss] != 0 {
			s.Task = p.Miss
		}
	case 2, 3:
		s.Task = p.Cross[stage-2]
		s.Line = p.Arms[stage-2]
		if f.Marks[puntMiss] != 0 {
			s.Line = p.Slack + " " + s.Line
		}
	}
	return s
}

func (f *fieldSession) puntCard(add func(string, string)) bool {
	p := &f.secondToll.salt.Punt
	switch f.puntStage() {
	case 1:
		for i, line := range p.Hooks {
			add(fmt.Sprintf("chart:%d", i), line)
		}
	case 2, 3:
		add("pull", p.Pull)
	default:
		return false
	}
	add("leave-punt", p.Back)
	return true
}

func (f *fieldSession) puntReply(j riverJob, verb string) bool {
	stage := f.puntStage()
	site := f.place(f.secondToll.salt.Cable.Pick.Site)
	if stage == 0 {
		if verb != "call-elka" {
			return false
		}
		charter := f.saltCharter()
		if charter == 0 {
			return true
		}
		if charter == 2 && f.anchor().X > site.X {
			charter++
		}
		f.Marks[puntWork] = charter
	} else if verb == "leave-punt" {
		delete(f.Marks, puntWork)
	} else {
		if stage == 1 && verb != "chart:0" && verb != "chart:1" || stage != 1 && verb != "pull" {
			return true
		}
		side := f.anchor().X - site.X
		if stage == 1 && verb != fmt.Sprintf("chart:%d", f.saltDepth()) || stage == 2 && side < .5 || stage == 3 && side > -.5 {
			f.Marks[puntMiss] = 1
			f.Progress.Message = f.secondToll.salt.Punt.Slack
			if stage == 1 {
				f.Progress.Message = f.secondToll.salt.Punt.Miss
			}
			f.dirty = true
			return true
		}
		f.Marks[saltCable] = cableSalvaged
		f.Marks[puntPaid] = f.saltCharter()
		delete(f.Marks, puntWork)
	}
	delete(f.Marks, puntMiss)
	delete(f.Marks, saltSnag)
	f.Progress.Message = f.saltStep(j, 0).Task
	f.dirty = true
	return true
}
