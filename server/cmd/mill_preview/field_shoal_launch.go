package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	provingRun     = "shoal:launch"
	provingOut     = 1
	provingBack    = 2
	provingRisk    = "shoal:load"
	provingHeading = "shoal:heading"
	provingCover   = "shoal:covered"
	provingReceipt = "shoal:crossed"
)

type provingCargo struct {
	Board, Deliver, Shelter riverStep
	Safe                    string
	End, Dock               [2]string
}

type provingCourse struct {
	Water                               fieldRect
	Spray                               []fieldRect
	WetPerMeter, TurnDegrees, TurnShock int
	Return, Recover                     riverStep
	Back, Resume, Ashore                string
	Cargo                               [2]provingCargo
}

type provingView struct {
	Cargo     int         `json:"cargo"`
	Boating   bool        `json:"boating"`
	Delivered bool        `json:"delivered"`
	Risk      int         `json:"risk"`
	Cue       string      `json:"cue"`
	Spray     []fieldRect `json:"spray,omitempty"`
	Shelter   *point      `json:"shelter,omitempty"`
}

func (f *fieldSession) checkLaunch() error {
	d := &f.secondToll.shoals.Launch
	if d.Water.W <= 0 || d.Water.D <= 0 || !slices.Contains(f.world.Areas, d.Water) || d.WetPerMeter <= 0 || d.TurnDegrees <= 0 || d.TurnDegrees >= 180 || d.TurnShock <= 0 || d.TurnShock > 100 || len(d.Spray) == 0 || d.Back == "" || d.Resume == "" || d.Ashore == "" {
		return fmt.Errorf("invalid launch course")
	}
	at := f.place(d.Return.Site).point
	if !f.onLaunch(at) || len(f.mesh.route(f.place(shoalCoast).point, at)) > 0 || len(f.mesh.route(f.place(lightReturn).point, at)) > 0 {
		return fmt.Errorf("launch connected to foot traffic")
	}
	for _, r := range d.Spray {
		if r.W <= 0 || r.D <= 0 || !f.onLaunch(r.point) {
			return fmt.Errorf("invalid launch spray")
		}
	}
	for _, cargo := range d.Cargo {
		if cargo.Board.Site != shoalCoast || d.Recover.Site != shoalCoast || cargo.Safe == "" || slices.Contains(cargo.End[:], "") || slices.Contains(cargo.Dock[:], "") {
			return fmt.Errorf("invalid launch load")
		}
		for _, s := range []riverStep{cargo.Board, cargo.Shelter, cargo.Deliver, d.Return, d.Recover} {
			site := f.place(s.Site)
			if site.Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != 1 || s.Choices[0] == "" || s.Site != shoalCoast && (!f.onLaunch(site.point) || site.point != at && len(f.mesh.route(at, site.point)) == 0) {
				return fmt.Errorf("invalid launch stop %s", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) onLaunch(at point) bool {
	d := &f.secondToll.shoals.Launch
	return d.Water.W > 0 && d.Water.inside(at)
}

func (f *fieldSession) provingCargo() *provingCargo {
	return &f.secondToll.shoals.Launch.Cargo[f.shoalIndex(shoalFirst)]
}

func (f *fieldSession) launchStep() riverStep {
	cargo := f.provingCargo()
	if f.returningWithTwins() {
		if !f.onLaunch(f.anchor()) {
			d := f.secondToll.shoals.breach
			return riverStep{Site: d.Dock, Task: d.Resume}
		}
		return riverStep{Site: f.secondToll.shoals.Launch.Return.Site, Task: f.secondToll.shoals.breach.PutIn}
	}
	switch {
	case !f.onLaunch(f.anchor()):
		if f.Marks[provingRun] == provingBack {
			return f.secondToll.shoals.Launch.Recover
		}
		s := cargo.Board
		if f.Marks[canvasWon] > 0 && f.Marks[canvasSpent] == 0 {
			s.Line += " " + f.secondToll.shoals.Canvas.Board
		}
		return s
	case f.Marks[provingRun] == provingBack:
		return f.secondToll.shoals.Launch.Return
	case f.Marks[provingRisk] >= 10000 && f.Marks[provingCover] == 0:
		return cargo.Shelter
	}
	s := cargo.Deliver
	if f.Marks[provingCover] != 0 {
		s.Task = cargo.Safe
	}
	if f.offerReturnRescue() {
		i := f.shoalIndex(shoalFirst)
		d := f.secondToll.shoals.breach
		s.Line = d.Aboard[i] + " " + d.Run
		s.Choices = append(slices.Clip(s.Choices), d.Together[i])
	}
	return s
}

func (f *fieldSession) launchView() *provingView {
	if f.Marks[breachFirst] != 0 && f.onLaunch(f.anchor()) {
		return f.breachView()
	}
	if f.Marks[provingRun] == 0 || f.shoalIsland(f.anchor()) != 3 {
		return nil
	}
	v := &provingView{Cargo: f.shoalIndex(shoalFirst) + 1, Boating: f.onLaunch(f.anchor()), Delivered: f.Marks[provingRun] == provingBack, Cue: f.launchStep().Task}
	if v.Delivered || f.Marks[provingCover] != 0 {
		return v
	}
	v.Risk = max(0, min(100, f.Marks[provingRisk]/100))
	if v.Risk == 100 {
		pos := f.place(f.provingCargo().Shelter.Site).point
		v.Shelter = &pos
	} else if v.Cargo == 1 {
		v.Spray = f.secondToll.shoals.Launch.Spray
	}
	return v
}

func (f *fieldSession) launchMotion(a, b point) {
	rescue := f.Marks[breachFirst] != 0
	if (!rescue && f.Marks[provingRun] != provingOut) || f.Marks[provingCover] != 0 || f.Marks[provingRisk] >= 10000 {
		return
	}
	d := &f.secondToll.shoals.Launch
	risk := f.Marks[provingRisk]
	cargo := f.shoalIndex(shoalFirst)
	if rescue {
		cargo = f.breachCargo()
	}
	if cargo == 0 {
		mid := a.add(b).mul(.5)
		for _, r := range d.Spray {
			if r.inside(mid) {
				risk += int(math.Round(a.dist(b) * float64(d.WetPerMeter) * 100))
				break
			}
		}
	} else if a == b {
		delete(f.Marks, provingHeading)
	} else {
		h := 181 + int(math.Round(math.Atan2(b.Z-a.Z, b.X-a.X)*180/math.Pi))
		if before := f.Marks[provingHeading]; before != 0 {
			delta := int(math.Abs(float64(before - h)))
			if min(delta, 360-delta) > d.TurnDegrees {
				risk += 100 * d.TurnShock
			}
		}
		f.Marks[provingHeading] = h
	}
	if !rescue && risk >= 10000 && f.Marks[canvasWon] > 0 && f.Marks[canvasSpent] == 0 {
		f.Marks[canvasSpent] = 1
		delete(f.Marks, provingRisk)
		f.Progress.Message = f.secondToll.shoals.Canvas.Frayed
		f.dirty = true
		return
	}
	if risk != f.Marks[provingRisk] {
		f.Marks[provingRisk] = min(10000, risk)
		if risk >= 10000 {
			f.Progress.Message = d.Cargo[cargo].Shelter.Task
			if rescue {
				f.Progress.Message = f.secondToll.shoals.breach.Shelter[cargo]
			}
		}
		f.dirty = true
	}
}

func (f *fieldSession) launchTurn(site string, choice int) {
	if f.returningWithTwins() {
		return
	}
	d := &f.secondToll.shoals
	cargo := f.provingCargo()
	switch site {
	case shoalCoast:
		landing := d.Launch.Return.Site
		if f.Marks[provingRun] == provingBack {
			landing = cargo.Deliver.Site
		}
		f.warp(f.place(landing).point)
		f.Facing = point{Z: 1}
		f.seatReedboat()
	case cargo.Shelter.Site:
		f.Marks[provingCover] = 1
		delete(f.Marks, provingRisk)
	case cargo.Deliver.Site:
		if choice == 1 {
			if !f.offerReturnRescue() {
				return
			}
			f.Marks[provingReceipt] = 1 + f.Marks[provingCover]
			delete(f.Marks, provingCover)
			delete(f.Marks, provingRisk)
			f.Marks[breachFirst] = 1 + f.shoalIndex(shoalFirst)
			f.questItem("accepted:"+breachQuest, 1)
			f.questItem(d.breach.Quest.Event, 2)
			f.Pinned = breachQuest
		}
		delete(f.Marks, provingHeading)
		f.Marks[provingRun] = provingBack
	case d.Launch.Return.Site:
		f.Marks[provingReceipt] = 1 + f.Marks[provingCover]
		delete(f.Marks, provingCover)
		delete(f.Marks, provingRun)
		delete(f.Marks, provingRisk)
		delete(f.Marks, provingHeading)
		f.warpInFormation(f.place(shoalCoast).point)
		f.questItem(d.Jobs[9].Quest.Event, 1)
		f.Progress.Message = d.Jobs[9].Quest.ReturnNote
		return
	}
	f.dirty = true
	if f.returningWithTwins() {
		_, f.Progress.Message = f.breachTarget()
	} else {
		f.Progress.Message = f.launchStep().Task
	}
}

func (f *fieldSession) launchBack() {
	delete(f.Marks, provingRisk)
	delete(f.Marks, provingHeading)
	f.warpInFormation(f.place(shoalCoast).point)
	f.Progress.Message = f.secondToll.shoals.Launch.Resume
}
