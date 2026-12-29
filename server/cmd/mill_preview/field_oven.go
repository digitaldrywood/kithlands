package main

import (
	"fmt"
	"strings"
)

const ovenQuest = "side_oven"

type ovenProject struct {
	sideBrief
	Votes                          []jobPrompt
	Choose                         jobPrompt
	Plans                          []ovenPlan
	Trays                          []string
	Remaining, Retry, Full, Closed string
}

type ovenPlan struct {
	Road                          []jobPrompt
	Assemble, Bake                jobPrompt
	Batches                       []int
	Finish, Item, Collect, Served string
	Quantity                      int
}

type ovenView struct {
	Rule     int    `json:"rule"`
	Plan     int    `json:"plan"`
	Step     int    `json:"step"`
	Built    bool   `json:"built"`
	Load     int    `json:"load"`
	Capacity int    `json:"capacity"`
	Batches  int    `json:"batches"`
	Waiting  [3]int `json:"waiting"`
	Done     bool   `json:"done"`
	Ready    bool   `json:"ready"`
}

func (f *fieldSession) initOven(dir, previous string) error {
	var d struct {
		Oven    string
		Project ovenProject
	}
	if err := f.loadLocalJobs(dir, "oven", "oven", &d); err != nil {
		return err
	}
	a := &d.Project
	if d.Oven != f.quorum.Home || a.ID != ovenQuest || a.Previous != previous || a.Level != 9 || len(a.Votes) != 2 || len(a.Plans) != 2 || len(a.Choose.Choices) != 2 || len(a.Trays) != 3 || strings.Count(a.Remaining, "%d") != 3 || a.Retry == "" || a.Full == "" || a.Closed == "" {
		return fmt.Errorf("invalid lodge oven charter")
	}
	s := &localSide{home: d.Oven, host: a.Host, quest: a.homelandJob, previous: a.Previous, state: a.state, task: a.task, advance: a.advance, service: a.meal}
	stops := append([]jobPrompt{a.Choose}, a.Votes...)
	for _, p := range a.Plans {
		if len(p.Road) < 3 || p.Assemble.Site != p.Bake.Site || len(p.Bake.Choices) != 3 || len(p.Batches) != 3 || p.Finish == "" || p.Item == "" || p.Quantity < 1 || p.Collect == "" || p.Served == "" {
			return fmt.Errorf("invalid oven plan at %q", p.Bake.Site)
		}
		total := 0
		for _, n := range p.Batches {
			if n < 1 {
				return fmt.Errorf("empty tray at %q", p.Bake.Site)
			}
			total += n
		}
		if total != 12 {
			return fmt.Errorf("oven must fit both shifts at %q", p.Bake.Site)
		}
		for _, r := range p.Road {
			s.road = append(s.road, r.Site)
		}
		stops = append(stops, p.Road...)
		stops = append(stops, p.Assemble, p.Bake)
	}
	return f.addSide(s, stops...)
}

func (a *ovenProject) view(f *fieldSession) ovenView {
	v := ovenView{Rule: min(2, max(1, f.Marks["quorum_rule"])), Plan: f.Marks[a.Choose.Site], Step: f.Marks[a.ID], Done: f.done(a.ID)}
	if v.Plan < 1 || v.Plan > len(a.Plans) {
		v.Plan = 0
		return v
	}
	p := a.Plans[v.Plan-1]
	v.Ready = v.Done && f.Marks["picked:"+a.ID] < f.provisionDay()
	v.Built = v.Step >= 3+len(p.Road)
	if v.Built {
		v.Batches = f.Marks[p.Bake.Site]
		if v.Batches < len(p.Batches) {
			v.Capacity = p.Batches[v.Batches]
		}
		v.Load = f.Marks[a.ID+":load"]
		for i, k := range a.Trays {
			v.Waiting[i] = 2 - f.Marks[a.ID+":"+k]
		}
	}
	return v
}

func (a *ovenProject) state(f *fieldSession) any { return a.view(f) }

func (a *ovenProject) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	s := jobStep{mode: "oven", index: v.Step}
	switch {
	case v.Step == 0:
		s.jobPrompt = a.Votes[v.Rule-1]
	case v.Plan == 0:
		s.jobPrompt = a.Choose
		s.anyChoice = true
	default:
		p := a.Plans[v.Plan-1]
		switch {
		case v.Step < 2+len(p.Road):
			s.jobPrompt = p.Road[v.Step-2]
		case !v.Built:
			s.jobPrompt = p.Assemble
		case v.Batches < len(p.Batches):
			s.jobPrompt = p.Bake
			s.mode = "tray"
			s.index = f.Marks[a.ID+":turn"]
			s.anyChoice = true
			s.Task += fmt.Sprintf(" · %d/%d · %d/%d", v.Batches+1, len(p.Batches), v.Load, v.Capacity)
			s.Line += " " + fmt.Sprintf(a.Remaining, v.Waiting[0], v.Waiting[1], v.Waiting[2])
			if f.Marks[a.ID+":retry"] > 0 {
				s.Line += " " + a.Retry
			}
		default:
			s = f.jobFinish(&a.homelandJob, a.Host)
			s.Line = p.Finish + " " + s.Line
		}
	}
	return s
}

func (a *ovenProject) advance(f *fieldSession, s jobStep, k int) string {
	if s.mode != "tray" {
		if s.index == 1 {
			f.Marks[a.Choose.Site] = k + 1
		}
		f.questItem(a.ID, 1)
		if a.task(f, "").Site == s.Site {
			f.detourHost = s.Site
		}
		return ""
	}
	v := a.view(f)
	f.questItem(a.ID+":turn", 1)
	load := v.Load + k + 1
	if v.Waiting[k] == 0 || load > v.Capacity {
		for _, key := range a.Trays {
			delete(f.Marks, a.ID+":"+key)
		}
		delete(f.Marks, s.Site)
		delete(f.Marks, a.ID+":load")
		f.Marks[a.ID+":retry"] = 1
		f.detourHost = s.Site
		return a.Retry + " "
	}
	delete(f.Marks, a.ID+":retry")
	f.questItem(a.ID+":"+a.Trays[k], 1)
	if load == v.Capacity {
		f.questItem(s.Site, 1)
		delete(f.Marks, a.ID+":load")
		if v.Batches+1 == len(a.Plans[v.Plan-1].Batches) {
			return a.Full + " "
		}
	} else {
		f.Marks[a.ID+":load"] = load
	}
	f.detourHost = s.Site
	return ""
}

func (a *ovenProject) meal(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if !v.Done || v.Plan == 0 {
		return ""
	}
	p := a.Plans[v.Plan-1]
	if site.ID != p.Bake.Site {
		return ""
	}
	if !v.Ready {
		return a.Closed
	}
	if use {
		f.give(p.Item, p.Quantity)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = p.Served
	}
	return p.Collect
}
