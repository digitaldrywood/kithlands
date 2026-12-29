package main

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

type assayRail struct {
	Line, Choice, Rim, Bottom, Retry, Stamp string
	Pick                                    [2]string
}
type assayClasp struct {
	Task, Line, Rim, Hooks, Turn, Shift, Lift, Rotate, Narrow, Wide string
}

type assayDef struct {
	Clasp                                               assayClasp
	Rail                                                assayRail
	Float                                               tavFloat
	Home                                                string `json:"abandoned_mint"`
	Host, Profession, Trait, Enemy, Floats, Sinks, Cold string
	Cool, Insulated                                     float64
	Quests                                              []homelandJob
	Rack, Basin, Report, Tray, Stove, Seal, Gong, Cache jobPrompt
	Tags                                                []string
}
type assayView struct {
	Collected bool    `json:"collected"`
	Tested    int     `json:"tested"`
	Floating  int     `json:"floating"`
	SetAside  int     `json:"set_aside"`
	Tray      bool    `json:"tray"`
	Warm      bool    `json:"warm"`
	WarmLeft  float64 `json:"warm_left"`
	Exposed   bool    `json:"exposed"`
	Rung      bool    `json:"rung"`
	Defeated  bool    `json:"defeated"`
	Recovered bool    `json:"recovered"`
	Returned  bool    `json:"returned"`
}

func (f *fieldSession) initAssay(dir string) error {
	d := &f.assay
	if err := f.loadLocalJobs(dir, "assay", "abandoned_mint", d); err != nil {
		return err
	}
	if !d.Float.valid() || len(d.Tags) != 5 || d.Cool <= 0 || d.Insulated < d.Cool || d.Profession == "" || d.Trait == "" || d.Floats == "" || d.Sinks == "" || d.Cold == "" {
		return fmt.Errorf("incomplete offering table for %q", d.Home)
	}
	c := d.Clasp
	if c.Task == "" || c.Line == "" || c.Rim == "" || c.Hooks == "" || c.Turn == "" || c.Shift == "" || c.Lift == "" || c.Rotate == "" || c.Narrow == "" || c.Wide == "" {
		return fmt.Errorf("incomplete sweepings box for %q", d.Home)
	}
	r := d.Rail
	if r.Line == "" || r.Choice == "" || r.Rim == "" || r.Bottom == "" || r.Retry == "" || r.Stamp == "" || r.Pick[0] == "" || r.Pick[1] == "" {
		return fmt.Errorf("incomplete basin instructions for %q", d.Home)
	}
	return f.assayJobs().checkStops([]jobPrompt{d.Rack, d.Basin, d.Report, d.Tray, d.Stove, d.Seal, d.Gong, d.Cache}, d.Enemy)
}
func (f *fieldSession) assayJobs() homelandJobs {
	d := &f.assay
	return homelandJobs{f: f, kind: "assay", home: d.Home, host: d.Host, quests: d.Quests, task: f.assayTask, notes: f.assayNotes, detail: f.assayDetail}
}

func (f *fieldSession) assayPin(id string) bool            { return f.assayJobs().canPin(id) }
func (f *fieldSession) assayHosts(hosts map[string]string) { f.assayJobs().hosts(hosts) }
func (f *fieldSession) assayOption(site fieldSite) (option, bool) {
	if label := f.tavPrompt(site); label != "" {
		return option{ID: site.ID, Label: label}, true
	}
	return f.assayJobs().option(site)
}
func (f *fieldSession) visitAssay(site fieldSite) {
	if _, ok := f.assayOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}
func (f *fieldSession) assayCard() *councilCard {
	if c := f.tavCard(); c != nil {
		return c
	}
	j := f.assayJobs()
	c := j.card()
	if c != nil && f.detourHost == f.assay.Host && f.Marks[tavReady] == 0 {
		if q := j.next(); q == nil || q.ID == "assay_tin" && j.step(q, f.detourHost).mode == "finish" {
			c.Question = f.tavLead()
		}
	}
	if c != nil && f.detourHost == f.assay.Host && f.done("assay_tin") {
		d := &f.secondToll.pier.pan
		if f.done(d.Quest.ID) {
			plan := d.Plans[f.panIndex()]
			c.Quest, c.Clue = d.Quest.Name, plan.News+" "+plan.Coda
		} else {
			c.Clue += " " + d.Lead
		}
	}
	return c
}
func (f *fieldSession) assayReply(c *councilCard, action string) {
	if strings.HasPrefix(action, "reply:assay:tav:") {
		f.tavReply(action)
		return
	}
	f.assayJobs().reply(c, action, f.advanceAssay)
}
func (f *fieldSession) pendingAssay(home string) *journalEntry { return f.assayJobs().pending(home) }

func (f *fieldSession) assayFrame(frame *fieldFrame) {
	if f.errandID() != f.assay.Home {
		return
	}
	v := f.assayState()
	frame.Assay = &v
	f.assayJobs().appendRows(frame)
}

func (f *fieldSession) hollowOfferings() int {
	first := int(uint64(f.Seed) % 5)
	second := (first + 1 + int(uint64(f.Seed)/5%4)) % 5
	return 1<<first | 1<<second
}

func (f *fieldSession) assayState() assayView {
	d := &f.assay
	v := assayView{Collected: f.Marks["assay_collected"] > 0, Tested: f.Marks["assay_tested"], SetAside: f.Marks["assay_aside"], Tray: f.Marks["assay_insulated"] > 0, Exposed: f.Marks["assay_exposed"] > 0, Rung: f.Marks["assay_rung"] > 0, Defeated: f.Marks["assay_defeated"] > 0, Recovered: f.Marks["assay_recovered"] > 0, Returned: f.done(d.Quests[2].ID)}
	v.Floating = v.Tested & f.hollowOfferings()
	v.WarmLeft = max(0, f.Refill[d.Stove.Site]-f.Elapsed)
	v.Warm = v.WarmLeft > 0
	return v
}

func (f *fieldSession) assayNotes(q *homelandJob) string {
	d := &f.assay
	v := f.assayState()
	if q == &d.Quests[0] {
		var lines []string
		for i, tag := range d.Tags {
			if v.Tested&(1<<i) == 0 {
				continue
			}
			line := d.Sinks
			if v.Floating&(1<<i) != 0 {
				line = d.Floats
			}
			lines = append(lines, tag+" · "+line)
		}
		return strings.Join(lines, "\n")
	}
	if q == &d.Quests[2] && !v.Recovered {
		_, note := f.assayTags()
		return note
	}
	if q == &d.Quests[1] && !v.Exposed && !v.Warm && f.Marks["assay_heated"] > 0 {
		return d.Cold
	}
	return ""
}

func (f *fieldSession) assayTags() (int, string) {
	d := &f.assay
	mask := f.Marks["assay_aside"]
	if mask>>len(d.Tags) != 0 || bits.OnesCount(uint(mask)) != 2 {
		mask = f.hollowOfferings()
	}
	var names []string
	for i, tag := range d.Tags {
		if mask&(1<<i) != 0 {
			names = append(names, tag)
		}
	}
	return mask, d.Clasp.Rim + strings.Join(names, " + ")
}

func (f *fieldSession) assayClaspStep() jobStep {
	d := &f.assay
	ring, lock := d.Tags, d.Clasp
	target, note := f.assayTags()
	turns, shifts, misses := f.Marks["assay_turn"], f.Marks["assay_shift"], f.Marks["assay_miss"]
	first := max(0, turns) % len(ring)
	if target == 1<<0|1<<1 {
		first = (first + 1) % len(ring)
	}
	gap := 1 + max(0, shifts)%2
	pair := func(at, gap int) string { return ring[at%len(ring)] + " + " + ring[(at+gap)%len(ring)] }
	m := jobStep{mode: "clasp", index: turns + shifts + misses, anyChoice: true}
	m.Site, m.Task = d.Cache.Site, lock.Task
	m.Line = strings.Join([]string{lock.Line, strings.Join(ring, " → "), note, lock.Hooks + pair(first, gap)}, "\n")
	m.Choices = []string{lock.Turn + " · " + pair(first+1, gap), lock.Shift + " · " + pair(first, 3-gap), lock.Lift}
	if 1<<first|1<<((first+gap)%len(ring)) == target {
		m.mode = "aligned"
		m.Task = lock.Lift
	} else if misses > 0 {
		adjacent := target&(target<<1|target>>(len(ring)-1)) != 0
		switch {
		case adjacent && gap == 2:
			m.Task = lock.Narrow
		case !adjacent && gap == 1:
			m.Task = lock.Wide
		default:
			m.Task = lock.Rotate
		}
	}
	return m
}

func (f *fieldSession) assayRailStep(v assayView) jobStep {
	d := &f.assay
	side := bits.OnesCount(uint(v.SetAside & v.Floating))
	m := jobStep{mode: "rail", index: side}
	m.Site, m.Task, m.Hint = d.Basin.Site, d.Rail.Pick[side], d.Rail.Retry
	var rim, bottom []string
	for i, tag := range d.Tags {
		if v.Floating&(1<<i) != 0 {
			rim = append(rim, tag)
			if len(rim)-1 != side {
				continue
			}
			m.Correct = len(m.Choices)
		} else {
			bottom = append(bottom, tag)
			if (len(bottom)-1)%2 != side {
				continue
			}
		}
		m.Choices = append(m.Choices, tag)
		m.choices = append(m.choices, i)
	}
	m.Line = d.Rail.Rim + strings.Join(rim, ", ") + "\n" + d.Rail.Bottom + strings.Join(bottom, ", ")
	return m
}

func (f *fieldSession) assayTask(q *homelandJob, requested string) jobStep {
	d := &f.assay
	v := f.assayState()
	switch q {
	case &d.Quests[0]:
		if !v.Collected {
			return jobStep{jobPrompt: d.Rack, mode: "collect"}
		}
		if f.Marks["assay_rail"] > 0 && v.SetAside&v.Floating != v.Floating {
			return f.assayRailStep(v)
		}
		i := f.Marks["assay_sorted"]
		if i < len(d.Tags) {
			m := jobStep{jobPrompt: d.Basin, index: i, mode: "dip"}
			m.Task += " · " + d.Tags[i]
			m.Choices = []string{"Lower the " + d.Tags[i] + " offering"}
			if i == 0 && v.Tested == 0 {
				m.Line = d.Rail.Line
				m.Task = d.Basin.Task
				m.Choices = append(m.Choices, d.Rail.Choice)
				m.anyChoice = true
			}
			if v.Tested&(1<<i) != 0 {
				m.mode = "sort"
				m.Line = d.Tags[i] + " · " + d.Sinks
				m.Task = "Sort the " + d.Tags[i] + " offering"
				m.Choices = []string{"Return to the rack", "Set aside for Vos"}
				m.Hint = "Set aside only the pieces that rose."
				if v.Floating&(1<<i) != 0 {
					m.Line = d.Tags[i] + " · " + d.Floats
					m.Correct = 1
				}
			}
			return m
		}
		if f.Marks["assay_compared"] == 0 {
			m := jobStep{jobPrompt: d.Report, mode: "compare"}
			if f.Marks["assay_rail"] > 0 {
				m.Line += "\n" + d.Rail.Stamp
			} else {
				m.Line += "\n" + f.assayNotes(q)
			}
			return m
		}
	case &d.Quests[1]:
		if !v.Exposed {
			if v.Warm {
				m := jobStep{jobPrompt: d.Seal, mode: "seal", index: f.Marks["assay_heated"]}
				m.Task += fmt.Sprintf(" · %.0fs", math.Ceil(v.WarmLeft))
				return m
			}
			if !v.Tray && (requested == d.Tray.Site || !f.localSkill(d.Trait, d.Profession)) {
				return jobStep{jobPrompt: d.Tray, mode: "tray"}
			}
			m := jobStep{jobPrompt: d.Stove, mode: "warm", index: f.Marks["assay_heated"]}
			if m.index > 0 {
				m.Line = d.Cold + "\n" + m.Line
			}
			return m
		}
	case &d.Quests[2]:
		if !v.Rung {
			return jobStep{jobPrompt: d.Gong, mode: "ring"}
		}
		if !v.Defeated {
			return jobStep{jobPrompt: jobPrompt{Site: d.Gong.Site, Task: "Dodge the pounce and defeat the gilded scavenger"}, mode: "hunt"}
		}
		if !v.Recovered {
			if f.Marks["assay_open"] == 0 {
				return f.assayClaspStep()
			}
			return jobStep{jobPrompt: d.Cache, mode: "recover"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q == &d.Quests[2] {
		m.Line += " " + f.secondToll.pier.pan.Lead
	}
	return m
}

func (f *fieldSession) assayDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "rail":
		row.Progress = fmt.Sprintf("5 tested · %d / 2 set aside", m.index)
	case "dip", "sort":
		row.Progress = fmt.Sprintf("%d / 5 sorted · %d / 2 set aside", m.index, bits.OnesCount(uint(f.Marks["assay_aside"])))
	case "seal":
		row.Progress = "Wax clear"
	case "warm":
		if m.index > 0 {
			row.Progress = "Wax cooled"
		}
	case "hunt":
		row.Action = "engage:" + f.assay.Enemy
	}
}
func (f *fieldSession) advanceAssay(m jobStep, chosen int) string {
	d := &f.assay
	switch m.mode {
	case "collect":
		f.questItem("assay_collected", 1)
	case "dip":
		if chosen == 1 {
			f.questItem("assay_rail", 1)
			f.questItem("assay_tested", (1<<len(d.Tags))-1)
			f.detourHost = m.Site
		} else {
			f.questItem("assay_tested", 1<<m.index)
		}
	case "rail":
		f.questItem("assay_aside", 1<<m.choices[chosen])
		if m.index == 0 {
			f.detourHost = m.Site
		} else {
			f.questItem("assay_sorted", len(d.Tags))
		}
	case "sort":
		f.questItem("assay_sorted", 1)
		if chosen == 1 {
			f.questItem("assay_aside", 1<<m.index)
		}
	case "compare":
		f.questItem("assay_compared", 1)
	case "tray":
		f.questItem("assay_insulated", 1)
	case "warm":
		duration := d.Cool
		if f.Marks["assay_insulated"] > 0 {
			duration = d.Insulated
		}
		f.Refill[m.Site] = f.Elapsed + duration
		f.questItem("assay_heated", 1)
	case "seal":
		delete(f.Refill, d.Stove.Site)
		f.questItem("assay_exposed", 1)
	case "ring":
		site := f.place(m.Site)
		f.events = append(f.events, fieldEvent{Kind: "market_bell", Target: site.ID, X: site.X, Z: site.Z})
		f.questItem("assay_rung", 1)
		f.revivePatrol(d.Enemy)
	case "clasp", "aligned":
		switch chosen {
		case 0:
			f.questItem("assay_turn", 1)
		case 1:
			f.questItem("assay_shift", 1)
		case 2:
			if m.mode == "aligned" {
				f.questItem("assay_open", 1)
			} else {
				f.questItem("assay_miss", 1)
			}
		}
		f.detourHost = m.Site
	case "recover":
		f.questItem("assay_recovered", 1)
	}
	return ""
}
func (f *fieldSession) scavengerActive() bool {
	return f.Marks["assay_rung"] > 0 && f.Marks["assay_defeated"] == 0
}
func (f *fieldSession) holdScavenger(e *foeState) bool {
	return e.ID == f.assay.Enemy && f.holdLocalFoe(e, f.assay.Enemy, f.assay.Home, f.scavengerActive())
}
func (f *fieldSession) prepareScavenger() {
	f.prepareLocalFoe(f.assay.Enemy, f.assay.Home, f.scavengerActive())
}
func (f *fieldSession) assayKill(e *foeState) {
	d := &f.assay
	if e.ID != d.Enemy || f.errandID() != d.Home || !f.scavengerActive() {
		return
	}
	f.questItem("assay_defeated", 1)
	f.Progress.Message = d.Cache.Task
}
