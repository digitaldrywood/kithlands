package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	coveStage = "sound:tow"
	coveSide  = "sound:shore"
	covePull  = "sound:pull"
	coveUsed  = "sound:fed"
	coveBait  = "bait_cove"
)

type coveTow struct {
	Hatch, Spar                                           point
	Bank, Radius                                          float64
	Lead, Task, Repeat, Haul, Loose, Reward, Bait, Legacy string
	Portions                                              int
	Landings                                              []coveLanding
}

type coveLanding struct {
	Turn, Pull                    point
	Site, Task, Line, Secure, End string
}

type coveView struct {
	point
	Loose    bool    `json:"loose"`
	Player   point   `json:"player"`
	Spar     point   `json:"spar"`
	Stage    int     `json:"stage"`
	Shore    int     `json:"shore"`
	Goal     point   `json:"goal"`
	Second   *point  `json:"second,omitempty"`
	Radius   float64 `json:"radius"`
	Hint     string  `json:"hint"`
	Progress float64 `json:"progress"`
}

func (f *fieldSession) checkCove() error {
	d := &f.secondToll.sound
	a := &d.Cove
	if len(a.Landings) != 2 || a.Radius <= 0 || a.Bank >= a.Spar.Z || a.Spar.Z >= a.Hatch.Z || a.Spar.X != a.Hatch.X || a.Portions <= 0 || f.material(a.Reward).Use != "Eat" || slices.Contains([]string{a.Lead, a.Task, a.Repeat, a.Haul, a.Loose, a.Bait, a.Legacy}, "") {
		return fmt.Errorf("invalid castaway rescue")
	}
	for i, l := range a.Landings {
		if l.Site != d.Jobs[2*i].Steps[1].Site || slices.Contains([]string{l.Task, l.Line, l.Secure, l.End}, "") || l.Turn.X != l.Pull.X || float64(2*i-1)*(l.Turn.X-a.Hatch.X) <= a.Radius || l.Pull.Z >= l.Turn.Z-a.Radius || l.Turn.Z >= a.Bank || !f.mesh.clear(f.place(d.Jobs[2].Steps[0].Site).point, l.Turn) || !f.mesh.clear(l.Turn, l.Pull) || !f.mesh.clear(l.Pull, f.place(l.Site).point) {
			return fmt.Errorf("invalid castaway landing %d", i)
		}
	}
	return nil
}

func (f *fieldSession) coveBaitReady() bool {
	return f.Marks[coveSide] == 2 && f.Marks[coveUsed] == 0 && f.done("salt_cove") && f.Marks["bait:"+pressHound] == 0 && !f.inBattle()
}

func (f *fieldSession) coveStep() riverStep {
	d := &f.secondToll.sound
	a := &d.Cove
	s := riverStep{Site: d.Jobs[2].Steps[0].Site, Task: a.Task, Line: a.Lead, Choices: []string{a.Repeat}}
	if k := f.Marks[coveSide]; k > 0 && k <= len(a.Landings) {
		l := a.Landings[k-1]
		if f.Marks[coveStage] == 3 {
			return riverStep{Site: l.Site, Task: l.Task, Line: l.Line, Choices: []string{l.Secure}}
		}
		s.Task = a.Haul
	}
	return s
}

func (f *fieldSession) describeCove(q *questDef) {
	a := &f.secondToll.sound.Cove
	if f.Marks[coveStage] > 0 {
		q.Description = f.coveStep().Line
		if v := f.coveState(); v != nil && (v.Stage == 2 || v.Loose) {
			q.Objective = v.Hint
			q.huntingGround = &fieldSite{ID: "cove_landing", Name: f.place(q.To).Name, Kind: "search", Prop: "quest", point: v.Goal}
		}
	} else if k := f.Marks[coveSide]; k > 0 && k <= len(a.Landings) {
		q.Coda = a.Landings[k-1].End
		q.ReadyLine += " " + q.Coda
	} else if f.progress(*q) > 0 || f.done(q.ID) {
		q.Benefit = a.Legacy
	}
}

func (f *fieldSession) coveCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	s := f.coveStep()
	if s.Site != site.ID {
		return nil
	}
	c.Quest, c.Question, c.Clue = f.secondToll.sound.Jobs[2].Quest.Name, s.Task, s.Line
	if f.Marks[coveStage] == 3 {
		add("cove:tie", s.Choices[0])
	} else {
		add("cove:read", s.Choices[0])
	}
	return c
}

func (f *fieldSession) coveReply(site, verb string) {
	s := f.coveStep()
	if site != s.Site || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if verb == "cove:read" {
		f.Progress.Message = s.Task
		return
	}
	if verb != "cove:tie" || f.Marks[coveStage] != 3 {
		return
	}
	d := &f.secondToll.sound
	k := f.Marks[coveSide]
	if k < 1 || k > len(d.Cove.Landings) {
		return
	}
	if k == 1 {
		f.give(d.Cove.Reward, d.Cove.Portions)
	}
	delete(f.Marks, coveStage)
	delete(f.Marks, covePull)
	f.dirty = true
	f.Progress.Message = d.Cove.Landings[k-1].End + " " + d.Jobs[2].Steps[1].Task
}

func (f *fieldSession) walkCove(before point) {
	pos := f.anchor()
	if f.inBattle() || f.Progress.HP[f.Leader] <= 0 || f.departed() || pos.dist(before) > 1 {
		return
	}
	a := &f.secondToll.sound.Cove
	switch f.Marks[coveStage] {
	case 1:
		k := 0
		if pos.X > a.Hatch.X {
			k = 1
		}
		l := a.Landings[k]
		if math.Abs(pos.Z-l.Turn.Z) > a.Radius || math.Abs(pos.X-a.Hatch.X) > math.Abs(l.Turn.X-a.Hatch.X)+a.Radius {
			return
		}
		lastX := a.Hatch.X + float64(f.Marks[covePull])/100
		if math.Abs(pos.X-lastX) > a.Radius {
			return
		}
		f.Marks[covePull] = int(math.Round((pos.X - a.Hatch.X) * 100))
		f.dirty = true
		if pos.dist(l.Turn) <= a.Radius {
			f.Marks[coveSide] = k + 1
			f.Marks[coveStage] = 2
			delete(f.Marks, covePull)
			f.Progress.Message = a.Haul
		}
	case 2:
		l := a.Landings[f.shoalIndex(coveSide)]
		if math.Abs(pos.X-l.Pull.X) > a.Radius {
			return
		}
		progress := (l.Turn.Z - pos.Z) / (l.Turn.Z - l.Pull.Z)
		last := float64(f.Marks[covePull]) / 1000
		if (progress-last)*(l.Turn.Z-l.Pull.Z) > a.Radius+1 {
			return
		}
		if progress > last {
			f.Marks[covePull] = int(math.Round(min(1, progress) * 1000))
			f.dirty = true
		}
		if pos.dist(l.Pull) <= a.Radius {
			f.Marks[coveStage] = 3
			f.dirty = true
			delete(f.Marks, covePull)
			f.Progress.Message = l.Task
		}
	}
}

func (f *fieldSession) coveState() *coveView {
	n, k := f.Marks[coveStage], f.Marks[coveSide]
	if n == 0 && k == 0 {
		return nil
	}
	a := &f.secondToll.sound.Cove
	pos := f.anchor()
	v := &coveView{point: a.Hatch, Player: pos, Spar: a.Spar, Stage: n, Shore: k, Radius: a.Radius}
	if n == 1 {
		v.Goal = a.Landings[0].Turn
		east := a.Landings[1].Turn
		v.Second = &east
		v.X += float64(f.Marks[covePull]) / 100
		target := v.Goal
		if v.X > a.Hatch.X {
			target = east
		}
		v.Progress = min(1, math.Abs((v.X-a.Hatch.X)/(target.X-a.Hatch.X)))
		v.Hint = a.Task
		if math.Abs(pos.X-v.X) > a.Radius || math.Abs(pos.Z-v.Goal.Z) > a.Radius {
			v.Hint = a.Loose
			v.Loose = true
			v.Goal.X = v.X
			v.Second = nil
		}
		return v
	}
	if k < 1 || k > len(a.Landings) {
		return nil
	}
	l := a.Landings[k-1]
	v.X = l.Pull.X
	if n == 2 {
		v.Hint = a.Haul
		v.Progress = min(1, float64(f.Marks[covePull])/1000)
		v.Goal = l.Pull
		v.Z += (a.Bank - a.Hatch.Z) * v.Progress
		resume := l.Turn.Z + (l.Pull.Z-l.Turn.Z)*v.Progress
		if math.Abs(pos.X-l.Pull.X) > a.Radius || math.Abs(pos.Z-resume) > a.Radius+1 {
			v.Hint = a.Loose
			v.Loose = true
			v.Goal.Z = resume
		}
		return v
	}
	v.Z = a.Bank
	v.Goal = f.place(l.Site).point
	v.Progress = 1
	v.Hint = l.Task
	if n == 0 {
		if pos.dist(v.point) > 50 {
			return nil
		}
		v.Stage = 4
		v.Hint = l.End
		v.Radius = 0
	}
	return v
}
