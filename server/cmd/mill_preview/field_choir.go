package main

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

type choirVenue struct {
	Site, Name string
	Notes      []int
	Verse      []string
}
type choirDef struct {
	Valve, Vented, Crystal                                   string
	Home                                                     string `json:"choir_breath"`
	Host, Previous, Brooch, Cloak, Pendant, Slot, Miss, Safe string
	Surge, Slide, Shelter, Interval, Beat                    float64
	Quests                                                   []homelandJob
	Gauge, Pump, Fork, Conduct                               jobPrompt
	Singers                                                  []jobPrompt
	Shelters, Names                                          []string
	Venues                                                   []choirVenue
	Passage                                                  localPassage
}

type choirView struct {
	Reserve int     `json:"reserve"`
	Singers int     `json:"singers"`
	Brooch  bool    `json:"brooch"`
	Ribs    int     `json:"ribs"`
	Empty   int     `json:"empty"`
	Shelter string  `json:"shelter"`
	Surge   float64 `json:"surge"`
	Slide   float64 `json:"slide"`
	Valve   string  `json:"valve,omitempty"`
	Safe    bool    `json:"safe"`
	Radius  float64 `json:"radius"`
	Venue   int     `json:"venue"`
	Bar     int     `json:"bar"`
	Open    bool    `json:"open"`
	Voice   int     `json:"voice"`
	Lyric   string  `json:"lyric"`
}

func (f *fieldSession) initChoir(dir string) error {
	d := &f.choir
	if err := f.loadLocalJobs(dir, "choir", "choir_breath", d); err != nil {
		return err
	}
	if len(f.conch.Quests) != 3 || d.Home != f.conch.Home || d.Previous != f.conch.Quests[2].ID || d.Cloak == "" || d.Slot == "" || d.Pendant == "" || d.Brooch == "" || d.Surge <= d.Slide || d.Slide <= 0 || d.Shelter <= 0 || d.Miss == "" || d.Safe == "" || d.Beat <= 0 || d.Interval <= 4*d.Beat || len(d.Shelters) != 2 || len(d.Singers) != 3 || len(d.Names) != 3 || len(d.Venues) != 2 || len(d.Gauge.Choices) != 3 || len(d.Pump.Choices) != 3 || len(d.Fork.Choices) != 2 || len(d.Conduct.Choices) != 3 || !d.Passage.valid(f.choirJobs()) {
		return fmt.Errorf("invalid choir for %q", d.Home)
	}
	if d.Valve == "" || d.Vented == "" || d.Crystal == "" || d.Crystal != f.conch.Quests[1].Item {
		return fmt.Errorf("invalid glass valve for %q", d.Home)
	}
	a, b := f.place(d.Shelters[0]), f.place(d.Shelters[1])
	if a.Kind != "choir" || b.Kind != "choir" || a.dist(b.point) <= 2*d.Shelter {
		return fmt.Errorf("invalid baffle shelters for %q", d.Home)
	}
	for _, v := range d.Venues {
		if f.place(v.Site).Kind != "choir" || v.Name == "" || len(v.Notes) != 4 || len(v.Verse) != 4 {
			return fmt.Errorf("invalid venue %q", v.Site)
		}
		for i, n := range v.Notes {
			if n < 0 || n >= len(d.Names) || d.Names[n] == "" || v.Verse[i] == "" {
				return fmt.Errorf("invalid bar %d at %q", i, v.Site)
			}
		}
	}
	return f.choirJobs().checkStops(append([]jobPrompt{d.Gauge, d.Pump, d.Fork, d.Conduct}, d.Singers...))
}

func (f *fieldSession) choirJobs() homelandJobs {
	d := &f.choir
	return homelandJobs{f: f, kind: "choir", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.choirPayout, task: f.choirTask, notes: f.choirNotes, detail: f.choirDetail}
}

func (f *fieldSession) choirTrip() localTrip {
	return localTrip{f.choirJobs(), &f.choir.Passage, f.Marks["choir_venue"]}
}

func (f *fieldSession) choirPin(id string) bool                { return f.choirJobs().canPin(id) }
func (f *fieldSession) choirHosts(hosts map[string]string)     { f.choirJobs().hosts(hosts) }
func (f *fieldSession) pendingChoir(home string) *journalEntry { return f.choirJobs().invitation(home) }

func (f *fieldSession) choirValve(s fieldSite) bool {
	if s.Kind != "choir" || f.Refill[f.choir.Pump.Site] <= f.Elapsed {
		return false
	}
	v := f.choirState()
	return v.Valve != "" && v.Shelter == s.ID
}

func (f *fieldSession) choirOption(s fieldSite) (option, bool) {
	if f.choirValve(s) {
		return option{ID: s.ID, Label: f.choir.Valve}, true
	}
	return f.choirTrip().option(s)
}

func (f *fieldSession) visitChoir(s fieldSite) {
	if f.choirValve(s) {
		f.questItem("choir_vents", 1)
		f.setChoirRib()
		f.Progress.Message = fmt.Sprintf("%s · %d / 3", f.choir.Vented, f.Marks["choir_vents"])
		return
	}
	f.choirTrip().visit(s)
}

func (f *fieldSession) choirCard() *councilCard { return f.choirTrip().card() }
func (f *fieldSession) choirReply(c *councilCard, action string) {
	f.choirTrip().reply(c, action, f.advanceChoir)
}

func (f *fieldSession) choirFrame(frame *fieldFrame) {
	if f.errandID() != f.choir.Home || !f.done(f.choir.Previous) {
		return
	}
	v := f.choirState()
	frame.Choir = &v
	f.choirJobs().appendRows(frame)
}

func (f *fieldSession) choirVenue() *choirVenue {
	i := f.Marks["choir_venue"] - 1
	if i < 0 || i >= len(f.choir.Venues) {
		return nil
	}
	return &f.choir.Venues[i]
}

func (f *fieldSession) choirState() choirView {
	d := &f.choir
	v := choirView{Reserve: f.Marks["choir_reserve"], Singers: f.Marks["choir_singers"], Brooch: f.done(d.Quests[0].ID), Ribs: f.Marks["choir_ribs"], Venue: f.Marks["choir_venue"], Bar: f.Marks["choir_bar"], Open: f.done(d.Quests[2].ID)}
	if v.Ribs < 3 && f.Marks["accepted:"+d.Quests[1].ID] > 0 {
		v.Empty = 1 + (int(uint64(f.Seed)/3%3)+v.Ribs*2)%3
		if deadline := f.Refill[d.Pump.Site]; deadline > 0 {
			v.Shelter = d.Shelters[(int(uint64(f.Seed)%2)+v.Ribs)%2]
			v.Surge = max(0, deadline-f.Elapsed)
			v.Slide = min(1., max(0., (d.Surge-v.Surge)/d.Slide))
			v.Radius = d.Shelter
			shell := f.place(v.Shelter)
			v.Safe = v.Slide >= 1 && f.anchor().dist(shell.point) <= v.Radius
			if v.Safe && v.Surge > 0 && f.near(shell) && f.errandID() == d.Home && f.done(d.Previous) && !f.done(d.Quests[1].ID) && !f.departed() && !f.inBattle() {
				v.Valve = d.Valve
			}
		}
	}
	if hall := f.choirVenue(); hall != nil {
		part := -1
		if v.Open {
			part = int(math.Mod(f.Elapsed, d.Interval) / d.Beat)
		} else if f.Refill["choir_phrase"] > f.Elapsed {
			part = v.Bar - 1
		}
		if part >= 0 && part < len(hall.Notes) {
			v.Voice = hall.Notes[part] + 1
			v.Lyric = hall.Verse[part]
		}
	}
	return v
}

func (f *fieldSession) setChoirRib() {
	delete(f.Refill, f.choir.Pump.Site)
	f.questItem("choir_ribs", 1)
}

func (f *fieldSession) tickChoir() {
	end := f.Refill[f.choir.Pump.Site]
	if end <= 0 || end > f.Elapsed {
		return
	}
	safe := f.errandID() == f.choir.Home && !f.inBattle() && !f.departed() && f.choirState().Safe
	if safe {
		f.setChoirRib()
		f.Progress.Message = f.choir.Safe
		return
	}
	delete(f.Refill, f.choir.Pump.Site)
	f.dirty = true
	if f.errandID() == f.choir.Home {
		f.Progress.Message = f.choir.Miss
	}
}

func (f *fieldSession) choirPayout(q *homelandJob) (string, string, bool) {
	d := &f.choir
	switch q {
	case &d.Quests[0]:
		return f.localGear(q, d.Cloak, d.Brooch)
	case &d.Quests[1]:
		loot, id, ok := f.localGear(q, d.Slot, d.Pendant)
		if ok && f.Marks["choir_vents"] == 3 {
			f.give(d.Crystal, 1)
			loot += " · " + f.material(d.Crystal).Name + " ×1"
		}
		return loot, id, ok
	default:
		if hall := f.choirVenue(); hall != nil {
			return hall.Name + " · " + d.Passage.Name, "", true
		}
		return "", "", false
	}
}

func (f *fieldSession) choirNotes(q *homelandJob) string {
	d := &f.choir
	v := f.choirState()
	switch q {
	case &d.Quests[0]:
		if v.Reserve > 0 {
			return fmt.Sprintf("Reserve · %d of 10 breaths", v.Reserve)
		}
	case &d.Quests[1]:
		if v.Shelter != "" {
			return f.place(v.Shelter).Name + " · Vent the glass when the baffle seats or wait out the wave."
		}
		if v.Ribs > 0 && v.Ribs == f.Marks["choir_vents"] {
			return fmt.Sprintf("%d / 3 vented · %s", v.Ribs, f.material(d.Crystal).Name)
		}
	case &d.Quests[2]:
		if hall := f.choirVenue(); hall != nil {
			var score []string
			for _, n := range hall.Notes {
				score = append(score, d.Names[n])
			}
			return hall.Name + " · " + strings.Join(score, " → ")
		}
	}
	return ""
}

func (f *fieldSession) choirTask(q *homelandJob, requested string) jobStep {
	d := &f.choir
	v := f.choirState()
	switch q {
	case &d.Quests[0]:
		if v.Reserve == 0 {
			m := jobStep{jobPrompt: d.Gauge, mode: "measure"}
			m.Correct = int(uint64(f.Seed) % 3)
			m.Line += fmt.Sprintf("\nUsed · %d of 10 breaths", 9-m.Correct)
			return m
		}
		if v.Singers != 7 {
			return localChoice(d.Singers, v.Singers, requested, "singer")
		}
	case &d.Quests[1]:
		if v.Shelter != "" {
			return jobStep{jobPrompt: jobPrompt{Site: v.Shelter, Task: "Shelter at " + f.place(v.Shelter).Name}, mode: "hold"}
		}
		if v.Ribs < 3 {
			m := jobStep{jobPrompt: d.Pump, mode: "fill", index: f.Marks["choir_attempt"]}
			m.Correct = v.Empty - 1
			m.Line += fmt.Sprintf("\nEmpty rings · %d", v.Empty)
			return m
		}
	case &d.Quests[2]:
		hall := f.choirVenue()
		if hall == nil {
			if n := f.Marks["choir_plan"]; n > 0 && n <= len(d.Venues) {
				m := jobStep{jobPrompt: d.Fork, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Fit the only glass lung at " + d.Venues[n-1].Name + "?"
				m.Choices = []string{"Seal the collar permanently", "Consider both venues"}
				return m
			}
			return jobStep{jobPrompt: d.Fork, mode: "plan", anyChoice: true}
		}
		if v.Bar < len(hall.Notes) {
			m := jobStep{jobPrompt: d.Conduct, mode: "cue", index: f.Marks["choir_cue"], anyChoice: true}
			m.Site = hall.Site
			m.Correct = hall.Notes[v.Bar]
			m.Line += "\n" + f.choirNotes(q)
			m.Task = fmt.Sprintf("Bar %d · %s", v.Bar+1, hall.Verse[v.Bar])
			return m
		}
	}
	return f.jobFinish(q, d.Host)
}

func (f *fieldSession) choirDetail(row *journalEntry, m jobStep) {
	v := f.choirState()
	switch m.mode {
	case "singer":
		row.Progress = fmt.Sprintf("%d / 3 entrances", bits.OnesCount(uint(v.Singers)))
	case "hold", "fill":
		row.Progress = fmt.Sprintf("%d / 3 ribs", v.Ribs)
		if m.mode == "hold" {
			row.Action = ""
		}
	case "cue":
		row.Progress = fmt.Sprintf("%d / 4 bars", v.Bar)
	}
}

func (f *fieldSession) advanceChoir(m jobStep, chosen int) string {
	switch m.mode {
	case "measure":
		f.questItem("choir_reserve", chosen+1)
	case "singer":
		f.questItem("choir_singers", 1<<m.index)
	case "fill":
		f.questItem("choir_attempt", 1)
		f.Refill[m.Site] = f.Elapsed + f.choir.Surge
	case "plan":
		f.questItem("choir_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "choir_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("choir_venue", m.index)
		}
	case "cue":
		f.questItem("choir_cue", 1)
		if chosen != m.Correct {
			delete(f.Marks, "choir_bar")
			return m.Hint + " · "
		}
		f.questItem("choir_bar", 1)
		f.Refill["choir_phrase"] = f.Elapsed + f.choir.Beat
	}
	return ""
}
