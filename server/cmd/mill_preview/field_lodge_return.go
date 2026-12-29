package main

import (
	"fmt"
	"math"
)

type freightDef struct {
	sideBrief
	Road, Seals                                       []jobPrompt
	Fit, Push, Brake                                  jobPrompt
	Seconds, Transit                                  int
	Goods                                             []string
	Retry, Send, Collect, Gone, Sent, Moving, Arrived string
}
type freightView struct {
	Rule     int     `json:"rule"`
	Step     int     `json:"step"`
	Open     bool    `json:"open"`
	Crossing float64 `json:"crossing"`
	Left     float64 `json:"left"`
	Loaded   bool    `json:"loaded"`
}
type dissentDef struct {
	homelandElite
	Steps []string
}

func (f *fieldSession) initLodgeReturn(dir string) error {
	var d struct {
		Home    string `json:"lodge_return"`
		Freight freightDef
		Dissent dissentDef
	}
	if err := f.loadLocalJobs(dir, "lodge_return", "lodge_return", &d); err != nil {
		return err
	}
	a, h := &d.Freight, &d.Dissent
	if d.Home != f.quorum.Home || a.Level != 8 || a.Previous != f.quorum.Quests[2].ID || len(a.Road) != 4 || len(a.Seals) != 2 || len(a.Goods) != 2 || a.Seconds < 1 || a.Transit < 1 || a.Transit > a.Seconds || a.Retry == "" || a.Send == "" || a.Collect == "" || a.Gone == "" || a.Sent == "" || a.Moving == "" || a.Arrived == "" || len(h.Marks) != 2 || len(h.Steps) != 2 || h.Travel <= 0 || h.Travel >= h.Windup {
		return fmt.Errorf("invalid freight or tally")
	}
	for _, id := range a.Goods {
		if id == "" {
			return fmt.Errorf("unknown freight %q", id)
		}
	}
	s := &localSide{home: d.Home, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.delivery}
	for _, p := range a.Road {
		s.road = append(s.road, p.Site)
	}
	prompts := append([]jobPrompt{a.Fit, a.Push, a.Brake}, a.Road...)
	if err := f.addSide(s, append(prompts, a.Seals...)...); err != nil {
		return err
	}
	h.guide = h.marker
	h.resolve = h.strike
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initOven(dir, a.ID)
}
func (a *freightDef) duration(f *fieldSession) float64 {
	if f.done(a.ID) {
		return float64(a.Transit)
	}
	return float64(a.Seconds)
}
func (a *freightDef) view(f *fieldSession) freightView {
	v := freightView{Step: f.Marks[a.ID], Rule: min(2, max(1, f.Marks["quorum_rule"])), Open: f.done(a.ID), Loaded: f.Marks[a.Brake.Site] > 0}
	if (v.Step == 7 && !v.Open) || v.Loaded {
		v.Left = max(0, float64(f.Marks[a.Push.Site])/10-f.Elapsed)
		v.Crossing = min(1., max(0., 1-v.Left/a.duration(f)))
		if !v.Open && v.Left <= 0 {
			v.Crossing = 0
		}
	} else if v.Step >= 8 && !v.Open {
		v.Crossing = 1
	}
	return v
}
func (a *freightDef) state(f *fieldSession) any { return a.view(f) }
func (a *freightDef) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	var p jobPrompt
	switch v.Step {
	case 0, 1, 2, 3:
		p = a.Road[v.Step]
	case 4:
		p = a.Fit
	case 5:
		p = a.Seals[v.Rule-1]
	case 6:
		p = a.Push
	case 7:
		if v.Left > 0 {
			p = a.Brake
			p.Task += fmt.Sprintf(" · %ds", int(math.Ceil(v.Left)))
		} else {
			p = a.Push
			p.Line = a.Retry + " " + p.Line
		}
	default:
		return f.jobFinish(&a.homelandJob, a.Host)
	}
	return jobStep{jobPrompt: p, mode: "freight", index: v.Step}
}
func (a *freightDef) launch(f *fieldSession) {
	f.Marks[a.Push.Site] = int(math.Round((f.Elapsed + a.duration(f)) * 10))
	f.dirty = true
}
func (a *freightDef) advance(f *fieldSession, m jobStep, _ int) string {
	if m.Site == a.Push.Site {
		a.launch(f)
		if m.index == 7 {
			return ""
		}
	}
	f.questItem(a.ID, 1)
	return ""
}
func (a *freightDef) delivery(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if site.ID == a.Push.Site && !v.Loaded {
		if f.Marks["loaded:"+a.ID] >= f.provisionDay() {
			if use {
				f.Progress.Message = a.Gone
			}
			return a.Gone
		}
		if use {
			a.launch(f)
			f.Marks["loaded:"+a.ID] = f.provisionDay()
			f.questItem(a.Brake.Site, 1)
			f.Progress.Message = a.Sent
		}
		return a.Send
	}
	if site.ID != a.Brake.Site || !v.Loaded {
		return ""
	}
	if v.Left > 0 {
		wait := fmt.Sprintf("%s · %ds", a.Moving, int(math.Ceil(v.Left)))
		if use {
			f.Progress.Message = wait
		}
		return wait
	}
	item := a.Goods[v.Rule-1]
	if use && f.roomFor(companyBag) {
		f.give(item, 1)
		delete(f.Marks, a.Brake.Site)
		f.Progress.Message = a.Arrived + " " + f.material(item).Name
		f.dirty = true
	}
	return a.Collect + " · " + f.material(item).Name
}
func (h *dissentDef) marker(e *foeState, p *jobPrompt) {
	i := e.Trial.Last & 1
	p.Task, p.Site = h.Steps[i], h.Marks[i]
}
func (h *dissentDef) strike(f *fieldSession, e *foeState, center point) bool {
	for i, id := range h.Marks {
		target := f.place(id).point
		if center.dist(target) > h.Near || e.dist(target) > h.Near || f.insideImpact(f.Leader, center, h.Radius) {
			continue
		}
		e.Trial.Last |= 1 << i
		if e.Trial.Last == 3 {
			e.Trial.Last = 0
			e.Trial.Hits++
			return true
		}
	}
	return false
}
