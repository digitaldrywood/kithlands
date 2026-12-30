package main

import (
	"fmt"
	"math"
)

const (
	drayJob   = "load_dose"
	drayStage = "dray:stage"
	drayBrake = "dray:brake"
	draySafe  = "dray:safe"
)

type winterDray struct {
	Shelters                                                    []point
	Tasks                                                       []string
	Radius, Wide, Brake, HalfWidth, Road                        float64
	Offer, Park, Hint, Guide, Padded, Retry, Lost, Safe, Answer string
}

func (d winterDray) check() error {
	if len(d.Shelters) != 3 || len(d.Tasks) != len(d.Shelters) || d.Radius <= 0 || d.Wide < d.Radius || d.Brake <= d.Wide || d.Offer == "" || d.Park == "" || d.Hint == "" || d.Guide == "" || d.Padded == "" || d.Retry == "" || d.Lost == "" || d.Safe == "" || d.Answer == "" {
		return fmt.Errorf("invalid hospice sled")
	}
	for i, s := range d.Shelters {
		if d.Tasks[i] == "" || math.Abs(s.Z-d.Road)+d.Wide > d.HalfWidth || i > 0 && s.X-d.Shelters[i-1].X < d.Brake+d.Wide {
			return fmt.Errorf("invalid windbreak %d", i+1)
		}
	}
	return nil
}

type drayView struct {
	point
	Radius float64 `json:"radius"`
	Stage  int     `json:"stage"`
	Reset  bool    `json:"reset"`
}

func (f *fieldSession) drayView() *drayView {
	stage := f.Marks[drayStage]
	if stage < 1 {
		return nil
	}
	d := &f.secondToll.cargo.Dray
	if stage > len(d.Shelters) {
		return nil
	}
	v := &drayView{point: d.Shelters[stage-1], Stage: stage, Radius: d.Radius, Reset: f.Marks[drayBrake] > 0}
	if f.Marks["haul:load_wick"] == 2 {
		v.Radius = d.Wide
	}
	if v.Reset {
		v.X -= d.Brake
	}
	return v
}

func (f *fieldSession) drayTask() string {
	d := &f.secondToll.cargo.Dray
	if n := f.Marks[drayStage]; n > 0 && n <= len(d.Tasks) && f.Marks[drayBrake] == 0 {
		return d.Tasks[n-1]
	}
	return d.Retry
}

func (f *fieldSession) drayGuide(q *questDef) {
	d := &f.secondToll.cargo.Dray
	if f.Marks[draySafe] != 0 {
		q.ReadyLine, q.Coda = d.Answer, d.Answer
	} else if v := f.drayView(); v != nil {
		q.Objective = f.drayTask()
		q.Description = d.Guide
		if v.Radius > d.Radius {
			q.Description += " " + d.Padded
		}
		q.huntingGround = &fieldSite{ID: "dray_brace", Name: q.Objective, Kind: "search", Prop: "quest", point: v.point}
	}
}

func (f *fieldSession) parkDray(msg string) {
	delete(f.Marks, drayStage)
	delete(f.Marks, drayBrake)
	f.Progress.Message = msg
	f.dirty = true
}

func (f *fieldSession) drayReply(verb string) bool {
	d := &f.secondToll.cargo.Dray
	if f.Marks[drayStage] != 0 {
		if verb == "park" {
			f.parkDray(d.Lost)
		}
		return true
	}
	if verb != "sled" {
		return false
	}
	f.Progress.Message = d.Guide
	if f.rider == "" && !f.inBattle() && !f.departed() {
		f.Marks[drayStage] = 1
		delete(f.Marks, drayBrake)
		f.dirty = true
	}
	return true
}

func (f *fieldSession) advanceDray() {
	d := &f.secondToll.cargo.Dray
	v := f.drayView()
	at := f.anchor()
	j := &f.secondToll.cargo.Jobs[3]
	q := j.Quest
	if v == nil || f.rider != "" || f.departed() || !f.tollAvailable() || f.Marks["accepted:"+drayJob] == 0 || f.done(drayJob) || f.progress(q) != 0 || math.Abs(at.Z-d.Road) > d.HalfWidth || at.X < f.place(j.Step.Site).X-d.HalfWidth || at.X > f.place(q.NPC).X+d.HalfWidth {
		f.parkDray(d.Lost)
		return
	}
	if v.Reset {
		if at.dist(v.point) > v.Radius {
			return
		}
		delete(f.Marks, drayBrake)
	} else if at.dist(v.point) <= v.Radius || f.Shield > 0 && math.Abs(at.X-v.X) <= v.Radius && math.Abs(at.Z-d.Road) <= v.Radius {
		if v.Stage == len(d.Shelters) {
			f.parkDray(d.Safe)
			f.Marks[draySafe] = 1
			f.Marks["haul:"+q.ID] = 1
			f.questItem(q.Event, q.Goal)
			return
		}
		f.Marks[drayStage]++
	} else if at.X > v.X+v.Radius {
		f.Marks[drayBrake] = 1
	} else {
		return
	}
	f.Progress.Message = f.drayTask()
	f.dirty = true
}
