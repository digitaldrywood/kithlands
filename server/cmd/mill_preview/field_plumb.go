package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type plumbSeat struct {
	Site, Label, Where, Line string
}

type plumbDef struct {
	Witness                                                                 []string
	Home                                                                    string `json:"plumb_table"`
	Host, Profession, Still, Ripples, Hollow, Solid, Shaken, Moved, Latched string
	Calm, Tremor, Hold                                                      float64
	Mites                                                                   []string
	Quests                                                                  []homelandJob
	Seats                                                                   []plumbSeat
	Press, Identify, Hammer, Lever, Petition                                jobPrompt
	Trace                                                                   []jobPrompt
}

type plumbView struct {
	Cups     int     `json:"cups"`
	Ripple   int     `json:"ripple"`
	Legs     int     `json:"legs"`
	Trace    int     `json:"trace"`
	Chalk    bool    `json:"chalk"`
	Tremor   bool    `json:"tremor"`
	Needed   float64 `json:"needed"`
	Window   float64 `json:"window"`
	Hold     float64 `json:"hold"`
	Braces   int     `json:"braces"`
	Mites    int     `json:"mites"`
	Settled  bool    `json:"settled"`
	Petition bool    `json:"petition"`
}

func (f *fieldSession) initPlumb(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_plumb.json"))
	if err != nil {
		return err
	}
	d := &f.plumb
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"plumb_table", data}); err != nil {
		return err
	}
	ok := func(id string) bool { return strings.HasPrefix(id, "plumb_") && f.place(id).Kind == "plumb" }
	if len(d.Witness) != 2 || slices.Contains(d.Witness, "") || f.story(d.Home).ID == "" || !ok(d.Host) || d.Profession == "" || len(d.Quests) != 3 || len(d.Seats) != 3 || len(d.Trace) != 3 || len(d.Mites) != 2 || d.Calm <= d.Hold || d.Hold <= 0 || d.Tremor <= 0 || d.Hammer.Site != d.Host || d.Identify.Site != d.Press.Site || d.Identify.Hint == "" || d.Identify.Line == "" || d.Identify.Task == "" {
		return fmt.Errorf("invalid Splitstone table %q", d.Home)
	}
	seen := map[string]bool{}
	for i, seat := range d.Seats {
		q := d.Quests[i]
		if !q.valid("plumb") || q.Level != i+1 || seen[q.ID] || !ok(seat.Site) || seen[seat.Site] || seat.Label == "" || seat.Where == "" || seat.Line == "" {
			return fmt.Errorf("invalid Splitstone seat or assignment %q", seat.Site)
		}
		seen[seat.Site], seen[q.ID] = true, true
	}
	prompts := []jobPrompt{d.Press, d.Hammer, d.Lever, d.Petition}
	for _, m := range append(prompts, d.Trace...) {
		if !ok(m.Site) || !m.valid() || m.Task == "" || seen[m.Site] {
			return fmt.Errorf("invalid Splitstone stop %q", m.Site)
		}
		seen[m.Site] = true
	}
	for _, id := range d.Mites {
		if seen[id] || !strings.HasPrefix(id, "plumb_mite_") || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id }) {
			return fmt.Errorf("invalid stone mite %q", id)
		}
		seen[id] = true
	}
	return nil
}

func (f *fieldSession) plumbJobs() homelandJobs {
	d := &f.plumb
	return homelandJobs{f: f, kind: "plumb", home: d.Home, host: d.Host, quests: d.Quests, task: f.plumbTask, notes: f.plumbNotes, detail: f.plumbDetail}
}

func (f *fieldSession) plumbPin(id string) bool                   { return f.plumbJobs().canPin(id) }
func (f *fieldSession) plumbHosts(hosts map[string]string)        { f.plumbJobs().hosts(hosts) }
func (f *fieldSession) plumbOption(site fieldSite) (option, bool) { return f.plumbJobs().option(site) }
func (f *fieldSession) visitPlumb(site fieldSite)                 { f.plumbJobs().visit(site) }
func (f *fieldSession) plumbCard() *councilCard {
	c := f.plumbJobs().card()
	if c != nil && f.detourHost == f.plumb.Host && f.done("plumb_brace") {
		d := &f.secondToll.pier.knock
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			plan := d.Plans[f.knockPlan()]
			c.Quest, c.Question, c.Clue = d.Quest.Name, plan.News, plan.Coda
		}
		if tool := f.Marks["plumb_tool"]; tool > 0 && tool <= len(f.plumb.Witness) {
			c.Clue += "\n" + f.plumb.Witness[tool-1]
		}
	}
	return c
}
func (f *fieldSession) plumbReply(c *councilCard, action string) {
	f.plumbJobs().reply(c, action, f.advancePlumb)
}
func (f *fieldSession) pendingPlumb(home string) *journalEntry { return f.plumbJobs().pending(home) }

func (f *fieldSession) plumbFrame(frame *fieldFrame) {
	if f.errandID() != f.plumb.Home {
		return
	}
	v := f.plumbState()
	frame.Plumb = &v
	f.plumbJobs().appendRows(frame)
}

func (f *fieldSession) plumbCycle() (bool, float64) {
	d := &f.plumb
	period := d.Calm + d.Tremor
	phase := math.Mod(f.Elapsed, period)
	if phase >= d.Calm {
		return true, period - phase
	}
	return false, d.Calm - phase
}

func (f *fieldSession) plumbState() plumbView {
	d := &f.plumb
	v := plumbView{
		Cups: f.Marks["plumb_cups_set"], Ripple: f.Marks["plumb_ripple"], Legs: f.Marks["plumb_legs"],
		Trace: min(2, f.Marks["plumb_trace"]), Chalk: f.Marks["plumb_trace"] == len(d.Trace),
		Braces: f.Marks["plumb_braces"], Mites: f.Marks["plumb_defeated"], Petition: f.Marks["plumb_petition"] > 0,
	}
	v.Settled = v.Mites == len(d.Mites)
	if !v.Settled && v.Braces == v.Mites && f.Marks["accepted:"+d.Quests[2].ID] > 0 && f.errandID() == d.Home && f.near(f.place(d.Lever.Site)) {
		v.Needed = d.Hold
		v.Tremor, v.Window = f.plumbCycle()
		v.Hold = max(0, f.Refill[d.Lever.Site]-f.Elapsed)
	}
	return v
}

func (f *fieldSession) plumbNotes(q *homelandJob) string {
	d := &f.plumb
	var notes []string
	for i, seat := range d.Seats {
		affected := f.Marks["plumb_ripple"]&(1<<i) != 0
		switch {
		case q == &d.Quests[0] && f.Marks["plumb_ripple"] != 0:
			line := d.Still
			if affected {
				line = d.Ripples
			}
			notes = append(notes, seat.Label+" · "+line)
		case q == &d.Quests[1] && f.Marks["plumb_legs"]&(1<<i) != 0:
			line := d.Solid
			if affected {
				line = d.Hollow
			}
			notes = append(notes, seat.Label+" · "+line)
		}
	}
	return strings.Join(notes, "\n")
}

func (f *fieldSession) plumbSeatTask(mask int, requested string, sound bool) jobStep {
	for i, s := range f.plumb.Seats {
		if mask&(1<<i) != 0 || requested != "" && requested != s.Site {
			continue
		}
		m := jobStep{mode: "cup", index: i}
		m.Site, m.Line = s.Site, s.Line
		m.Task = "Set water at the " + s.Label + " seat · " + s.Where
		m.Choices = []string{"Set a full cup in the hollow"}
		if sound {
			m.mode = "sound"
			m.Task = "Sound the " + s.Label + " leg · " + s.Where
			m.Choices = []string{"Strike the leg with the lodge hammer"}
			if f.Marks["plumb_tool"] == 2 {
				m.Choices = []string{"Read the vibration through the stone"}
			}
		}
		return m
	}
	return jobStep{}
}

func (f *fieldSession) plumbTask(q *homelandJob, requested string) jobStep {
	d := &f.plumb
	v := f.plumbState()
	switch q {
	case &d.Quests[0]:
		if v.Cups != 7 {
			return f.plumbSeatTask(v.Cups, requested, false)
		}
		if v.Ripple == 0 {
			return jobStep{jobPrompt: d.Press, mode: "press"}
		}
		if f.Marks["plumb_diagram"] == 0 {
			m := jobStep{jobPrompt: d.Identify, mode: "diagram"}
			m.Line += "\n" + f.plumbNotes(q)
			for i, s := range d.Seats {
				m.Choices = append(m.Choices, s.Label)
				if v.Ripple&(1<<i) != 0 {
					m.Correct = i
				}
			}
			return m
		}
	case &d.Quests[1]:
		if f.Marks["plumb_tool"] == 0 {
			m := jobStep{jobPrompt: d.Hammer, mode: "tool", anyChoice: true}
			if f.hero(f.Lineup[f.Leader]).Passive.Profession == d.Profession || f.Studies != nil && f.hasProfession(d.Profession) || f.Studies == nil && f.tradeXP(d.Profession) > 0 {
				m.Choices = append(m.Choices, "Use Stone sense or "+d.Profession)
			}
			return m
		}
		if v.Legs != 7 {
			return f.plumbSeatTask(v.Legs, requested, true)
		}
		if !v.Chalk {
			return jobStep{jobPrompt: d.Trace[v.Trace], mode: "trace", index: v.Trace}
		}
	case &d.Quests[2]:
		if v.Mites < v.Braces {
			return jobStep{jobPrompt: jobPrompt{Site: d.Lever.Site, Task: fmt.Sprintf("Clear the stone mites · %d / 2", v.Mites)}, mode: "hunt", index: v.Mites}
		}
		if !v.Settled {
			if v.Hold > 0 {
				return jobStep{jobPrompt: jobPrompt{Site: d.Lever.Site, Task: "Stay beside the brace until it locks"}, mode: "hold"}
			}
			return jobStep{jobPrompt: d.Lever, mode: "brace", index: v.Braces}
		}
		if !v.Petition {
			return jobStep{jobPrompt: d.Petition, mode: "petition"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q.ID == "plumb_brace" {
		m.Line += " " + f.secondToll.pier.knock.Lead
	}
	return m
}

func (f *fieldSession) plumbDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "cup":
		row.Progress = fmt.Sprintf("%d / 3 cups", bits.OnesCount(uint(f.Marks["plumb_cups_set"])))
	case "sound":
		row.Progress = fmt.Sprintf("%d / 3 legs", bits.OnesCount(uint(f.Marks["plumb_legs"])))
	case "trace":
		row.Progress = fmt.Sprintf("%d / 3 marks", m.index)
	case "brace":
		row.Progress = fmt.Sprintf("%d / 2 braces", m.index)
	case "hold":
		row.Progress = "Holding"
		row.Action = ""
	case "hunt":
		row.Progress = fmt.Sprintf("%d / 2 mites", m.index)
		row.Action = "engage:" + f.plumb.Mites[m.index]
	}
}

func (f *fieldSession) advancePlumb(m jobStep, chosen int) string {
	d := &f.plumb
	switch m.mode {
	case "cup":
		f.questItem("plumb_cups_set", 1<<m.index)
	case "press":
		f.questItem("plumb_ripple", 1<<(uint64(f.Seed)%3))
	case "diagram":
		f.questItem("plumb_diagram", 1)
	case "tool":
		f.questItem("plumb_tool", chosen+1)
	case "sound":
		f.questItem("plumb_legs", 1<<m.index)
		line := d.Solid
		if f.Marks["plumb_ripple"]&(1<<m.index) != 0 {
			line = d.Hollow
		}
		if f.Marks["plumb_legs"] == 7 && f.Marks["plumb_tool"] == 2 {
			f.questItem("plumb_trace", 1)
			return d.Trace[0].Line + " · "
		}
		return line + " · "
	case "trace":
		f.questItem("plumb_trace", 1)
	case "brace":
		if tremor, remaining := f.plumbCycle(); tremor || remaining < d.Hold {
			f.detourHost = d.Lever.Site
			return d.Shaken + " · "
		}
		f.Refill[d.Lever.Site] = f.Elapsed + d.Hold
		f.dirty = true
	case "petition":
		f.questItem("plumb_petition", 1)
	}
	return ""
}

func (f *fieldSession) advanceBrace() {
	d := &f.plumb
	until := f.Refill[d.Lever.Site]
	if until == 0 {
		return
	}
	shaking, remaining := f.plumbCycle()
	switch {
	case f.errandID() != d.Home || !f.near(f.place(d.Lever.Site)) || f.inBattle():
		f.Progress.Message = d.Moved
	case shaking && until > f.Elapsed-(d.Tremor-remaining)+1e-8:
		f.Progress.Message = d.Shaken
	case f.Elapsed < until:
		return
	default:
		n := f.Marks["plumb_braces"]
		if n < len(d.Mites) && n == f.Marks["plumb_defeated"] {
			f.questItem("plumb_braces", 1)
			f.revivePatrol(d.Mites[n])
			f.Progress.Message = d.Latched
		}
	}
	delete(f.Refill, d.Lever.Site)
	f.dirty = true
}

func (f *fieldSession) holdStoneMite(e *foeState) bool {
	if !strings.HasPrefix(e.ID, "plumb_mite_") {
		return false
	}
	i := slices.Index(f.plumb.Mites, e.ID)
	if i == 0 {
		f.advanceBrace()
	}
	if i >= 0 && f.errandID() == f.plumb.Home && f.Marks["plumb_braces"] > i && f.Marks["plumb_defeated"] == i {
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

func (f *fieldSession) prepareStoneMites() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if strings.HasPrefix(e.ID, "plumb_mite_") && !f.holdStoneMite(e) && e.HP == 0 {
			f.revivePatrol(e.ID)
		}
	}
}

func (f *fieldSession) plumbKill(e *foeState) {
	if !strings.HasPrefix(e.ID, "plumb_mite_") || f.errandID() != f.plumb.Home {
		return
	}
	i := slices.Index(f.plumb.Mites, e.ID)
	if i < 0 || f.Marks["plumb_defeated"] != i || f.Marks["plumb_braces"] != i+1 {
		return
	}
	f.questItem("plumb_defeated", 1)
	f.Progress.Message = f.plumbTask(&f.plumb.Quests[2], "").Task
}
