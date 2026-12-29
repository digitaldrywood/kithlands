package main

import (
	"fmt"
	"slices"
)

const (
	quenchPail = "quench:pail"
	quenchJug  = "quench:jug"
	quenchWard = "quench:ward"
)

type winterQuench struct {
	Quest                                                                              questDef
	Measures                                                                           [3]int
	Vessels                                                                            [3]string
	Pump, Rules, Pour, Equal, Ward, East, Full, Short, Deliver, Paid, Gift, Rack, Dray string
	Delay                                                                              float64
	Wages, Waters                                                                      int
}

func (d *winterCargo) initQuench() error {
	w := &d.Quench
	q := &w.Quest
	j := d.Jobs[1].Quest
	if q.ID != "winter_quench" || q.Level != j.Level || q.NPC != j.NPC || q.XP <= 0 || q.Gold >= d.Forge.Price || w.Wages <= 0 || w.Wages >= q.Gold || w.Waters < 1 || w.Delay <= 0 || w.Delay > 8 || w.Measures != [3]int{8, 5, 3} || slices.Contains(w.Vessels[:], "") || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.Benefit, q.ReturnNote, w.Pump, w.Rules, w.Pour, w.Equal, w.Ward, w.East, w.Full, w.Short, w.Deliver, w.Paid, w.Gift, w.Rack, w.Dray}, "") {
		return fmt.Errorf("invalid pump measures")
	}
	q.After, q.Event, q.Goal = j.ID, "pier:"+q.ID, 2
	return nil
}

func (f *fieldSession) quenchBook(book []questDef) []questDef {
	d := &f.secondToll.cargo
	w := &d.Quench
	q := w.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	if f.Marks[quenchWard] > 0 {
		q.Gold, q.Benefit, q.ReadyLine = w.Wages, w.Gift, w.Paid
	}
	switch n := f.progress(q); {
	case f.done(q.ID) || n >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case n == 1:
		q.To, q.Objective = d.Jobs[0].Step.Site, w.East
	default:
		q.To, q.Objective = d.Jobs[1].Step.Site, w.Pump
	}
	return append(book, q)
}

func (f *fieldSession) quenchLevels() [3]int {
	m := f.secondToll.cargo.Quench.Measures
	b, c := f.Marks[quenchPail], f.Marks[quenchJug]
	if b < 0 || b > m[1] || c < 0 || c > m[2] {
		return [3]int{m[0]}
	}
	return [3]int{m[0] - b - c, b, c}
}

func (f *fieldSession) quenchCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.cargo
	w := &d.Quench
	q := w.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return false
	}
	n := f.progress(q)
	if n < 0 || n >= q.Goal || site != d.Jobs[1-n].Step.Site {
		return false
	}
	c.Quest = q.Name
	if n == 1 {
		c.Question, c.Clue = w.East, w.Full
		if f.Marks[quenchWard] > 0 {
			c.Clue = w.Short
		}
		add("quench:deliver", w.Deliver)
		return true
	}
	v := f.quenchLevels()
	c.Question = fmt.Sprintf("%s %d/%d · %s %d/%d · %s %d/%d", w.Vessels[0], v[0], w.Measures[0], w.Vessels[1], v[1], w.Measures[1], w.Vessels[2], v[2], w.Measures[2])
	c.Clue = w.Rules
	if v[2] == 0 && v[1] == w.Measures[1] {
		add("quench:ward", w.Ward)
	}
	if v[2] == 0 && v[0] == v[1] {
		add("quench:equal", w.Equal)
	}
	for i, a := range v {
		for j, b := range v {
			if amount := min(a, w.Measures[j]-b); i != j && amount > 0 {
				add(fmt.Sprintf("quench:%d:%d:%d:%d", v[1], v[2], i, j), fmt.Sprintf(w.Pour, w.Vessels[i], w.Vessels[j], amount))
			}
		}
	}
	return true
}

func (f *fieldSession) quenchReply(verb string) {
	d := &f.secondToll.cargo.Quench
	switch verb {
	case "quench:deliver":
		f.Progress.Message = d.Quest.ReturnNote
		if f.Marks[cargoOrder] > 0 {
			f.detourHost = ""
		}
	case "quench:ward", "quench:equal":
		if verb == "quench:ward" {
			f.Marks[quenchWard] = 1
		}
		f.Progress.Message = d.East
		f.detourHost = ""
	default:
		var b, c, i, j int
		v := f.quenchLevels()
		if _, err := fmt.Sscanf(verb, "quench:%d:%d:%d:%d", &b, &c, &i, &j); err != nil || b != v[1] || c != v[2] || i < 0 || i >= len(v) || j < 0 || j >= len(v) || i == j {
			return
		}
		amount := min(v[i], d.Measures[j]-v[j])
		v[i] -= amount
		v[j] += amount
		f.Marks[quenchPail], f.Marks[quenchJug] = v[1], v[2]
		f.dirty = true
		return
	}
	f.questItem(d.Quest.Event, 1)
}

func (f *fieldSession) quenchHelp(j *cargoJob) (float64, string) {
	d := &f.secondToll.cargo
	w := &d.Quench
	if !f.done(w.Quest.ID) {
		return 0, ""
	}
	if f.Marks[quenchWard] > 0 {
		if j == &d.Jobs[2] {
			return w.Delay, w.Rack
		}
	} else if j == &d.Jobs[3] {
		return w.Delay, w.Dray
	}
	return 0, ""
}
