package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	woodPullQuest = "wood_pull"
	pullIndex     = 31
	pullMark      = "wood:tug"
	pullOut       = 1
	pullBack      = 2
	pullSnag      = 3
	pullReady     = 4
)

type woodPullRule struct {
	Coils                                        []float64
	Reach, Slack                                 float64
	Starts, Ends                                 []string
	Coil, ReachFor, Return, Snag, Hold, Finished string
}

func (f *fieldSession) checkPull() error {
	d := &f.secondToll.wood
	r := d.Pull
	j := d.Jobs[pullIndex]
	if len(r.Coils) != 2 || len(r.Starts) != 2 || len(r.Ends) != 2 || slices.Contains(slices.Concat(r.Starts, r.Ends), "") || r.Reach <= 0 || r.Slack <= r.Reach || slices.Contains([]string{r.Coil, r.ReachFor, r.Return, r.Snag, r.Hold, r.Finished}, "") || len(j.Steps[1].Choices) != 2 || len(j.Steps[3].Choices) != 2 {
		return fmt.Errorf("invalid West Bell pulls")
	}
	for sign := -1; sign <= 1; sign += 2 {
		anchor := f.place(woodPrefix + d.Sides[(sign+1)/2] + "_south").point
		for _, x := range r.Coils {
			if x <= 0 || x+r.Slack >= math.Abs(anchor.X) || !f.mesh.clear(anchor, point{float64(sign) * x, anchor.Z}) {
				return fmt.Errorf("unsafe West Bell turn %v", x)
			}
		}
	}
	return nil
}

func (f *fieldSession) pullSide() string {
	return f.secondToll.wood.Sides[1-woodBank(f.woodIndex(), f.Marks[woodRoute])]
}

func (f *fieldSession) secondCradle(south bool) string {
	id := woodPrefix + f.pullSide()
	if south {
		return id + "_south"
	}
	return id + "_north"
}

func (f *fieldSession) pullDetails(q *questDef) {
	a := &f.secondToll.wood.Pull
	k := f.shoalIndex(woodLure)
	q.Description += " " + a.Starts[k]
	q.ReadyLine += " " + a.Ends[k]
	q.Coda = a.Ends[k]
	q.Benefit = strings.ReplaceAll(q.Benefit, "{side}", f.pullSide())
}

func (f *fieldSession) pullCoil() point {
	anchor := f.place(f.secondCradle(true)).point
	return point{math.Copysign(f.secondToll.wood.Pull.Coils[f.shoalIndex(woodLure)], anchor.X), anchor.Z}
}

func (f *fieldSession) bellPullView(v *woodView) {
	if f.done(woodPullQuest) {
		v.Pull = 2
		return
	}
	if f.progress(f.secondToll.wood.Jobs[pullIndex].Quest) >= 5 {
		v.Pull = 1
		if f.Marks[pullMark] > 0 {
			coil := f.pullCoil()
			v.Tug = &coil
		}
	}
}

func (f *fieldSession) pullStep(n int) riverStep {
	d := &f.secondToll.wood
	j := &d.Jobs[pullIndex]
	s := j.Steps[n]
	switch n {
	case 0:
		if f.Marks[woodLure] == 2 {
			s = j.Reverse[0]
		}
	case 1:
		s.Correct = f.shoalIndex(woodLure)
	case 2:
		if f.Marks[woodRoute] == 2 {
			s = j.Reverse[1]
		}
	case 3:
		s.Correct = f.shoalIndex(woodRoute)
	case 5:
		switch f.Marks[pullMark] {
		case pullOut:
			s.Task = fmt.Sprintf(d.Pull.ReachFor, int(math.Ceil(f.anchor().dist(f.pullCoil()))))
		case pullBack:
			s.Task = d.Pull.Return
		case pullSnag:
			s.Task = d.Pull.Snag
		}
	}
	replace := strings.NewReplacer("{side}", f.pullSide(), "{open}", d.Sides[woodBank(f.woodIndex(), f.Marks[woodRoute])])
	s.Site = replace.Replace(s.Site)
	s.Task = replace.Replace(s.Task)
	s.Line = replace.Replace(s.Line)
	return s
}

func (f *fieldSession) pullWork(n, k int, s riverStep) bool {
	if k != s.Correct {
		f.detourHost = s.Site
		f.Marks["retry:"+s.Site] = 1
		f.Progress.Message = s.Retry
		return false
	}
	if n == 4 {
		f.Marks[pullMark] = pullOut
	}
	if n == 5 {
		if f.Marks[pullMark] != pullReady {
			return false
		}
		delete(f.Marks, pullMark)
	}
	return true
}

func (f *fieldSession) walkBellPull(before point) {
	if !f.inWood(before) && !f.inWood(f.anchor()) {
		return
	}
	pos := f.anchor()
	d := &f.secondToll.wood
	a := d.Pull
	home := f.place(f.secondCradle(true)).point
	coil := f.pullCoil()
	old := f.Marks[pullMark]
	switch {
	case old == pullReady:
		return
	case old == pullSnag:
		if pos.dist(home) <= interactionReach {
			f.Marks[pullMark] = pullOut
		}
	case f.departed() || pos.dist(before) > 1 || math.Abs(pos.Z-home.Z) > a.Slack || pos.X*home.X < 0 || math.Abs(pos.X) < math.Abs(coil.X)-a.Slack || math.Abs(pos.X) > math.Abs(home.X)+a.Slack:
		f.Marks[pullMark] = pullSnag
	case old == pullOut && pos.dist(coil) <= a.Reach:
		f.Marks[pullMark] = pullBack
	case old == pullBack && pos.dist(home) <= interactionReach:
		f.Marks[pullMark] = pullReady
	}
	if old != f.Marks[pullMark] {
		f.dirty = true
		f.Progress.Message = f.pullStep(5).Task
		if f.Marks[pullMark] == pullReady {
			f.Progress.Message = a.Finished
		}
	}
}
