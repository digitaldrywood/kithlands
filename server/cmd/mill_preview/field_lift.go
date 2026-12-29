package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

type roostLot struct {
	Item         string
	Count, Price int
}

func (lot roostLot) label(f *fieldSession) string {
	return fmt.Sprintf("%s ×%d for %dg", f.material(lot.Item).Name, lot.Count, lot.Price)
}

type liftDef struct {
	Deals                                                                    []roostLot
	Home                                                                     string `json:"passenger_lift"`
	Host, Previous, Slot, Boots, Unsafe                                      string
	Quests                                                                   []homelandJob
	Passage                                                                  localPassage
	Papers, Sacks                                                            []jobPrompt
	Latch, Correction, Brake, Land, Crew, Post, Load, Send, Receive, Publish jobPrompt
	Rates, Kites                                                             []string
}
type liftView struct {
	Papers    int    `json:"papers"`
	Quill     bool   `json:"quill"`
	Readings  [2]int `json:"readings"`
	Released  int    `json:"released"`
	Landed    bool   `json:"landed"`
	Cleared   int    `json:"cleared"`
	Tariff    int    `json:"tariff"`
	Carrying  bool   `json:"carrying"`
	Sent      bool   `json:"sent"`
	Delivered bool   `json:"delivered"`
	Open      bool   `json:"open"`
}

func (f *fieldSession) initLift(dir string) error {
	d := &f.lift
	if err := f.loadLocalJobs(dir, "lift", "passenger_lift", d); err != nil {
		return err
	}
	if len(f.roost.Quests) != 3 || f.roost.Home != d.Home || d.Previous != f.roost.Quests[2].ID || d.Slot == "" || d.Boots == "" || len(d.Rates) != 2 || len(d.Post.Choices) != 2 || len(d.Load.Choices) != 3 || len(d.Papers) != 2 || len(d.Sacks) != 2 || len(d.Kites) != 2 || d.Unsafe == "" || !d.Passage.valid(f.liftJobs()) {
		return fmt.Errorf("invalid lift for %q", d.Home)
	}
	if len(d.Deals) != len(d.Rates) {
		return fmt.Errorf("missing market deals for %q", d.Home)
	}
	for _, lot := range d.Deals {
		if lot.Item == "" || lot.Count < 2 || lot.Price < 1 {
			return fmt.Errorf("invalid fish stall deal for %q", d.Home)
		}
	}
	prompts := []jobPrompt{d.Latch, d.Correction, d.Brake, d.Land, d.Crew, d.Post, d.Load, d.Send, d.Receive, d.Publish}
	prompts = append(prompts, d.Papers...)
	return f.liftJobs().checkStops(append(prompts, d.Sacks...), d.Kites...)
}
func (f *fieldSession) liftJobs() homelandJobs {
	d := &f.lift
	return homelandJobs{f: f, kind: "lift", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.liftPayout, task: f.liftTask, notes: f.liftNotes, detail: f.liftDetail}
}
func (f *fieldSession) liftTrip() localTrip {
	return localTrip{f.liftJobs(), &f.lift.Passage, f.Marks["lift_tariff"]}
}
func (f *fieldSession) liftPin(id string) bool            { return f.liftJobs().canPin(id) }
func (f *fieldSession) liftHosts(hosts map[string]string) { f.liftJobs().hosts(hosts) }
func (f *fieldSession) pendingLift(home string) *journalEntry {
	return f.liftJobs().invitation(home)
}
func (f *fieldSession) liftOption(s fieldSite) (option, bool) { return f.liftTrip().option(s) }
func (f *fieldSession) visitLift(s fieldSite)                 { f.liftTrip().visit(s) }
func (f *fieldSession) liftCard() *councilCard {
	c := f.liftTrip().card()
	if c != nil && f.detourHost == f.lift.Host && f.done("lift_tariff") {
		d := &f.secondToll.cargo.rig
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			c.Quest, c.Question, c.Clue = d.Quest.Name, d.News, d.Quest.Coda
		}
	}
	return c
}
func (f *fieldSession) liftReply(c *councilCard, action string) {
	f.liftTrip().reply(c, action, f.advanceLift)
}
func (f *fieldSession) liftFrame(frame *fieldFrame) {
	if f.errandID() != f.lift.Home || !f.done(f.lift.Previous) {
		return
	}
	v := f.liftState()
	frame.Lift = &v
	f.liftJobs().appendRows(frame)
}

func (f *fieldSession) liftWeight(i int) int {
	seed := uint64(f.Seed)
	n := 4 + int(seed/2%3)
	if i == int(seed%2) {
		n += 3
	}
	return n
}
func (f *fieldSession) liftState() liftView {
	d := &f.lift
	v := liftView{Papers: f.Marks["lift_papers"], Quill: f.done(d.Quests[0].ID), Released: f.Marks["lift_released"], Landed: f.Marks["lift_landed"] > 0, Cleared: f.Marks["lift_cleared"], Tariff: f.Marks["lift_tariff"], Carrying: f.Marks["lift_carry"] > 0, Sent: f.Marks["lift_sent"] > 0, Delivered: f.Marks["lift_delivered"] > 0, Open: f.done(d.Quests[2].ID)}
	for i := range v.Readings {
		if f.Marks["lift_measured"]&(1<<i) != 0 {
			v.Readings[i] = f.liftWeight(i)
		}
	}
	return v
}
func (f *fieldSession) liftPayout(q *homelandJob) (string, string, bool) {
	d := &f.lift
	switch q {
	case &d.Quests[1]:
		return f.localGear(q, d.Slot, d.Boots)
	case &d.Quests[2]:
		return d.Rates[f.Marks["lift_tariff"]-1] + " · " + d.Passage.Name, "", true
	}
	return q.Reward, "", true
}
func (f *fieldSession) liftNotes(q *homelandJob) string {
	d := &f.lift
	v := f.liftState()
	var lines []string
	switch q {
	case &d.Quests[0]:
		for i, p := range d.Papers {
			if v.Papers&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Line)
			}
		}
	case &d.Quests[1]:
		for i, n := range v.Readings {
			if n > 0 {
				lines = append(lines, fmt.Sprintf("%s · %d lb", f.place(d.Sacks[i].Site).Name, n))
			}
		}
	case &d.Quests[2]:
		if v.Tariff > 0 {
			return d.Rates[v.Tariff-1]
		}
	}
	return strings.Join(lines, "\n")
}

func (f *fieldSession) liftTask(q *homelandJob, requested string) jobStep {
	d := &f.lift
	v := f.liftState()
	switch q {
	case &d.Quests[0]:
		if v.Papers != 3 {
			return localChoice(d.Papers, v.Papers, requested, "paper")
		}
		if f.Marks["lift_latch_fee"] == 0 {
			m := jobStep{jobPrompt: d.Latch, mode: "latch"}
			m.Line += "\n" + f.liftNotes(q)
			return m
		}
		if f.Marks["lift_corrected"] == 0 {
			m := jobStep{jobPrompt: d.Correction, mode: "correct"}
			m.Line += "\n" + f.liftNotes(q)
			return m
		}
	case &d.Quests[1]:
		if f.Marks["lift_brake"] == 0 {
			return jobStep{jobPrompt: d.Brake, mode: "brake"}
		}
		if n := f.Marks["lift_measured"]; n != 3 {
			m := localChoice(d.Sacks, n, requested, "weigh")
			m.Line += fmt.Sprintf("\n%d lb", f.liftWeight(m.index))
			return m
		}
		if v.Released != 3 {
			for i, s := range d.Sacks {
				if v.Released&(1<<i) != 0 || requested != "" && requested != s.Site {
					continue
				}
				light := v.Released == 0 && v.Readings[i] < v.Readings[1-i]
				if requested == "" && light {
					continue
				}
				m := jobStep{jobPrompt: s, mode: "release", index: i}
				m.Task = "Release the " + f.place(s.Site).Name
				m.Line = "Pull the heavy pin first.\n" + f.liftNotes(q)
				m.Choices = []string{"Pull this pin"}
				if light {
					m.Correct = -1
					m.Hint = d.Unsafe
				}
				return m
			}
			return jobStep{}
		}
		if !v.Landed {
			return jobStep{jobPrompt: d.Land, mode: "land"}
		}
		if v.Cleared < f.Marks["lift_unloading"] {
			return jobStep{jobPrompt: jobPrompt{Site: d.Crew.Site, Task: fmt.Sprintf("Defend the crew · %d / 2 kites", v.Cleared)}, mode: "hunt", index: v.Cleared}
		}
		if v.Cleared < 2 {
			return jobStep{jobPrompt: d.Crew, mode: "crew"}
		}
	case &d.Quests[2]:
		if v.Tariff == 0 {
			if n := f.Marks["lift_plan"]; n > 0 {
				m := jobStep{jobPrompt: d.Post, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Permanently adopt this rate?"
				m.Line = d.Rates[n-1] + ". Passengers ride free.\nFish stall after opening · " + d.Deals[n-1].label(f)
				m.Choices = []string{"Sign the tariff", "Reconsider"}
				return m
			}
			m := jobStep{jobPrompt: d.Post, mode: "choose", anyChoice: true}
			m.Choices = slices.Clone(d.Post.Choices)
			for i, lot := range d.Deals {
				m.Choices[i] += " · " + lot.label(f)
			}
			return m
		}
		if !v.Sent {
			if v.Carrying {
				return jobStep{jobPrompt: d.Send, mode: "send"}
			}
			m := jobStep{jobPrompt: d.Load, mode: "load"}
			m.Line += "\n" + f.liftNotes(q)
			m.Correct = v.Tariff
			return m
		}
		if !v.Delivered {
			return jobStep{jobPrompt: d.Receive, mode: "receive"}
		}
		if f.Marks["lift_published"] == 0 {
			return jobStep{jobPrompt: d.Publish, mode: "publish"}
		}
	}
	return f.jobFinish(q, d.Host)
}

func (f *fieldSession) liftDetail(row *journalEntry, m jobStep) {
	v := f.liftState()
	switch m.mode {
	case "paper":
		row.Progress = fmt.Sprintf("%d / 2 tallies", bits.OnesCount(uint(v.Papers)))
	case "weigh":
		row.Progress = fmt.Sprintf("%d / 2 weights", bits.OnesCount(uint(f.Marks["lift_measured"])))
	case "release":
		row.Progress = fmt.Sprintf("%d / 2 sacks", bits.OnesCount(uint(v.Released)))
	case "hunt":
		row.Action = "engage:" + f.lift.Kites[m.index]
		row.Progress = fmt.Sprintf("%d / 2 kites", v.Cleared)
	case "send":
		row.Progress = "Two baskets"
	case "receive":
		row.Progress = "Sent uphill"
	}
}

func (f *fieldSession) advanceLift(m jobStep, chosen int) string {
	d := &f.lift
	switch m.mode {
	case "paper":
		f.questItem("lift_papers", 1<<m.index)
	case "latch":
		f.questItem("lift_latch_fee", 1)
	case "correct":
		f.questItem("lift_corrected", 1)
	case "brake":
		f.questItem("lift_brake", 1)
	case "weigh":
		f.questItem("lift_measured", 1<<m.index)
	case "release":
		f.questItem("lift_released", 1<<m.index)
	case "land", "crew":
		if m.mode == "land" {
			f.questItem("lift_landed", 1)
		}
		f.revivePatrol(d.Kites[f.Marks["lift_unloading"]])
		f.questItem("lift_unloading", 1)
	case "choose":
		f.questItem("lift_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "lift_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("lift_tariff", m.index)
		}
	case "load":
		f.questItem("lift_carry", 1)
	case "send":
		delete(f.Marks, "lift_carry")
		f.questItem("lift_sent", 1)
	case "receive":
		f.questItem("lift_delivered", 1)
	case "publish":
		f.questItem("lift_published", 1)
	}
	return ""
}

func (f *fieldSession) kiteActive(i int) bool {
	return f.Marks["lift_unloading"] == i+1 && f.Marks["lift_cleared"] == i
}
func (f *fieldSession) holdKite(e *foeState) bool {
	if !strings.HasPrefix(e.ID, "lift_kite_") {
		return false
	}
	i := slices.Index(f.lift.Kites, e.ID)
	return i >= 0 && f.holdLocalFoe(e, e.ID, f.lift.Home, f.kiteActive(i))
}
func (f *fieldSession) prepareKites() {
	for i, id := range f.lift.Kites {
		f.prepareLocalFoe(id, f.lift.Home, f.kiteActive(i))
	}
}
func (f *fieldSession) liftKill(e *foeState) {
	d := &f.lift
	i := slices.Index(d.Kites, e.ID)
	if i < 0 || f.errandID() != d.Home || !f.kiteActive(i) {
		return
	}
	f.questItem("lift_cleared", 1)
	f.Progress.Message = f.liftTask(&d.Quests[1], "").Task
}
