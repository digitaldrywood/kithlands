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

type roostBasket struct {
	Site, Label, Where, Line string
	Load, Tare               int
}
type roostDef struct {
	Home                                                 string `json:"cliff_market"`
	Host, Profession, Light, Late, Wrong, Compare, Hint  string
	Window                                               int
	Baskets                                              []roostBasket
	Quests                                               []homelandJob
	Clappers                                             []string
	Ballast, Glass, Sight, Wheel, Wax, Bait, Hang, Latch jobPrompt
	Stall                                                struct{ Site, Item, Line string }
}
type roostView struct {
	Weighed  int     `json:"weighed"`
	Opened   string  `json:"opened"`
	Spotted  bool    `json:"spotted"`
	Imprint  bool    `json:"imprint"`
	Hung     bool    `json:"hung"`
	Side     string  `json:"side"`
	Window   int     `json:"window"`
	Seconds  float64 `json:"seconds"`
	Driven   int     `json:"driven"`
	Latched  bool    `json:"latched"`
	Reopened bool    `json:"reopened"`
}

func (f *fieldSession) initRoost(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_roost.json"))
	if err != nil {
		return err
	}
	d := &f.roost
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"cliff_market", data}); err != nil {
		return err
	}
	ok := func(id string) bool { return strings.HasPrefix(id, "roost_") && f.place(id).Kind == "roost" }
	if f.story(d.Home).ID == "" || !ok(d.Host) || d.Profession == "" || len(d.Quests) != 3 || len(d.Baskets) != 3 || len(d.Clappers) != 2 || d.Window < 6 || d.Compare == "" || d.Hint == "" || d.Light == "" || d.Late == "" || d.Wrong == "" || !d.Ballast.valid() || d.Stall.Site != d.Bait.Site || d.Stall.Item == "" || d.Stall.Line == "" {
		return fmt.Errorf("invalid cliff market %q", d.Home)
	}
	seen := map[string]bool{d.Host: true}
	for i, b := range d.Baskets {
		q := d.Quests[i]
		if !q.valid("roost") || q.Level != i+1 || seen[q.ID] || !ok(b.Site) || seen[b.Site] || b.Label == "" || b.Where == "" || b.Line == "" || b.Load <= 0 || b.Tare <= 0 {
			return fmt.Errorf("invalid freight basket %q", b.Site)
		}
		seen[b.Site], seen[q.ID] = true, true
	}
	for _, p := range []jobPrompt{d.Glass, d.Sight, d.Wheel, d.Wax, d.Bait, d.Hang, d.Latch} {
		if !ok(p.Site) || !p.valid() || p.Task == "" {
			return fmt.Errorf("invalid roost stop %q", p.Site)
		}
	}
	for _, id := range d.Clappers {
		if !ok(id) || seen[id] {
			return fmt.Errorf("invalid market clapper %q", id)
		}
		seen[id] = true
	}
	return nil
}

func (f *fieldSession) roostJobs() homelandJobs {
	d := &f.roost
	return homelandJobs{f: f, kind: "roost", home: d.Home, host: d.Host, quests: d.Quests, task: f.roostTask, notes: f.roostNotes, detail: f.roostDetail}
}

func (f *fieldSession) roostPin(id string) bool                { return f.roostJobs().canPin(id) }
func (f *fieldSession) roostHosts(hosts map[string]string)     { f.roostJobs().hosts(hosts) }
func (f *fieldSession) pendingRoost(home string) *journalEntry { return f.roostJobs().pending(home) }
func (f *fieldSession) roostFrame(frame *fieldFrame) {
	if f.errandID() != f.roost.Home {
		return
	}
	v := f.roostState()
	frame.Roost = &v
	f.roostJobs().appendRows(frame)
}

func (f *fieldSession) roostIndex() int { return int(uint64(f.Seed) % 3) }

func (f *fieldSession) roostState() roostView {
	d := &f.roost
	v := roostView{Weighed: f.Marks["roost_weighed"], Spotted: f.Marks["roost_spotted"] > 0, Imprint: f.Marks["roost_imprint"] > 0, Driven: f.Marks["roost_driven"], Latched: f.Marks["roost_latched"] > 0, Reopened: f.done(d.Quests[2].ID)}
	if f.Marks["roost_ballast"] > 0 {
		v.Opened = d.Baskets[f.roostIndex()].Site
	}
	v.Window = d.Window
	v.Seconds = math.Max(0, f.Refill[d.Hang.Site]-f.Elapsed)
	if v.Seconds > 0 {
		side := (int(uint64(f.Seed)%2) + v.Driven) % 2
		v.Side = strings.TrimPrefix(d.Clappers[side], "roost_")
	}
	v.Hung = v.Seconds > 0 || v.Driven == 2 && !v.Latched
	return v
}

func (f *fieldSession) roostReading(i int) string {
	b := f.roost.Baskets[i]
	manifest := b.Load + b.Tare
	actual := manifest
	if i == f.roostIndex() {
		actual += 3
	}
	return fmt.Sprintf("%s · manifest %d lb · scale %d lb", b.Label, manifest, actual)
}

func (f *fieldSession) roostNotes(q *homelandJob) string {
	d := &f.roost
	if q == &d.Quests[0] {
		var lines []string
		for i := range d.Baskets {
			if f.Marks["roost_weighed"]&(1<<i) != 0 {
				lines = append(lines, f.roostReading(i))
			}
		}
		return strings.Join(lines, "\n")
	}
	if q == &d.Quests[2] {
		return d.Quests[1].Finish
	}
	return ""
}

func (f *fieldSession) roostScale(v roostView, requested string) jobStep {
	d := &f.roost
	if v.Weighed == 7 {
		i := f.roostIndex()
		if requested != "" {
			i = slices.IndexFunc(d.Baskets, func(b roostBasket) bool { return b.Site == requested })
			if i < 0 {
				return jobStep{}
			}
		}
		if f.Marks["roost_identified"] == 0 {
			if requested == "" {
				i = len(d.Baskets) / 2
			}
			m := jobStep{mode: "compare", index: i}
			m.Site, m.Task, m.Hint = d.Baskets[i].Site, d.Compare, d.Hint
			m.Line, m.Correct = f.roostNotes(&d.Quests[0]), f.roostIndex()
			for _, b := range d.Baskets {
				m.Choices = append(m.Choices, b.Label)
			}
			return m
		}
		m := jobStep{jobPrompt: d.Ballast, mode: "open", index: i}
		m.Site = d.Baskets[i].Site
		if i != f.roostIndex() {
			m.Line, m.Choices = f.roostReading(i)+"\n"+d.Light, nil
		}
		return m
	}
	for i, b := range d.Baskets {
		if v.Weighed&(1<<i) != 0 || requested != "" && requested != b.Site {
			continue
		}
		m := jobStep{mode: "weigh", index: i}
		m.Site, m.Task = b.Site, "Weigh "+b.Label+" · "+b.Where
		m.Line = fmt.Sprintf("%s\nDeclared goods %d lb · empty basket %d lb. Where should the beam balance?", b.Line, b.Load, b.Tare)
		m.Hint = "Add the declared load and the empty basket before setting the brass slider."
		m.Correct = (f.roostIndex() + i) % 3
		weights := [3]int{b.Load, b.Load + b.Tare - 1, b.Load + b.Tare}
		weights[m.Correct], weights[2] = weights[2], weights[m.Correct]
		for _, w := range weights {
			m.Choices = append(m.Choices, fmt.Sprintf("Set the slider to %d lb", w))
		}
		return m
	}
	return jobStep{}
}

func (f *fieldSession) roostSight() bool {
	d := &f.roost
	return f.hero(f.Lineup[f.Leader]).Passive.Profession == d.Profession || f.Studies != nil && f.secondarySkill(d.Profession) > 0 || f.tradeXP(d.Profession) > 0
}

func (f *fieldSession) roostTask(q *homelandJob, requested string) jobStep {
	d := &f.roost
	v := f.roostState()
	switch q {
	case &d.Quests[0]:
		if v.Opened == "" {
			return f.roostScale(v, requested)
		}
	case &d.Quests[1]:
		if !v.Spotted {
			if requested != d.Glass.Site && f.roostSight() {
				return jobStep{jobPrompt: d.Sight, mode: "sight"}
			}
			return jobStep{jobPrompt: d.Glass, mode: "sight"}
		}
		if f.Marks["roost_weight"] == 0 {
			return jobStep{jobPrompt: d.Wheel, mode: "weight"}
		}
		if !v.Imprint {
			return jobStep{jobPrompt: d.Wax, mode: "wax"}
		}
	case &d.Quests[2]:
		if f.Marks["roost_bait"] == 0 {
			return jobStep{jobPrompt: d.Bait, mode: "bait"}
		}
		if v.Driven < 2 {
			if v.Side == "" {
				m := jobStep{jobPrompt: d.Hang, mode: "hang", index: v.Driven}
				m.Line += fmt.Sprintf("\nYou have %d seconds for each approach.", d.Window)
				return m
			}
			m := jobStep{mode: "ring", index: v.Driven}
			m.Site = "roost_" + v.Side
			if slices.Contains(d.Clappers, requested) {
				m.Site = requested
			}
			m.Task = fmt.Sprintf("Ring the %s clapper · %d s", v.Side, int(math.Ceil(v.Seconds)))
			return m
		}
		if !v.Latched {
			return jobStep{jobPrompt: d.Latch, mode: "latch"}
		}
	}
	m := f.jobFinish(q, d.Host)
	if q == &d.Quests[2] && !f.done(f.secondToll.pier.counterfoil.Quest.ID) {
		m.Line += " " + f.secondToll.pier.counterfoil.Lead
	}
	return m
}

func (f *fieldSession) roostDetail(row *journalEntry, m jobStep) {
	switch m.mode {
	case "weigh":
		row.Progress = fmt.Sprintf("%d / 3 baskets", bits.OnesCount(uint(f.Marks["roost_weighed"])))
	case "compare", "open":
		row.Progress = "Weighed"
	case "ring", "hang":
		row.Progress = fmt.Sprintf("%d / 2 martens", m.index)
	}
}

func (f *fieldSession) advanceRoost(m jobStep, _ int) string {
	switch m.mode {
	case "weigh":
		f.questItem("roost_weighed", 1<<m.index)
		return f.roostReading(m.index) + " · "
	case "compare":
		f.questItem("roost_identified", 1)
	case "open":
		f.questItem("roost_ballast", 1)
	case "sight":
		f.questItem("roost_spotted", 1)
	case "weight":
		f.questItem("roost_weight", 1)
	case "wax":
		f.questItem("roost_imprint", 1)
	case "bait":
		f.questItem("roost_bait", 1)
	case "hang":
		f.Refill[m.Site] = f.Elapsed + float64(f.roost.Window)
		f.dirty = true
	case "latch":
		f.questItem("roost_latched", 1)
	}
	return ""
}

func (f *fieldSession) advanceMartens() {
	d := &f.roost
	if until := f.Refill[d.Hang.Site]; until > 0 && until <= f.Elapsed {
		delete(f.Refill, d.Hang.Site)
		if f.errandID() == d.Home {
			f.Progress.Message = d.Late
		}
		f.dirty = true
	}
}

func (f *fieldSession) roostShop(id string) bool {
	d := &f.roost
	return id == d.Stall.Site && f.errandID() == d.Home && f.done(d.Quests[2].ID)
}

func (f *fieldSession) roostOption(site fieldSite) (option, bool) {
	if f.roostShop(site.ID) {
		return option{ID: site.ID, Label: "Shop · " + site.Name}, true
	}
	return f.roostJobs().option(site)
}

func (f *fieldSession) visitRoost(site fieldSite) {
	if f.inBattle() || !f.near(site) || f.errandID() != f.roost.Home {
		return
	}
	d := &f.roost
	if slices.Contains(d.Clappers, site.ID) {
		v := f.roostState()
		if v.Side == "" {
			return
		}
		f.events = append(f.events, fieldEvent{Kind: "market_bell", Target: site.ID, X: site.X, Z: site.Z})
		delete(f.Refill, d.Hang.Site)
		f.dirty = true
		if site.ID != "roost_"+v.Side {
			f.Progress.Message = d.Wrong
			return
		}
		f.questItem("roost_driven", 1)
		if v.Driven == 0 {
			f.Refill[d.Hang.Site] = f.Elapsed + float64(d.Window)
		}
		f.Progress.Message = f.roostTask(&d.Quests[2], "").Task
		return
	}
	if f.roostShop(site.ID) {
		f.detourHost = site.ID
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
		return
	}
	f.roostJobs().visit(site)
}

func (f *fieldSession) roostStock() []roostLot {
	id := f.roost.Stall.Item
	stock := []roostLot{{Item: id, Count: 1, Price: f.economy.Vendor[id]}}
	if rate := f.Marks["lift_tariff"]; rate > 0 && rate <= len(f.lift.Deals) && f.done(f.lift.Quests[2].ID) {
		stock = append(stock, f.lift.Deals[rate-1])
	}
	return stock
}

func (lot roostLot) quote(f *fieldSession) string {
	return fmt.Sprintf("roost:buy:%s:%d:%d:%d:%d", lot.Item, lot.Count, lot.Price, f.Gold, f.count(lot.Item))
}

func (f *fieldSession) roostCard() *councilCard {
	if !f.roostShop(f.detourHost) {
		return f.roostJobs().card()
	}
	site := f.place(f.detourHost)
	if f.inBattle() || !f.near(site) {
		return nil
	}
	c := &councilCard{Name: site.Name, HeroID: f.roost.Home, Quest: site.Name, Clue: f.roost.Stall.Line, Question: fmt.Sprintf("You have %d gold", f.Gold), Replies: []answer{}}
	for _, lot := range f.roostStock() {
		label := lot.label(f)
		if lot.Price > 0 && f.Gold >= lot.Price {
			c.Replies = append(c.Replies, answer{ID: lot.quote(f), Label: "Buy " + label})
		} else {
			c.Clue += "\n" + label + " · Not enough gold"
		}
	}
	return c
}

func (f *fieldSession) roostReply(c *councilCard, action string) {
	if !f.roostShop(f.detourHost) {
		f.roostJobs().reply(c, action, f.advanceRoost)
		return
	}
	if c == nil || f.inBattle() || !f.near(f.place(f.detourHost)) {
		return
	}
	for _, lot := range f.roostStock() {
		if lot.Price <= 0 || f.Gold < lot.Price || action != "reply:"+lot.quote(f) {
			continue
		}
		f.Gold -= lot.Price
		f.give(lot.Item, lot.Count)
		f.Progress.Message = fmt.Sprintf("%s ×%d · −%d gold", f.material(lot.Item).Name, lot.Count, lot.Price)
		f.detourHost = ""
		return
	}
}
