package main

import (
	"fmt"
	"strings"
)

type swarmPath struct {
	Name, Herb string
	Path       []jobPrompt
}
type swarmDef struct {
	moth                                                  *lanternMoth
	Home                                                  string `json:"garden_flight"`
	Host, Previous, Slot, Hood, Honey                     string
	Price                                                 int
	Gust, Cooldown                                        float64
	Quests                                                []homelandJob
	Trace                                                 []jobPrompt
	Mason, Screen, Clean, Dust, Sign, Fork, Meadow, Stall jobPrompt
	Sides, Winds                                          []string
	Routes                                                []swarmPath
}
type swarmView struct {
	Traced   int     `json:"traced"`
	Consent  bool    `json:"consent"`
	Bursts   int     `json:"bursts"`
	Side     string  `json:"side"`
	Wind     string  `json:"wind"`
	Gust     float64 `json:"gust"`
	Route    int     `json:"route"`
	Guided   int     `json:"guided"`
	Workshop bool    `json:"workshop"`
	Open     bool    `json:"open"`
	Bloom    bool    `json:"bloom"`
}

func (f *fieldSession) initSwarm(dir string) error {
	d := &f.swarm
	if err := f.loadLocalJobs(dir, "swarm", "garden_flight", d); err != nil {
		return err
	}
	if len(f.apiary.Quests) != 3 || f.apiary.Home != d.Home || d.Previous != f.apiary.Quests[2].ID || d.Slot == "" || d.Hood == "" || len(d.Trace) != 3 || len(d.Screen.Choices) != 3 || len(d.Sides) != 3 || len(d.Winds) != 3 || d.Gust <= 0 || len(d.Fork.Choices) != 2 || len(d.Routes) != 2 || d.Cooldown <= 0 || d.Honey == "" || d.Price <= 0 || len(d.Stall.Choices) != 1 || d.Dust.Site != d.Screen.Site || d.Clean.Site != d.Screen.Site {
		return fmt.Errorf("incomplete bee trail for %q", d.Home)
	}
	prompts := []jobPrompt{d.Mason, d.Screen, d.Clean, d.Dust, d.Sign, d.Fork, d.Meadow, d.Stall}
	prompts = append(prompts, d.Trace...)
	for _, r := range d.Routes {
		if r.Name == "" || r.Herb == "" || len(r.Path) != 2 {
			return fmt.Errorf("invalid flight path %q", r.Name)
		}
		prompts = append(prompts, r.Path...)
	}
	return f.swarmJobs().checkStops(prompts)
}
func (f *fieldSession) swarmJobs() homelandJobs {
	d := &f.swarm
	return homelandJobs{f: f, kind: "swarm", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.swarmPayout, task: f.swarmTask, notes: f.swarmNotes, detail: f.swarmDetail}
}
func (f *fieldSession) swarmPin(id string) bool                { return f.swarmJobs().canPin(id) }
func (f *fieldSession) swarmHosts(hosts map[string]string)     { f.swarmJobs().hosts(hosts) }
func (f *fieldSession) pendingSwarm(home string) *journalEntry { return f.swarmJobs().invitation(home) }
func (f *fieldSession) swarmFrame(frame *fieldFrame) {
	if f.errandID() != f.swarm.Home || !f.done(f.swarm.Previous) {
		return
	}
	v := f.swarmState()
	frame.Swarm = &v
	f.swarmJobs().appendRows(frame)
}

func (f *fieldSession) swarmPath() *swarmPath {
	i := f.Marks["swarm_route"] - 1
	if i < 0 || i >= len(f.swarm.Routes) {
		return nil
	}
	return &f.swarm.Routes[i]
}

func (f *fieldSession) swarmState() swarmView {
	d := &f.swarm
	v := swarmView{Traced: f.Marks["swarm_traced"], Consent: f.Marks["swarm_consent"] > 0, Bursts: f.Marks["swarm_passed"], Route: f.Marks["swarm_route"], Guided: f.Marks["swarm_guided"], Workshop: f.done(d.Quests[1].ID), Open: f.done(d.Quests[2].ID)}
	if v.Consent && v.Bursts < 3 {
		v.Wind = d.Sides[f.swarmWind(v.Bursts)]
		if n := f.Marks["swarm_side"]; n > 0 && n <= 3 {
			v.Side = d.Sides[n-1]
			v.Gust = max(0, f.Refill[d.Screen.Site]-f.Elapsed)
		}
	}
	if r := f.swarmPath(); r != nil && v.Open {
		v.Bloom = f.Refill[r.Path[1].Site] <= f.Elapsed
	}
	return v
}

func (f *fieldSession) swarmWind(n int) int {
	seed := uint64(f.Seed)
	return (int(seed%3) + n*(1+int(seed/3%2))) % 3
}

func (f *fieldSession) swarmPayout(q *homelandJob) (string, string, bool) {
	d := &f.swarm
	switch q {
	case &d.Quests[0]:
		return f.localGear(q, d.Slot, d.Hood)
	case &d.Quests[2]:
		r := f.swarmPath()
		if r == nil {
			return "", "", false
		}
		return r.Name + " · " + f.material(r.Herb).Name + " · " + f.place(d.Stall.Site).Name, "", true
	}
	return q.Reward, "", true
}

func (f *fieldSession) swarmNotes(q *homelandJob) string {
	d := &f.swarm
	v := f.swarmState()
	switch q {
	case &d.Quests[0]:
		var lines []string
		for i, p := range d.Trace {
			if i < v.Traced {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Choices[p.Correct])
			}
		}
		return strings.Join(lines, "\n")
	case &d.Quests[1]:
		if v.Consent && v.Bursts < 3 {
			return d.Winds[f.swarmWind(v.Bursts)]
		}
	case &d.Quests[2]:
		if r := f.swarmPath(); r != nil {
			return "Flight path · " + r.Name
		}
	}
	return ""
}

func (f *fieldSession) swarmTask(q *homelandJob, _ string) jobStep {
	d := &f.swarm
	v := f.swarmState()
	switch q {
	case &d.Quests[0]:
		if v.Traced < len(d.Trace) {
			return jobStep{jobPrompt: d.Trace[v.Traced], mode: "trace", index: v.Traced}
		}
	case &d.Quests[1]:
		if !v.Consent {
			return jobStep{jobPrompt: d.Mason, mode: "consent"}
		}
		if v.Bursts < 3 {
			attempt := f.Marks["swarm_attempt"]
			switch {
			case v.Side == "":
				m := jobStep{jobPrompt: d.Screen, mode: "slide", index: attempt, anyChoice: true}
				m.Line += "\n" + d.Winds[f.swarmWind(v.Bursts)]
				return m
			case v.Gust > 0:
				return jobStep{jobPrompt: jobPrompt{Site: d.Screen.Site, Task: "Let the pollen settle on the cloth"}, mode: "hold"}
			case v.Side != v.Wind:
				return jobStep{jobPrompt: d.Dust, mode: "reset", index: attempt}
			default:
				return jobStep{jobPrompt: d.Clean, mode: "pass", index: attempt}
			}
		}
		if f.Marks["swarm_signed"] == 0 {
			return jobStep{jobPrompt: d.Sign, mode: "sign"}
		}
	case &d.Quests[2]:
		r := f.swarmPath()
		if r == nil {
			if n := f.Marks["swarm_plan"]; n > 0 && n <= len(d.Routes) {
				m := jobStep{jobPrompt: d.Fork, mode: "confirm", anyChoice: true, index: n}
				m.Task = "Use the only screen for " + d.Routes[n-1].Name + "?"
				m.Choices = []string{"Commit to this route", "Review both plans"}
				return m
			}
			return jobStep{jobPrompt: d.Fork, mode: "choose", anyChoice: true}
		}
		if v.Guided < len(r.Path) {
			return jobStep{jobPrompt: r.Path[v.Guided], mode: "guide", index: v.Guided}
		}
		if v.Guided == len(r.Path) {
			return jobStep{jobPrompt: d.Meadow, mode: "guide", index: v.Guided}
		}
	}
	return f.jobFinish(q, d.Host)
}
func (f *fieldSession) swarmDetail(row *journalEntry, m jobStep) {
	v := f.swarmState()
	switch m.mode {
	case "trace":
		row.Progress = fmt.Sprintf("%d / 3 markers", v.Traced)
	case "hold", "slide", "pass", "reset", "sign":
		row.Progress = fmt.Sprintf("%d / 3 clean tests", v.Bursts)
		if m.mode == "hold" {
			row.Action = ""
		}
	case "guide":
		row.Progress = fmt.Sprintf("%d / 3 stops", v.Guided)
	}
}
func (f *fieldSession) advanceSwarm(m jobStep, chosen int) string {
	d := &f.swarm
	switch m.mode {
	case "trace":
		f.questItem("swarm_traced", 1)
	case "consent":
		f.questItem("swarm_consent", 1)
	case "slide":
		f.questItem("swarm_attempt", 1)
		f.questItem("swarm_side", chosen+1)
		f.Refill[m.Site] = f.Elapsed + d.Gust
	case "reset", "pass":
		delete(f.Marks, "swarm_side")
		delete(f.Refill, m.Site)
		f.dirty = true
		if m.mode == "pass" {
			f.questItem("swarm_passed", 1)
		}
	case "sign":
		f.questItem("swarm_signed", 1)
	case "choose":
		f.questItem("swarm_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "swarm_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("swarm_route", m.index)
		}
	case "guide":
		f.questItem("swarm_guided", 1)
	}
	return ""
}

func (f *fieldSession) swarmOption(s fieldSite) (option, bool) {
	d := &f.swarm
	if f.errandID() == d.Home && f.done(d.Quests[2].ID) {
		if s.ID == d.Stall.Site {
			return option{ID: s.ID, Label: d.Stall.Task}, true
		}
		if r := f.swarmPath(); r != nil && s.ID == r.Path[1].Site && f.Refill[s.ID] <= f.Elapsed && f.hasProfession(f.apiary.Profession) {
			return option{ID: s.ID, Label: "Gather " + f.material(r.Herb).Name}, true
		}
	}
	return f.swarmJobs().option(s)
}
func (f *fieldSession) visitSwarm(s fieldSite) {
	d := &f.swarm
	if !f.done(d.Quests[2].ID) || s.ID == d.Host {
		f.swarmJobs().visit(s)
		return
	}
	if _, ok := f.swarmOption(s); !ok || !f.near(s) || f.inBattle() {
		return
	}
	if s.ID == d.Stall.Site {
		f.detourHost = s.ID
		f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
		return
	}
	r := f.swarmPath()
	n := f.nodeYield(f.apiary.Profession, r.Herb)
	f.give(r.Herb, n)
	f.practice(f.apiary.Profession, 1)
	f.discover(f.apiary.Profession, r.Herb)
	f.Refill[s.ID] = f.Elapsed + d.Cooldown
	f.events = append(f.events, fieldEvent{Kind: "gather", Target: s.ID})
	f.Progress.Message = fmt.Sprintf("Gathered %s ×%d", f.material(r.Herb).Name, n)
}
func (f *fieldSession) swarmCard() *councilCard {
	d := &f.swarm
	if f.detourHost != d.Stall.Site {
		return f.swarmJobs().card()
	}
	s := f.place(d.Stall.Site)
	if _, ok := f.swarmOption(s); !ok || !f.near(s) || f.inBattle() {
		return nil
	}
	c := &councilCard{Name: s.Name, HeroID: d.Home, Quest: f.material(d.Honey).Name, Clue: d.Stall.Line, Question: fmt.Sprintf("One jar costs %d gold. You have %d.", d.Price, f.Gold), Replies: []answer{}}
	if f.Gold >= d.Price {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("swarm:jar:%d", f.Marks["swarm_sold"]), Label: d.Stall.Choices[0]})
	}
	return c
}

func (f *fieldSession) swarmReply(c *councilCard, action string) {
	d := &f.swarm
	if f.detourHost != d.Stall.Site {
		f.swarmJobs().reply(c, action, f.advanceSwarm)
		return
	}
	current := f.swarmCard()
	if c == nil || current == nil || c.Quest != current.Quest || len(current.Replies) != 1 || action != "reply:"+current.Replies[0].ID {
		return
	}
	f.detourHost = ""
	f.Gold -= d.Price
	f.questItem("swarm_sold", 1)
	f.give(d.Honey, 1)
	f.Progress.Message = fmt.Sprintf("%s ×1 · −%d gold", f.material(d.Honey).Name, d.Price)
}
