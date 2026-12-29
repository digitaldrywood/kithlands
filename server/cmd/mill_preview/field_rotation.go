package main

import (
	"fmt"
	"slices"
	"strings"
)

type rotationOrder struct {
	tradeOrder
	Plot, Herb, Seed, Press, Rotate, Failed, Retry, Ripe, Clear, Source string
	first                                                               string
}

func (l *rotationOrder) discoverySteps(f *fieldSession) []string {
	return []string{f.place(l.Quest.NPC).Name + " · " + l.Quest.PartyGuide, "First, " + l.first, fmt.Sprintf("Level %d · %s", l.Quest.Level, l.Quest.Name)}
}

func (f *fieldSession) checkRotation() error {
	s := &f.studiesB.sow
	l := &s.Rotation
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	q := l.Quest
	if q.NPC != s.Quest.NPC || q.Level >= s.Quest.Level || l.Prior != s.Prior || l.Rank != l.pattern.Level || f.place(l.Plot).Kind != "plant" || l.Press == "" || l.Rotate == "" || l.Retry == "" || l.Failed == "" || l.Ripe == "" || l.Clear == "" || l.Source == "" {
		return fmt.Errorf("invalid rotation order %q", q.ID)
	}
	for _, lesson := range f.workshopLessons.Orders {
		if lesson.Quest.ID == l.Prior && lesson.Quest.Level < q.Level {
			l.first = lesson.Quest.Name
		}
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	r := &f.economy.Recipes[i]
	target, herb := f.seed(l.Seed), f.seed(l.Herb)
	sap := f.economy.Specialties[r.Profession].Find
	if l.first == "" || r.teacher != nil || r.pattern != nil || r.Profession != s.pattern.Profession || r.Output != target.Stock || target.Level != s.Rank || f.economy.Vendor[r.Output] <= 0 || herb.ID == "" || herb.Stock != "" || herb.Level > l.Rank || len(r.Needs) != 3 || r.Needs[s.Fruit] != 1 || r.Needs[l.Herb] != 1 || r.Needs[sap] != 1 {
		return fmt.Errorf("invalid rotation recipe %q", r.ID)
	}
	r.Source = strings.Join(l.discoverySteps(f), " · ")
	r.teacher = l
	l.pattern = *r
	return nil
}

func (f *fieldSession) appendRotation(book []questDef) []questDef {
	s := &f.studiesB.sow
	l := &s.Rotation
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok {
		return book
	}
	q.To = l.Plot
	stage := f.Marks[q.Event]
	b := f.Beds[l.Plot]
	switch {
	case f.done(q.ID) || stage >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case stage == 1 && f.LastCrop[l.Plot] == s.Fruit:
		switch {
		case b.ID == l.Herb && b.Flow.Wet == allWatered && b.Flow.Turn == 0:
			q.Objective = l.Ripe
		case b.ID != "" && b.ID != l.Herb:
			q.Objective = l.Clear
		default:
			q.Objective = l.Rotate
		}
	case b.ID == s.Fruit:
		if b.Flow.Prize || b.Fed && (b.Due <= f.Elapsed || b.Flow.Turn == 0) {
			q.Objective = l.Ripe
		} else {
			q.Objective = l.Press
		}
	case b.ID != "":
		q.Objective = l.Clear
	case stage == 1:
		q.Objective = l.Retry
	}
	return append(book, q)
}

func (f *fieldSession) rotationHarvest(plot, previous string, b farmBed) {
	s := &f.studiesB.sow
	l := &s.Rotation
	if plot != l.Plot {
		return
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return
	}
	stage := f.Marks[q.Event]
	switch {
	case stage == 1 && b.ID == l.Herb && previous == s.Fruit && b.Flow.Rotated && b.Flow.Wet == allWatered:
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + q.ReturnNote
	case stage == 1 && b.ID != s.Fruit:
		f.Progress.Message += " · " + l.Retry
	case stage == 0 && b.ID == s.Fruit:
		if !b.Fed && !b.Flow.Prize {
			f.Progress.Message += " · " + l.Failed
			return
		}
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + l.Rotate
	}
}
