package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

type wageBranch struct {
	Name, Service string
	Path          []jobPrompt
}

type wageDef struct {
	watch                                               *lifelineDef
	Home                                                string `json:"service_hours"`
	Host, Steward, Previous, Slot, Ring, Enemy, Station string
	Price                                               int
	Quests                                              []homelandJob
	Witnesses                                           []jobPrompt
	Rota, Guard, Gate, Press, Scale, Proof, Choice      jobPrompt
	Branches                                            []wageBranch
}

type wageView struct {
	Accounts int  `json:"accounts"`
	Recorded bool `json:"recorded"`
	Guarded  bool `json:"guarded"`
	Raised   bool `json:"raised"`
	Defeated bool `json:"defeated"`
	Struck   bool `json:"struck"`
	Notch    int  `json:"notch"`
	Verified bool `json:"verified"`
	Service  int  `json:"service"`
	Tasks    int  `json:"tasks"`
	Open     bool `json:"open"`
}

func (f *fieldSession) initWage(dir string) error {
	d := &f.wage
	if err := f.loadLocalJobs(dir, "wage", "service_hours", d); err != nil {
		return err
	}
	if f.place(d.Steward).Kind != "wage" || len(f.assay.Quests) != 3 || d.Home != f.assay.Home || d.Previous != f.assay.Quests[2].ID || d.Slot == "" || d.Ring == "" || d.Station == "" || d.Price <= 0 || len(d.Witnesses) != 2 || len(d.Scale.Choices) != 4 || len(d.Choice.Choices) != 2 || len(d.Branches) != 2 || len(d.Quests) != 3 || d.Quests[0].Item == "" || d.Quests[0].Quantity != 2 {
		return fmt.Errorf("invalid service roll for %q", d.Home)
	}
	prompts := append([]jobPrompt{d.Rota, d.Guard, d.Gate, d.Press, d.Scale, d.Proof, d.Choice}, d.Witnesses...)
	for _, b := range d.Branches {
		if b.Name == "" || b.Service == "" || len(b.Path) != 2 || b.Path[1].Site != d.Branches[0].Path[1].Site {
			return fmt.Errorf("invalid courtyard service %q", b.Name)
		}
		prompts = append(prompts, b.Path...)
	}
	return f.wageJobs().checkStops(prompts, d.Enemy)
}

func (f *fieldSession) wageJobs() homelandJobs {
	d := &f.wage
	return homelandJobs{f: f, kind: "wage", home: d.Home, host: d.Host, quests: d.Quests, previous: d.Previous, startLevel: 4, payout: f.wagePayout, task: f.wageTask, notes: f.wageNotes, detail: f.wageDetail}
}

func (f *fieldSession) wagePin(id string) bool                { return f.wageJobs().canPin(id) }
func (f *fieldSession) wageHosts(hosts map[string]string)     { f.wageJobs().hosts(hosts) }
func (f *fieldSession) pendingWage(home string) *journalEntry { return f.wageJobs().invitation(home) }
func (f *fieldSession) wageFrame(frame *fieldFrame) {
	if f.errandID() != f.wage.Home || !f.done(f.wage.Previous) {
		return
	}
	v := f.wageState()
	frame.Wage = &v
	f.wageJobs().appendRows(frame)
}

func (f *fieldSession) wageState() wageView {
	return wageView{
		Accounts: f.Marks["wage_accounts"], Recorded: f.Marks["wage_recorded"] > 0, Guarded: f.Marks["wage_guarded"] > 0, Raised: f.Marks["wage_raised"] > 0, Defeated: f.Marks["wage_defeated"] > 0,
		Struck: f.Marks["wage_struck"] > 0, Notch: f.Marks["wage_notch"] + 1, Verified: f.Marks["wage_verified"] > 0,
		Service: f.Marks["wage_service"], Tasks: f.Marks["wage_tasks"], Open: f.done(f.wage.Quests[2].ID),
	}
}

func (f *fieldSession) wageBranch() *wageBranch {
	i := f.Marks["wage_service"] - 1
	if i < 0 || i >= len(f.wage.Branches) {
		return nil
	}
	return &f.wage.Branches[i]
}

func (f *fieldSession) wagePayout(q *homelandJob) (string, string, bool) {
	switch q {
	case &f.wage.Quests[0]:
		f.give(q.Item, q.Quantity)
		return f.wageJobs().loot(q), "", true
	case &f.wage.Quests[1]:
		return f.localGear(q, f.wage.Slot, f.wage.Ring)
	default:
		if b := f.wageBranch(); b != nil {
			return b.Name, "", true
		}
		return "", "", false
	}
}

func (f *fieldSession) wageNotes(q *homelandJob) string {
	d := &f.wage
	switch q {
	case &d.Quests[0]:
		var lines []string
		for i, p := range d.Witnesses {
			if f.Marks["wage_accounts"]&(1<<i) != 0 {
				lines = append(lines, f.place(p.Site).Name+" · "+p.Hint)
			}
		}
		return strings.Join(lines, "\n")
	case &d.Quests[2]:
		if b := f.wageBranch(); b != nil {
			return b.Name
		}
	}
	return ""
}

func (f *fieldSession) wageTask(q *homelandJob, requested string) jobStep {
	d, v := &f.wage, f.wageState()
	switch q {
	case &d.Quests[0]:
		if v.Accounts != 3 {
			return localChoice(d.Witnesses, v.Accounts, requested, "account")
		}
		if !v.Recorded {
			return jobStep{jobPrompt: d.Rota, mode: "rota"}
		}
	case &d.Quests[1]:
		if !v.Guarded {
			return jobStep{jobPrompt: d.Guard, mode: "guard"}
		}
		if !v.Raised {
			return jobStep{jobPrompt: d.Gate, mode: "gate"}
		}
		if !v.Defeated {
			return jobStep{jobPrompt: jobPrompt{Site: d.Gate.Site, Task: "Drive off the grate thief in the die room"}, mode: "hunt"}
		}
		if !v.Struck {
			return jobStep{jobPrompt: d.Press, mode: "strike"}
		}
		if !v.Verified {
			m := jobStep{jobPrompt: d.Scale, mode: "weigh", index: v.Notch, anyChoice: true}
			pan := "The beam is level."
			if v.Notch < 3 {
				pan = "Tav’s token hangs lower."
			} else if v.Notch > 3 {
				pan = "Oth’s coin hangs lower."
			}
			m.Line += fmt.Sprintf("\nRight notch · %d / 5. %s", v.Notch, pan)
			return m
		}
	case &d.Quests[2]:
		if f.Marks["wage_proof"] == 0 {
			return jobStep{jobPrompt: d.Proof, mode: "prove"}
		}
		b := f.wageBranch()
		if b == nil {
			if n := f.Marks["wage_plan"]; n > 0 && n <= len(d.Branches) {
				m := jobStep{jobPrompt: d.Choice, mode: "confirm", index: n, anyChoice: true}
				m.Task = "Give Orva the bench for the " + strings.ToLower(d.Branches[n-1].Name) + "?"
				m.Choices = []string{"Commit to this service", "Hear both proposals again"}
				return m
			}
			return jobStep{jobPrompt: d.Choice, mode: "choose", anyChoice: true}
		}
		if v.Tasks < len(b.Path) {
			return jobStep{jobPrompt: b.Path[v.Tasks], mode: "work", index: v.Tasks}
		}
	}
	return f.jobFinish(q, d.Host)
}

func (f *fieldSession) wageDetail(row *journalEntry, m jobStep) {
	v := f.wageState()
	switch m.mode {
	case "account", "rota":
		row.Progress = fmt.Sprintf("%d / 2 accounts", bits.OnesCount(uint(v.Accounts)))
	case "hunt":
		row.Action = "engage:" + f.wage.Enemy
	case "weigh":
		row.Progress = fmt.Sprintf("Right notch · %d / 5", v.Notch)
	case "work":
		row.Progress = fmt.Sprintf("%d / 2 tasks", v.Tasks)
	}
}

func (f *fieldSession) advanceWage(m jobStep, chosen int) string {
	switch m.mode {
	case "account":
		f.questItem("wage_accounts", 1<<m.index)
	case "rota":
		f.questItem("wage_recorded", 1)
	case "guard":
		f.questItem("wage_guarded", 1)
	case "gate":
		f.questItem("wage_raised", 1)
		f.revivePatrol(f.wage.Enemy)
	case "strike":
		f.questItem("wage_struck", 1)
	case "weigh":
		if chosen < 2 {
			f.Marks["wage_notch"] = max(0, min(4, m.index-2+2*chosen))
			f.dirty = true
		} else if chosen == 2 && m.index == 3 {
			f.questItem("wage_verified", 1)
		} else {
			return m.Hint + " · "
		}
	case "prove":
		f.questItem("wage_proof", 1)
	case "choose":
		f.questItem("wage_plan", chosen+1)
	case "confirm":
		delete(f.Marks, "wage_plan")
		f.dirty = true
		if chosen == 0 {
			f.questItem("wage_service", m.index)
		}
	case "work":
		f.questItem("wage_tasks", 1)
	}
	return ""
}

func (f *fieldSession) grateThiefActive() bool {
	return f.Marks["wage_raised"] > 0 && f.Marks["wage_defeated"] == 0
}
func (f *fieldSession) holdGrateThief(e *foeState) bool {
	return e.ID == f.wage.Enemy && f.holdLocalFoe(e, f.wage.Enemy, f.wage.Home, f.grateThiefActive())
}
func (f *fieldSession) prepareGrateThief() {
	f.prepareLocalFoe(f.wage.Enemy, f.wage.Home, f.grateThiefActive())
}
func (f *fieldSession) wageKill(e *foeState) {
	if e.ID == f.wage.Enemy && f.errandID() == f.wage.Home && f.grateThiefActive() {
		f.questItem("wage_defeated", 1)
		f.Progress.Message = f.wage.Press.Task
	}
}

func (f *fieldSession) wageService(id string) *wageBranch {
	if f.errandID() != f.wage.Home || !f.done(f.wage.Quests[2].ID) {
		return nil
	}
	if b := f.wageBranch(); b != nil && (id == b.Path[1].Site || id == f.wage.Steward) {
		return b
	}
	return nil
}

func (f *fieldSession) wageOption(s fieldSite) (option, bool) {
	if b := f.wageService(s.ID); b != nil {
		return option{ID: s.ID, Label: b.Name}, true
	}
	return f.wageJobs().option(s)
}

func (f *fieldSession) visitWage(s fieldSite) {
	if f.wageService(s.ID) == nil {
		f.wageJobs().visit(s)
		return
	}
	if f.near(s) && !f.inBattle() {
		f.detourHost = s.ID
		f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
	}
}

func (f *fieldSession) wageCard() *councilCard {
	b := f.wageService(f.detourHost)
	if b == nil {
		return f.wageJobs().card()
	}
	if !f.near(f.place(f.detourHost)) || f.inBattle() {
		return nil
	}
	return f.wageCounter(b)
}

func (f *fieldSession) wageCounter(b *wageBranch) *councilCard {
	d := &f.wage
	c := &councilCard{Name: f.place(d.Steward).Name, HeroID: d.Home, Quest: b.Name, Clue: b.Service, Replies: []answer{}}
	if b == &d.Branches[0] {
		c.Question = fmt.Sprintf("%s · %d gold. You have %d.", f.material(d.Quests[0].Item).Name, d.Price, f.Gold)
		if f.Gold >= d.Price {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("wage:bowl:%d", f.Marks["wage_sold"]), Label: "Buy one bowl"})
		}
		return c
	}
	c.Question = "Equip a piece that can still be reinforced."
	for _, g := range f.Equipment {
		if !g.Equipped || g.OwnerID != f.Lineup[f.Leader] {
			continue
		}
		bill, block := f.quote(g, "upgrade", d.Station, false)
		if block != "" {
			if len(c.Replies) == 0 {
				c.Question = g.Name + " · " + bill + " · " + block
			}
			continue
		}
		cost, _ := f.gearPlan(g, "upgrade", d.Station)
		if _, warning := f.supplyRisk("", cost.Needs); warning != "" {
			if len(c.Replies) == 0 {
				c.Question = "Supplies reserved for quests. " + warning
			}
			continue
		}
		c.Question = "Choose a piece to reinforce at the price shown."
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("wage:reinforce:%s:%d", g.ID, g.Upgrade), Label: g.Name + " · " + bill})
	}
	return c
}

func (f *fieldSession) wageReply(c *councilCard, action string) {
	if f.wageService(f.detourHost) == nil {
		f.wageJobs().reply(c, action, f.advanceWage)
		return
	}
	current := f.wageCard()
	if c == nil || current == nil || c.Quest != current.Quest || !slices.ContainsFunc(current.Replies, func(a answer) bool { return "reply:"+a.ID == action }) {
		return
	}
	f.detourHost = ""
	f.buyWageService(action)
}

func (f *fieldSession) buyWageService(action string) {
	d := &f.wage
	if gear, ok := strings.CutPrefix(action, "reply:wage:reinforce:"); ok {
		f.improve("upgrade", gear, d.Station)
		return
	}
	f.Gold -= d.Price
	f.questItem("wage_sold", 1)
	f.give(d.Quests[0].Item, 1)
	f.Progress.Message = fmt.Sprintf("%s ×1 · −%d gold", f.material(d.Quests[0].Item).Name, d.Price)
}
