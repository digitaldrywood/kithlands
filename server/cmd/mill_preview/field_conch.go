package main

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type conchCrab struct {
	ID string
	nativeEncounter
}
type conchBand struct{ Name, Band, Shape, Note, Clue, Current string }
type conchDef struct {
	Home                                                       string `json:"concert_shell"`
	Host, Profession, Inward, Outward, Interrupted, Downstream string
	Hold                                                       float64
	Doors                                                      []struct{ Site, Where, Line string }
	Crabs                                                      []conchCrab
	Bands                                                      []conchBand
	Quests                                                     []homelandJob
	Tank, Shell, Grate                                         jobPrompt
	Trail                                                      []jobPrompt
}
type conchView struct {
	Tested  int     `json:"tested"`
	Inward  int     `json:"inward"`
	Marked  int     `json:"marked"`
	Holding string  `json:"holding"`
	Hold    float64 `json:"hold"`
	Sample  string  `json:"sample"`
	Band    string  `json:"band"`
	Shape   string  `json:"shape"`
	Traced  int     `json:"traced"`
	Note    string  `json:"note"`
	Sounded bool    `json:"sounded"`
	Cleared int     `json:"cleared"`
	Sealed  bool    `json:"sealed"`
	Singing bool    `json:"singing"`
}

func (f *fieldSession) initConch(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_conch.json"))
	if err != nil {
		return err
	}
	d := &f.conch
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"concert_shell", data}); err != nil {
		return err
	}
	ok := func(id string) bool { return strings.HasPrefix(id, "conch_") && f.place(id).Kind == "conch" }
	h := f.story(d.Home).Habitat
	if h == nil || h.Motion != "surge" || f.natives == nil || !ok(d.Host) || len(d.Quests) != 3 || len(d.Bands) != 3 || len(d.Doors) != 3 || len(d.Trail) != 2 || len(d.Trail[1].Choices) != len(d.Bands) || d.Downstream == "" || len(d.Crabs) != 2 || d.Hold <= 0 || d.Profession == "" || len(d.Shell.Choices) != 3 || !ok(d.Tank.Site) || d.Tank.Line == "" || d.Tank.Hint == "" || d.Tank.Task == "" {
		return fmt.Errorf("invalid concert court %q", d.Home)
	}
	currents := map[string]bool{}
	seen := map[string]bool{d.Host: true, d.Tank.Site: true}
	for i, s := range d.Doors {
		b, q := d.Bands[i], d.Quests[i]
		if !ok(s.Site) || s.Where == "" || s.Line == "" || seen[s.Site] || !q.valid("conch") || q.Level != i+1 || seen[q.ID] || b.Name == "" || b.Band == "" || b.Shape == "" || b.Note == "" || b.Clue == "" {
			return fmt.Errorf("invalid pressure test %q", s.Site)
		}
		if b.Current == "" || currents[b.Current] || !slices.Contains(d.Trail[1].Choices, b.Current) {
			return fmt.Errorf("invalid current %q", b.Current)
		}
		currents[b.Current] = true
		seen[s.Site], seen[q.ID] = true, true
	}
	for _, m := range append([]jobPrompt{d.Shell, d.Grate}, d.Trail...) {
		if !m.valid() || !ok(m.Site) || m.Task == "" || seen[m.Site] {
			return fmt.Errorf("invalid concert stop %q", m.Site)
		}
		seen[m.Site] = true
	}
	for i := range d.Crabs {
		n := &d.Crabs[i]
		j := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == n.ID })
		if !strings.HasPrefix(n.ID, "conch_crab_") || j < 0 || f.natives[n.ID] != nil || n.Cast == "" || n.Radius <= 0 || n.Windup <= h.Travel || n.Reach <= 0 || n.Variant == "" {
			return fmt.Errorf("invalid snapclaw %q", n.ID)
		}
		n.Name, n.habitat = f.world.Patrols[j].Name, h
		f.natives[n.ID] = &n.nativeEncounter
	}
	return nil
}

func (f *fieldSession) conchJobs() homelandJobs {
	d := &f.conch
	return homelandJobs{f: f, kind: "conch", home: d.Home, host: d.Host, quests: d.Quests, task: f.conchTask, notes: f.conchNotes, detail: f.conchDetail}
}

func (f *fieldSession) conchPin(id string) bool            { return f.conchJobs().canPin(id) }
func (f *fieldSession) conchHosts(hosts map[string]string) { f.conchJobs().hosts(hosts) }
func (f *fieldSession) conchCard() *councilCard {
	if s := f.ferryAssayStep(); s != nil && f.detourHost == s.Site {
		return f.ferryAssayCard(s)
	}
	j := f.conchJobs()
	c := j.card()
	if c != nil && f.detourHost == f.conch.Host && j.next() == &f.conch.Quests[1] && f.Marks["conch_sample"] == 0 {
		c.Clue += "\n" + f.conchNotes(&f.conch.Quests[1])
	}
	if c != nil && f.detourHost == f.conch.Host && f.done("conch_crabs") {
		d := &f.secondToll.pier.fry
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			plan := d.Banks[f.fryPlan()]
			c.Quest, c.Question, c.Clue = d.Quest.Name, plan.News, plan.Coda
		}
	}
	return c
}
func (f *fieldSession) conchReply(c *councilCard, action string) {
	if s := f.ferryAssayStep(); s != nil && f.detourHost == s.Site {
		f.ferryAssayReply(c, action, s)
		return
	}
	f.conchJobs().reply(c, action, f.advanceConch)
}
func (f *fieldSession) pendingConch(home string) *journalEntry { return f.conchJobs().pending(home) }

func (f *fieldSession) conchFrame(frame *fieldFrame) {
	if f.errandID() != f.conch.Home {
		return
	}
	v := f.conchState()
	frame.Conch = &v
	f.conchJobs().appendRows(frame)
}

func (f *fieldSession) conchOption(site fieldSite) (option, bool) {
	if s := f.ferryAssayStep(); s != nil && site.ID == s.Site {
		return option{ID: s.Site, Label: s.Task}, true
	}
	if site.ID == f.conch.Shell.Site && f.errandID() == f.conch.Home && f.done(f.conch.Quests[2].ID) {
		return option{ID: site.ID, Label: "Play the concert shell"}, true
	}
	return f.conchJobs().option(site)
}

func (f *fieldSession) visitConch(site fieldSite) {
	if s := f.ferryAssayStep(); s != nil && site.ID == s.Site {
		if !f.inBattle() && f.near(site) {
			f.detourHost = site.ID
			f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
		}
		return
	}
	if site.ID == f.conch.Shell.Site && f.done(f.conch.Quests[2].ID) {
		if f.errandID() == f.conch.Home && !f.inBattle() && f.near(site) {
			f.ringConch()
		}
		return
	}
	f.conchJobs().visit(site)
}

func (f *fieldSession) conchBandIndex() int {
	return int((uint64(f.Seed)/3 + uint64(f.Marks["conch_sample"])) % 3)
}

func (f *fieldSession) conchState() conchView {
	d := &f.conch
	v := conchView{Tested: f.Marks["conch_tested"], Marked: f.Marks["conch_marked"], Traced: f.Marks["conch_trace"], Cleared: f.Marks["conch_cleared"], Sealed: f.Marks["conch_sealed"] > 0, Singing: f.done(d.Quests[2].ID)}
	v.Inward = v.Tested &^ (1 << (uint64(f.Seed) % 3))
	v.Sounded = f.Marks["conch_strikes"] > v.Cleared
	if n := f.Marks["conch_held"]; n > 0 && n <= len(d.Doors) {
		v.Holding = d.Doors[n-1].Site
		v.Hold = max(0, f.Refill[v.Holding]-f.Elapsed)
	}
	if n := f.Marks["conch_sample"]; n > 0 && n <= len(d.Doors) {
		b := d.Bands[f.conchBandIndex()]
		v.Sample, v.Band, v.Shape = d.Doors[n-1].Site, b.Band, b.Shape
		if f.Marks["conch_note"] > 0 {
			v.Note = b.Note
		}
	}
	return v
}

func (f *fieldSession) conchNotes(q *homelandJob) string {
	d := &f.conch
	v := f.conchState()
	if q == &d.Quests[0] {
		var notes []string
		for i, s := range d.Doors {
			if v.Tested&(1<<i) == 0 {
				continue
			}
			line := d.Outward
			if v.Inward&(1<<i) != 0 {
				line = d.Inward
			}
			notes = append(notes, f.place(s.Site).Name+" · "+line)
		}
		return strings.Join(notes, "\n")
	}
	if q == &d.Quests[1] && v.Sample == "" {
		var doors []string
		for i, door := range d.Doors {
			if v.Marked&(1<<i) != 0 {
				doors = append(doors, f.place(door.Site).Name+" ("+door.Where+")")
			}
		}
		if len(doors) > 0 {
			return "Marked seams · " + strings.Join(doors, " or ")
		}
	}
	if v.Note != "" {
		return "Tuning note · " + v.Note
	}
	if v.Sample != "" {
		report := f.place(v.Sample).Name + " · " + v.Band + " " + v.Shape
		if q == &d.Quests[1] && v.Traced == len(d.Trail) {
			report += "\n" + d.Downstream + " " + d.Bands[f.conchBandIndex()].Clue
		}
		return report
	}
	return ""
}

func (f *fieldSession) doorStep(v conchView, requested, mode string, available int) jobStep {
	d := &f.conch
	for i, s := range d.Doors {
		if available&(1<<i) == 0 || requested != "" && requested != s.Site {
			continue
		}
		m := jobStep{mode: mode, index: i}
		m.Site, m.Line = s.Site, s.Line
		name := f.place(s.Site).Name + " · " + s.Where
		switch mode {
		case "reed":
			m.Task = "Test the " + name
			m.Choices = []string{"Hold the reed at the seam"}
		case "mark":
			m.Task = "Mark an inward seam · " + name
			m.Line += "\n" + f.conchNotes(&d.Quests[0])
			m.Choices = []string{"Mark this door"}
			if v.Inward&(1<<i) == 0 {
				m.Hint = d.Outward
				m.Correct = -1
			}
		case "sample":
			m.Task = "Catch a bubble at the " + name
			m.Choices = []string{"Close the gauge around one bubble"}
		}
		return m
	}
	return jobStep{}
}
func (f *fieldSession) conchTask(q *homelandJob, requested string) jobStep {
	d := &f.conch
	v := f.conchState()
	switch q {
	case &d.Quests[0]:
		if v.Holding != "" {
			return jobStep{jobPrompt: jobPrompt{Site: v.Holding, Task: "Keep the reed still at " + f.place(v.Holding).Name}, mode: "hold"}
		}
		if v.Tested != 7 {
			return f.doorStep(v, requested, "reed", 7&^v.Tested)
		}
		if v.Marked != v.Inward {
			mask := v.Inward
			if requested != "" {
				mask = v.Tested
			}
			return f.doorStep(v, requested, "mark", mask&^v.Marked)
		}
	case &d.Quests[1]:
		if v.Sample == "" {
			return f.doorStep(v, requested, "sample", v.Marked)
		}
		k := f.conchBandIndex()
		if f.Marks["conch_identified"] == 0 {
			m := jobStep{jobPrompt: d.Tank, mode: "identify"}
			if requested != d.Tank.Site && (f.hero(f.Lineup[f.Leader]).Passive.Profession == d.Profession || f.Studies != nil && f.hasProfession(d.Profession) || f.Studies == nil && f.tradeXP(d.Profession) > 0) {
				m.Site = v.Sample
				m.Task = "Read the gauge here with Tidal lore or " + d.Profession
			}
			m.Line += "\n" + f.conchNotes(q)
			for _, b := range d.Bands {
				m.Choices = append(m.Choices, b.Name)
			}
			m.Correct = k
			return m
		}
		if v.Traced < len(d.Trail) {
			m := jobStep{jobPrompt: d.Trail[v.Traced], mode: "trace", index: v.Traced}
			if v.Traced == 1 {
				m.mode = "fork"
				m.Line += "\n" + f.conchNotes(q)
				m.Correct = slices.Index(m.Choices, d.Bands[k].Current)
			}
			return m
		}
		if v.Note == "" {
			m := jobStep{jobPrompt: d.Shell, mode: "listen"}
			if requested != d.Shell.Site {
				m.Task = d.Downstream
			}
			m.Line += "\n" + d.Bands[k].Clue
			m.Correct = k
			return m
		}
	case &d.Quests[2]:
		if v.Cleared < len(d.Crabs) {
			if v.Sounded {
				return jobStep{jobPrompt: jobPrompt{Site: d.Shell.Site, Task: "Sidestep and defeat the " + d.Crabs[v.Cleared].Name}, mode: "hunt", index: v.Cleared}
			}
			m := jobStep{jobPrompt: d.Shell, mode: "strike", index: v.Cleared}
			m.Task = "Strike the " + v.Note + " note to draw out the " + d.Crabs[v.Cleared].Name
			m.Line += "\n" + f.conchNotes(q)
			m.Correct = f.conchBandIndex()
			m.Hint = f.conchNotes(q)
			return m
		}
		if !v.Sealed {
			return jobStep{jobPrompt: d.Grate, mode: "seal"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q.ID == "conch_crabs" {
		m.Line += " " + f.secondToll.pier.fry.Lead
	}
	return m
}

func (f *fieldSession) conchDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "reed":
		row.Progress = fmt.Sprintf("%d / 3 doors", bits.OnesCount(uint(f.Marks["conch_tested"])))
	case "hold":
		row.Progress = "Holding"
		row.Action = ""
	case "mark":
		row.Progress = fmt.Sprintf("%d / 2 marks", bits.OnesCount(uint(f.Marks["conch_marked"])))
	case "trace", "fork":
		row.Progress = fmt.Sprintf("%d / 2 currents", m.index)
	case "hunt", "strike":
		row.Progress = fmt.Sprintf("%d / 2 snapclaws", m.index)
		if m.mode == "hunt" {
			row.Action = "engage:" + f.conch.Crabs[m.index].ID
		}
	}
}
func (f *fieldSession) ringConch() {
	s := f.place(f.conch.Shell.Site)
	note := f.conch.Bands[f.conchBandIndex()].Note
	f.events = append(f.events, fieldEvent{Kind: "conch_note", Target: s.ID, Label: note, X: s.X, Z: s.Z})
}

func (f *fieldSession) advanceConch(m jobStep, _ int) string {
	d := &f.conch
	switch m.mode {
	case "reed":
		f.questItem("conch_held", m.index+1)
		f.Refill[m.Site] = f.Elapsed + d.Hold
	case "mark":
		f.questItem("conch_marked", 1<<m.index)
	case "sample":
		f.questItem("conch_sample", m.index+1)
	case "identify":
		f.questItem("conch_identified", 1)
	case "trace", "fork":
		f.questItem("conch_trace", 1)
	case "listen":
		f.questItem("conch_note", 1)
		f.ringConch()
	case "strike":
		f.questItem("conch_strikes", 1)
		f.ringConch()
		f.revivePatrol(d.Crabs[m.index].ID)
	case "seal":
		f.questItem("conch_sealed", 1)
	}
	return ""
}

func (f *fieldSession) advanceReed() {
	d := &f.conch
	i := f.Marks["conch_held"] - 1
	if i < 0 || i >= len(d.Doors) {
		return
	}
	s := f.place(d.Doors[i].Site)
	if f.errandID() != d.Home || !f.near(s) || f.inBattle() {
		f.Progress.Message = d.Interrupted
	} else if f.Elapsed < f.Refill[s.ID] {
		return
	} else {
		f.questItem("conch_tested", 1<<i)
		line := d.Outward
		if f.conchState().Inward&(1<<i) != 0 {
			line = d.Inward
		}
		f.Progress.Message = s.Name + " · " + line
	}
	delete(f.Refill, s.ID)
	delete(f.Marks, "conch_held")
	f.dirty = true
}
func (f *fieldSession) holdSnapclaw(e *foeState) bool {
	if !strings.HasPrefix(e.ID, "conch_crab_") {
		return false
	}
	i := slices.IndexFunc(f.conch.Crabs, func(c conchCrab) bool { return c.ID == e.ID })
	if i == 0 {
		f.advanceReed()
	}
	if i >= 0 && f.errandID() == f.conch.Home && f.Marks["conch_strikes"] > i && f.Marks["conch_cleared"] == i {
		return false
	}
	if e.HP > 0 || e.Chasing {
		e.disengage()
		e.HP = 0
		e.Returning = false
		e.Status = ""
	}
	return true
}

func (f *fieldSession) prepareSnapclaws() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if strings.HasPrefix(e.ID, "conch_crab_") && !f.holdSnapclaw(e) && e.HP == 0 {
			f.revivePatrol(e.ID)
		}
	}
}

func (f *fieldSession) conchKill(e *foeState) {
	if !strings.HasPrefix(e.ID, "conch_crab_") || f.errandID() != f.conch.Home {
		return
	}
	i := slices.IndexFunc(f.conch.Crabs, func(c conchCrab) bool { return c.ID == e.ID })
	if i < 0 || f.Marks["conch_cleared"] != i || f.Marks["conch_strikes"] != i+1 {
		return
	}
	f.questItem("conch_cleared", 1)
	f.Progress.Message = f.conchTask(&f.conch.Quests[2], "").Task
}
