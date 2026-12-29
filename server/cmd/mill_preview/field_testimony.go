package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

const testimonyWrap = "testimony_wrap"

type testimonyDef struct {
	Wrap                                        struct{ Line, Choice, Warning string }
	Home                                        string `json:"speaking_mirror"`
	Host, Profession, Trait, Enemy, Print       string
	Delay                                       float64
	Quests                                      []homelandJob
	Guards, Masks                               []jobPrompt
	Tap, Compare, Lift, Clamp, Focus, Turn, Tor jobPrompt
	Directions                                  []string
}
type testimonyView struct {
	Guards  int     `json:"guards"`
	Delay   float64 `json:"delay"`
	Heard   bool    `json:"heard"`
	Fixed   bool    `json:"fixed"`
	Masks   int     `json:"masks"`
	Angle   int     `json:"angle"`
	Exposed bool    `json:"exposed"`
	Quiet   bool    `json:"quiet"`
	Freed   bool    `json:"freed"`
}

func (f *fieldSession) initTestimony(dir string) error {
	d := &f.testimony
	if err := f.loadLocalJobs(dir, "testimony", "speaking_mirror", d); err != nil {
		return err
	}
	if len(d.Guards) != 2 || len(d.Masks) != 2 || len(d.Directions) != 4 || len(d.Turn.Choices) != 3 || d.Delay <= 0 || d.Trait == "" || d.Profession == "" || d.Print == "" {
		return fmt.Errorf("incomplete speaking mirror for %q", d.Home)
	}
	if d.Wrap.Line == "" || d.Wrap.Choice == "" || d.Wrap.Warning == "" || len(d.Quests) != 3 || d.Quests[1].Item == "" || d.Quests[1].Quantity < 1 {
		return fmt.Errorf("invalid speaking mirror wrap for %q", d.Home)
	}
	prompts := []jobPrompt{d.Tap, d.Compare, d.Lift, d.Clamp, d.Focus, d.Turn, d.Tor}
	prompts = append(prompts, d.Guards...)
	return f.testimonyJobs().checkStops(append(prompts, d.Masks...), d.Enemy)
}
func (f *fieldSession) testimonyJobs() homelandJobs {
	d := &f.testimony
	return homelandJobs{f: f, kind: "testimony", home: d.Home, host: d.Host, quests: d.Quests, task: f.testimonyTask, notes: f.testimonyNotes, detail: f.testimonyDetail}
}

func (f *fieldSession) testimonyPin(id string) bool            { return f.testimonyJobs().canPin(id) }
func (f *fieldSession) testimonyHosts(hosts map[string]string) { f.testimonyJobs().hosts(hosts) }
func (f *fieldSession) testimonyOption(site fieldSite) (option, bool) {
	return f.testimonyJobs().option(site)
}
func (f *fieldSession) visitTestimony(site fieldSite) { f.testimonyJobs().visit(site) }
func (f *fieldSession) testimonyCard() *councilCard {
	c := f.testimonyJobs().card()
	if c != nil && f.detourHost == f.testimony.Host && f.done("testimony_mouth") {
		d := &f.secondToll.pier.seat
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			s := d.Stops[f.seatIndex()]
			c.Quest, c.Question, c.Clue = d.Quest.Name, s.News, s.Coda
		}
	}
	return c
}
func (f *fieldSession) testimonyReply(c *councilCard, action string) {
	f.testimonyJobs().reply(c, action, f.advanceTestimony)
}
func (f *fieldSession) pendingTestimony(home string) *journalEntry {
	return f.testimonyJobs().pending(home)
}

func (f *fieldSession) testimonyFrame(frame *fieldFrame) {
	if f.errandID() != f.testimony.Home {
		return
	}
	v := f.testimonyState()
	frame.Testimony = &v
	f.testimonyJobs().appendRows(frame)
}

func (f *fieldSession) testimonyState() testimonyView {
	d := &f.testimony
	v := testimonyView{Guards: f.Marks["testimony_guards"], Fixed: f.Marks["testimony_fixed"] > 0, Masks: f.Marks["testimony_masks"], Angle: f.Marks["testimony_angle"] % 4, Exposed: f.Marks["testimony_exposed"] > 0, Quiet: f.Marks["testimony_quiet"] > 0, Freed: f.Marks["testimony_freed"] > 0}
	v.Delay = max(0, f.Refill[d.Tap.Site]-f.Elapsed)
	v.Heard = f.Marks["testimony_tapped"] > 0 && v.Delay == 0
	return v
}

func (f *fieldSession) testimonyNotes(q *homelandJob) string {
	d := &f.testimony
	v := f.testimonyState()
	if q == &d.Quests[0] {
		var lines []string
		for i, p := range d.Guards {
			if v.Guards&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Line)
			}
		}
		return strings.Join(lines, "\n")
	}
	if v.Fixed {
		return d.Print
	}
	return ""
}

func (f *fieldSession) testimonyTask(q *homelandJob, requested string) jobStep {
	d := &f.testimony
	v := f.testimonyState()
	switch q {
	case &d.Quests[0]:
		if v.Guards != 3 {
			return localChoice(d.Guards, v.Guards, requested, "witness")
		}
		if v.Delay > 0 {
			return jobStep{jobPrompt: jobPrompt{Site: d.Tap.Site, Task: "Wait for the mirror to repeat the order"}, mode: "hold"}
		}
		if !v.Heard {
			return jobStep{jobPrompt: d.Tap, mode: "tap"}
		}
		if f.Marks["testimony_compared"] == 0 {
			m := jobStep{jobPrompt: d.Compare, mode: "compare"}
			m.Line += "\n" + f.testimonyNotes(q)
			return m
		}
	case &d.Quests[1]:
		if f.Marks["testimony_lifted"] == 0 {
			return jobStep{jobPrompt: d.Lift, mode: "lift"}
		}
		if !v.Fixed {
			if requested != d.Clamp.Site && f.localSkill(d.Trait, d.Profession) {
				return jobStep{jobPrompt: d.Focus, mode: "focus"}
			}
			return jobStep{jobPrompt: d.Clamp, mode: "clamp"}
		}
		if v.Masks != 3 {
			m := localChoice(d.Masks, v.Masks, requested, "mask")
			m.Line += "\n" + d.Print
			return m
		}
	case &d.Quests[2]:
		if !v.Exposed {
			m := jobStep{jobPrompt: d.Turn, mode: "turn", index: f.Marks["testimony_angle"], anyChoice: true}
			if v.Angle == 1 {
				m.Line = d.Wrap.Line
				if item := d.Quests[1].Item; f.count(item) > 0 {
					m.Choices = append(slices.Clone(m.Choices), d.Wrap.Choice+" · 1 "+f.material(item).Name)
				}
			} else {
				m.Line += "\nThe mirror faces " + d.Directions[v.Angle] + "."
			}
			m.Task += " · Facing " + d.Directions[v.Angle]
			return m
		}
		if !v.Quiet {
			return jobStep{jobPrompt: jobPrompt{Site: d.Turn.Site, Task: "Dodge the reflected bolts and defeat the Borrowed Voice"}, mode: "hunt"}
		}
		if !v.Freed {
			return jobStep{jobPrompt: d.Tor, mode: "tor"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q == &d.Quests[2] {
		m.Line += " " + f.secondToll.pier.seat.Lead
	}
	return m
}
func (f *fieldSession) testimonyDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "witness":
		row.Progress = fmt.Sprintf("%d / 2 guards", bits.OnesCount(uint(f.Marks["testimony_guards"])))
	case "hold":
		row.Progress = "Listening"
		row.Action = ""
	case "mask":
		row.Progress = fmt.Sprintf("%d / 2 masks", bits.OnesCount(uint(f.Marks["testimony_masks"])))
	case "hunt":
		row.Action = "engage:" + f.testimony.Enemy
	}
}
func (f *fieldSession) advanceTestimony(m jobStep, chosen int) string {
	d := &f.testimony
	switch m.mode {
	case "witness":
		f.questItem("testimony_guards", 1<<m.index)
	case "tap":
		f.questItem("testimony_tapped", 1)
		f.Refill[m.Site] = f.Elapsed + d.Delay
	case "compare":
		delete(f.Refill, m.Site)
		f.questItem("testimony_compared", 1)
	case "lift":
		f.questItem("testimony_lifted", 1)
	case "focus", "clamp":
		f.questItem("testimony_fixed", 1)
	case "mask":
		f.questItem("testimony_masks", 1<<m.index)
	case "turn":
		switch chosen {
		case 0:
			f.questItem("testimony_angle", 1)
		case 1:
			f.questItem("testimony_angle", 3)
		case 2, 3:
			if f.testimonyState().Angle != 1 {
				return d.Turn.Hint + " · "
			}
			if chosen == 3 {
				if !f.take(d.Quests[1].Item, 1) {
					return ""
				}
				f.questItem(testimonyWrap, 1)
			}
			f.questItem("testimony_exposed", 1)
			f.revivePatrol(d.Enemy)
		}
	case "tor":
		f.questItem("testimony_freed", 1)
	}
	return ""
}
func (f *fieldSession) echoActive() bool {
	return f.Marks["testimony_exposed"] > 0 && f.Marks["testimony_quiet"] == 0
}
func (f *fieldSession) holdEcho(e *foeState) bool {
	return e.ID == f.testimony.Enemy && f.holdLocalFoe(e, f.testimony.Enemy, f.testimony.Home, f.echoActive())
}
func (f *fieldSession) prepareEcho() {
	f.prepareLocalFoe(f.testimony.Enemy, f.testimony.Home, f.echoActive())
}
func (f *fieldSession) testimonyKill(e *foeState) {
	d := &f.testimony
	if e.ID != d.Enemy || f.errandID() != d.Home || !f.echoActive() {
		return
	}
	f.questItem("testimony_quiet", 1)
	f.Progress.Message = d.Tor.Task
}
