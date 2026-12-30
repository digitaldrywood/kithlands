package main

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

type flueDef struct {
	eaves                                                     *eaveJob
	Home                                                      string `json:"branch_flue"`
	Host, Previous, Slot, Gloves, Answer, Again, Safe, Unsafe string
	Pulse                                                     float64
	Low, High                                                 int
	Quests                                                    []homelandJob
	Mason, Rack, Audit, Valve, Check                          jobPrompt
	Bricks, Branches                                          []jobPrompt
	Baskets                                                   []struct {
		Name string
		Heat int
	}
	Benches []struct {
		Site string
		Gain int
	}
}

type flueView struct {
	Bricks   int     `json:"bricks"`
	Pulse    float64 `json:"pulse"`
	Placed   int     `json:"placed"`
	Carrying bool    `json:"carrying"`
	Heat     int     `json:"heat"`
	Counts   [3]int  `json:"counts"`
	Gauges   [3]int  `json:"gauges"`
	Cradle   bool    `json:"cradle"`
	Route    int     `json:"route"`
	Open     bool    `json:"open"`
	Rested   bool    `json:"rested"`
}

func (f *fieldSession) initFlue(dir string) error {
	d := &f.flue
	if err := f.loadLocalJobs(dir, "flue", "branch_flue", d); err != nil {
		return err
	}
	if len(f.nursery.Quests) != 3 || f.nursery.Home != d.Home || d.Previous != f.nursery.Quests[2].ID || d.Pulse <= 0 || d.Slot == "" || d.Gloves == "" || len(d.Bricks) != 3 || len(d.Mason.Choices) != 2 || len(d.Baskets) != 6 || len(d.Benches) != 3 || d.High < d.Low || len(d.Branches) != 2 || len(d.Valve.Choices) != 2 {
		return fmt.Errorf("invalid branch flue for %q", d.Home)
	}
	var counts [3]int
	for i, b := range d.Baskets {
		options := 0
		for j, s := range d.Benches {
			if f.place(s.Site).Kind != "flue" {
				return fmt.Errorf("invalid nursery bench %q", s.Site)
			}
			if g := b.Heat + s.Gain - i/2; g >= d.Low && g <= d.High {
				options++
				counts[j]++
			}
		}
		if options != 1 || b.Name == "" {
			return fmt.Errorf("basket %q needs one safe bench", b.Name)
		}
	}
	if counts != [3]int{2, 2, 2} {
		return fmt.Errorf("unbalanced nursery benches %v", counts)
	}
	prompts := []jobPrompt{d.Mason, d.Rack, d.Audit, d.Valve, d.Check}
	prompts = append(prompts, d.Bricks...)
	return f.flueJobs().checkStops(append(prompts, d.Branches...))
}
func (f *fieldSession) flueJobs() homelandJobs {
	d := &f.flue
	return homelandJobs{f: f, kind: "flue", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.fluePayout, task: f.flueTask, notes: f.flueNotes, detail: f.flueDetail}
}
func (f *fieldSession) fluePin(id string) bool            { return f.flueJobs().canPin(id) }
func (f *fieldSession) flueHosts(hosts map[string]string) { f.flueJobs().hosts(hosts) }
func (f *fieldSession) flueCard() *councilCard            { return f.flueJobs().card() }
func (f *fieldSession) flueReply(c *councilCard, action string) {
	f.flueJobs().reply(c, action, f.advanceFlue)
}
func (f *fieldSession) pendingFlue(home string) *journalEntry { return f.flueJobs().invitation(home) }
func (f *fieldSession) flueFrame(frame *fieldFrame) {
	if f.errandID() != f.flue.Home || !f.done(f.flue.Previous) {
		return
	}
	v := f.flueState()
	frame.Flue = &v
	f.flueJobs().appendRows(frame)
}
func (f *fieldSession) flueBench() fieldSite {
	d := &f.flue
	i := f.Marks["flue_route"] - 1
	if i < 0 || i >= len(d.Branches) || !f.done(d.Quests[2].ID) || f.errandID() != d.Home {
		return fieldSite{}
	}
	return f.place(d.Branches[i].Site)
}
func (f *fieldSession) flueRest() string {
	s := f.flueBench()
	if s.ID != "" && f.anchor().dist(s.point) <= f.rules.Rested.Radius && f.mesh.clear(f.anchor(), s.point) {
		return s.Name
	}
	return ""
}
func (f *fieldSession) flueOption(site fieldSite) (option, bool) {
	if site.ID != "" && site.ID == f.flueBench().ID {
		return option{ID: site.ID, Label: "Rest at " + site.Name}, true
	}
	return f.flueJobs().option(site)
}
func (f *fieldSession) visitFlue(site fieldSite) {
	if site.ID != "" && site.ID == f.flueBench().ID {
		if !f.inBattle() && f.near(site) && f.flueRest() != "" {
			f.restAtBench()
			f.dirty = true
		}
		return
	}
	f.flueJobs().visit(site)
}

func (f *fieldSession) fluePayout(q *homelandJob) (string, string, bool) {
	d := &f.flue
	switch q {
	case &d.Quests[0]:
		return f.localGear(q, d.Slot, d.Gloves)
	case &d.Quests[2]:
		branch := d.Branches[f.Marks["flue_route"]-1]
		return f.place(branch.Site).Name + " · Rest bench", "", true
	}
	return q.Reward, "", true
}

func (f *fieldSession) flueBasket(placed int) int {
	return placed ^ int((uint64(f.Seed)>>(placed/2))&1)
}
func (f *fieldSession) flueState() flueView {
	d := &f.flue
	v := flueView{Bricks: f.Marks["flue_pried"], Placed: f.Marks["flue_placed"], Carrying: f.Marks["flue_carry"] > 0, Cradle: f.done(d.Quests[1].ID), Route: f.Marks["flue_route"], Open: f.Marks["flue_open"] > 0, Rested: f.done(d.Quests[2].ID)}
	if v.Bricks != 7 {
		v.Pulse = max(0, f.Refill[d.Mason.Site]-f.Elapsed)
		if v.Pulse == 0 {
			v.Bricks = 0
		}
	}
	if v.Placed < len(d.Baskets) {
		v.Heat = d.Baskets[f.flueBasket(v.Placed)].Heat
	}
	for i, b := range d.Benches {
		v.Counts[i] = f.Marks["load:"+b.Site]
		if v.Placed < len(d.Baskets) {
			v.Gauges[i] = v.Heat + b.Gain - v.Placed/2
		}
	}
	return v
}
func (f *fieldSession) flueNotes(q *homelandJob) string {
	d := &f.flue
	v := f.flueState()
	switch q {
	case &d.Quests[0]:
		if f.Marks["flue_asked"] > 0 {
			return d.Mason.Line
		}
	case &d.Quests[1]:
		if v.Placed < len(d.Baskets) {
			lines := []string{fmt.Sprintf("%s · %d heat · Floor down %d", d.Baskets[f.flueBasket(v.Placed)].Name, v.Heat, v.Placed/2)}
			for i, b := range d.Benches {
				lines = append(lines, fmt.Sprintf("%s · %d · %d/2 settled", f.place(b.Site).Name, v.Gauges[i], v.Counts[i]))
			}
			return strings.Join(lines, "\n")
		}
	case &d.Quests[2]:
		if v.Route > 0 {
			return "Heat committed to " + f.place(d.Branches[v.Route-1].Site).Name
		}
	}
	return ""
}

func (f *fieldSession) flueTask(q *homelandJob, requested string) jobStep {
	d := &f.flue
	v := f.flueState()
	switch q {
	case &d.Quests[0]:
		if f.Marks["flue_asked"] == 0 {
			m := jobStep{jobPrompt: d.Mason, mode: "ask"}
			m.Choices = m.Choices[:1]
			return m
		}
		if v.Bricks != 7 {
			attempt := f.Marks["flue_pulses"]
			if v.Pulse <= 0 {
				m := jobStep{jobPrompt: d.Mason, mode: "cool", index: attempt}
				m.Line = d.Answer
				if attempt > 0 {
					m.Line = d.Again
				}
				m.Task = "Ask Hal to cool the mortar"
				if f.cradleShift() == offerAid {
					m.Task += " · " + fmt.Sprintf(f.nursery.Brother.Pulse, f.nursery.Brother.Extra)
				}
				m.Choices = m.Choices[1:]
				return m
			}
			for i, bit := range []int{1, 4, 2} {
				p := d.Bricks[i]
				if v.Bricks&bit != 0 || requested != "" && requested != p.Site || bit == 2 && v.Bricks != 5 {
					continue
				}
				m := jobStep{jobPrompt: p, mode: "pry", index: attempt}
				m.Task += fmt.Sprintf(" · %.0fs", math.Ceil(v.Pulse))
				return m
			}
			return jobStep{}
		}
	case &d.Quests[1]:
		if v.Placed < len(d.Baskets) {
			safeBench := func(i int) bool {
				return v.Gauges[i] >= d.Low && v.Gauges[i] <= d.High && v.Counts[i] < 2
			}
			if !v.Carrying {
				m := jobStep{jobPrompt: d.Rack, mode: "carry", index: v.Placed}
				if f.cradleShift() == standWatch {
					for i, b := range d.Benches {
						if safeBench(i) {
							m.Line += "\n" + fmt.Sprintf(f.nursery.Brother.Chalk, f.place(b.Site).Name)
							break
						}
					}
				}
				m.Line += "\n" + f.flueNotes(q)
				return m
			}
			for i, b := range d.Benches {
				if requested != "" && requested != b.Site {
					continue
				}
				safe := safeBench(i)
				if requested == "" && !safe {
					continue
				}
				m := jobStep{mode: "place", index: v.Placed}
				m.Site = b.Site
				m.Line = f.flueNotes(q)
				m.Task = fmt.Sprintf("Check %s · %d heat · band %d–%d", f.place(b.Site).Name, v.Gauges[i], d.Low, d.High)
				m.Choices = []string{"Settle the basket"}
				if !safe {
					m.Correct = -1
					m.Hint = d.Unsafe
				}
				return m
			}
			return jobStep{}
		}
		if f.Marks["flue_etched"] == 0 {
			return jobStep{jobPrompt: d.Audit, mode: "etch"}
		}
	case &d.Quests[2]:
		if v.Route == 0 {
			if n := f.Marks["flue_proposal"]; n > 0 {
				m := jobStep{jobPrompt: d.Valve, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Permanently heat " + f.place(d.Branches[n-1].Site).Name + "?"
				m.Choices = []string{"Drive the pin and lock this route", "Reconsider"}
				return m
			}
			return jobStep{jobPrompt: d.Valve, mode: "choose", anyChoice: true}
		}
		if !v.Open {
			return jobStep{jobPrompt: d.Branches[v.Route-1], mode: "open", index: v.Route}
		}
		if f.Marks["flue_checked"] == 0 {
			return jobStep{jobPrompt: d.Check, mode: "check"}
		}
	}
	return f.jobFinish(q, d.Host)
}
func (f *fieldSession) flueDetail(row *journalEntry, m jobStep) {
	v := f.flueState()
	switch m.mode {
	case "cool", "pry":
		row.Progress = fmt.Sprintf("%d / 3 bricks", bits.OnesCount(uint(v.Bricks)))
	case "carry", "place", "etch":
		row.Progress = fmt.Sprintf("%d / 6 baskets", v.Placed)
	case "open", "check":
		row.Progress = f.place(f.flue.Branches[v.Route-1].Site).Name
	}
}
func (f *fieldSession) advanceFlue(m jobStep, chosen int) string {
	d := &f.flue
	switch m.mode {
	case "ask":
		f.questItem("flue_asked", 1)
	case "cool":
		delete(f.Marks, "flue_pried")
		f.Refill[d.Mason.Site] = f.Elapsed + d.Pulse
		if f.cradleShift() == offerAid {
			f.Refill[d.Mason.Site] += float64(f.nursery.Brother.Extra)
		}
		f.questItem("flue_pulses", 1)
	case "pry":
		for i, p := range d.Bricks {
			if p.Site == m.Site {
				f.questItem("flue_pried", []int{1, 4, 2}[i])
				break
			}
		}
		if f.Marks["flue_pried"] == 7 {
			delete(f.Refill, d.Mason.Site)
		}
	case "carry":
		f.questItem("flue_carry", 1)
	case "place":
		delete(f.Marks, "flue_carry")
		f.questItem("load:"+m.Site, 1)
		f.questItem("flue_placed", 1)
		return d.Safe + " · "
	case "etch":
		f.questItem("flue_etched", 1)
	case "choose":
		f.questItem("flue_proposal", chosen+1)
	case "confirm":
		delete(f.Marks, "flue_proposal")
		f.dirty = true
		if chosen == 0 {
			f.questItem("flue_route", m.index)
		}
	case "open":
		f.questItem("flue_open", 1)
	case "check":
		f.questItem("flue_checked", 1)
	}
	return ""
}
