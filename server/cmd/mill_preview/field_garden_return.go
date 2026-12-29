package main

import (
	"fmt"
	"math"
	"math/bits"
)

type gardenPear struct {
	sideBrief
	Book, Sap, Bud, Moss, Kit                         jobPrompt
	Beds                                              []jobPrompt
	Crop, Pick, Spent, Empty, Picked, School, Orchard string
}
type gardenQueen struct {
	homelandElite
	Cocoon, Hurry float64
	Heal          int
	Lost, Shed    string
	Steps         []string
}
type pearView struct {
	Step  int  `json:"step"`
	Spare bool `json:"spare"`
	Route int  `json:"route"`
	Ripe  bool `json:"ripe"`
}

func (f *fieldSession) initGardenReturn(dir string) error {
	var d struct {
		Home  string `json:"garden_return"`
		Pear  gardenPear
		Queen gardenQueen
	}
	if err := f.loadLocalJobs(dir, "garden_return", "garden_return", &d); err != nil {
		return err
	}
	a, h := &d.Pear, &d.Queen
	if d.Home != f.swarm.Home || a.Level != 8 || a.Previous != f.swarm.Quests[2].ID || len(a.Beds) != 2 || len(a.Bud.Choices) != 2 || a.Crop == "" || a.Pick == "" || a.Spent == "" || a.Empty == "" || a.Picked == "" || a.School == "" || a.Orchard == "" || len(h.Marks) != 4 || len(h.Steps) != 4 || h.Cocoon <= h.Hurry || h.Hurry <= 0 || h.Shed == "" || h.Heal < 1 || h.Heal > 100 || h.Lost == "" {
		return fmt.Errorf("invalid graft or silk")
	}
	prompts := []jobPrompt{a.Book, a.Sap, a.Bud, a.Moss, a.Kit}
	s := &localSide{home: d.Home, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.harvest, road: []string{a.Book.Site, a.Sap.Site, a.Bud.Site, a.Moss.Site}}
	if err := f.addSide(s, append(prompts, a.Beds...)...); err != nil {
		return err
	}
	h.tick = h.silk
	h.guide = h.marker
	h.resolve = h.sleep
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initLanternMoth(dir, a.ID, a.Bud.Site)
}
func (f *fieldSession) provisionDay() int {
	return 1 + (3*60+int(min(f.Elapsed, 1<<29))+f.RestMinutes)/1440
}
func (a *gardenPear) view(f *fieldSession) pearView {
	return pearView{Step: f.Marks[a.ID], Spare: f.Marks[a.Bud.Site] == 2, Route: min(2, max(1, f.Marks["swarm_route"])), Ripe: f.done(a.ID) && f.Marks["picked:"+a.ID] < f.provisionDay()}
}
func (a *gardenPear) state(f *fieldSession) any { return a.view(f) }
func (a *gardenPear) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	if v.Step >= 6 {
		m := f.jobFinish(&a.homelandJob, a.Host)
		if v.Spare {
			m.Line += " " + a.School
		} else {
			m.Line += " " + a.Orchard
		}
		return m
	}
	p := []jobPrompt{a.Book, a.Sap, a.Bud, a.Moss, a.Kit, a.Beds[v.Route-1]}[v.Step]
	return jobStep{jobPrompt: p, mode: "graft", index: v.Step, anyChoice: v.Step == 2}
}
func (a *gardenPear) advance(f *fieldSession, m jobStep, i int) string {
	if m.Site == a.Bud.Site {
		f.questItem(m.Site, i+1)
	}
	f.questItem(a.ID, 1)
	return ""
}
func (a *gardenPear) harvest(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if site.ID != a.Beds[v.Route-1].Site {
		return ""
	}
	if !v.Ripe {
		if use {
			f.Progress.Message = a.Empty
		}
		return a.Spent
	}
	if use && f.roomFor(companyBag) {
		f.give(a.Crop, 1)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = a.Picked
		f.dirty = true
	}
	return a.Pick
}

func (h *gardenQueen) marker(e *foeState, p *jobPrompt) {
	i := min(3, bits.TrailingZeros(^uint(e.Trial.Last)))
	p.Task, p.Site = h.Steps[i], h.Marks[i]
	if e.Trial.Clock > 0 {
		p.Task += fmt.Sprintf(" · %ds", int(math.Ceil(e.Trial.Clock)))
	}
}
func (h *gardenQueen) silk(f *fieldSession, e *foeState, dt float64) bool {
	v := e.Trial
	if v.Open > 0 {
		if v.Hits == 1 && e.HP*2 <= e.MaxHP {
			v.Open = 0
			e.Timer = h.Interval
			e.Status = h.Warning
			f.Progress.Message = h.Shed
			return true
		}
		return false
	}
	first := 0
	if v.Clock > 0 {
		first = 2
		v.Clock -= dt
		if v.Clock <= 0 {
			v.Clock, v.Last = 0, 0
			e.HP = min(e.MaxHP, e.HP+e.MaxHP*h.Heal/100)
			f.Progress.Message = h.Lost
			e.Timer = h.Interval
			return true
		}
	}
	for i := first; i < first+2; i++ {
		if v.Last&(1<<i) != 0 || f.anchor().dist(f.place(h.Marks[i]).point) > h.Near {
			continue
		}
		v.Last |= 1 << i
		f.dirty = true
		if v.Last == 3 {
			e.endWindup()
			v.Clock = h.Cocoon
			if v.Hits > 0 {
				v.Clock = h.Hurry
			}
		}
		if v.Last == 15 {
			v.Clock, v.Last, v.Open = 0, 0, h.Window
			v.Hits++
			f.Progress.Message = h.Hit
			return true
		}
	}
	if v.Clock > 0 {
		e.Status = h.Steps[min(3, bits.TrailingZeros(^uint(v.Last)))]
		return true
	}
	return false
}
func (h *gardenQueen) sleep(f *fieldSession, e *foeState, center point) bool {
	if f.insideImpact(f.Leader, center, h.Radius) {
		e.Trial.Last = 0
	}
	return false
}
