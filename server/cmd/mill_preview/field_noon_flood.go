package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	floodLift   = "noon_six"
	floodFerry  = "noon_fare"
	floodBroker = "noon_broker"
	floodLoad   = "noon:load"
	floodRope   = "noon:rope"
	floodMiss   = "noon:miss"
)

type noonFlood struct {
	Jobs                                              [2]questDef
	Dry, Lift, Release, Launch                        riverStep
	Banks, Houses                                     [2]riverStep
	Routes                                            [2]noonPath
	Loads, Open, Result, Where                        [2]string
	Passage, Free                                     string
	Ashore                                            [2]string
	Sign, Lead, Return, Next, Out, Fight, Slack, Rest string
}

func (d *noonFlood) init() error {
	after := "noon_pay"
	for i, id := range []string{floodLift, floodFerry} {
		q := &d.Jobs[i]
		if q.ID != id || q.Level != 9 || q.XP <= 0 || q.Gold < 0 || q.NPC != "vale_reeve" || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReadyLine, q.ReturnNote}, "") {
			return fmt.Errorf("invalid flood job %d", i)
		}
		q.Goal, q.After, q.Event = 4, after, "case:"+id
		after = id
	}
	return nil
}

func (f *fieldSession) checkFlood() error {
	d := &f.secondToll.hearing.Noon.Flood
	if slices.Contains([]string{d.Passage, d.Free, d.Sign, d.Lead, d.Return, d.Next, d.Out, d.Fight, d.Slack, d.Rest}, "") || len(d.Dry.Choices) != 2 || len(d.Release.Choices) != 2 || d.Release.Retry == "" {
		return fmt.Errorf("incomplete flood instructions")
	}
	for _, s := range []riverStep{d.Dry, d.Lift, d.Release, d.Launch, d.Banks[0], d.Banks[1], d.Houses[0], d.Houses[1]} {
		if f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || len(s.Choices) == 0 || slices.Contains(s.Choices, "") {
			return fmt.Errorf("invalid flood site %s", s.Site)
		}
	}
	for i, r := range d.Routes {
		h := d.Houses[i]
		if len(r.Marks) != 2 || len(r.Titles) != 2 || len(r.Tasks) != 2 || len(h.Choices) != 2 || h.Correct < 0 || h.Correct > 1 || f.place(h.Site).BenchAfter != floodFerry || slices.Contains([]string{h.Retry, d.Loads[i], d.Result[i], d.Open[i], d.Where[i], d.Ashore[i]}, "") {
			return fmt.Errorf("invalid flood crossing %d", i)
		}
		for _, m := range r.Marks {
			if p, _ := f.mesh.project(m); m.dist(p) > .1 {
				return fmt.Errorf("unreachable flood mark %v", m)
			}
		}
		if i == 1 && !f.mesh.clear(r.Marks[0], r.Marks[1]) {
			return fmt.Errorf("blocked towline")
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == floodBroker && p.Level == 9 && p.Opener != nil && p.dist(f.place(d.Lift.Site).point) < 4
	}) {
		return fmt.Errorf("missing salvage broker")
	}
	return nil
}

func (f *fieldSession) floodRoute() int {
	if f.Marks[noonCharter] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) floodStep(i, n int) riverStep {
	d := &f.secondToll.hearing.Noon.Flood
	if i == 0 {
		switch n {
		case 0:
			return d.Dry
		case 1:
			return d.Lift
		case 2:
			return riverStep{Site: d.Lift.Site, Task: d.Fight, Line: d.Lift.Line}
		default:
			s := d.Release
			k := 0
			if f.Marks[floodLoad] == 2 {
				k = 1
			}
			s.Correct = 1 - k
			s.Line = d.Loads[k] + " " + s.Line
			return s
		}
	}
	k := f.floodRoute()
	switch n {
	case 0:
		return d.Launch
	case 1:
		return d.Banks[k]
	case 2:
		s := d.Houses[k]
		s.Task = d.Routes[k].Tasks[f.floodMark()]
		s.Line, s.Choices = d.Banks[k].Line, nil
		return s
	default:
		return d.Houses[k]
	}
}

func (f *fieldSession) floodMark() int {
	if f.Marks[floodRope] == 1 {
		return 1
	}
	return 0
}

func (f *fieldSession) floodBook(book []questDef) []questDef {
	if f.saltCharter() == 0 {
		return book
	}
	d := &f.secondToll.hearing.Noon.Flood
	for i, q := range d.Jobs {
		if !f.done(q.After) {
			break
		}
		n := f.progress(q)
		if f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 1 {
				k := min(1, max(0, f.Marks[floodLoad]-1))
				q.ReadyLine += " " + d.Result[k] + " " + d.Where[f.floodRoute()]
				q.Coda = d.Open[k] + " " + d.Out
			}
		} else {
			s := f.floodStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == 1 && n == 2 {
				route := d.Routes[f.floodRoute()]
				j := f.floodMark()
				q.huntingGround = &fieldSite{ID: "noon_boards", Kind: "search", Prop: "quest", Name: route.Titles[j], point: route.Marks[j]}
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) floodHouse(site string, load int) bool {
	return f.Marks[floodLoad] == load && f.done(floodFerry) && site == f.secondToll.hearing.Noon.Flood.Houses[f.floodRoute()].Site
}

func (f *fieldSession) floodRest() string {
	if f.Marks[floodLoad] != 1 || !f.done(floodFerry) {
		return ""
	}
	s := f.place(f.secondToll.hearing.Noon.Flood.Houses[f.floodRoute()].Site)
	if f.anchor().dist(s.point) <= f.rules.Rested.Radius && f.mesh.clear(s.point, f.anchor()) {
		return s.Name
	}
	return ""
}

func (f *fieldSession) floodJob() (int, int, bool) {
	if f.saltCharter() == 0 {
		return 0, 0, false
	}
	for i, q := range f.secondToll.hearing.Noon.Flood.Jobs {
		if f.Marks["accepted:"+q.ID] > 0 && f.done(q.After) && !f.done(q.ID) {
			n := f.progress(q)
			return i, n, n < q.Goal
		}
	}
	return 0, 0, false
}

func (f *fieldSession) floodCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.hearing.Noon.Flood
	if f.floodHouse(site, 1) {
		c.Quest, c.Question, c.Clue = d.Jobs[1].Name, f.place(site).Name, d.Open[0]
		add("noon:rest", d.Rest)
		return true
	}
	i, n, active := f.floodJob()
	if !active {
		return false
	}
	s := f.floodStep(i, n)
	if site != s.Site {
		return false
	}
	c.Quest, c.Question, c.Clue = d.Jobs[i].Name, s.Task, s.Line
	if f.Marks[floodMiss] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("noon:flood:%d:%d:%d", i, n, k), label)
	}
	return true
}

func (f *fieldSession) floodCrossing(site string, c *councilCard) string {
	x := &f.secondToll.hearing.Noon
	d := &x.Flood
	c.Quest, c.Question = d.Passage, d.Free
	if f.done(floodFerry) {
		route := f.floodRoute()
		where := d.Where[route]
		if site == f.noonLanding() {
			where = d.Ashore[route]
		}
		c.Clue = d.Result[min(1, max(0, f.Marks[floodLoad]-1))] + " " + where
		return c.Clue
	}
	i, n, active := f.floodJob()
	q := d.Jobs[i]
	switch {
	case active:
		s := f.floodStep(i, n)
		c.Quest, c.Question, c.Clue = q.Name, s.Task, d.Free
		if i == 1 && n == 2 {
			c.Clue = s.Line
		}
		return c.Question
	case n >= q.Goal:
		c.Quest, c.Question, c.Clue = q.Name, q.ReturnNote, d.Free
		return c.Question
	case f.done(floodLift):
		c.Clue = d.Jobs[0].Coda
	default:
		c.Clue = d.Next
	}
	return c.Clue
}

func (f *fieldSession) floodReply(key string, idx int) bool {
	if key == "rest" && f.floodHouse(f.detourHost, 1) {
		f.detourHost = ""
		f.restAtBench()
		return true
	}
	if !strings.HasPrefix(key, "flood:") {
		return false
	}
	i, n, active := f.floodJob()
	if !active || key != fmt.Sprintf("flood:%d:%d:%d", i, n, idx) {
		return true
	}
	x := &f.secondToll.hearing.Noon
	d := &x.Flood
	q := d.Jobs[i]
	s := f.floodStep(i, n)
	if n == 3 && s.Correct != idx {
		f.Marks[floodMiss] = 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return true
	}
	f.detourHost = ""
	delete(f.Marks, floodMiss)
	f.questItem(q.Event, 1)
	switch {
	case i == 0 && n == 0:
		f.Marks[floodLoad] = idx + 1
	case i == 0 && n == 1:
		f.revivePatrol(floodBroker)
	case i == 1 && n == 0:
		f.resetActions()
		f.warpInFormation(x.Landings[1-f.floodRoute()])
	}
	f.Progress.Message = q.ReturnNote
	if n < 3 {
		f.Progress.Message = f.floodStep(i, n+1).Task
	}
	return true
}

func (f *fieldSession) walkFlood() {
	d := &f.secondToll.hearing.Noon.Flood
	q := d.Jobs[1]
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.departed() {
		return
	}
	k := f.floodRoute()
	r := d.Routes[k]
	j := f.floodMark()
	at := f.anchor()
	if f.rider == "" && at.dist(r.Marks[j]) <= f.secondToll.hearing.Noon.Distance {
		if j == 0 {
			f.Marks[floodRope] = 1
			f.dirty = true
			f.Progress.Message = r.Tasks[1]
		} else {
			delete(f.Marks, floodRope)
			f.questItem(q.Event, 1)
			f.Progress.Message = d.Houses[k].Task
		}
	} else if k == 1 && j == 1 && (f.rider != "" || at.Z < r.Marks[0].Z-2 || at.Z > r.Marks[1].Z+2 || at.X < r.Marks[0].X-2 || at.X > r.Marks[0].X+2) {
		delete(f.Marks, floodRope)
		f.Progress.Message = d.Slack
		f.dirty = true
	}
}

func (f *fieldSession) showNoonFerry() bool {
	return f.tollAvailable() && f.activeLevel() >= 3 && f.activeLevel() < 10 && !f.done("toll_receipts") && f.Marks["accepted:toll_receipts"] == 0
}
