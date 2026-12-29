package main

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

type grovewalkDef struct {
	fish                               *fenShoal
	Home                               string `json:"walking_grove"`
	Host, Previous, Slot, Cuffs, Retry string
	Hold                               float64
	Quests                             []homelandJob
	Passage                            localPassage
	Houses, Elders, Ropes              []jobPrompt
	Rule, Pin, Choose, Path            jobPrompt
	Routes                             []struct {
		Name string
		Path []jobPrompt
	}
}
type grovewalkView struct {
	Measured int     `json:"measured"`
	Low      int     `json:"low"`
	Hood     bool    `json:"hood"`
	Elders   int     `json:"elders"`
	Ropes    int     `json:"ropes"`
	Retry    bool    `json:"retry,omitempty"`
	Hold     float64 `json:"hold"`
	Locked   bool    `json:"locked"`
	Design   int     `json:"design"`
	Guided   int     `json:"guided"`
	Open     bool    `json:"open"`
}

func (f *fieldSession) initGrovewalk(dir string) error {
	d := &f.grovewalk
	if err := f.loadLocalJobs(dir, "grovewalk", "walking_grove", d); err != nil {
		return err
	}
	if len(f.reedway.Quests) != 3 || f.reedway.Home != d.Home || d.Previous != f.reedway.Quests[2].ID || d.Slot == "" || d.Cuffs == "" || len(d.Houses) != 5 || len(d.Elders) != 2 || len(d.Ropes) != 2 || d.Hold <= 0 || d.Retry == "" || len(d.Choose.Choices) != 2 || len(d.Routes) != 2 || !d.Passage.valid(f.grovewalkJobs()) {
		return fmt.Errorf("invalid walking grove for %q", d.Home)
	}
	prompts := []jobPrompt{d.Rule, d.Pin, d.Choose, d.Path}
	prompts = append(prompts, d.Houses...)
	prompts = append(prompts, d.Elders...)
	prompts = append(prompts, d.Ropes...)
	var marked []string
	for _, s := range d.Houses {
		if s.Correct == 0 {
			marked = append(marked, s.Site)
		}
	}
	for _, r := range d.Routes {
		if r.Name == "" || len(r.Path) != 3 || len(marked) != 3 {
			return fmt.Errorf("invalid grove route %q", r.Name)
		}
		for i, p := range r.Path {
			if p.Site != marked[i] {
				return fmt.Errorf("unmarked roof %q", p.Site)
			}
		}
		prompts = append(prompts, r.Path...)
	}
	return f.grovewalkJobs().checkStops(prompts)
}
func (f *fieldSession) grovewalkJobs() homelandJobs {
	d := &f.grovewalk
	return homelandJobs{f: f, kind: "grovewalk", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.grovewalkPayout, task: f.grovewalkTask, notes: f.grovewalkNotes, detail: f.grovewalkDetail}
}
func (f *fieldSession) grovewalkTrip() localTrip {
	return localTrip{f.grovewalkJobs(), &f.grovewalk.Passage, f.Marks["grovewalk_design"]}
}
func (f *fieldSession) grovewalkPin(id string) bool            { return f.grovewalkJobs().canPin(id) }
func (f *fieldSession) grovewalkHosts(hosts map[string]string) { f.grovewalkJobs().hosts(hosts) }
func (f *fieldSession) pendingGrovewalk(home string) *journalEntry {
	return f.grovewalkJobs().invitation(home)
}
func (f *fieldSession) grovewalkOption(s fieldSite) (option, bool) {
	return f.grovewalkTrip().option(s)
}
func (f *fieldSession) visitGrovewalk(s fieldSite) { f.grovewalkTrip().visit(s) }

func (f *fieldSession) readingGrovewalkLift() bool {
	d := &f.grovewalk
	if f.detourHost == "" || f.Refill[d.Pin.Site] <= f.Elapsed {
		return false
	}
	return (f.detourHost == d.Pin.Site || f.detourHost == d.Ropes[0].Site || f.detourHost == d.Ropes[1].Site) && !f.inBattle()
}

func (f *fieldSession) grovewalkCard() *councilCard {
	c := f.grovewalkTrip().card()
	if c != nil && f.readingGrovewalkLift() {
		c.Dismiss = fmt.Sprintf("grovewalk:%s:%d:decline", f.detourHost, f.Marks["grovewalk_attempt"])
	}
	return c
}

func (f *fieldSession) grovewalkReply(c *councilCard, action string) {
	f.grovewalkTrip().reply(c, action, f.advanceGrovewalk)
}
func (f *fieldSession) grovewalkFrame(frame *fieldFrame) {
	if f.errandID() != f.grovewalk.Home || !f.done(f.grovewalk.Previous) {
		return
	}
	v := f.grovewalkState()
	frame.Grovewalk = &v
	f.grovewalkJobs().appendRows(frame)
}
func (f *fieldSession) grovewalkState() grovewalkView {
	d := &f.grovewalk
	v := grovewalkView{Measured: f.Marks["grovewalk_survey"], Low: f.Marks["grovewalk_low"], Hood: f.done(d.Quests[0].ID), Elders: f.Marks["grovewalk_elders"], Ropes: f.Marks["grovewalk_signals"], Locked: f.Marks["grovewalk_locked"] > 0, Design: f.Marks["grovewalk_design"], Guided: f.Marks["grovewalk_guided"], Open: f.done(d.Quests[2].ID)}
	if end, timed := f.Refill[d.Pin.Site]; !v.Locked && (timed || v.Ropes != 3) {
		v.Hold = max(0, end-f.Elapsed)
		if v.Hold <= 0 {
			v.Ropes = 0
			v.Retry = f.Marks["grovewalk_attempt"] > 0
		}
	}
	return v
}
func (f *fieldSession) grovewalkPayout(q *homelandJob) (string, string, bool) {
	d := &f.grovewalk
	switch q {
	case &d.Quests[1]:
		return f.localGear(q, d.Slot, d.Cuffs)
	case &d.Quests[2]:
		return d.Routes[f.Marks["grovewalk_design"]-1].Name + " · " + d.Passage.Name, "", true
	}
	return q.Reward, "", true
}
func (f *fieldSession) grovewalkNotes(q *homelandJob) string {
	d := &f.grovewalk
	v := f.grovewalkState()
	switch q {
	case &d.Quests[0]:
		if f.Marks["grovewalk_limit"] == 0 {
			return ""
		}
		lines := []string{"Eight rings of clearance"}
		for i, p := range d.Houses {
			if v.Measured&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Choices[p.Correct])
			}
		}
		return strings.Join(lines, "\n")
	case &d.Quests[1]:
		if v.Retry {
			return d.Retry
		}
	case &d.Quests[2]:
		if v.Design != 0 {
			return d.Routes[v.Design-1].Name
		}
	}
	return ""
}
func (f *fieldSession) grovewalkTask(q *homelandJob, requested string) jobStep {
	d := &f.grovewalk
	v := f.grovewalkState()
	switch q {
	case &d.Quests[0]:
		if f.Marks["grovewalk_limit"] == 0 {
			return jobStep{jobPrompt: d.Rule, mode: "measure"}
		}
		if v.Measured != 31 {
			return localChoice(d.Houses, v.Measured, requested, "survey")
		}
	case &d.Quests[1]:
		if v.Elders != 3 {
			return localChoice(d.Elders, v.Elders, requested, "ask")
		}
		if v.Ropes != 3 {
			m := localChoice(d.Ropes, v.Ropes, requested, "signal")
			if m.Site == "" {
				return m
			}
			m.index += len(d.Ropes) * f.Marks["grovewalk_attempt"]
			if v.Hold > 0 {
				m.mode = "second"
				m.Task += fmt.Sprintf(" · %.0fs", math.Ceil(v.Hold))
			} else if v.Retry {
				m.Line = d.Retry + "\n" + m.Line
			}
			return m
		}
		if !v.Locked {
			m := jobStep{jobPrompt: d.Pin, mode: "lock", index: f.Marks["grovewalk_attempt"], anyChoice: true}
			if v.Hold > 0 {
				m.Task += fmt.Sprintf(" · %.0fs", math.Ceil(v.Hold))
			}
			return m
		}
	case &d.Quests[2]:
		if v.Design == 0 {
			if n := f.Marks["grovewalk_plan"]; n > 0 {
				m := jobStep{jobPrompt: d.Choose, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Build " + d.Routes[n-1].Name + " along the whole row?"
				m.Choices = []string{"Set the permanent hinges", "Reconsider"}
				return m
			}
			return jobStep{jobPrompt: d.Choose, mode: "choose", anyChoice: true}
		}
		path := d.Routes[v.Design-1].Path
		if v.Guided < len(path) {
			return jobStep{jobPrompt: path[v.Guided], mode: "guide", index: v.Guided}
		}
		if f.Marks["grovewalk_ribbon"] == 0 {
			return jobStep{jobPrompt: d.Path, mode: "ribbon"}
		}
	}
	return f.jobFinish(q, d.Host)
}
func (f *fieldSession) grovewalkDetail(row *journalEntry, m jobStep) {
	v := f.grovewalkState()
	switch m.mode {
	case "survey":
		row.Progress = fmt.Sprintf("%d / 5 surveyed · %d / 3 low", bits.OnesCount(uint(v.Measured)), bits.OnesCount(uint(v.Low)))
	case "ask":
		row.Progress = fmt.Sprintf("%d / 2 elders", bits.OnesCount(uint(v.Elders)))
	case "signal", "second":
		row.Progress = fmt.Sprintf("%d / 2 ropes", bits.OnesCount(uint(v.Ropes)))
	case "guide":
		row.Progress = fmt.Sprintf("%d / 3 houses", v.Guided)
	}
}
func (f *fieldSession) advanceGrovewalk(m jobStep, chosen int) string {
	d := &f.grovewalk
	switch m.mode {
	case "measure":
		f.questItem("grovewalk_limit", 1)
	case "survey":
		f.questItem("grovewalk_survey", 1<<m.index)
		if chosen == 0 {
			f.questItem("grovewalk_low", 1<<m.index)
		}
	case "ask":
		f.questItem("grovewalk_elders", 1<<m.index)
	case "signal", "second":
		if m.mode == "signal" {
			delete(f.Marks, "grovewalk_signals")
			f.Refill[d.Pin.Site] = f.Elapsed + d.Hold
			f.questItem("grovewalk_attempt", 1)
		}
		f.questItem("grovewalk_signals", 1<<(m.index%len(d.Ropes)))
	case "lock":
		delete(f.Refill, d.Pin.Site)
		if chosen != m.Correct {
			delete(f.Marks, "grovewalk_signals")
			f.dirty = true
			return d.Retry + " · "
		}
		f.questItem("grovewalk_locked", 1)
	case "choose":
		f.questItem("grovewalk_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "grovewalk_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("grovewalk_design", m.index)
		}
	case "guide":
		f.questItem("grovewalk_guided", 1)
	case "ribbon":
		f.questItem("grovewalk_ribbon", 1)
	}
	return ""
}
