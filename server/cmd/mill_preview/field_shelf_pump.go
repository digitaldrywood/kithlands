package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	shelfPump = "shelf_pump"
	pumpAlarm = "shelf:pump_alarm"
	pumpSide  = "shelf:pump_side"
	pumpGuard = "shelf_shellback"
)

type shelfPumpDef struct {
	Quest                                      questDef
	Branches, Valves                           [2]riverStep
	Intake, Junction                           riverStep
	Families, Prime, Paid, Benefits, Materials [2]string
	Short, Danger, Draw, Fill                  string
	Water                                      pierGood
}

func (f *fieldSession) checkShelfPump() error {
	d := &f.secondToll.shelf.Pump
	q := d.Quest
	if q.ID != shelfPump || q.Level != 20 || q.Gold != 0 || q.XP != 0 || f.place(q.NPC).Kind != "npc" || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.Benefit, d.Short, d.Danger, d.Draw, d.Fill}, "") {
		return fmt.Errorf("invalid Shelf pump job")
	}
	for i, s := range []riverStep{d.Branches[0], d.Branches[1], d.Valves[0], d.Valves[1], d.Intake, d.Junction} {
		site := f.place(s.Site)
		choices := 2
		if i < 2 {
			choices = 1
		}
		if site.Kind != "toll" || !strings.HasPrefix(site.ID, shelfPrefix) || !f.inShelf(site.point) || s.Task == "" || s.Line == "" || slices.Contains(s.Choices, "") || len(s.Choices) != choices || s.Correct < 0 || s.Correct >= len(s.Choices) {
			return fmt.Errorf("invalid pump stop %s", s.Site)
		}
	}
	for i, s := range d.Valves {
		if s.Site != d.Intake.Site || f.material(d.Materials[i]).ID == "" || slices.Contains([]string{s.Retry, d.Families[i], d.Prime[i], d.Paid[i], d.Benefits[i]}, "") {
			return fmt.Errorf("bad pump option %d", i)
		}
	}
	if d.Water.ID != "water" || d.Water.Price <= f.material(d.Water.ID).Value || d.Water.Price != f.economy.Vendor[d.Water.ID] || d.Materials[0] == d.Materials[1] || d.Branches[0].Site == d.Branches[1].Site {
		return fmt.Errorf("invalid pump supplies")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == pumpGuard && p.Level == q.Level && p.dist(f.place(d.Intake.Site).point) < 3 && p.Trap != nil && p.Trap.CounterOnBrace && p.Trap.CounterThreats == 2
	}) {
		return fmt.Errorf("missing intake guard")
	}
	return nil
}

func (f *fieldSession) pumpStep(n int) riverStep {
	d := &f.secondToll.shelf.Pump
	switch n {
	case 0:
		return d.Branches[1-f.shoalIndex(shelfNight)]
	case 1:
		return d.Valves[f.shoalIndex(shelfRope)]
	case 2:
		s := d.Intake
		if f.Marks[pumpAlarm] > 0 {
			s.Task = d.Danger
		}
		return s
	case 3:
		s := d.Junction
		s.Line = d.Families[f.shoalIndex(shelfNight)] + " " + s.Line
		return s
	default:
		k := f.shoalIndex(pumpSide)
		return riverStep{Site: d.Branches[k].Site, Task: d.Prime[k], Line: d.Benefits[k], Choices: []string{d.Draw}}
	}
}

func (f *fieldSession) pumpBook(book []questDef) []questDef {
	d := &f.secondToll.shelf.Pump
	q := d.Quest
	if q.ID == "" || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.Description += " " + d.Families[f.shoalIndex(shelfNight)]
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		k := f.shoalIndex(pumpSide)
		q.To, q.Objective, q.ReadyLine, q.Coda, q.Benefit = q.NPC, q.ReturnNote, d.Paid[k], d.Paid[k], d.Benefits[k]
	} else {
		s := f.pumpStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) pumpStock() bool {
	claims := f.ingredientClaims()
	for _, m := range f.secondToll.shelf.Pump.Materials {
		if f.count(m) <= claims.needed(m) {
			return false
		}
	}
	return true
}

func (f *fieldSession) pumpCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shelf.Pump
	if f.done(shelfPump) {
		k := f.shoalIndex(pumpSide)
		if site != d.Branches[k].Site {
			return false
		}
		c.Clue = d.Benefits[k]
		add(fmt.Sprintf("pump:buy:%s:%d:%d", d.Water.ID, d.Water.Price, f.Gold), fmt.Sprintf(d.Fill, d.Water.Price))
		return true
	}
	if f.Marks["accepted:"+shelfPump] == 0 {
		return false
	}
	n := f.progress(d.Quest)
	if n >= d.Quest.Goal {
		return false
	}
	s := f.pumpStep(n)
	if site != s.Site {
		return false
	}
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	if n == 1 && f.Marks["retry:"+shelfPump] != 0 {
		c.Question = s.Retry
	}
	if n == 2 {
		if f.Marks[pumpAlarm] != 0 {
			c.Clue = ""
			add("leave", f.secondToll.shelf.Leave)
			return true
		}
		if !f.pumpStock() {
			s.Choices = s.Choices[:1]
			c.Clue = d.Short
		}
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("pump:%d:%d", n, k), label)
	}
	return true
}

func (f *fieldSession) pumpReply(verb string) {
	d := &f.secondToll.shelf.Pump
	if strings.HasPrefix(verb, "pump:buy:") {
		f.buyPierGood([]pierGood{d.Water}, strings.TrimPrefix(verb, "pump:"))
		return
	}
	n := f.progress(d.Quest)
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch n {
	case 1:
		if s := f.pumpStep(n); s.Correct != k {
			f.Marks["retry:"+shelfPump] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			return
		}
		delete(f.Marks, "retry:"+shelfPump)
	case 2:
		if k == 0 {
			f.questItem(pumpAlarm, 1)
			f.revivePatrol(pumpGuard)
			f.Progress.Message = d.Danger
			return
		}
		if !f.pumpStock() {
			return
		}
		for _, m := range d.Materials {
			f.take(m, 1)
		}
	case 3:
		f.Marks[pumpSide] = k + 1
	}
	f.advancePump(n)
}

func (f *fieldSession) advancePump(n int) {
	q := f.secondToll.shelf.Pump.Quest
	if f.done(shelfPump) || f.Marks["accepted:"+shelfPump] == 0 || f.progress(q) != n {
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.pumpStep(n + 1).Task
	}
}

func (f *fieldSession) holdPump() {
	if f.Marks[pumpAlarm] != 0 {
		delete(f.Marks, pumpAlarm)
		f.prepareSaltCeasefire()
		f.dirty = true
	}
}
