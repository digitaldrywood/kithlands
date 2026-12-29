package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	parcelChoice = "works:parcel"
	parcelSpent  = "works:used"
	parcelRetry  = "works:retry"
	parcelQuest  = "salt_parcel"
)

type pilotParcel struct {
	Quest                              questDef
	Cot, Training, Fish, Source, Short string
	Trades, Armed, Spent               []string
	Steps                              []riverStep
}

func (f *fieldSession) checkParcel() error {
	d := &f.secondToll.works.Parcel
	q := &d.Quest
	if q.ID != parcelQuest || q.Level != 12 || q.Gold < 0 || q.XP < 1 || q.NPC != f.secondToll.works.Jobs[0].Quest.NPC || f.place(d.Cot).Kind != "rest" || f.place(d.Source).Kind != "fish" || f.economy.Nodes[f.wild.Resources[d.Source]].Item != d.Fish || len(d.Steps) != 3 || !slices.Equal(d.Trades, []string{"Cooking", "First Aid"}) || len(d.Armed) != 2 || len(d.Spent) != 2 || slices.Contains(d.Armed, "") || slices.Contains(d.Spent, "") || strings.Count(d.Training, "%s") != 1 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.Benefit, q.ReadyLine, q.ReturnNote, d.Short, d.Fish}, "") {
		return fmt.Errorf("invalid pilot parcel")
	}
	for i, s := range d.Steps {
		if !strings.HasPrefix(s.Site, worksPrefix) || s.Site == worksTable || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || i < 2 && (s.Correct < 0 || s.Correct >= len(s.Choices) || s.Retry == "") {
			return fmt.Errorf("invalid pilot parcel step %d", i)
		}
	}
	q.Goal, q.After, q.Event = 4, f.secondToll.works.Jobs[0].Quest.ID, "works:"+q.ID
	return nil
}

func (f *fieldSession) parcelTask() (string, string) {
	d := &f.secondToll.works.Parcel
	q := d.Quest
	n := f.progress(q)
	if n == 0 {
		return d.Source, q.Objective
	}
	if n >= q.Goal {
		return q.NPC, q.ReturnNote
	}
	if n <= len(d.Trades) && !f.hasProfession(d.Trades[n-1]) {
		return d.Cot, fmt.Sprintf(d.Training, d.Trades[n-1])
	}
	if n == 1 && f.count(d.Fish) <= f.ingredientClaims().needed(d.Fish) {
		return d.Source, d.Short
	}
	s := d.Steps[n-1]
	return s.Site, s.Task
}

func (f *fieldSession) parcelBook(book []questDef) []questDef {
	d := &f.secondToll.works.Parcel
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.To, q.Objective = f.parcelTask()
	if k := f.Marks[parcelChoice]; k > 0 && k <= len(d.Armed) {
		q.Benefit = d.Armed[k-1]
		q.Coda = q.Benefit
		if f.Marks[parcelSpent] > 0 {
			q.Coda = d.Spent[k-1]
		}
	}
	return append(book, q)
}

func (f *fieldSession) parcelCatch(site string) {
	d := &f.secondToll.works.Parcel
	q := d.Quest
	if site == d.Source && f.Marks["accepted:"+q.ID] > 0 && f.done(q.After) && !f.done(q.ID) && f.progress(q) == 0 {
		f.questItem(q.Event, 1)
		_, task := f.parcelTask()
		f.Progress.Message += " · " + task
	}
}

func (f *fieldSession) parcelStep(site string) int {
	d := &f.secondToll.works.Parcel
	q := d.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || !f.done(q.After) {
		return -1
	}
	i := f.progress(q) - 1
	if i < 0 || i >= len(d.Steps) || d.Steps[i].Site != site {
		return -1
	}
	if target, _ := f.parcelTask(); target != site {
		return -1
	}
	return i
}

func (f *fieldSession) parcelCard(i int, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works.Parcel
	s := d.Steps[i]
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	if f.Marks[parcelRetry] > 0 {
		c.Question = s.Retry
	}
	for a, label := range s.Choices {
		add(fmt.Sprintf("parcel:%d:%d", i, a), label)
	}
	return c
}

func (f *fieldSession) parcelReply(site, verb string) {
	i := f.parcelStep(site)
	if i < 0 {
		return
	}
	d := &f.secondToll.works.Parcel
	s := d.Steps[i]
	choice := 0
	if verb == fmt.Sprintf("parcel:%d:1", i) {
		choice = 1
	} else if verb != fmt.Sprintf("parcel:%d:0", i) {
		return
	}
	if i < len(d.Trades) {
		if choice != s.Correct {
			f.detourHost = site
			f.Marks[parcelRetry] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			return
		}
		if i == 0 && !f.take(d.Fish, 1) {
			return
		}
		f.practiceSecondary(fieldRecipe{Profession: d.Trades[i], Level: 1})
	} else {
		f.Marks[parcelChoice] = choice + 1
	}
	delete(f.Marks, parcelRetry)
	f.questItem(d.Quest.Event, 1)
	_, f.Progress.Message = f.parcelTask()
}

func (f *fieldSession) parcelReady() int {
	if !f.done(parcelQuest) || f.Marks[parcelSpent] != 0 {
		return 0
	}
	return f.Marks[parcelChoice]
}

func (f *fieldSession) triggerParcel(choice int) {
	f.questItem(parcelSpent, 1)
	f.Progress.Message = f.secondToll.works.Parcel.Spent[choice-1]
}
