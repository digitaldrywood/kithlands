package main

import (
	"fmt"
	"slices"
	"strings"
)

type railTread struct {
	Quest                                                      questDef
	Steps                                                      []riverStep
	Rank, Price                                                int
	Slot, Trade, Material, Class, Lesson                       string
	Benefit, Key, KeyHint, Smith, Hire, Later, Short, Reserved string
}

func (f *fieldSession) checkTread() error {
	d := &f.secondToll.coal.Yard.Tread
	q := &d.Quest
	if q.ID != "coal_tread" || q.Level != 16 || q.NPC != "coal_myra" || q.Quality != 2 || q.XP != 0 || q.Gold != 0 || q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || d.Slot != "feet" || len(d.Steps) != 3 || d.Rank < 1 || !f.knownTrade(d.Trade) || d.Price <= gearPrice(q.Quality, q.Level) || f.material(d.Material).ID == "" || f.classUtilities[d.Class].Quest.ID != d.Lesson {
		return fmt.Errorf("invalid rail boot order")
	}
	if slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Keepsake.Name, q.Keepsake.Icon, d.Lesson, d.Benefit, d.Key, d.KeyHint, d.Smith, d.Hire, d.Later, d.Short, d.Reserved}, "") {
		return fmt.Errorf("incomplete rail boot instructions")
	}
	for i, name := range q.Keepsake.Affixes {
		if slices.Contains(q.Keepsake.Affixes[:i], name) || !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
			return fmt.Errorf("invalid boot affix %q", name)
		}
	}
	for i, s := range d.Steps {
		if !strings.HasPrefix(s.Site, yardPrefix) || !f.inCoal(f.place(s.Site).point) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || i < 2 && (len(s.Choices) != 2 || slices.Contains(s.Choices, "") || s.Retry == "" || s.Correct < 0 || s.Correct >= len(s.Choices)) {
			return fmt.Errorf("invalid tread step %d", i)
		}
	}
	q.Event, q.Goal, q.After = "yard:"+q.ID, len(d.Steps), "coal_catch"
	q.Benefit = fmt.Sprintf(d.Benefit, d.Trade, d.Rank, f.material(d.Material).Name, d.Price)
	if old := f.economy.Drops.QuestSlots[q.ID]; old != "" && old != d.Slot {
		return fmt.Errorf("conflicting rail boot slot %q", old)
	}
	if q.Level <= len(f.rules.Levels) {
		f.economy.Drops.QuestSlots[q.ID] = d.Slot
	}
	return nil
}

func (f *fieldSession) treadBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Yard.Tread
	q := d.Quest
	if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		s := d.Steps[n]
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) treadStage(site string) int {
	d := &f.secondToll.coal.Yard.Tread
	q := d.Quest
	if q.Level <= len(f.rules.Levels) && f.done(q.After) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] > 0 {
		if n := f.progress(q); n >= 0 && n < q.Goal && d.Steps[n].Site == site {
			return n
		}
	}
	return -1
}

func (f *fieldSession) treadKey(d *railTread) bool {
	u, q, ok := f.currentUtility()
	return ok && u.Class == d.Class && f.done(q.ID)
}

func (f *fieldSession) treadIron(d *railTread) bool {
	return f.tradeLevel(d.Trade) >= d.Rank && f.count(d.Material) > f.ingredientClaims().needed(d.Material)
}

func (f *fieldSession) treadCard(site string, c *councilCard, add func(string, string)) *councilCard {
	n := f.treadStage(site)
	if n < 0 {
		return nil
	}
	d := &f.secondToll.coal.Yard.Tread
	s := d.Steps[n]
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	if n < 2 {
		if f.Marks["retry:tread:"+site] > 0 {
			c.Question = s.Retry
		}
		for i, label := range s.Choices {
			add(fmt.Sprintf("tread:%d", i), label)
		}
		if n == 0 && f.treadKey(d) {
			c.Clue += " " + d.KeyHint
			add("tread:key", d.Key)
		}
		return c
	}
	skilled := f.tradeLevel(d.Trade) >= d.Rank
	if skilled && f.near(f.place(site)) {
		if f.treadIron(d) {
			add("tread:forge", fmt.Sprintf(d.Smith, f.material(d.Material).Name))
		} else {
			c.Clue += " " + d.Reserved
		}
	}
	if f.Gold >= d.Price {
		add("tread:hire", fmt.Sprintf(d.Hire, d.Price))
	} else {
		c.Clue += " " + fmt.Sprintf(d.Short, d.Price)
	}
	add("tread:later", d.Later)
	return c
}

func (f *fieldSession) treadReply(site, verb string) {
	d := &f.secondToll.coal.Yard.Tread
	n := f.treadStage(site)
	if n < 0 || !f.near(f.place(site)) {
		return
	}
	delta := 1
	switch {
	case n == 0 && verb == "tread:key" && f.treadKey(d):
		delta = 2
	case n < 2:
		s := d.Steps[n]
		if verb != "tread:0" && verb != "tread:1" {
			return
		}
		if verb != fmt.Sprintf("tread:%d", s.Correct) {
			f.questItem("retry:tread:"+site, 1)
			f.Progress.Message = s.Retry
			return
		}
	case verb == "tread:forge" && f.treadIron(d) && f.take(d.Material, 1):
		f.practice(d.Trade, 1)
	case verb == "tread:hire" && f.Gold >= d.Price:
		f.Gold -= d.Price
	default:
		return
	}
	f.questItem(d.Quest.Event, delta)
	f.Progress.Message = d.Quest.ReturnNote
	if n+delta < d.Quest.Goal {
		f.Progress.Message = d.Steps[n+delta].Task
	}
}
