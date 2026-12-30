package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	bearingStage = "sound:bearing"
	bearingLane  = "sound:channel"
	bearingRetry = "sound:wrong"
)

type pilotBearing struct {
	Ranges                                                                  []pilotRange
	Courses                                                                 []pilotCourse
	Tolerance                                                               float64
	Drift                                                                   point
	Lead, Left, Right, Aligned, Adjust, Record, Report, Retry, Rule, Legacy string
}

type pilotRange struct {
	Site, Task string
	Near, Far  point
}

type pilotCourse struct {
	West, East, Choice, End string
}

type bearingView struct {
	Stage   int     `json:"stage"`
	Player  point   `json:"player"`
	Near    point   `json:"near"`
	Far     point   `json:"far"`
	Round   point   `json:"round"`
	Twin    point   `json:"twin"`
	Bench   point   `json:"bench"`
	Aligned bool    `json:"aligned"`
	Hint    string  `json:"hint"`
	Offset  float64 `json:"offset"`
}

func (f *fieldSession) checkBearing() error {
	b := &f.secondToll.sound.Bearing
	if len(b.Ranges) != 2 || len(b.Courses) != 2 || b.Tolerance <= 0 || b.Tolerance >= interactionReach || b.Ranges[0].Far.X >= b.Drift.X || b.Ranges[1].Far.X <= b.Drift.X || slices.Contains([]string{b.Lead, b.Left, b.Right, b.Aligned, b.Adjust, b.Record, b.Report, b.Retry, b.Rule, b.Legacy}, "") {
		return fmt.Errorf("invalid Sound bearings")
	}
	for i, r := range b.Ranges {
		s := f.place(r.Site)
		c := b.Courses[i]
		target := point{r.Near.X, s.Z}
		if s.Kind != "toll" || !strings.HasPrefix(r.Site, soundPrefix) || s.dist(target) <= b.Tolerance || s.dist(target)+b.Tolerance > interactionReach || !f.mesh.clear(s.point, target) || s.Z >= r.Near.Z || r.Near.Z >= r.Far.Z || r.Near.X != r.Far.X || b.Drift.Z >= r.Far.Z || slices.Contains([]string{r.Task, c.West, c.East, c.Choice, c.End}, "") {
			return fmt.Errorf("invalid Sound bench %s", r.Site)
		}
	}
	return nil
}

func (f *fieldSession) bearingState() *bearingView {
	n := f.Marks[bearingStage]
	if n == 0 {
		n = f.portBearing()
	}
	if n < 1 || n > 3 {
		return nil
	}
	b := &f.secondToll.sound.Bearing
	k := f.shoalIndex(bearingLane)
	r := b.Ranges[min(n-1, 1)]
	bench := f.place(r.Site)
	pos := f.anchor()
	v := &bearingView{Stage: n, Player: pos, Near: r.Near, Far: r.Far, Round: b.Ranges[k].Far, Twin: b.Ranges[1-k].Far, Bench: bench.point, Offset: r.Near.X - pos.X, Hint: r.Task}
	if n == 2 {
		west := b.Ranges[0].Near.X
		fraction := min(1, max(0, (pos.X-west)/(r.Near.X-west)))
		v.Twin = v.Twin.add(b.Drift.sub(v.Twin).mul(fraction))
	}
	if n == 3 {
		v.Hint = b.Report
		v.Offset = 0
		v.Twin = b.Drift
		v.Bench = f.place(f.secondToll.sound.Jobs[0].Steps[1].Site).point
		return v
	}
	if f.near(bench) {
		switch {
		case v.Offset < -b.Tolerance:
			v.Hint = fmt.Sprintf(b.Left, -v.Offset)
		case v.Offset > b.Tolerance:
			v.Hint = fmt.Sprintf(b.Right, v.Offset)
		default:
			v.Hint = b.Aligned
			v.Aligned = true
		}
	}
	return v
}

func (f *fieldSession) bearingStep() riverStep {
	d := &f.secondToll.sound
	b := &d.Bearing
	v := f.bearingState()
	if v == nil {
		return d.Jobs[0].Steps[1]
	}
	c := b.Courses[f.shoalIndex(bearingLane)]
	if v.Stage == 3 {
		question := b.Rule
		if f.Marks[bearingRetry] > 0 {
			question = b.Retry
		}
		return riverStep{Site: d.Jobs[0].Steps[1].Site, Task: b.Report, Line: c.West + " " + c.East + " " + question, Choices: []string{b.Courses[0].Choice, b.Courses[1].Choice}, Correct: f.shoalIndex(bearingLane)}
	}
	s := riverStep{Site: b.Ranges[v.Stage-1].Site, Task: v.Hint, Line: b.Lead, Choices: []string{b.Adjust}}
	if v.Aligned {
		s.Line = c.West
		if v.Stage == 2 {
			s.Line = c.East
		}
		s.Choices = []string{b.Record}
	}
	return s
}

func (f *fieldSession) describeBearing(q *questDef) {
	b := &f.secondToll.sound.Bearing
	c := b.Courses[f.shoalIndex(bearingLane)]
	switch f.Marks[bearingStage] {
	case 1:
		q.Description = b.Lead
	case 2:
		q.Description = c.West + " " + b.Lead
	case 3:
		q.Description = f.bearingStep().Line
	default:
		if f.Marks[bearingLane] > 0 {
			q.Coda = c.End
		} else if f.progress(*q) > 0 || f.done(q.ID) {
			q.Benefit = b.Legacy
		}
	}
}

func (f *fieldSession) bearingCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	s := f.bearingStep()
	if site.ID != s.Site {
		return nil
	}
	c.Quest, c.Question, c.Clue = f.secondToll.sound.Jobs[0].Quest.Name, s.Task, s.Line
	v := f.bearingState()
	if v == nil {
		return nil
	}
	switch {
	case v.Stage == 3:
		for i, label := range s.Choices {
			add(fmt.Sprintf("bearing:signal:%d", i), label)
		}
	case v.Aligned:
		add("bearing:record", s.Choices[0])
	default:
		add("bearing:adjust", s.Choices[0])
	}
	return c
}

func (f *fieldSession) bearingReply(site, verb string) {
	s := f.bearingStep()
	v := f.bearingState()
	if v == nil || site != s.Site || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if v.Stage < 3 {
		if verb != "bearing:record" || !v.Aligned {
			f.Progress.Message = v.Hint
			return
		}
		f.questItem(bearingStage, 1)
		f.Progress.Message = f.bearingStep().Task
		return
	}
	d := &f.secondToll.sound
	if verb == fmt.Sprintf("bearing:signal:%d", 1-s.Correct) {
		f.Marks[bearingRetry] = 1
		f.dirty = true
		f.Progress.Message = d.Bearing.Retry
	} else if verb == fmt.Sprintf("bearing:signal:%d", s.Correct) {
		delete(f.Marks, bearingRetry)
		delete(f.Marks, bearingStage)
		q := d.Jobs[0].Quest
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
	}
}
