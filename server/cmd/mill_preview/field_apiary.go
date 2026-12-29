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

const apiaryNet = "apiary_net"

type apiaryKeeper struct {
	Offer, Ready, Cast string
	Seconds            int
}

type apiaryTea struct {
	Item, Brew, Refill, Missing, Served string
}

type apiaryDef struct {
	Tea                              apiaryTea
	Keeper                           apiaryKeeper
	Home                             string `json:"garden_apiary"`
	Host, Profession, Hunter, Reseal string
	Window                           int
	Cooks                            []apiaryCook
	Hives                            []apiaryHive
	Quests                           []homelandJob
	Mark, Wall, Pot, Bed, Basin      jobPrompt
}

type apiaryCook struct {
	Site, Task, Line, Bland, Sweet string
}

type apiaryHive struct {
	Site, Label, Where, Line, Trace string
	Smoke                           jobPrompt
}

type apiaryView struct {
	Tasted  int  `json:"tasted"`
	Bland   int  `json:"bland"`
	Revived int  `json:"revived"`
	Matched int  `json:"matched"`
	Open    int  `json:"open"`
	Seconds int  `json:"seconds"`
	Bees    bool `json:"bees"`
	Drink   bool `json:"drink"`
}

func (f *fieldSession) initApiary(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_apiary.json"))
	if err != nil {
		return err
	}
	a := &f.apiary
	if err = json.Unmarshal(data, a); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"garden_apiary", data}); err != nil {
		return err
	}
	validSite := func(id string) bool { return strings.HasPrefix(id, "apiary_") && f.place(id).Kind == "apiary" }
	if f.story(a.Home).ID == "" || !validSite(a.Host) || a.Profession == "" || len(a.Hives) != 3 || len(a.Cooks) != 3 || len(a.Quests) != 3 || a.Window < 10 || a.Reseal == "" || a.Mark.Hint == "" || a.Mark.Task == "" || a.Mark.Line == "" {
		return fmt.Errorf("invalid garden apiary for %q", a.Home)
	}
	if !strings.HasPrefix(a.Hunter, "apiary_") || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == a.Hunter && p.Level == a.Quests[2].Level }) {
		return fmt.Errorf("missing silk hunter %q", a.Hunter)
	}
	if k := a.Keeper; strings.Count(k.Offer, "%d") != 1 || k.Ready == "" || k.Cast == "" || k.Seconds <= 0 || k.Seconds >= a.Window {
		return fmt.Errorf("invalid keeper at %q", a.Host)
	}
	if tea := a.Tea; tea.Item == "" || tea.Brew == "" || strings.Count(tea.Refill, "%d") != 1 || tea.Missing == "" || tea.Served == "" {
		return fmt.Errorf("invalid tea service at %q", a.Host)
	}
	used := map[string]bool{a.Host: true}
	for _, p := range []jobPrompt{a.Pot, a.Bed, a.Basin, a.Wall} {
		if used[p.Site] || !validSite(p.Site) || !p.valid() {
			return fmt.Errorf("invalid apiary station %q", p.Site)
		}
		used[p.Site] = true
	}
	for i, c := range a.Cooks {
		h := a.Hives[i]
		q := a.Quests[i]
		if used[c.Site] || !validSite(c.Site) || c.Task == "" || c.Line == "" || c.Bland == "" || c.Sweet == "" {
			return fmt.Errorf("invalid garden cook %q", c.Site)
		}
		used[c.Site] = true
		if used[h.Site] || !validSite(h.Site) || h.Label == "" || h.Where == "" || h.Line == "" || h.Trace == "" || !h.Smoke.valid() {
			return fmt.Errorf("invalid garden hive %q", h.Site)
		}
		used[h.Site] = true
		if used[q.ID] || !q.valid("apiary") || q.Level != i+1 || q.Item == "" {
			return fmt.Errorf("invalid apiary quest %q", q.ID)
		}
		used[q.ID] = true
	}
	return nil
}

func (f *fieldSession) apiaryJobs() homelandJobs {
	a := &f.apiary
	return homelandJobs{f: f, kind: "apiary", home: a.Home, host: a.Host, quests: a.Quests, task: f.apiaryTask, notes: f.apiaryNotes, detail: f.apiaryDetail}
}
func (f *fieldSession) apiaryPin(id string) bool { return f.apiaryJobs().canPin(id) }

func (f *fieldSession) apiaryState() apiaryView {
	v := apiaryView{Tasted: f.Marks["apiary_tasted"], Bland: f.Marks["apiary_bland"], Revived: f.Marks["apiary_revived"], Matched: f.Marks["apiary_matched"], Open: f.Marks["apiary_open"], Bees: f.Marks["apiary_bees"] > 0, Drink: f.done(f.apiary.Quests[2].ID)}
	v.Seconds = max(0, int(math.Ceil(f.Refill[f.apiary.Hunter]-f.Elapsed)))
	return v
}

func (f *fieldSession) apiarySweet() int { return int(uint64(f.Seed) % 3) }

func (f *fieldSession) apiaryTaste(i int) string {
	a := &f.apiary
	c := a.Cooks[i]
	j := f.Marks["jar:"+c.Site] - 1
	if j < 0 || j >= len(a.Hives) {
		return ""
	}
	line := c.Bland
	if j == f.apiarySweet() {
		line = c.Sweet
	}
	return fmt.Sprintf("%s · %s · %s", a.Hives[j].Label, f.place(c.Site).Name, line)
}

func (f *fieldSession) apiaryNotes(q *homelandJob) string {
	a := &f.apiary
	var lines []string
	for i, h := range a.Hives {
		switch {
		case q == &a.Quests[0]:
			if note := f.apiaryTaste(i); note != "" {
				lines = append(lines, note)
			}
		case f.Marks["apiary_bland"]&(1<<i) != 0:
			line := fmt.Sprintf("%s hive · %s", h.Label, h.Where)
			if q == &a.Quests[1] && f.Marks["apiary_revived"]&(1<<i) != 0 {
				line += " · " + h.Trace
			}
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (f *fieldSession) apiaryDew() bool {
	return f.Lineup[f.Leader] == f.apiary.Home || f.Studies != nil && f.hasProfession(f.apiary.Profession) || f.tradeXP(f.apiary.Profession) > 0
}

func (f *fieldSession) apiaryTasting(requested string) jobStep {
	a := &f.apiary
	if f.Marks["apiary_tasted"] == 7 {
		m := jobStep{jobPrompt: a.Mark, mode: "mark"}
		m.Site = a.Host
		m.Line += "\n" + f.apiaryNotes(&a.Quests[0])
		for i := range a.Hives {
			m.Choices = append(m.Choices, a.Hives[(i+1)%3].Label+" and "+a.Hives[(i+2)%3].Label)
		}
		m.Correct = f.apiarySweet()
		return m
	}
	for i, c := range a.Cooks {
		if f.Marks["jar:"+c.Site] != 0 || requested != "" && requested != c.Site {
			continue
		}
		m := jobStep{mode: "taste", index: i, anyChoice: true}
		m.Site, m.Task, m.Line = c.Site, c.Task, c.Line
		for j, h := range a.Hives {
			if f.Marks["apiary_given"]&(1<<j) == 0 {
				m.Choices = append(m.Choices, "Offer the "+h.Label+" jar")
				m.choices = append(m.choices, j)
			}
		}
		return m
	}
	return jobStep{}
}

func (f *fieldSession) apiaryPollen(v apiaryView, requested string) jobStep {
	a := &f.apiary
	taken := f.Marks["apiary_taken"]
	if taken != v.Bland {
		for i, h := range a.Hives {
			if v.Bland&(1<<i) == 0 || taken&(1<<i) != 0 || requested != "" && requested != h.Site {
				continue
			}
			m := jobStep{mode: "take", index: i, anyChoice: true}
			m.Site, m.Task, m.Line = h.Site, "Collect a flower at the "+h.Label+" hive · "+h.Where, h.Line
			m.Choices = []string{"Wrap it for the Rain Conservatory"}
			if f.apiaryDew() {
				m.Choices = append(m.Choices, "Revive it here with dew")
			}
			return m
		}
		return jobStep{}
	}
	if v.Revived != v.Bland {
		return jobStep{jobPrompt: a.Basin, mode: "soak"}
	}
	for i, h := range a.Hives {
		if v.Revived&(1<<i) != 0 && v.Matched&(1<<i) == 0 {
			m := jobStep{jobPrompt: a.Wall, mode: "match", index: i}
			m.Task = "Match the " + h.Label + " sample at the garden wall"
			m.Line = h.Trace + "\n" + m.Line
			return m
		}
	}
	return jobStep{}
}

func (f *fieldSession) apiaryRescue(v apiaryView, requested string) jobStep {
	a := &f.apiary
	if f.Marks["apiary_packed"] == 0 {
		return jobStep{jobPrompt: a.Pot, mode: "pack"}
	}
	if f.Marks["apiary_safe"] > 0 {
		return jobStep{jobPrompt: a.Bed, mode: "bed"}
	}
	if v.Open == v.Bland {
		return jobStep{jobPrompt: jobPrompt{Site: a.Pot.Site, Task: fmt.Sprintf("Defeat the silk hunter · %d s before it reseals the doors", v.Seconds)}, mode: "hunt"}
	}
	for i, h := range a.Hives {
		if v.Bland&(1<<i) == 0 || v.Open&(1<<i) != 0 || requested != "" && requested != h.Site {
			continue
		}
		m := jobStep{jobPrompt: h.Smoke, mode: "smoke", index: i}
		m.Site, m.Task = h.Site, "Smoke the "+h.Label+" hive · "+h.Where
		if v.Open != 0 {
			m.Line += fmt.Sprintf("\nOpening this door gives you %d seconds to defeat the silk hunter.", a.Window)
		}
		return m
	}
	return jobStep{}
}

func (f *fieldSession) apiaryTask(q *homelandJob, requested string) jobStep {
	a := &f.apiary
	v := f.apiaryState()
	switch q {
	case &a.Quests[0]:
		if v.Bland == 0 {
			return f.apiaryTasting(requested)
		}
	case &a.Quests[1]:
		if v.Matched != v.Bland {
			return f.apiaryPollen(v, requested)
		}
	case &a.Quests[2]:
		if !v.Bees {
			return f.apiaryRescue(v, requested)
		}
	}
	m := f.jobFinish(q, a.Host)
	if q.ID == "apiary_quiet" {
		m.Line += " " + f.secondToll.pier.bloom.Lead
	}
	return m
}
func (f *fieldSession) apiaryHosts(hosts map[string]string) { f.apiaryJobs().hosts(hosts) }
func (f *fieldSession) apiaryOption(site fieldSite) (option, bool) {
	return f.apiaryJobs().option(site)
}
func (f *fieldSession) visitApiary(site fieldSite) { f.apiaryJobs().visit(site) }
func (f *fieldSession) apiaryKeeperOffer(c *councilCard) {
	if c == nil || f.Marks["apiary_open"] == 0 {
		return
	}
	m := f.apiaryRescue(f.apiaryState(), f.detourHost)
	if m.mode != "smoke" || m.Site != f.detourHost {
		return
	}
	k := f.apiary.Keeper
	if f.Marks[apiaryNet] != 0 {
		c.Clue += "\n" + k.Ready
		return
	}
	s := f.readiness(f.ability(f.tacticSkill("mend")))
	if s.Owner != f.Leader || !s.Learned {
		return
	}
	c.Clue += "\n" + fmt.Sprintf(k.Offer, k.Seconds)
	if s.Locked || s.Remaining > 0 || f.channeling(s.Owner) {
		c.Clue += " " + s.Reason
		return
	}
	c.Replies = append(c.Replies, answer{
		ID:    "apiary:tend:" + m.Site + ":" + f.Lineup[s.Owner],
		Label: fmt.Sprintf("%s %s · %d mana · %g s cooldown", s.Name, k.Cast, s.Cost, s.Cooldown),
	})
}

func (f *fieldSession) apiaryTeaOffer(c *councilCard) {
	a := &f.apiary
	honey, water := a.Quests[0].Item, a.Quests[2].Item
	if f.count(honey) > 0 && f.count(water) > 0 {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("apiary:tea:brew:%d:%d:%d", f.count(honey), f.count(water), f.Marks[a.Tea.Item]), Label: a.Tea.Brew})
	} else {
		c.Clue += "\n" + a.Tea.Missing
	}
	if price := f.economy.Vendor[water]; price > 0 {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("apiary:tea:buy:%s:%d:%d", water, price, f.Gold), Label: fmt.Sprintf(a.Tea.Refill, price)})
	}
}

func (f *fieldSession) apiaryCard() *councilCard {
	c := f.apiaryJobs().card()
	f.apiaryKeeperOffer(c)
	if c != nil && f.detourHost == f.apiary.Host && f.done("apiary_quiet") {
		d := &f.secondToll.pier.bloom
		c.Question = d.Lead
		if f.done(d.Quest.ID) {
			plan := d.Plans[f.bloomPlan()]
			c.Quest, c.Question, c.Clue = d.Quest.Name, plan.News, plan.Coda
		}
		f.apiaryTeaOffer(c)
	}
	return c
}
func (f *fieldSession) apiaryReply(c *councilCard, action string) {
	if verb, ok := strings.CutPrefix(action, "reply:apiary:tea:"); ok {
		live := f.apiaryCard()
		if live == nil || !slices.ContainsFunc(live.Replies, func(r answer) bool { return action == "reply:"+r.ID }) {
			return
		}
		a := &f.apiary
		honey, water := a.Quests[0].Item, a.Quests[2].Item
		if strings.HasPrefix(verb, "buy:") {
			f.buyPierGood([]pierGood{{ID: water, Price: f.economy.Vendor[water]}}, verb)
			return
		}
		f.take(honey, 1)
		f.take(water, 1)
		f.give(a.Tea.Item, 1)
		f.detourHost = ""
		f.Progress.Message = a.Tea.Served
		return
	}
	if strings.HasPrefix(action, "reply:apiary:tend:") {
		live := f.apiaryCard()
		if live == nil || !slices.ContainsFunc(live.Replies, func(r answer) bool { return action == "reply:"+r.ID }) {
			return
		}
		s := f.readiness(f.ability(f.tacticSkill("mend")))
		f.spendMana(s.Owner, float64(s.Cost))
		f.startCooldown(s)
		f.questItem(apiaryNet, 1)
		f.Progress.Message = f.apiary.Keeper.Ready
		return
	}
	f.apiaryJobs().reply(c, action, f.advanceApiary)
}

func (f *fieldSession) advanceApiary(m jobStep, chosen int) string {
	switch m.mode {
	case "taste":
		jar := m.choices[chosen]
		f.questItem("jar:"+m.Site, jar+1)
		f.questItem("apiary_tasted", 1<<m.index)
		f.questItem("apiary_given", 1<<jar)
		return f.apiaryTaste(m.index) + " · "
	case "mark":
		f.questItem("apiary_bland", 7^(1<<chosen))
	case "take":
		f.questItem("apiary_taken", 1<<m.index)
		if chosen == 1 {
			f.questItem("apiary_revived", 1<<m.index)
		}
	case "soak":
		f.questItem("apiary_revived", f.Marks["apiary_bland"]&^f.Marks["apiary_revived"])
	case "match":
		f.questItem("apiary_matched", 1<<m.index)
	case "pack":
		f.questItem("apiary_packed", 1)
	case "smoke":
		f.questItem("apiary_open", 1<<m.index)
		if f.Marks["apiary_open"] == f.Marks["apiary_bland"] {
			f.Refill[f.apiary.Hunter] = f.Elapsed + float64(f.apiary.Window)
			f.revivePatrol(f.apiary.Hunter)
			if f.Marks[apiaryNet] > 0 {
				delete(f.Marks, apiaryNet)
				if e := f.foe(f.apiary.Hunter); e != nil {
					e.Stun = float64(f.apiary.Keeper.Seconds)
					e.Status = "Stunned"
				}
			}
		}
	case "bed":
		f.questItem("apiary_bees", 1)
	}
	return ""
}

func (f *fieldSession) holdSilkHunter(e *foeState) bool {
	if e.ID != f.apiary.Hunter {
		return false
	}
	if until := f.Refill[e.ID]; until > 0 {
		if until <= f.Elapsed {
			delete(f.Refill, e.ID)
			delete(f.Marks, "apiary_open")
			if f.Target == e.ID {
				f.Target = ""
			}
			if f.errandID() == f.apiary.Home {
				f.Progress.Message = f.apiary.Reseal
			}
			f.dirty = true
		} else if f.errandID() == f.apiary.Home {
			return false
		}
	}
	if e.HP > 0 || e.Chasing {
		e.disengage()
		e.HP = 0
		e.Returning = false
		e.Status = ""
	}
	return true
}

func (f *fieldSession) prepareSilkHunter() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != f.apiary.Hunter {
			continue
		}
		if !f.holdSilkHunter(e) && e.HP == 0 {
			f.revivePatrol(e.ID)
		}
		return
	}
}

func (f *fieldSession) apiaryKill(e *foeState) {
	if e.ID != f.apiary.Hunter || f.Refill[e.ID] == 0 || f.errandID() != f.apiary.Home {
		return
	}
	delete(f.Refill, e.ID)
	f.questItem("apiary_safe", 1)
	f.Progress.Message = f.apiary.Bed.Task
}

func (f *fieldSession) apiaryDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "taste":
		row.Progress = fmt.Sprintf("%d / 3 cooks", bits.OnesCount(uint(f.Marks["apiary_tasted"])))
	case "take":
		row.Progress = fmt.Sprintf("%d / 2 samples", bits.OnesCount(uint(f.Marks["apiary_taken"])))
	case "match":
		row.Progress = fmt.Sprintf("%d / 2 flowers", bits.OnesCount(uint(f.Marks["apiary_matched"])))
	case "smoke":
		row.Progress = fmt.Sprintf("%d / 2 doors", bits.OnesCount(uint(f.Marks["apiary_open"])))
	case "hunt":
		row.Progress = "Doors open"
		row.Action = "engage:" + f.apiary.Hunter
	}
}
func (f *fieldSession) pendingApiary(home string) *journalEntry { return f.apiaryJobs().pending(home) }

func (f *fieldSession) apiaryFrame(frame *fieldFrame) {
	if f.errandID() != f.apiary.Home {
		return
	}
	v := f.apiaryState()
	frame.Apiary = &v
	f.apiaryJobs().appendRows(frame)
}
