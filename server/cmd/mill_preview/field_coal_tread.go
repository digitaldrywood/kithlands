package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	treadPin   = "yard:wheel-pin"
	treadSpent = "yard:tread-catch"
)

type railTread struct {
	Lead, Chock, Split, Skip, Packed, Bench, Cut, Grip, Catch  string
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
	if strings.Count(d.Grip, "%s") != 1 || slices.Contains([]string{d.Lead, d.Chock, d.Split, d.Skip, d.Packed, d.Bench, d.Cut, d.Catch, q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Keepsake.Name, q.Keepsake.Icon, d.Lesson, d.Benefit, d.Key, d.KeyHint, d.Smith, d.Hire, d.Later, d.Short, d.Reserved}, "") {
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
	n := f.progress(q)
	if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		n = max(0, f.Marks[q.Event])
		if n == 2 {
			q.Description = d.Cut
		}
	}
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		s := d.Steps[n]
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) pairedSalvage(site string) bool {
	y := &f.secondToll.coal.Yard
	d := &y.Tread
	if len(d.Steps) != 3 || site != d.Steps[0].Site || f.done(d.Quest.After) || f.Marks["accepted:"+d.Quest.ID] != 0 || f.done(d.Quest.ID) || f.Marks[d.Quest.Event] < 0 || f.Marks[d.Quest.Event] >= 2 {
		return false
	}
	hook := y.Jobs[1].Quest
	return hook.Level <= len(f.rules.Levels) && f.progress(hook) >= 2 && f.Marks[treadPin] > 0
}

func (f *fieldSession) treadStage(site string) int {
	d := &f.secondToll.coal.Yard.Tread
	q := d.Quest
	if f.pairedSalvage(site) {
		return f.Marks[q.Event]
	}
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

func treadAction(paired bool, stage, choice int) string {
	if paired && stage == 1 {
		return fmt.Sprintf("tread:split:%d", choice)
	}
	return fmt.Sprintf("tread:%d", choice)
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
		paired := f.pairedSalvage(site)
		if paired {
			c.Question = []string{d.Chock, d.Split}[n]
		}
		if f.Marks["retry:tread:"+site] > 0 {
			c.Question = s.Retry
		}
		for i, label := range s.Choices {
			add(treadAction(paired, n, i), label)
		}
		if n == 0 && f.treadKey(d) {
			c.Clue += " " + d.KeyHint
			add("tread:key", d.Key)
		}
		if paired {
			add("tread:skip", d.Skip)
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
	paired := f.pairedSalvage(site)
	if paired && verb == "tread:skip" {
		delete(f.Marks, treadPin)
		f.dirty = true
		return
	}
	delta := 1
	switch {
	case n == 0 && verb == "tread:key" && f.treadKey(d):
		delta = 2
	case n < 2:
		s := d.Steps[n]
		if verb != treadAction(paired, n, 0) && verb != treadAction(paired, n, 1) {
			return
		}
		if verb != treadAction(paired, n, s.Correct) {
			f.questItem("retry:tread:"+site, 1)
			f.Progress.Message = s.Retry
			if paired {
				f.detourHost = site
			}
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
	delete(f.Marks, "retry:tread:"+site)
	if paired {
		if n+delta == 2 {
			delete(f.Marks, treadPin)
			f.Progress.Message = d.Packed
		} else {
			f.detourHost = site
			f.Progress.Message = d.Split
		}
		return
	}
	f.Progress.Message = d.Quest.ReturnNote
	if n+delta < d.Quest.Goal {
		f.Progress.Message = d.Steps[n+delta].Task
	}
}
