package main

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	mothFlight = "sound:flight"
	mothRoute  = "sound:route"
	mothPerch  = "sound:perch"
)

type soundFlight struct {
	Shades                   []mothShade
	Radius, Warning          float64
	Fork                     riverStep
	Perches                  []riverStep
	Ends                     []string
	Lead, Change, Look, Hurt string
	warnings                 [3][]fieldPhase
}

type mothShade struct {
	point
	Name, Hint string
}

type soundMothView struct {
	point
	Stage  int     `json:"stage"`
	Goal   point   `json:"goal"`
	Radius float64 `json:"radius"`
	Hint   string  `json:"hint"`
	Perch  int     `json:"perch"`
}

func (f *fieldSession) checkMothFlight() error {
	d := &f.secondToll.sound
	l := &d.Flight
	if len(l.Shades) != 3 || l.Radius <= 0 || l.Warning <= 0 || l.Fork.Site != d.Jobs[0].Steps[1].Site || len(l.Fork.Choices) != 2 || len(l.Perches) != 2 || len(l.Ends) != 2 || slices.Contains(l.Ends, "") || l.Lead == "" || l.Change == "" || l.Look == "" || l.Hurt == "" {
		return fmt.Errorf("invalid lantern flight")
	}
	prev := f.place(d.Jobs[1].Safe.Site).point
	for _, s := range l.Shades {
		if s.Name == "" || s.Hint == "" || prev.dist(s.point) <= 2*l.Radius || !f.mesh.clear(prev, s.point) {
			return fmt.Errorf("unreachable lantern shade %s", s.Name)
		}
		prev = s.point
	}
	if prev.dist(f.place(l.Fork.Site).point) <= l.Radius || !f.mesh.clear(prev, f.place(l.Fork.Site).point) || l.Fork.Task == "" || l.Fork.Line == "" || slices.Contains(l.Fork.Choices, "") {
		return fmt.Errorf("invalid lantern choice")
	}
	for i, s := range l.Perches {
		if f.place(s.Site).dist(f.place(l.Fork.Site).point) <= l.Radius || s.Site != d.Jobs[2].Steps[i].Site || s.Task == "" || s.Line == "" || len(s.Choices) != 1 || s.Choices[0] == "" {
			return fmt.Errorf("invalid lantern perch %d", i)
		}
	}
	for i, base := range [][]fieldPhase{d.Phases, d.slowed, d.grounded} {
		l.warnings[i] = slices.Clone(base)
		l.warnings[i][0].Windup += l.Warning
	}
	return nil
}

func (f *fieldSession) mothShade() *mothShade {
	l := &f.secondToll.sound.Flight
	if n := f.Marks[mothFlight]; n > 0 && n <= len(l.Shades) {
		return &l.Shades[n-1]
	}
	return nil
}

func (f *fieldSession) mothStep() riverStep {
	l := &f.secondToll.sound.Flight
	s := l.Fork
	if shade := f.mothShade(); shade != nil {
		s.Task, s.Line, s.Choices = shade.Hint, l.Lead, []string{l.Look}
	} else if i := f.Marks[mothRoute]; i > 0 && i <= len(l.Perches) {
		s = l.Perches[i-1]
		s.Line += " " + l.Change
	}
	return s
}

func (f *fieldSession) describeMoth(q *questDef) {
	l := &f.secondToll.sound.Flight
	if k := f.Marks[mothPerch]; k > 0 && k <= len(l.Ends) {
		q.Coda = l.Ends[k-1]
		q.ReadyLine += " " + q.Coda
	} else if f.Marks[mothFlight] > 0 {
		if shade := f.mothShade(); shade != nil {
			q.Description = l.Lead
			q.huntingGround = &fieldSite{ID: "moth_shade", Name: shade.Name, Kind: "search", Prop: "quest", point: shade.point}
		} else {
			q.Description = f.mothStep().Line
		}
	}
}

func (f *fieldSession) walkMoth() {
	if s := f.mothShade(); s != nil && f.anchor().dist(s.point) <= f.secondToll.sound.Flight.Radius && (f.Afterlife == nil || f.Afterlife.Stage == "weak") && f.Progress.HP[f.Leader] > 0 {
		f.questItem(mothFlight, 1)
		f.Progress.Message = f.mothStep().Task
	}
}

func (f *fieldSession) mothCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.sound
	s := f.mothStep()
	if site.ID == d.Flight.Fork.Site && f.mothShade() == nil {
		s = d.Flight.Fork
	}
	if site.ID != s.Site {
		return nil
	}
	c.Quest, c.Question, c.Clue = d.Jobs[1].Quest.Name, s.Task, s.Line
	if f.mothShade() != nil {
		add("moth:look", d.Flight.Look)
	} else if site.ID == d.Flight.Fork.Site {
		for i, label := range s.Choices {
			add("moth:route:"+strconv.Itoa(i+1), label)
		}
	} else {
		add("moth:hang", s.Choices[0])
	}
	return c
}

func (f *fieldSession) mothReply(site, verb string) {
	d := &f.secondToll.sound
	l := &d.Flight
	if f.mothShade() != nil {
		f.Progress.Message = f.mothStep().Task
		return
	}
	if site == l.Fork.Site {
		for i := range l.Perches {
			if verb == "moth:route:"+strconv.Itoa(i+1) {
				f.Marks[mothRoute] = i + 1
				f.dirty = true
				f.Progress.Message = l.Perches[i].Task
				return
			}
		}
		return
	}
	k := f.Marks[mothRoute]
	if verb != "moth:hang" || k < 1 || k > len(l.Perches) || site != l.Perches[k-1].Site || f.Marks[mothPerch] > 0 {
		return
	}
	if k == 1 {
		f.give(d.Bait, 1)
	}
	delete(f.Marks, mothFlight)
	delete(f.Marks, mothRoute)
	f.questItem(mothPerch, k)
	f.questItem(d.Jobs[1].Quest.Event, 1)
	f.Progress.Message = l.Ends[k-1]
}

func (f *fieldSession) mothState() *soundMothView {
	stage, k := f.Marks[mothFlight], f.Marks[mothPerch]
	if stage == 0 && k == 0 {
		return nil
	}
	d := &f.secondToll.sound
	l := &d.Flight
	if k > 0 && k <= len(l.Perches) {
		pos := f.place(l.Perches[k-1].Site).point
		if f.anchor().dist(pos) > 50 {
			return nil
		}
		return &soundMothView{point: pos, Goal: pos, Hint: l.Ends[k-1], Perch: k}
	}
	if stage <= 0 || stage > len(l.Shades)+1 {
		return nil
	}
	prev := f.place(d.Jobs[1].Safe.Site).point
	if stage > 1 {
		prev = l.Shades[stage-2].point
	}
	if f.Marks[mothRoute] > 0 {
		prev = f.place(l.Fork.Site).point
	}
	s := f.mothStep()
	goal := f.place(s.Site).point
	if shade := f.mothShade(); shade != nil {
		goal = shade.point
	}
	pos := f.anchor()
	offset := goal.sub(prev)
	delta := pos.sub(prev)
	frac := min(1, max(0, (delta.X*offset.X+delta.Z*offset.Z)/(offset.X*offset.X+offset.Z*offset.Z)))
	at := prev.add(offset.mul(frac))
	if f.mothShade() != nil {
		drift := max(0, pos.dist(at)-l.Radius)
		at = prev.add(offset.mul(frac * max(0, 1-drift/(2*l.Radius))))
	}
	return &soundMothView{point: at, Goal: goal, Radius: l.Radius, Stage: stage, Hint: s.Task}
}
