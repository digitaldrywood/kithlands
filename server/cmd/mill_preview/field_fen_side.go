package main

import (
	"fmt"
	"math"
)

type fenSnails struct {
	sideBrief
	Basket, Trace, Terms jobPrompt
	Beds                 []jobPrompt
	Shells               []string
	Seconds              float64
	Extra, Waiting       string
}
type fenChair struct {
	sideBrief
	Inspect, Sling, Free, Water, Route jobPrompt
	Beds                               []jobPrompt
	Seconds                            float64
}
type snailView struct {
	Started int        `json:"started"`
	Traced  int        `json:"traced"`
	Left    [3]float64 `json:"left"`
	Rights  int        `json:"rights"`
}
type chairView struct {
	Lifted  bool    `json:"lifted"`
	Left    float64 `json:"left"`
	Route   int     `json:"route"`
	Planted bool    `json:"planted"`
	Rested  bool    `json:"rested"`
}

func (f *fieldSession) initFenSide(dir string) error {
	var d struct {
		Home   string `json:"fen_side"`
		Snails fenSnails
		Chair  fenChair
	}
	if err := f.loadLocalJobs(dir, "fen_side", "fen_side", &d); err != nil {
		return err
	}
	s, c := &d.Snails, &d.Chair
	if d.Home != f.reedway.Home || s.Previous != f.reedway.Quests[1].ID || c.Previous != f.grovewalk.Quests[0].ID || s.Level != 3 || c.Level != 5 || len(s.Beds) != 3 || len(s.Shells) != 3 || len(s.Terms.Choices) != 2 || s.Extra == "" || s.Waiting == "" || s.Seconds <= 0 || c.Seconds <= 0 || len(c.Route.Choices) != 2 || len(c.Beds) != 2 {
		return fmt.Errorf("invalid fen jobs")
	}
	for i := range s.Beds {
		s.Beds[i].Choices = s.Shells
		s.Beds[i].Correct = i
	}
	s.Trace.Site = s.Beds[0].Site
	if err := f.addSide(&localSide{home: d.Home, previous: s.Previous, host: s.Host, quest: s.homelandJob, task: s.task, advance: s.advance, state: s.state, pay: s.pay}, append(s.Beds, s.Trace, s.Basket, s.Terms)...); err != nil {
		return err
	}
	for i := range c.Beds {
		c.Beds[i].Hint = c.Route.Hint
	}
	return f.addSide(&localSide{home: d.Home, previous: c.Previous, host: c.Host, quest: c.homelandJob, task: c.task, advance: c.advance, state: c.state, bench: c.bench, pay: c.pay}, append(c.Beds, c.Inspect, c.Sling, c.Free, c.Water, c.Route)...)
}
func (s *fenSnails) view(f *fieldSession) snailView {
	v := snailView{Started: f.Marks[s.ID], Traced: f.Marks["trace:"+s.ID], Rights: f.Marks[s.Terms.Site]}
	for i, b := range s.Beds {
		v.Left[i] = max(0, f.Refill[b.Site]-f.Elapsed)
	}
	return v
}
func (s *fenSnails) state(f *fieldSession) any { return s.view(f) }
func (s *fenSnails) task(f *fieldSession, requested string) jobStep {
	v := s.view(f)
	if v.Rights > 0 {
		return f.jobFinish(&s.homelandJob, s.Host)
	}
	if v.Traced == 7 {
		return jobStep{jobPrompt: s.Terms, mode: "terms", anyChoice: true}
	}
	if f.Marks[s.Basket.Site] == 0 {
		return jobStep{jobPrompt: s.Basket, mode: "basket"}
	}
	best, priority := 0, 4
	for i, b := range s.Beds {
		if v.Traced&(1<<i) != 0 {
			continue
		}
		if requested == b.Site {
			best = i
			break
		}
		rank := 1
		if v.Started&(1<<i) == 0 {
			rank = 0
		} else if v.Left[i] > 0 {
			rank = 2
		}
		if rank < priority {
			priority = rank
			best = i
		}
	}
	b := s.Beds[best]
	if v.Started&(1<<best) == 0 {
		return jobStep{jobPrompt: b, mode: "graze", index: best}
	}
	p := s.Trace
	p.Site = b.Site
	p.Task += " · " + f.place(b.Site).Name
	if v.Left[best] > 0 {
		p.Task = fmt.Sprintf("%s · %ds", s.Waiting, int(math.Ceil(v.Left[best])))
		return jobStep{jobPrompt: p, mode: "hold"}
	}
	return jobStep{jobPrompt: p, mode: "trace", index: best}
}
func (s *fenSnails) advance(f *fieldSession, m jobStep, i int) string {
	switch m.mode {
	case "graze":
		f.Refill[m.Site] = f.Elapsed + s.Seconds
		f.questItem(s.ID, 1<<m.index)
	case "trace":
		delete(f.Refill, m.Site)
		f.questItem("trace:"+s.ID, 1<<m.index)
	default:
		f.questItem(m.Site, i+1)
	}
	return ""
}
func (s *fenSnails) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	return sideExtra(f, q, s.Extra)
}
func (c *fenChair) view(f *fieldSession) chairView {
	return chairView{Lifted: f.Marks[c.ID] >= 3, Left: max(0, f.Refill[c.Water.Site]-f.Elapsed), Route: f.Marks["site:"+c.ID], Planted: f.Marks["plant:"+c.ID] > 0, Rested: f.done(c.ID)}
}
func (c *fenChair) state(f *fieldSession) any { return c.view(f) }
func (c *fenChair) task(f *fieldSession, _ string) jobStep {
	i := f.Marks[c.ID]
	if i < 3 {
		return jobStep{jobPrompt: []jobPrompt{c.Inspect, c.Sling, c.Free}[i], mode: "free", index: i}
	}
	v := c.view(f)
	if v.Planted {
		return f.jobFinish(&c.homelandJob, c.Host)
	}
	if v.Left <= 0 {
		return jobStep{jobPrompt: c.Water, mode: "wet", index: i}
	}
	if v.Route == 0 {
		return jobStep{jobPrompt: c.Route, mode: "route", index: i, anyChoice: true}
	}
	p := c.Beds[v.Route-1]
	p.Task += fmt.Sprintf(" · %ds", int(math.Ceil(v.Left)))
	return jobStep{jobPrompt: p, mode: "plant", index: i, anyChoice: true}
}
func (c *fenChair) advance(f *fieldSession, m jobStep, i int) string {
	switch m.mode {
	case "wet":
		f.Refill[m.Site] = f.Elapsed + c.Seconds
		delete(f.Marks, "site:"+c.ID)
	case "route":
		f.Marks["site:"+c.ID] = i + 1
	case "plant":
		delete(f.Refill, c.Water.Site)
		if i == 0 {
			f.questItem("plant:"+c.ID, 1)
		} else {
			delete(f.Marks, "site:"+c.ID)
		}
	}
	f.questItem(c.ID, 1)
	return ""
}
func (c *fenChair) bench(f *fieldSession) string {
	i := f.Marks["site:"+c.ID] - 1
	if i < 0 || i >= len(c.Beds) {
		return ""
	}
	return c.Beds[i].Site
}
func (c *fenChair) pay(f *fieldSession, _ *homelandJob) (string, string, bool) {
	site := f.place(c.bench(f))
	return site.Name, "", site.ID != ""
}
