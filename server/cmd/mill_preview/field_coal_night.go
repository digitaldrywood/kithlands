package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	nightQuest = "coal_night"
	nightEvent = "night:stage"
	nightTools = "night:wedges"
	nightAid   = "night:kits"
	nightWave  = "night:attack"
	nightQueue = "night:waiting"
	nightTreat = "night:aid"
	nightEnd   = "night:crew"
)

type nightStage struct {
	Site, Task, Clue, Item, Offer string
	Foes                          []string
}
type nightRun struct {
	Root                                                                              nightRoot
	Quest                                                                             questDef
	Slot, Lead, Brief, Start, Load, Plan, Iron, Wedge, Short, Medicine                string
	Paused, Release, Drive, Fight, Hold, Split, Triage, Empty, Away, Busy, Lost, Rest string
	Assign, Decision, Arrival                                                         string
	Who                                                                               []string
	Stages                                                                            []nightStage
	Ends                                                                              []struct{ Label, Coda, Order string }
	Ore                                                                               struct {
		Price, Units int
		Silver, Poor string
	}
	Charges, Percent int
	open             bool
	cart             point
}
type nightView struct {
	point
	Stage int `json:"stage"`
}

func (f *fieldSession) initNightRun(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_night.json"))
	if err != nil {
		return err
	}
	var d nightRun
	if err = json.Unmarshal(b, &d); err != nil {
		return err
	}
	q := &d.Quest
	if q.ID != nightQuest || q.Level != 20 || q.Quality != 3 || q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || d.Slot != "wrists" || d.Charges != 2 || d.Percent <= 0 || d.Percent > 100 || len(d.Stages) != 3 || len(d.Ends) != 2 || len(d.Who) != 2 || slices.Contains(d.Who, "") {
		return fmt.Errorf("invalid night car contract")
	}
	q.After, q.Event, q.Goal = "coal_roof", nightEvent, len(d.Stages)+2
	q.To, q.Objective = d.Stages[0].Site, d.Start
	f.secondToll.coal.Night = &d
	return f.mergeRealms(realmLayer{"night_car", b})
}

func (f *fieldSession) checkNightRun() error {
	d := f.secondToll.coal.Night
	if d == nil {
		return nil
	}
	q := d.Quest
	if old := f.economy.Drops.QuestSlots[q.ID]; old != "" && old != d.Slot {
		return fmt.Errorf("duplicate night fitting")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	if f.place(q.NPC).Kind != "npc" || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReadyLine, q.ReturnNote, d.Lead, d.Brief, d.Start, d.Load, d.Plan, d.Wedge, d.Short, d.Medicine, d.Paused, d.Release, d.Drive, d.Fight, d.Hold, d.Split, d.Triage, d.Empty, d.Away, d.Busy, d.Lost, d.Rest, d.Assign, d.Decision, d.Arrival, d.Ore.Poor}, "") {
		return fmt.Errorf("missing night instructions")
	}
	if err := f.checkNightRoot(d.Root); err != nil {
		return err
	}
	if d.Ore.Units <= 0 || f.material(d.Iron).ID == "" || f.material(d.Ore.Silver).ID == "" || d.Ore.Price <= d.Ore.Units*f.material(d.Iron).Value+f.material(d.Ore.Silver).Value {
		return fmt.Errorf("invalid night crew order")
	}
	for _, e := range d.Ends {
		if e.Label == "" || e.Coda == "" || e.Order == "" {
			return fmt.Errorf("missing night crew settlement")
		}
	}
	seen := map[string]bool{}
	for i, s := range d.Stages {
		if s.Site != f.secondToll.coal.ShiftLine.Stops[4-i].Site || len(s.Foes) != 3 || s.Task == "" || s.Clue == "" || s.Offer == "" || f.material(s.Item).ID == "" {
			return fmt.Errorf("invalid night stage %d", i)
		}
		at := f.place(s.Site).point
		for _, id := range s.Foes {
			if seen[id] || !strings.HasPrefix(id, "night_") || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
				return p.ID == id && p.Level == q.Level && p.Opener != nil && at.dist(p.point) < musterRadius && f.mesh.clear(at, p.point)
			}) {
				return fmt.Errorf("invalid night guard %s", id)
			}
			seen[id] = true
		}
	}
	return nil
}

func (f *fieldSession) nightRolling() bool {
	n := f.Marks[nightEvent]
	return n > 0 && n <= 4 && f.secondToll.coal.Night != nil
}

func (f *fieldSession) nightBattle() *nightStage {
	if !f.nightRolling() {
		return nil
	}
	d := f.secondToll.coal.Night
	n := f.Marks[nightEvent]
	if n > len(d.Stages) {
		return nil
	}
	return &d.Stages[n-1]
}

func (f *fieldSession) nightBook(book []questDef) []questDef {
	d := f.secondToll.coal.Night
	if d == nil || !f.done(d.Quest.After) || f.Marks[shiftPaid] == 0 {
		return book
	}
	q := d.Quest
	if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.Description += " " + d.Who[f.shoalIndex(choirRoof)] + " " + d.Brief
	switch {
	case f.done(q.ID) || f.progress(q) >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Ends[f.shoalIndex(nightEnd)].Coda
		if cut := f.Marks[nightSprig]; cut >= 1 && cut <= len(d.Root.Return) {
			q.Coda += " " + d.Root.Return[cut-1]
		}
		q.ReadyLine += " " + q.Coda
	case f.Marks[nightEvent] == 0 && f.Marks[nightSprig] == 0:
		q.Description += " " + d.Root.Lead
	case f.Marks[nightEvent] == 4:
		q.To, q.Objective = coalScales, d.Assign
	case f.nightRolling():
		s := f.nightBattle()
		q.To, q.Objective = s.Site, s.Task
		if f.Marks[nightWave] > 0 {
			q.Objective = d.Hold
		} else if f.Marks[nightQueue] > 0 {
			q.Objective = d.Paused
		}
	}
	return append(book, q)
}

func (f *fieldSession) nightSite() string {
	d := f.secondToll.coal.Night
	if d == nil || f.Marks[shiftPaid] == 0 || !f.done(d.Quest.After) || f.done(nightQuest) || f.Marks["accepted:"+nightQuest] == 0 {
		return ""
	}
	switch n := f.Marks[nightEvent]; {
	case n == 0:
		return d.Stages[0].Site
	case n > 0 && n <= len(d.Stages):
		return d.Stages[n-1].Site
	case n == 4:
		return coalScales
	}
	return ""
}

func (f *fieldSession) nightSpare(id string) bool {
	return f.count(id) > 0 && f.count(id) > f.ingredientClaims().needed(id)
}

func (f *fieldSession) coalWorkCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.coal.Night
	if d == nil || !f.done("coal_roof") || f.Marks[shiftPaid] == 0 {
		return f.shiftCardAt(site, c, add)
	}
	if site.ID == f.nightSite() && d.open && f.detourHost == site.ID {
		c.Quest = d.Quest.Name
		switch f.Marks[nightEvent] {
		case 0:
			c.Question, c.Clue = d.Load, fmt.Sprintf(d.Plan, d.Percent)
			if f.nightRootCard(c, add) {
				return c
			}
			if f.nightSpare(d.Iron) {
				add("night:iron", d.Wedge)
			} else {
				c.Clue += " " + d.Short
			}
			add("night:aid", d.Medicine)
			add("leave", f.secondToll.coal.Leave)
		case 4:
			c.Question, c.Clue = d.Decision, d.Arrival
			for i, e := range d.Ends {
				add(fmt.Sprintf("night:end%d", i+1), e.Label)
			}
		default:
			s := f.nightBattle()
			if f.Marks[nightQueue] > 0 {
				c.Question, c.Clue = d.Paused, s.Clue+" "+d.Hold
				if f.Marks[nightQueue] == 1 {
					c.Clue = d.Root.Gate + " " + d.Hold
				}
				add("night:release", d.Release)
				if f.Marks[nightQueue] == 4 && f.nightSpare(s.Item) {
					add("night:divert", s.Offer)
				}
				add("night:away", d.Away)
				return c
			}
			c.Question, c.Clue = s.Task, s.Clue+" "+d.Hold
			if f.canSmokeBowl() {
				c.Clue = d.Root.Packed + " " + d.Hold
				add("night:smoke", d.Root.Light)
			}
			if n := f.Marks[nightTools]; n > 0 {
				add("night:split", fmt.Sprintf(d.Split, n))
			} else if n := f.Marks[nightAid]; n > 0 {
				add("night:kit", fmt.Sprintf(d.Triage, n))
			} else {
				c.Clue += " " + d.Empty
			}
			if f.nightSpare(s.Item) {
				add("night:lure", s.Offer)
			}
			add("night:pack", d.Fight)
			add("night:away", d.Away)
		}
		return c
	}
	base := f.shiftCardAt(site, c, add)
	if base == nil || !slices.Contains(f.shiftStops(), site.ID) {
		return base
	}
	started := f.Marks["accepted:"+nightQuest] > 0
	switch {
	case !started && site.ID == coalHome:
		c.Clue += " " + d.Lead
	case site.ID == f.nightSite():
		label := d.Drive
		if f.Marks[nightEvent] == 0 {
			label = d.Load
		}
		if f.Marks[nightEvent] == 4 {
			label = d.Decision
		}
		add("night:open", label)
		last := len(c.Replies) - 1
		a := c.Replies[last]
		copy(c.Replies[1:], c.Replies[:last])
		c.Replies[0] = a
	case f.nightRolling():
		add("night:away", d.Away)
	case f.done(nightQuest):
		switch f.Marks[nightEnd] {
		case 1:
			add("night:rest", d.Ends[0].Order)
		case 2:
			if site.ID == coalScales {
				if f.Gold >= d.Ore.Price {
					add("night:ore", d.Ends[1].Order)
				} else {
					c.Clue += " " + d.Ore.Poor
				}
			}
		}
	}
	return c
}

func (f *fieldSession) nightReply(site, verb string) {
	d := f.secondToll.coal.Night
	if d == nil || !f.near(f.place(site)) || f.inBattle() || !slices.Contains(f.shiftStops(), site) || !f.done("coal_roof") {
		return
	}
	if f.done(nightQuest) {
		switch {
		case verb == "rest" && f.Marks[nightEnd] == 1:
			f.restAtBench()
		case verb == "ore" && site == coalScales && f.Marks[nightEnd] == 2 && f.Gold >= d.Ore.Price:
			f.Gold -= d.Ore.Price
			f.setCount(d.Iron, f.count(d.Iron)+d.Ore.Units)
			f.setCount(d.Ore.Silver, f.count(d.Ore.Silver)+1)
			f.Progress.Message = d.Ends[1].Order
			f.chestReceipt(f.place(site), f.Progress.Message)
			f.dirty = true
		}
		return
	}
	if verb == "away" && f.nightRolling() {
		f.abortNight()
		return
	}
	if site != f.nightSite() {
		return
	}
	if verb == "open" {
		d.Root.step = 0
		d.open = true
		f.detourHost = site
		return
	}
	if !d.open {
		return
	}
	d.open = false
	switch f.Marks[nightEvent] {
	case 0:
		if f.nightRootReply(verb) {
			return
		}
		if verb == "iron" && f.nightSpare(d.Iron) && f.take(d.Iron, 1) {
			f.Marks[nightTools] = d.Charges
		} else if verb == "aid" {
			f.Marks[nightAid] = d.Charges
		} else {
			return
		}
		f.rider = ""
		d.cart = f.place(site).point
		f.questItem(nightEvent, 1)
		f.detourHost = site
		d.open = true
		f.Progress.Message = d.Stages[0].Task
	case 4:
		if verb != "end1" && verb != "end2" {
			return
		}
		k := 1
		if verb == "end2" {
			k = 2
		}
		f.clearNightLoad()
		f.Marks[nightEnd] = k
		f.questItem(nightEvent, 1)
		f.Progress.Message = d.Quest.ReturnNote
	default:
		f.startNightFight(verb)
	}
	f.dirty = true
}
