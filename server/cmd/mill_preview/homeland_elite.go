package main

import (
	"fmt"
	"math"
	"slices"
)

func (s *localSide) isRoad(f *fieldSession) bool {
	return len(s.road) > 0 && f.errandID() == "" && f.Contract == nil && !f.Rescue.Active && f.Marks["accepted:"+s.quest.ID] > 0 && !f.done(s.quest.ID) && slices.Contains(s.road, s.task(f, "").Site)
}
func (s *localSide) allows(f *fieldSession, home, id string) bool {
	if id == s.outpost && id != "" && home == "" && f.done(s.quest.ID) {
		return true
	}
	if slices.Contains(s.road, id) {
		return s.isRoad(f)
	}
	return home == s.home
}
func (f *fieldSession) sideRoadFrame(frame *fieldFrame) {
	if f.errandID() != "" {
		return
	}
	for _, s := range f.sides {
		if s.outpost != "" && f.done(s.quest.ID) && f.anchor().dist(f.place(s.outpost).point) < 48 {
			if frame.Side == nil {
				frame.Side = map[string]any{}
			}
			frame.Side[s.quest.ID] = s.state(f)
			continue
		}
		if !s.isRoad(f) {
			continue
		}
		if frame.Side == nil {
			frame.Side = map[string]any{}
		}
		frame.Side[s.quest.ID] = s.state(f)
		row := s.jobs(f).row(&s.quest)
		row.Local = false
		row.Region = f.place(s.task(f, "").Site).Name
		frame.Quests = append(frame.Quests, row)
	}
}

type eliteAttempt struct {
	Clock float64
	Open  float64
	Hits  int
	Last  int
}

type homelandElite struct {
	tick                                    func(*fieldSession, *foeState, float64) bool
	guide                                   func(*foeState, *jobPrompt)
	Model, Slot, Form, Display, OpenVariant string
	Travel                                  float64
	sideBrief
	Enemy, Warning, Hit, Miss, Cast, Opening string
	Start, Hunt, Claim                       jobPrompt
	Marks                                    []string
	Radius, Windup, Interval, Window, Near   float64
	Power                                    int
	home                                     string
	resolve                                  func(*fieldSession, *foeState, point) bool
	pay                                      func(*fieldSession, *homelandJob) (string, string, bool)
}
type eliteView struct {
	Clock    float64 `json:"clock,omitempty"`
	Active   bool    `json:"active"`
	Defeated bool    `json:"defeated"`
	Trophy   bool    `json:"trophy"`
	Open     float64 `json:"open"`
	Hits     int     `json:"hits"`
	Last     int     `json:"last"`
}

func (f *fieldSession) addHomelandElite(home, previous string, d *homelandElite) error {
	if d.Previous != previous || d.Level != 10 || d.Warning == "" || d.Hit == "" || d.Miss == "" || d.Cast == "" || d.Opening == "" || d.Windup <= 0 || d.Interval <= 0 || d.Window <= 0 || d.Near <= 0 || d.Radius <= 0 || d.Power < 0 || len(d.Marks) < 2 || d.resolve == nil || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == d.Enemy && p.Level == d.Level }) {
		return fmt.Errorf("invalid elite %s", d.ID)
	}
	for _, id := range d.Marks {
		if f.place(id).Kind != "side" {
			return fmt.Errorf("unknown elite landmark %s", id)
		}
	}
	if d.Slot != "" {
		if d.Display == "" || d.Form == "" {
			return fmt.Errorf("invalid elite attire %s", d.ID)
		}
		a := sideAttire{sideBrief: d.sideBrief, Slot: d.Slot, Form: d.Form, Display: d.Display}
		d.pay = a.pay
	}
	if f.homelandElites == nil {
		f.homelandElites = map[string]*homelandElite{}
	}
	if f.homelandElites[d.Enemy] != nil {
		return fmt.Errorf("duplicate elite %s", d.Enemy)
	}
	d.home = home
	f.homelandElites[d.Enemy] = d
	return f.addSide(&localSide{home: home, previous: previous, host: d.Host, quest: d.homelandJob, task: d.task, advance: d.advance, state: d.state, pay: d.pay}, d.Start, d.Hunt, d.Claim)
}
func (d *homelandElite) active(f *fieldSession) bool {
	return f.errandID() == d.home && f.Marks[d.Start.Site] > 0 && f.Marks[d.Enemy] == 0 && !f.done(d.ID)
}
func (d *homelandElite) state(f *fieldSession) any {
	v := eliteView{Active: d.active(f), Defeated: f.Marks[d.Enemy] > 0, Trophy: f.done(d.ID)}
	if e := f.foe(d.Enemy); e != nil && e.Trial != nil {
		v.Clock = e.Trial.Clock
		v.Last, v.Hits, v.Open = e.Trial.Last, e.Trial.Hits, e.Trial.Open
	}
	return v
}
func (d *homelandElite) task(f *fieldSession, _ string) jobStep {
	if f.Marks["claim:"+d.ID] > 0 {
		return f.jobFinish(&d.homelandJob, d.Host)
	}
	if f.Marks[d.Enemy] > 0 {
		return jobStep{jobPrompt: d.Claim, mode: "claim"}
	}
	if !d.active(f) && f.Marks[d.Start.Site] == 0 {
		return jobStep{jobPrompt: d.Start, mode: "challenge"}
	}
	m := d.Hunt
	if e := f.foe(d.Enemy); e != nil && e.Trial != nil {
		if d.guide != nil {
			d.guide(e, &m)
		}
		if e.Trial.Open > 0 {
			m.Task = fmt.Sprintf("%s · %ds", d.Opening, int(math.Ceil(e.Trial.Open)))
		}
	}
	return jobStep{jobPrompt: m, mode: "hunt"}
}
func (d *homelandElite) advance(f *fieldSession, m jobStep, _ int) string {
	if m.mode == "challenge" {
		f.questItem(d.Start.Site, 1)
		f.prepareLocalFoe(d.Enemy, d.home, true)
		return d.Warning + " "
	}
	f.questItem("claim:"+d.ID, 1)
	return ""
}
func (f *fieldSession) prepareHomelandElites() {
	for _, d := range f.homelandElites {
		f.prepareLocalFoe(d.Enemy, d.home, d.active(f))
	}
}
func (d *homelandElite) hold(f *fieldSession, e *foeState) bool {
	if f.holdLocalFoe(e, e.ID, d.home, d.active(f)) {
		return true
	}
	if e.HP == 0 {
		f.revivePatrol(e.ID)
	}
	if e.Trial == nil {
		e.Trial = &eliteAttempt{}
	}
	return false
}
func (d *homelandElite) update(f *fieldSession, e *foeState, dt float64) bool {
	if d.tick != nil && d.tick(f, e, dt) {
		return true
	}
	if e.Remaining > 0 {
		if d.Travel > 0 {
			f.approachMark(e, d.Travel, dt, .62)
		}
		return false
	}
	if e.Trial.Open > 0 {
		e.Trial.Open = max(0, e.Trial.Open-dt)
		e.Status = d.Opening
		if e.Trial.Open == 0 {
			e.Timer = d.Interval
		}
		return true
	}
	e.Status = d.Warning
	e.Timer -= dt
	if e.Timer <= 0 {
		f.markCast(e, d.Cast, d.Windup, d.Radius, f.anchor())
		f.Progress.Message = d.Warning
	}
	return true
}
func (d *homelandElite) impact(f *fieldSession, e *foeState, center point) {
	e.Timer = d.Interval
	if d.resolve(f, e, center) {
		e.Trial.Open = d.Window
		e.Status = d.Opening
		f.Progress.Message = d.Hit
	} else {
		f.Progress.Message = d.Miss
	}
}
