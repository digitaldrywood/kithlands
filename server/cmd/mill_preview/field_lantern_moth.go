package main

import (
	"fmt"
	"math"
	"strings"
)

const (
	mothQuest = "side_bloom"
	mothStage = "lantern:stage"
	mothLost  = "lantern:lost"
	mothUsed  = "lantern:whistle"
	mothBrood = "lantern:brood"
	mothX     = "lantern:x"
	mothZ     = "lantern:z"
)

type mothCrop struct {
	Item, Line, Pick, Picked string
	Quantity                 int
}
type lanternMoth struct {
	sideBrief
	bud                                                                        string
	Speed, Land                                                                float64
	Sight, Hardy                                                               int
	Routes                                                                     [][]jobPrompt
	Meadow, Choose                                                             jobPrompt
	Tips                                                                       []string
	Guide, Wait, Stay, Lost, Return, Resume, Whistle, Call, Back, Spent, Empty string
	Broods                                                                     []mothCrop
}
type mothView struct {
	point
	Route   int     `json:"route"`
	School  bool    `json:"school"`
	Stage   int     `json:"stage"`
	Flying  bool    `json:"flying"`
	Lost    bool    `json:"lost"`
	Whistle bool    `json:"whistle"`
	Limit   int     `json:"limit"`
	Gap     float64 `json:"gap"`
	Brood   int     `json:"brood"`
	Done    bool    `json:"done"`
	Ready   bool    `json:"ready"`
}

func (f *fieldSession) initLanternMoth(dir, previous, bud string) error {
	var d struct {
		Home string `json:"lantern_moth"`
		Moth lanternMoth
	}
	if err := f.loadLocalJobs(dir, "lantern_moth", "lantern_moth", &d); err != nil {
		return err
	}
	a := &d.Moth
	if d.Home != f.swarm.Home || a.ID != mothQuest || a.Level != 9 || a.Previous != previous || len(a.Routes) != 2 || len(a.Tips) != 2 || len(a.Broods) != 2 || len(a.Choose.Choices) != 2 || a.Choose.Site != a.Meadow.Site || a.Speed <= 0 || a.Land <= 0 || a.Sight <= int(a.Land) || a.Hardy <= a.Sight {
		return fmt.Errorf("invalid lantern moth lesson")
	}
	if !strings.Contains(a.Guide, "%.1f") || a.Wait == "" || a.Stay == "" || a.Resume == "" || a.Call == "" || a.Back == "" || a.Spent == "" || a.Empty == "" || !strings.Contains(a.Lost, "%s") || !strings.Contains(a.Return, "%s") || strings.Count(a.Whistle, "%s") != 2 {
		return fmt.Errorf("incomplete lantern moth directions")
	}
	stops := []jobPrompt{a.Meadow, a.Choose}
	for i, r := range a.Routes {
		b := a.Broods[i]
		if len(r) != 3 || a.Tips[i] == "" || b.Item == "" || b.Quantity < 1 || b.Pick == "" || b.Picked == "" || b.Line == "" {
			return fmt.Errorf("invalid moth path %d", i+1)
		}
		stops = append(stops, r...)
	}
	a.bud = bud
	f.swarm.moth = a
	return f.addSide(&localSide{home: d.Home, host: a.Host, quest: a.homelandJob, previous: a.Previous, state: a.state, task: a.task, advance: a.advance, service: a.harvest}, stops...)
}

func (a *lanternMoth) stop(route, n int) jobPrompt {
	if n >= 3 {
		return a.Meadow
	}
	return a.Routes[route-1][n]
}

func (a *lanternMoth) view(f *fieldSession) mothView {
	v := mothView{Route: min(2, max(1, f.Marks["swarm_route"])), Stage: f.Marks[mothStage], School: f.Marks[a.bud] == 2, Lost: f.Marks[mothLost] > 0, Limit: a.Hardy, Brood: f.Marks[mothBrood], Done: f.done(a.ID)}
	if v.School {
		v.Limit = a.Sight
		v.Whistle = f.Marks[mothUsed] == 0 && v.Stage < 4
	}
	v.Ready = v.Done && f.Marks["picked:"+a.ID] < f.provisionDay()
	v.Flying = v.Stage >= 1 && v.Stage <= 3 && !v.Lost
	if v.Flying || v.Lost {
		v.point = point{X: float64(f.Marks[mothX]) / 1000, Z: float64(f.Marks[mothZ]) / 1000}
		v.Gap = v.dist(f.anchor())
	} else {
		v.point = f.place(a.stop(v.Route, v.Stage).Site).point
	}
	return v
}

func (a *lanternMoth) state(f *fieldSession) any { return a.view(f) }

func (f *fieldSession) perchMoth(p point) {
	f.Marks[mothX] = int(math.Round(p.X * 1000))
	f.Marks[mothZ] = int(math.Round(p.Z * 1000))
	f.dirty = true
}

func (a *lanternMoth) fly(f *fieldSession, dt float64) {
	if f.errandID() != f.swarm.Home || f.Marks[mothLost] > 0 {
		return
	}
	v := a.view(f)
	if v.Gap > float64(v.Limit) {
		perch := f.place(a.stop(v.Route, v.Stage-1).Site)
		f.perchMoth(perch.point)
		f.Marks[mothLost] = 1
		f.Progress.Message = fmt.Sprintf(a.Lost, perch.Name)
		return
	}
	if v.Gap > 0.9 {
		f.perchMoth(v.toward(f.anchor(), min(dt*a.Speed, v.Gap-.85)))
	}
}

func (a *lanternMoth) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	switch v.Stage {
	case 0:
		s := a.stop(v.Route, 0)
		i := 0
		if v.School {
			i = 1
		}
		s.Line += " " + a.Tips[i]
		return jobStep{jobPrompt: s, mode: "wake"}
	case 1, 2, 3:
		s := a.stop(v.Route, v.Stage)
		goal := f.place(s.Site)
		if v.Lost {
			prev := a.stop(v.Route, v.Stage-1)
			home := f.place(prev.Site)
			if v.Whistle && requested != home.ID && f.Marks[mothLost] == 1 {
				s.Task = fmt.Sprintf(a.Whistle, goal.Name, home.Name)
				s.Line = fmt.Sprintf(a.Lost, home.Name)
				s.Choices = []string{a.Call, a.Back}
				return jobStep{jobPrompt: s, mode: "call", index: v.Stage, anyChoice: true}
			}
			prev.Task = fmt.Sprintf(a.Return, home.Name)
			prev.Line = fmt.Sprintf(a.Lost, home.Name)
			prev.Choices = []string{a.Resume}
			return jobStep{jobPrompt: prev, mode: "coax", index: v.Stage}
		}
		s.Task = fmt.Sprintf(a.Guide, s.Task, v.Gap, v.Limit)
		if v.dist(goal.point) > a.Land {
			s.Line = a.Wait
			s.Choices = []string{a.Stay}
			return jobStep{jobPrompt: s, mode: "wait", index: v.Stage}
		}
		return jobStep{jobPrompt: s, mode: "land", index: v.Stage}
	case 4:
		return jobStep{jobPrompt: a.Choose, mode: "choose", anyChoice: true}
	}
	s := f.jobFinish(&a.homelandJob, a.Host)
	if v.Brood > 0 && v.Brood <= len(a.Broods) {
		s.Line += " " + a.Broods[v.Brood-1].Line
	}
	return s
}

func (a *lanternMoth) advance(f *fieldSession, s jobStep, k int) string {
	switch s.mode {
	case "wait":
		f.detourHost = s.Site
		return ""
	case "call":
		if k == 1 {
			f.Marks[mothLost] = 2
			f.dirty = true
			return ""
		}
		f.questItem(mothUsed, 1)
		f.detourHost = s.Site
	case "wake", "land":
		f.questItem(mothStage, 1)
		if f.Marks[mothStage] == 4 {
			f.detourHost = s.Site
		}
	case "choose":
		f.questItem(mothBrood, k+1)
		f.questItem(mothStage, 1)
		delete(f.Marks, mothX)
		delete(f.Marks, mothZ)
		return ""
	}
	delete(f.Marks, mothLost)
	f.perchMoth(f.place(s.Site).point)
	return ""
}

func (a *lanternMoth) harvest(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Meadow.Site {
		return ""
	}
	v := a.view(f)
	if !v.Done || v.Brood < 1 || v.Brood > len(a.Broods) {
		return ""
	}
	if !v.Ready {
		if use {
			f.Progress.Message = a.Empty
		}
		return a.Spent
	}
	b := a.Broods[v.Brood-1]
	if use {
		f.give(b.Item, b.Quantity)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = b.Picked
	}
	return b.Pick
}
