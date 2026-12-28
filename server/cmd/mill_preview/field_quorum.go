package main

import (
	"cmp"
	"fmt"
	"math/bits"
	"strings"
)

type quorumDef struct {
	Home                                                                          string `json:"lodge_vote"`
	Host, Previous, Slot, Cuffs                                                   string
	Quests                                                                        []homelandJob
	Passage                                                                       localPassage
	Apprentice, Stool, Rail, Die, Scale, Clerk, Compare, Evidence, Petition, Rule jobPrompt
	Views, Tags                                                                   []string
	Methods                                                                       []struct {
		Name   string
		Count  []jobPrompt
		Result jobPrompt
	}
}
type quorumView struct {
	Carrying bool `json:"carrying"`
	Height   int  `json:"height"`
	Stool    bool `json:"stool"`
	Cast     bool `json:"cast"`
	Weight   int  `json:"weight"`
	Tilt     int  `json:"tilt"`
	Weighed  bool `json:"weighed"`
	Swap     bool `json:"swap"`
	Rule     int  `json:"rule"`
	Counted  int  `json:"counted"`
	Bridge   bool `json:"bridge"`
}

func (f *fieldSession) initQuorum(dir string) error {
	d := &f.quorum
	if err := f.loadLocalJobs(dir, "quorum", "lodge_vote", d); err != nil {
		return err
	}
	if len(f.plumb.Quests) != 3 || f.plumb.Home != d.Home || d.Previous != f.plumb.Quests[2].ID || d.Slot == "" || d.Cuffs == "" || len(d.Methods) != 2 || len(d.Rule.Choices) != 2 || len(d.Views) != 4 || len(d.Tags) != 3 || len(d.Compare.Choices) != 3 || len(d.Rail.Choices) != 3 || len(d.Scale.Choices) != 3 || !d.Passage.valid(f.quorumJobs()) {
		return fmt.Errorf("invalid vote for %q", d.Home)
	}
	prompts := []jobPrompt{d.Apprentice, d.Stool, d.Rail, d.Die, d.Scale, d.Clerk, d.Compare, d.Evidence, d.Petition, d.Rule}
	for _, m := range d.Methods {
		if len(m.Count) != 3 || m.Name == "" {
			return fmt.Errorf("invalid voting method %q", m.Name)
		}
		prompts = append(prompts, m.Count...)
		prompts = append(prompts, m.Result)
	}
	return f.quorumJobs().checkStops(prompts)
}
func (f *fieldSession) quorumJobs() homelandJobs {
	d := &f.quorum
	return homelandJobs{f: f, kind: "quorum", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.quorumPayout, task: f.quorumTask, notes: f.quorumNotes, detail: f.quorumDetail}
}
func (f *fieldSession) quorumTrip() localTrip {
	return localTrip{f.quorumJobs(), &f.quorum.Passage, f.Marks["quorum_rule"]}
}
func (f *fieldSession) quorumPin(id string) bool            { return f.quorumJobs().canPin(id) }
func (f *fieldSession) quorumHosts(hosts map[string]string) { f.quorumJobs().hosts(hosts) }
func (f *fieldSession) pendingQuorum(home string) *journalEntry {
	return f.quorumJobs().invitation(home)
}
func (f *fieldSession) quorumOption(s fieldSite) (option, bool) { return f.quorumTrip().option(s) }
func (f *fieldSession) visitQuorum(s fieldSite)                 { f.quorumTrip().visit(s) }
func (f *fieldSession) quorumCard() *councilCard                { return f.quorumTrip().card() }
func (f *fieldSession) quorumReply(c *councilCard, action string) {
	f.quorumTrip().reply(c, action, f.advanceQuorum)
}
func (f *fieldSession) quorumFrame(frame *fieldFrame) {
	if f.errandID() != f.quorum.Home || !f.done(f.quorum.Previous) {
		return
	}
	v := f.quorumState()
	frame.Quorum = &v
	f.quorumJobs().appendRows(frame)
}
func (f *fieldSession) quorumState() quorumView {
	d := &f.quorum
	v := quorumView{Carrying: f.Marks["quorum_carry"] > 0, Height: f.Marks["quorum_height"], Stool: f.done(d.Quests[0].ID), Cast: f.Marks["quorum_cast"] > 0, Weight: f.Marks["quorum_weight"], Weighed: f.Marks["quorum_weighed"] > 0, Swap: f.Marks["quorum_swap"] > 0, Rule: f.Marks["quorum_rule"], Counted: f.Marks["quorum_counted"], Bridge: f.done(d.Quests[2].ID)}
	if v.Cast {
		v.Tilt = cmp.Compare(f.quorumWeight(), v.Weight)
	}
	return v
}
func (f *fieldSession) quorumPayout(q *homelandJob) (string, string, bool) {
	d := &f.quorum
	switch q {
	case &d.Quests[1]:
		return f.localGear(q, d.Slot, d.Cuffs)
	case &d.Quests[2]:
		return d.Methods[f.Marks["quorum_rule"]-1].Name + " · " + d.Passage.Name, "", true
	}
	return q.Reward, "", true
}
func (f *fieldSession) quorumNotes(q *homelandJob) string {
	d := &f.quorum
	v := f.quorumState()
	switch q {
	case &d.Quests[0]:
		if v.Carrying {
			return d.Views[v.Height]
		}
	case &d.Quests[1]:
		if v.Weighed {
			return fmt.Sprintf("Full ballot · %d drams", v.Weight)
		}
	case &d.Quests[2]:
		if v.Rule > 0 {
			m := d.Methods[v.Rule-1]
			lines := []string{m.Name}
			for i, p := range m.Count {
				if v.Counted&(1<<i) != 0 {
					lines = append(lines, f.place(p.Site).Name+" · "+p.Choices[p.Correct])
				}
			}
			return strings.Join(lines, "\n")
		}
	}
	return ""
}
func (f *fieldSession) quorumWeight() int { return 2 + int(uint64(f.Seed)%3) }
func (f *fieldSession) quorumTask(q *homelandJob, requested string) jobStep {
	d := &f.quorum
	v := f.quorumState()
	switch q {
	case &d.Quests[0]:
		if f.Marks["quorum_found"] == 0 {
			return jobStep{jobPrompt: d.Apprentice, mode: "find"}
		}
		if f.Marks["quorum_shown"] == 0 {
			if !v.Carrying {
				return jobStep{jobPrompt: d.Stool, mode: "carry"}
			}
			m := jobStep{jobPrompt: d.Rail, mode: "height", index: v.Height, anyChoice: true}
			m.Line += fmt.Sprintf("\nNotch %d · %s", v.Height, d.Views[v.Height])
			return m
		}
	case &d.Quests[1]:
		if !v.Cast {
			return jobStep{jobPrompt: d.Die, mode: "cast"}
		}
		if !v.Weighed {
			m := jobStep{jobPrompt: d.Scale, mode: "weight", index: v.Weight, anyChoice: true}
			pan := "Both pans are level."
			if v.Tilt > 0 {
				pan = "The ballot hangs lower."
			} else if v.Tilt < 0 {
				pan = "The weights hang lower."
			}
			m.Line += fmt.Sprintf("\nRight pan · %d drams. %s", v.Weight, pan)
			return m
		}
		if f.Marks["quorum_stamped"] == 0 {
			return jobStep{jobPrompt: d.Clerk, mode: "stamp"}
		}
		if !v.Swap {
			m := jobStep{jobPrompt: d.Compare, mode: "compare"}
			m.Correct = int(uint64(f.Seed) / 3 % 3)
			m.Line += "\n" + f.quorumNotes(q)
			for i, tag := range d.Tags {
				n := v.Weight
				if i == m.Correct {
					n--
				}
				m.Line += fmt.Sprintf("\n%s · %d drams", tag, n)
			}
			return m
		}
		if f.Marks["quorum_evidence"] == 0 {
			return jobStep{jobPrompt: d.Evidence, mode: "evidence"}
		}
	case &d.Quests[2]:
		if f.Marks["quorum_read"] == 0 {
			return jobStep{jobPrompt: d.Petition, mode: "read"}
		}
		if v.Rule == 0 {
			if n := f.Marks["quorum_plan"]; n > 0 {
				m := jobStep{jobPrompt: d.Rule, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Permanently adopt " + d.Methods[n-1].Name + "?"
				m.Choices = []string{"Enter the rule in the ledger", "Reconsider"}
				return m
			}
			return jobStep{jobPrompt: d.Rule, mode: "choose", anyChoice: true}
		}
		method := d.Methods[v.Rule-1]
		if v.Counted != 7 {
			return localChoice(method.Count, v.Counted, requested, "count")
		}
		if f.Marks["quorum_result"] == 0 {
			m := jobStep{jobPrompt: method.Result, mode: "result"}
			m.Line += "\n" + f.quorumNotes(q)
			return m
		}
	}
	return f.jobFinish(q, d.Host)
}
func (f *fieldSession) quorumDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "height":
		row.Progress = fmt.Sprintf("Notch %d", m.index)
	case "weight":
		row.Progress = fmt.Sprintf("%d drams", m.index)
	case "count":
		row.Progress = fmt.Sprintf("%d / 3 benches", bits.OnesCount(uint(f.Marks["quorum_counted"])))
	}
}
func (f *fieldSession) advanceQuorum(m jobStep, chosen int) string {
	switch m.mode {
	case "find":
		f.questItem("quorum_found", 1)
	case "carry":
		f.questItem("quorum_carry", 1)
	case "height", "weight":
		key, target, limit := "quorum_height", 2, 3
		if m.mode == "weight" {
			key, target, limit = "quorum_weight", f.quorumWeight(), 5
		}
		if chosen < 2 {
			f.Marks[key] = max(0, min(limit, m.index+1-2*chosen))
			f.dirty = true
			return ""
		}
		if m.index != target {
			return m.Hint + " · "
		}
		if m.mode == "height" {
			delete(f.Marks, "quorum_carry")
			f.questItem("quorum_shown", 1)
		} else {
			f.questItem("quorum_weighed", 1)
		}
	case "cast":
		f.questItem("quorum_cast", 1)
	case "stamp":
		f.questItem("quorum_stamped", 1)
	case "compare":
		f.questItem("quorum_swap", 1)
	case "evidence":
		f.questItem("quorum_evidence", 1)
	case "read":
		f.questItem("quorum_read", 1)
	case "choose":
		f.questItem("quorum_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "quorum_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("quorum_rule", m.index)
		}
	case "count":
		f.questItem("quorum_counted", 1<<m.index)
	case "result":
		f.questItem("quorum_result", 1)
	}
	return ""
}
