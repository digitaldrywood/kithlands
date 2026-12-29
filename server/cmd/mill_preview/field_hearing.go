package main

import (
	"fmt"
	"math/bits"
	"strings"
)

type hearingDef struct {
	Home                                                         string `json:"witness_hall"`
	Host, Previous, Slot, Sash                                   string
	Quests                                                       []homelandJob
	Tube, Fit, Sample, Repeat, Word, Choose, Seal, Release, Room jobPrompt
	Sheets                                                       []jobPrompt
	Signals, Errors                                              []string
	Routes                                                       []struct {
		Name, Welcome, Source string
		Path                  []jobPrompt
		Stories               []string
	}
}
type hearingView struct {
	Carried  bool `json:"carried"`
	Fitted   bool `json:"fitted"`
	Tested   bool `json:"tested"`
	Ivory    bool `json:"ivory"`
	Sheets   int  `json:"sheets"`
	Route    int  `json:"route"`
	Evidence int  `json:"evidence"`
	Sealed   bool `json:"sealed"`
	Released bool `json:"released"`
	Open     bool `json:"open"`
}

func (f *fieldSession) initHearing(dir string) error {
	d := &f.hearing
	if err := f.loadLocalJobs(dir, "hearing", "witness_hall", d); err != nil {
		return err
	}
	if len(f.testimony.Quests) != 3 || f.testimony.Home != d.Home || d.Previous != f.testimony.Quests[2].ID || d.Slot == "" || d.Sash == "" || len(d.Sheets) != 3 || len(d.Signals) != 3 || len(d.Repeat.Choices) != 3 || len(d.Routes) != 2 || len(d.Choose.Choices) != 2 {
		return fmt.Errorf("incomplete hearing for %q", d.Home)
	}
	if len(d.Errors) != len(d.Sheets) || len(d.Seal.Choices) != len(d.Sheets) {
		return fmt.Errorf("incomplete seal press records for %q", d.Home)
	}
	prompts := []jobPrompt{d.Tube, d.Fit, d.Sample, d.Repeat, d.Word, d.Choose, d.Seal, d.Release, d.Room}
	prompts = append(prompts, d.Sheets...)
	for _, r := range d.Routes {
		if len(r.Path) != 3 || r.Source == "" || r.Name == "" || r.Welcome == "" || len(r.Stories) != 2 {
			return fmt.Errorf("invalid evidence route %q", r.Name)
		}
		prompts = append(prompts, r.Path...)
	}
	if err := f.hearingJobs().checkStops(prompts); err != nil {
		return err
	}
	for i, p := range d.Sheets {
		if d.Errors[i] == "" || d.Errors[i] == p.Choices[p.Correct] || d.Seal.Choices[i] == "" {
			return fmt.Errorf("invalid seal press correction %d", i)
		}
	}
	return nil
}
func (f *fieldSession) hearingJobs() homelandJobs {
	d := &f.hearing
	return homelandJobs{f: f, kind: "hearing", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.hearingPayout, task: f.hearingTask, notes: f.hearingNotes, detail: f.hearingDetail}
}
func (f *fieldSession) hearingPin(id string) bool            { return f.hearingJobs().canPin(id) }
func (f *fieldSession) hearingHosts(hosts map[string]string) { f.hearingJobs().hosts(hosts) }
func (f *fieldSession) pendingHearing(home string) *journalEntry {
	return f.hearingJobs().invitation(home)
}
func (f *fieldSession) hearingFrame(frame *fieldFrame) {
	if f.errandID() != f.hearing.Home || !f.done(f.hearing.Previous) {
		return
	}
	v := f.hearingState()
	frame.Hearing = &v
	f.hearingJobs().appendRows(frame)
}
func (f *fieldSession) hearingState() hearingView {
	d := &f.hearing
	return hearingView{Carried: f.Marks["hearing_carried"] > 0, Fitted: f.Marks["hearing_fitted"] > 0, Tested: f.Marks["hearing_tested"] > 0, Ivory: f.done(d.Quests[0].ID), Sheets: f.Marks["hearing_sheets"], Route: f.Marks["hearing_route"], Evidence: f.Marks["hearing_evidence"], Sealed: f.Marks["hearing_sealed"] > 0, Released: f.Marks["hearing_released"] > 0, Open: f.done(d.Quests[2].ID)}
}
func (f *fieldSession) hearingPayout(q *homelandJob) (string, string, bool) {
	d := &f.hearing
	switch q {
	case &d.Quests[1]:
		return f.localGear(q, d.Slot, d.Sash)
	case &d.Quests[2]:
		return d.Routes[f.Marks["hearing_route"]-1].Name, "", true
	}
	return q.Reward, "", true
}
func (f *fieldSession) hearingSignal() int { return int(uint64(f.Seed) % 3) }
func (f *fieldSession) hearingRecord(full bool) []string {
	var lines []string
	for i, p := range f.hearing.Sheets {
		if full || f.Marks["hearing_sheets"]&(1<<i) != 0 {
			lines = append(lines, p.Choices[p.Correct])
		}
	}
	return lines
}

func (f *fieldSession) hearingNotes(q *homelandJob) string {
	d := &f.hearing
	v := f.hearingState()
	switch q {
	case &d.Quests[0]:
		if v.Tested {
			return "At the witness chair · " + d.Signals[f.hearingSignal()]
		}
	case &d.Quests[1]:
		return strings.Join(f.hearingRecord(false), "\n")
	case &d.Quests[2]:
		lines := f.hearingRecord(true)
		if v.Route > 0 {
			lines = append([]string{d.Routes[v.Route-1].Name}, lines...)
		}
		return strings.Join(lines, "\n")
	}
	return ""
}
func (f *fieldSession) hearingTask(q *homelandJob, requested string) jobStep {
	d := &f.hearing
	v := f.hearingState()
	switch q {
	case &d.Quests[0]:
		if !v.Fitted {
			if !v.Carried {
				return jobStep{jobPrompt: d.Tube, mode: "take"}
			}
			return jobStep{jobPrompt: d.Fit, mode: "fit"}
		}
		if !v.Tested {
			m := jobStep{jobPrompt: d.Sample, mode: "test"}
			m.Line += "\n“" + d.Signals[f.hearingSignal()] + ".”"
			return m
		}
		if f.Marks["hearing_repeated"] == 0 {
			m := jobStep{jobPrompt: d.Repeat, mode: "repeat"}
			m.Correct = f.hearingSignal()
			return m
		}
	case &d.Quests[1]:
		if v.Sheets != 7 {
			return localChoice(d.Sheets, v.Sheets, requested, "sheet")
		}
		if f.Marks["hearing_word_found"] == 0 {
			m := jobStep{jobPrompt: d.Word, mode: "word"}
			m.Line += "\n" + f.hearingNotes(q)
			return m
		}
	case &d.Quests[2]:
		if v.Route == 0 {
			if n := f.Marks["hearing_proposal"]; n > 0 {
				m := jobStep{jobPrompt: d.Choose, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Make the records hall a " + d.Routes[n-1].Name + "?"
				m.Choices = []string{"Enter the decision", "Reconsider"}
				return m
			}
			return jobStep{jobPrompt: d.Choose, mode: "choose", anyChoice: true}
		}
		r := d.Routes[v.Route-1]
		if v.Evidence < len(r.Path) {
			return jobStep{jobPrompt: r.Path[v.Evidence], mode: "present", index: v.Evidence}
		}
		if !v.Sealed {
			lines := f.hearingRecord(true)
			i := (int(uint64(f.Seed)/3%3) + v.Route - 1) % 3
			m := jobStep{jobPrompt: d.Seal, mode: "correct", index: i}
			m.Correct = i
			m.Hint += " " + lines[i]
			lines[i] = d.Errors[i]
			m.Line = r.Source + "\n" + strings.Join(lines, "\n") + "\n" + m.Line
			return m
		}
		if !v.Released {
			return jobStep{jobPrompt: d.Release, mode: "release"}
		}
		if f.Marks["hearing_unlocked"] == 0 {
			m := jobStep{jobPrompt: d.Room, mode: "unlock"}
			m.Line += "\n" + r.Welcome
			return m
		}
	}
	return f.jobFinish(q, d.Host)
}
func (f *fieldSession) hearingDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "sheet":
		row.Progress = fmt.Sprintf("%d / 3 sentences", bits.OnesCount(uint(f.Marks["hearing_sheets"])))
	case "present":
		row.Progress = fmt.Sprintf("%d / 3 steps", m.index)
	case "release":
		row.Progress = "Sealed"
	case "unlock":
		row.Progress = "Released"
	}
}
func (f *fieldSession) advanceHearing(m jobStep, chosen int) string {
	switch m.mode {
	case "take":
		f.questItem("hearing_carried", 1)
	case "fit":
		delete(f.Marks, "hearing_carried")
		f.questItem("hearing_fitted", 1)
	case "test":
		f.questItem("hearing_tested", 1)
	case "repeat":
		f.questItem("hearing_repeated", 1)
	case "sheet":
		f.questItem("hearing_sheets", 1<<m.index)
	case "word":
		f.questItem("hearing_word_found", 1)
	case "choose":
		f.questItem("hearing_proposal", chosen+1)
	case "confirm":
		delete(f.Marks, "hearing_proposal")
		f.dirty = true
		if chosen == 0 {
			f.questItem("hearing_route", m.index)
		}
	case "present":
		f.questItem("hearing_evidence", 1)
	case "correct":
		f.questItem("hearing_sealed", 1)
	case "release":
		f.questItem("hearing_released", 1)
	case "unlock":
		f.questItem("hearing_unlocked", 1)
	}
	return ""
}
func (f *fieldSession) hearingRoom(id string) bool {
	d := &f.hearing
	return id == d.Room.Site && f.errandID() == d.Home && f.done(d.Quests[2].ID) && f.Marks["hearing_route"] > 0
}
func (f *fieldSession) hearingOption(s fieldSite) (option, bool) {
	if f.hearingRoom(s.ID) {
		return option{ID: s.ID, Label: f.hearing.Routes[f.Marks["hearing_route"]-1].Name}, true
	}
	return f.hearingJobs().option(s)
}
func (f *fieldSession) visitHearing(s fieldSite) {
	if !f.hearingRoom(s.ID) {
		f.hearingJobs().visit(s)
		return
	}
	if f.inBattle() || !f.near(s) {
		return
	}
	f.detourHost = s.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
}
func (f *fieldSession) hearingCard() *councilCard {
	if !f.hearingRoom(f.detourHost) {
		return f.hearingJobs().card()
	}
	if f.inBattle() || !f.near(f.place(f.detourHost)) {
		return nil
	}
	r := f.hearing.Routes[f.Marks["hearing_route"]-1]
	seen := f.Marks["hearing_stories"]
	verb := "Hear another voice"
	if f.Marks["hearing_route"] == 2 {
		verb = "Read another page"
	}
	return &councilCard{Name: f.place(f.detourHost).Name, HeroID: f.hearing.Home, Quest: r.Name, Clue: r.Stories[seen%len(r.Stories)], Question: r.Welcome, Replies: []answer{{ID: fmt.Sprintf("hearing:story:%d", seen), Label: verb}}}
}
func (f *fieldSession) hearingReply(c *councilCard, action string) {
	if !f.hearingRoom(f.detourHost) {
		f.hearingJobs().reply(c, action, f.advanceHearing)
		return
	}
	current := f.hearingCard()
	if current != nil && c != nil && current.Quest == c.Quest && action == "reply:"+current.Replies[0].ID {
		f.questItem("hearing_stories", 1)
	}
}
