package main

import (
	"fmt"
	"slices"
	"strings"
)

type filingsOrder struct {
	tradeOrder
	Iron, Survey, Rich, Grade, Retry string
	Veins                            []string
}

func (l *filingsOrder) discoverySteps(f *fieldSession) []string {
	return []string{f.place(l.Quest.NPC).Name + " · " + l.Quest.PartyGuide, "First, " + f.miningLesson.Quest.Name, fmt.Sprintf("Level %d · %s", l.Quest.Level, l.Quest.Name)}
}

func (f *fieldSession) checkFilings() error {
	m := &f.miningLesson
	l := &m.Filings
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	b := &f.economy.Husbandry.Prospecting
	if l.Quest.NPC != m.Quest.NPC || l.Quest.Level <= m.Quest.Level || l.Rank != l.pattern.Level || l.Survey == "" || l.Rich == "" || l.Grade == "" || l.Retry == "" || f.economy.Nodes[l.Iron].Item != m.Ore || b.Deposits[l.Iron].Name == "" || len(l.Veins) != 2 || l.Veins[0] == l.Veins[1] {
		return fmt.Errorf("invalid file survey %q", l.Quest.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	r := &f.economy.Recipes[i]
	if r.teacher != nil || r.pattern != nil || r.Output != f.economy.Artifice.Salvage || len(r.Needs) != 2 || r.Needs[b.Gem] != 1 || r.Needs[m.Ore] != 1 {
		return fmt.Errorf("invalid file recipe %q", r.ID)
	}
	for _, site := range l.Veins {
		item := f.economy.Nodes[site].Item
		found := false
		for _, socket := range f.economy.Artifice.Socket {
			if socket.Needs[item] == 1 && socket.Needs[r.Output] == 1 {
				found = true
			}
		}
		if !found || b.Deposits[site].Name == "" {
			return fmt.Errorf("invalid socket vein %q", site)
		}
	}
	r.Source = strings.Join(l.discoverySteps(f), " · ")
	r.teacher = l
	l.pattern = *r
	return nil
}

func (f *fieldSession) appendFilings(book []questDef) []questDef {
	l := &f.miningLesson.Filings
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" || !ok && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		q.To, q.Objective = q.NPC, l.Training
	default:
		q.To = l.Iron
		if f.Marks[q.Event+":ore"] > 0 || f.Marks[q.Event+":chart"] == 0 && f.Refill[l.Iron] > f.Elapsed && f.Prospecting.Open[l.Iron].Turn == 0 {
			q.Objective = l.Survey
			q.To = l.Veins[0]
			for _, site := range l.Veins {
				if f.Prospecting.Open[site].Turn > 0 {
					q.To = site
					break
				}
				if f.Refill[site] < f.Refill[q.To] {
					q.To = site
				}
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) filingsTarget(id string) (questDef, string) {
	l := &f.miningLesson.Filings
	var mark string
	switch {
	case id == l.Iron:
		mark = ":ore"
	case slices.Contains(l.Veins, id):
		mark = ":chart"
	default:
		return questDef{}, ""
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event+mark] != 0 {
		return questDef{}, ""
	}
	return q, mark
}

func (f *fieldSession) filingsGuide(c *seamView) {
	l := &f.miningLesson.Filings
	_, mark := f.filingsTarget(c.ID)
	switch mark {
	case ":ore":
		c.Detail += "\n" + l.Rich
	case ":chart":
		c.Detail += "\n" + l.Grade
	}
}

func (f *fieldSession) filingsCut(id, op string, ore int) {
	q, mark := f.filingsTarget(id)
	if mark == "" {
		return
	}
	l := &f.miningLesson.Filings
	if mark == ":ore" && (op != "a" || ore < 2) || mark == ":chart" && op != "b" {
		f.Progress.Message += " · " + l.Retry
		return
	}
	f.questItem(q.Event+mark, 1)
	f.questItem(q.Event, 1)
	next := l.Quest.Objective
	if f.Marks[q.Event] >= q.Goal {
		next = q.ReturnNote
	} else if mark == ":ore" {
		next = l.Survey
	}
	f.Progress.Message += " · " + next
}
