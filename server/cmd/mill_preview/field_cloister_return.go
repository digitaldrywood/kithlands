package main

import (
	"fmt"
	"math"
)

type paydayDef struct {
	sideBrief
	Orders, Deliveries         []jobPrompt
	Trade, Freight, Post, Seat jobPrompt
	Markets                    [][]jobPrompt
	Budget                     int
	Prices                     [][]int
	Lines                      [][]string
	Balance, Short, Read       string
}
type paydayView struct {
	Step    int  `json:"step"`
	Project int  `json:"project"`
	Premium int  `json:"premium"`
	Balance int  `json:"balance"`
	Posted  bool `json:"posted"`
	Seated  bool `json:"seated"`
}
type treasurerDef struct {
	homelandElite
	Hammer, Escape string
	Steps          []string
}

func (f *fieldSession) initCloisterReturn(dir string) error {
	var d struct {
		Home      string `json:"cloister_return"`
		Payday    paydayDef
		Treasurer treasurerDef
	}
	if err := f.loadLocalJobs(dir, "cloister_return", "cloister_return", &d); err != nil {
		return err
	}
	a, h := &d.Payday, &d.Treasurer
	if d.Home != f.wage.Home || a.Level != 8 || a.Previous != f.wage.Quests[2].ID || len(a.Orders) != 2 || len(a.Deliveries) != 2 || len(a.Markets) != 2 || len(a.Lines) != 2 || len(a.Prices) != 2 || len(a.Post.Choices) != 3 || len(a.Freight.Choices) != 2 || a.Read == "" || a.Short == "" || a.Balance == "" || len(h.Marks) != 4 || len(h.Steps) != 4 || h.Hammer == "" || h.Escape == "" {
		return fmt.Errorf("invalid mint ledger")
	}
	s := &localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.read, road: []string{a.Trade.Site, a.Freight.Site}}
	prompts := []jobPrompt{a.Trade, a.Freight, a.Post, a.Seat}
	for i, markets := range a.Markets {
		if len(markets) != 2 || len(a.Lines[i]) != 3 || len(a.Prices[i]) != 2 || a.Prices[i][0] <= 0 || a.Prices[i][1] <= a.Prices[i][0] {
			return fmt.Errorf("invalid wage lots")
		}
		prompts = append(prompts, a.Orders[i], a.Deliveries[i])
		for j, p := range markets {
			if len(p.Choices) != 2 || p.Site != a.Markets[0][j].Site {
				return fmt.Errorf("invalid wage offer")
			}
			if i == 0 {
				s.road = append(s.road, p.Site)
			}
			prompts = append(prompts, p)
		}
	}
	if a.Prices[0][1]+a.Prices[1][0] != a.Budget || a.Prices[0][0]+a.Prices[1][1] != a.Budget {
		return fmt.Errorf("unbalanced trade token")
	}
	if err := f.addSide(s, prompts...); err != nil {
		return err
	}
	h.guide = h.marker
	h.tick = h.count
	h.resolve = h.drop
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initLifeline(dir, a.ID)
}
func (a *paydayDef) view(f *fieldSession) paydayView {
	v := paydayView{Step: f.Marks[a.ID], Project: min(2, max(1, f.Marks["wage_service"])), Premium: f.Marks[a.ID+":premium"], Seated: f.done(a.ID)}
	v.Posted = v.Step >= 7
	if v.Step >= 2 && v.Step <= 4 {
		v.Balance = a.Budget
		for i := 0; i < v.Step-2; i++ {
			choice := 0
			if v.Premium == i+1 {
				choice = 1
			}
			v.Balance -= a.Prices[i][choice]
		}
	}
	return v
}
func (a *paydayDef) state(f *fieldSession) any { return a.view(f) }
func (a *paydayDef) read(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Post.Site && site.ID != a.Seat.Site {
		return ""
	}
	v := a.view(f)
	if use && v.Premium >= 1 && v.Premium <= 3 {
		f.Progress.Message = a.Lines[v.Project-1][v.Premium-1]
		d := &f.secondToll.pier.rota
		if f.done(d.Quest.ID) {
			f.Progress.Message = d.Branches[v.Project-1].News
		} else {
			f.Progress.Message += " " + d.Lead
		}
	}
	return a.Read
}
func (a *paydayDef) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	m := jobStep{mode: "payday", index: v.Step}
	switch v.Step {
	case 0:
		m.jobPrompt = a.Orders[v.Project-1]
	case 1:
		m.jobPrompt = a.Trade
	case 2, 3:
		m.jobPrompt = a.Markets[v.Project-1][v.Step-2]
		m.anyChoice = true
	case 4:
		m.jobPrompt = a.Freight
		if v.Balance > 0 {
			m.Correct = 1
		}
	case 5:
		m.jobPrompt = a.Deliveries[v.Project-1]
	case 6:
		m.jobPrompt = a.Post
		m.Correct = v.Premium - 1
	case 7:
		m.jobPrompt = a.Seat
	default:
		m = f.jobFinish(&a.homelandJob, a.Host)
		if v.Premium >= 1 && v.Premium <= 3 {
			m.Line += " " + a.Lines[v.Project-1][v.Premium-1] + " " + f.secondToll.pier.rota.Lead
		}
	}
	if v.Step >= 2 && v.Step <= 4 {
		m.Task += fmt.Sprintf(" · %s %d", a.Balance, v.Balance)
	}
	return m
}
func (a *paydayDef) advance(f *fieldSession, m jobStep, i int) string {
	if m.index == 2 || m.index == 3 {
		if a.Prices[m.index-2][i] > a.view(f).Balance {
			return a.Short + " "
		}
		if i == 1 {
			f.questItem(a.ID+":premium", m.index-1)
		}
	} else if m.index == 4 && i == 1 {
		f.questItem(a.ID+":premium", 3)
	}
	f.questItem(a.ID, 1)
	return ""
}
func (h *treasurerDef) target(v *eliteAttempt) int {
	if v.Last == 2 {
		return 2 + ((v.Hits ^ (v.Hits >> 1)) & 1)
	}
	return v.Hits % 2
}
func (h *treasurerDef) marker(e *foeState, p *jobPrompt) {
	if !e.Chasing {
		return
	}
	v := e.Trial
	i := h.target(v)
	p.Site = h.Marks[i]
	switch v.Last {
	case -1:
		p.Task = h.Escape
	case 0:
		p.Task = h.Warning
	case 1, 2:
		p.Task = fmt.Sprintf("%s · %ds", h.Steps[i], int(math.Ceil(v.Clock)))
	}
}
func (h *treasurerDef) count(f *fieldSession, e *foeState, dt float64) bool {
	v := e.Trial
	if e.Remaining > 0 || v.Open > 0 {
		return false
	}
	i := h.target(v)
	if v.Last <= 0 {
		v.Last = 0
		f.markCast(e, h.Cast, h.Windup, h.Radius, f.place(h.Marks[i]).point)
		f.Progress.Message = h.Warning
		return true
	}
	v.Clock -= dt
	if v.Clock <= 0 {
		v.Last, v.Clock = -1, 0
		f.markCast(e, h.Hammer, h.Windup, h.Radius, f.anchor())
		f.Progress.Message = h.Escape
		return true
	}
	e.Status = h.Steps[i]
	if f.anchor().dist(f.place(h.Marks[i]).point) > h.Near {
		return true
	}
	if v.Last == 1 {
		v.Last = 2
		f.Progress.Message = h.Steps[h.target(v)]
	} else {
		v.Last, v.Clock, v.Open = 0, 0, h.Window
		v.Hits++
		f.Progress.Message = h.Hit
	}
	f.dirty = true
	return true
}
func (h *treasurerDef) drop(f *fieldSession, e *foeState, center point) bool {
	v := e.Trial
	if v.Last == 0 && !f.insideImpact(f.Leader, center, h.Radius) {
		v.Last, v.Clock = 1, h.Interval
	} else {
		v.Last, v.Clock = 0, 0
	}
	return false
}
