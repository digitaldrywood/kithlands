package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

type reedwayDef struct {
	Home                       string `json:"migration_channel"`
	Host, Profession, Trait    string
	Quests                     []homelandJob
	Porches, Roots, Rattles    []jobPrompt
	Report, Hoop, Follow, Lift jobPrompt
	Measured, Sensed, Fish     []string
}
type reedwayView struct {
	Porches int  `json:"porches"`
	Hoop    bool `json:"hoop"`
	Tested  int  `json:"tested"`
	Growing int  `json:"growing"`
	Flushed int  `json:"flushed"`
	Cleared int  `json:"cleared"`
	Lifted  bool `json:"lifted"`
	Stable  bool `json:"stable"`
}

func (f *fieldSession) initReedway(dir string) error {
	d := &f.reedway
	if err := f.loadLocalJobs(dir, "reedway", "migration_channel", d); err != nil {
		return err
	}
	if len(d.Porches) != 2 || len(d.Roots) != 3 || len(d.Rattles) != 2 || len(d.Fish) != 2 || len(d.Measured) != 3 || len(d.Sensed) != 3 || d.Profession == "" || d.Trait == "" {
		return fmt.Errorf("incomplete survey for %q", d.Home)
	}
	prompts := []jobPrompt{d.Report, d.Hoop, d.Follow, d.Lift}
	prompts = append(prompts, d.Porches...)
	prompts = append(prompts, d.Roots...)
	return f.reedwayJobs().checkStops(append(prompts, d.Rattles...), d.Fish...)
}
func (f *fieldSession) reedwayJobs() homelandJobs {
	d := &f.reedway
	return homelandJobs{f: f, kind: "reedway", home: d.Home, host: d.Host, quests: d.Quests, task: f.reedwayTask, notes: f.reedwayNotes, detail: f.reedwayDetail}
}

func (f *fieldSession) reedwayPin(id string) bool            { return f.reedwayJobs().canPin(id) }
func (f *fieldSession) reedwayHosts(hosts map[string]string) { f.reedwayJobs().hosts(hosts) }
func (f *fieldSession) reedwayOption(site fieldSite) (option, bool) {
	return f.reedwayJobs().option(site)
}
func (f *fieldSession) visitReedway(site fieldSite) { f.reedwayJobs().visit(site) }
func (f *fieldSession) reedwayCard() *councilCard {
	c := f.reedwayJobs().card()
	if c != nil && f.detourHost == f.reedway.Host && f.done("reedway_pool") {
		d := &f.secondToll.pier.cutting
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			c.Question = d.Beds[f.cuttingBed()].Coda
		}
	}
	return c
}
func (f *fieldSession) reedwayReply(c *councilCard, action string) {
	f.reedwayJobs().reply(c, action, f.advanceReedway)
}
func (f *fieldSession) pendingReedway(home string) *journalEntry {
	return f.reedwayJobs().pending(home)
}

func (f *fieldSession) reedwayFrame(frame *fieldFrame) {
	if f.errandID() != f.reedway.Home {
		return
	}
	v := f.reedwayState()
	frame.Reedway = &v
	f.reedwayJobs().appendRows(frame)
}

func (f *fieldSession) reedwayState() reedwayView {
	return reedwayView{Porches: f.Marks["reedway_aligned"], Hoop: f.Marks["reedway_measured"] > 0, Tested: f.Marks["reedway_tested"], Growing: f.Marks["reedway_growing"], Flushed: f.Marks["reedway_flushed"], Cleared: f.Marks["reedway_cleared"], Lifted: f.Marks["reedway_lifted"] > 0, Stable: f.done(f.reedway.Quests[2].ID)}
}
func (f *fieldSession) reedwayNotes(q *homelandJob) string {
	d := &f.reedway
	v := f.reedwayState()
	var lines []string
	switch q {
	case &d.Quests[0]:
		for i, p := range d.Porches {
			if v.Porches&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Choices[p.Correct])
			}
		}
	case &d.Quests[1]:
		for i, p := range d.Roots {
			if v.Tested&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Choices[p.Correct]+" · "+p.Line)
			}
		}
	}
	return strings.Join(lines, "\n")
}
func (f *fieldSession) reedwayTask(q *homelandJob, requested string) jobStep {
	d := &f.reedway
	v := f.reedwayState()
	switch q {
	case &d.Quests[0]:
		if v.Porches != 3 {
			return localChoice(d.Porches, v.Porches, requested, "align")
		}
		if f.Marks["reedway_report"] == 0 {
			m := jobStep{jobPrompt: d.Report, mode: "report"}
			m.Line += "\n" + f.reedwayNotes(q)
			return m
		}
	case &d.Quests[1]:
		if v.Tested != 7 {
			if !v.Hoop && (requested == d.Hoop.Site || !f.localSkill(d.Trait, d.Profession)) {
				return jobStep{jobPrompt: d.Hoop, mode: "hoop"}
			}
			m := localChoice(d.Roots, v.Tested, requested, "root")
			if v.Hoop {
				m.Line += "\n" + d.Measured[m.index]
			} else {
				m.Line += "\n" + d.Sensed[m.index]
			}
			return m
		}
		if f.Marks["reedway_rubbing"] == 0 {
			m := jobStep{jobPrompt: d.Follow, mode: "follow"}
			m.Line += "\n" + f.reedwayNotes(q)
			return m
		}
	case &d.Quests[2]:
		if v.Cleared < v.Flushed {
			return jobStep{jobPrompt: jobPrompt{Site: d.Lift.Site, Task: fmt.Sprintf("Clear the mudfish · %d / 2", v.Cleared)}, mode: "hunt", index: v.Cleared}
		}
		if v.Cleared < len(d.Fish) {
			return jobStep{jobPrompt: d.Rattles[v.Cleared], mode: "rattle", index: v.Cleared}
		}
		if !v.Lifted {
			return jobStep{jobPrompt: d.Lift, mode: "lift"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q == &d.Quests[2] {
		m.Line += " " + f.secondToll.pier.cutting.Lead
	}
	return m
}
func (f *fieldSession) reedwayDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "align":
		row.Progress = fmt.Sprintf("%d / 2 porches", bits.OnesCount(uint(f.Marks["reedway_aligned"])))
	case "root":
		row.Progress = fmt.Sprintf("%d / 3 tips", bits.OnesCount(uint(f.Marks["reedway_tested"])))
	case "rattle", "hunt":
		row.Progress = fmt.Sprintf("%d / 2 mudfish", m.index)
		if m.mode == "hunt" {
			row.Action = "engage:" + f.reedway.Fish[m.index]
		}
	}
}
func (f *fieldSession) advanceReedway(m jobStep, chosen int) string {
	switch m.mode {
	case "align":
		f.questItem("reedway_aligned", 1<<m.index)
	case "report":
		f.questItem("reedway_report", 1)
	case "hoop":
		f.questItem("reedway_measured", 1)
	case "root":
		f.questItem("reedway_tested", 1<<m.index)
		if chosen == 0 {
			f.questItem("reedway_growing", 1<<m.index)
		}
	case "follow":
		f.questItem("reedway_rubbing", 1)
	case "rattle":
		f.questItem("reedway_flushed", 1)
		f.revivePatrol(f.reedway.Fish[m.index])
	case "lift":
		f.questItem("reedway_lifted", 1)
	}
	return ""
}
func (f *fieldSession) mudfishActive(i int) bool {
	return f.Marks["reedway_flushed"] == i+1 && f.Marks["reedway_cleared"] == i
}
func (f *fieldSession) holdMudfish(e *foeState) bool {
	if !strings.HasPrefix(e.ID, "reedway_") {
		return false
	}
	i := slices.Index(f.reedway.Fish, e.ID)
	return i >= 0 && f.holdLocalFoe(e, e.ID, f.reedway.Home, f.mudfishActive(i))
}
func (f *fieldSession) prepareMudfish() {
	for i, id := range f.reedway.Fish {
		f.prepareLocalFoe(id, f.reedway.Home, f.mudfishActive(i))
	}
}
func (f *fieldSession) reedwayKill(e *foeState) {
	d := &f.reedway
	i := slices.Index(d.Fish, e.ID)
	if i < 0 || f.errandID() != d.Home || !f.mudfishActive(i) {
		return
	}
	f.questItem("reedway_cleared", 1)
	f.Progress.Message = f.reedwayTask(&d.Quests[2], "").Task
}
