package main

import (
	"fmt"
	"math"
)

type parcelDef struct {
	sideBrief
	Book, Wax, Rate, Load, Tag, Stall jobPrompt
	Orders                            []struct {
		Fetch                   jobPrompt
		Left, Right             int
		Goods, Seal, End, Prize string
	}
	Limit                                int
	LimitHit, Uneven, Wrong, Take, Empty string
}
type parcelView struct {
	Step  int  `json:"step"`
	Order int  `json:"order"`
	Rule  int  `json:"rule"`
	Left  int  `json:"left"`
	Right int  `json:"right"`
	Open  bool `json:"open"`
	Stock bool `json:"stock"`
}
type rayDef struct {
	homelandElite
	Lap, Leash, DiveRadius float64
	Slip, Escape, Dive     string
	Steps                  []string
}

func (f *fieldSession) initPinesReturn(dir string) error {
	var d struct {
		Home   string `json:"pines_return"`
		Parcel parcelDef
		Ray    rayDef
	}
	if err := f.loadLocalJobs(dir, "pines_return", "pines_return", &d); err != nil {
		return err
	}
	a, h := &d.Parcel, &d.Ray
	if d.Home != f.lift.Home || a.Previous != f.lift.Quests[2].ID || a.Level != 8 || len(a.Orders) != 2 || len(a.Book.Choices) != 2 || len(a.Rate.Choices) != 3 || len(a.Tag.Choices) != 2 || len(a.Load.Choices) != 4 || a.Limit < 1 || a.LimitHit == "" || a.Uneven == "" || a.Wrong == "" || a.Take == "" || a.Empty == "" {
		return fmt.Errorf("invalid consignment")
	}
	if len(h.Marks) != 4 || len(h.Steps) != 4 || h.Slip == "" || h.Escape == "" || h.Lap <= 0 || h.Leash <= h.Radius || h.DiveRadius <= 0 || h.Dive == "" {
		return fmt.Errorf("invalid kite drum")
	}
	s := &localSide{home: d.Home, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.shop, pay: a.reward, road: []string{a.Book.Site, a.Wax.Site}}
	prompts := []jobPrompt{a.Book, a.Wax, a.Rate, a.Load, a.Tag, a.Stall}
	for _, o := range a.Orders {
		if o.Prize == "" || (o.Left+o.Right+1)/2 < 4 || (o.Left+o.Right+1)/2 > 6 || o.Goods == "" || o.End == "" || o.Seal == "" || o.Left == o.Right || min(o.Left, o.Right) < 1 || max(o.Left, o.Right) > a.Limit {
			return fmt.Errorf("invalid consignment at %s", o.Fetch.Site)
		}
		prompts = append(prompts, o.Fetch)
		s.road = append(s.road, o.Fetch.Site)
	}
	if err := f.addSide(s, prompts...); err != nil {
		return err
	}
	h.tick = h.wind
	h.resolve = h.sweep
	h.guide = h.marker
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initRoostExchange(dir, a.ID, a.Book.Site)
}
func (a *parcelDef) view(f *fieldSession) parcelView {
	v := parcelView{Step: f.Marks[a.ID], Order: min(2, max(0, f.Marks[a.Book.Site])), Rule: min(2, max(1, f.Marks["lift_tariff"])), Open: f.done(a.ID)}
	v.Stock = v.Open && f.Marks["stock:"+a.ID] < f.provisionDay()
	if v.Order != 0 {
		o := a.Orders[v.Order-1]
		v.Left, v.Right = o.Left+f.Marks[a.Load.Site+":left"], o.Right+f.Marks[a.Load.Site+":right"]
	}
	return v
}
func (a *parcelDef) state(f *fieldSession) any { return a.view(f) }
func (a *parcelDef) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	if v.Order == 0 {
		return jobStep{jobPrompt: a.Book, mode: "order", anyChoice: true}
	}
	o := a.Orders[v.Order-1]
	m := jobStep{mode: "parcel", index: v.Step}
	switch v.Step {
	case 1:
		m.jobPrompt = o.Fetch
	case 2:
		m.jobPrompt = a.Wax
		m.Line += " " + o.Seal
	case 3:
		m.jobPrompt = a.Rate
		m.Line += fmt.Sprintf(" %s. %d lb and %d lb in two baskets.", f.lift.Rates[v.Rule-1], o.Left, o.Right)
		m.Correct = 2
		if v.Rule == 1 {
			m.Correct = (o.Left+o.Right+1)/2 - 4
		}
	case 4:
		m.jobPrompt = a.Load
		m.anyChoice = true
		m.index = v.Left*(a.Limit+1) + v.Right
		m.Line += fmt.Sprintf(" Left %d lb · Right %d lb · %s.", v.Left, v.Right, f.lift.Rates[v.Rule-1])
		m.Task += fmt.Sprintf(" · %d / %d lb", v.Left, v.Right)
	case 5:
		m.jobPrompt = a.Tag
		m.Correct = 2 - v.Order
	case 6:
		m.jobPrompt = a.Stall
	default:
		m = f.jobFinish(&a.homelandJob, a.Host)
		m.Line += " " + o.End
	}
	return m
}
func (a *parcelDef) advance(f *fieldSession, m jobStep, i int) string {
	switch m.Site {
	case a.Book.Site:
		f.questItem(m.Site, i+1)
	case a.Load.Site:
		v := a.view(f)
		left, right := m.Site+":left", m.Site+":right"
		switch {
		case i == 0 && v.Left < a.Limit:
			f.questItem(left, 1)
			return ""
		case i == 1 && v.Right < a.Limit:
			f.questItem(right, 1)
			return ""
		case i < 2 || v.Left != v.Right:
			delete(f.Marks, left)
			delete(f.Marks, right)
			f.dirty = true
			if i < 2 {
				return a.LimitHit + " "
			}
			return a.Uneven + " "
		case i != v.Rule+1:
			return a.Wrong + " "
		}
	}
	f.questItem(a.ID, 1)
	return ""
}
func (a *parcelDef) reward(f *fieldSession, _ *homelandJob) (string, string, bool) {
	order := a.view(f).Order
	if order == 0 {
		return "", "", false
	}
	return a.Orders[order-1].Prize, "", true
}
func (a *parcelDef) shop(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Stall.Site {
		return ""
	}
	v := a.view(f)
	if !v.Stock || v.Order == 0 {
		if use {
			f.Progress.Message = a.Empty
		}
		return a.Empty
	}
	id := a.Orders[v.Order-1].Goods
	label := a.Take + " · " + f.material(id).Name
	if use && f.roomFor(companyBag) {
		f.give(id, 1)
		f.Marks["stock:"+a.ID] = f.provisionDay()
		f.Progress.Message = label
		f.dirty = true
	}
	return label
}
func (h *rayDef) next(v *eliteAttempt) int {
	if v.Hits%2 == 1 {
		return (4 - v.Last%4) % 4
	}
	return v.Last % 4
}
func (h *rayDef) marker(e *foeState, p *jobPrompt) {
	if e.Remaining > 0 && e.Trial.Last == 4 {
		p.Task, p.Site = h.Escape, h.Claim.Site
		return
	}
	i := h.next(e.Trial)
	p.Site = h.Marks[i]
	p.Task = fmt.Sprintf("%s · %d/4", h.Steps[i], e.Trial.Last)
	if e.Trial.Clock > 0 && e.Trial.Last > 0 {
		p.Task += fmt.Sprintf(" · %ds", int(math.Ceil(e.Trial.Clock)))
	}
}
func (h *rayDef) wind(f *fieldSession, e *foeState, dt float64) bool {
	v := e.Trial
	if v.Open > 0 || e.Remaining > 0 {
		return false
	}
	if v.Last >= 4 {
		v.Last, v.Clock = 0, 0
	}
	if v.Last == 0 {
		v.Clock += dt
		if v.Clock >= h.Interval {
			v.Clock = 0
			f.markCast(e, h.Dive, h.Windup, h.DiveRadius, f.anchor())
			f.Progress.Message = h.Warning
			return true
		}
	} else {
		v.Clock -= dt
		if v.Clock <= 0 || e.dist(f.anchor()) > h.Leash {
			v.Clock, v.Last = 0, 0
			f.Progress.Message = h.Slip
		}
	}
	i := h.next(v)
	e.Status = h.Steps[i]
	if f.anchor().dist(f.place(h.Marks[i]).point) > h.Near {
		return true
	}
	if v.Last == 0 {
		v.Clock = h.Lap
	}
	v.Last++
	f.dirty = true
	if v.Last == 4 {
		v.Clock = 0
		f.markCast(e, h.Cast, h.Windup, h.Radius, e.point)
		f.Progress.Message = h.Escape
	} else {
		f.Progress.Message = h.Steps[h.next(v)]
	}
	return true
}
func (h *rayDef) sweep(f *fieldSession, e *foeState, center point) bool {
	reeled := e.Trial.Last == 4
	e.Trial.Last = 0
	if !reeled || f.insideImpact(f.Leader, center, h.Radius) {
		return false
	}
	e.Trial.Hits++
	return true
}
