package main

import (
	"fmt"
	"slices"
)

type hayloftCase struct {
	Item, Call, Clue, Retry, Cast string
	Choices                       []string
	Right                         int
}

type hayloftRounds struct {
	Quest                        questDef
	Padded, Manual, Spares, Wait string
	Cases                        []hayloftCase
}

func (l *ribbonOrder) rounds() tradeOrder {
	return tradeOrder{Quest: l.Clinic.Quest, Post: l.Extra[1], Prior: l.Quest.ID, Rank: l.Rank, pattern: l.pattern}
}

func (f *fieldSession) checkHayloft() error {
	l := &f.studiesB.aid
	d := l.Clinic
	stores := l.Stores
	if stores.Apples < 1 || stores.Jars < 1 || stores.Baskets < 1 || f.material(l.Fruit).Value*stores.Apples < f.material(l.Honey).Value*stores.Jars || slices.Contains([]string{stores.Title, stores.Hint, stores.Offer, stores.Status, stores.Trade, stores.Thanks}, "") {
		return fmt.Errorf("invalid hayloft stores")
	}
	q := d.Quest
	if q.ID == "" || q.ID == l.Quest.ID || q.Level != l.Quest.Level || q.Goal != 2 || len(d.Cases) != q.Goal || q.NPC != l.Quest.NPC || q.To != l.Quest.To || q.XP <= 0 || q.Gold < 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Manual, d.Spares, d.Wait}, "") {
		return fmt.Errorf("invalid hayloft rounds")
	}
	if !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
		return r.Profession == l.pattern.Profession && r.ID == d.Padded && r.Output == d.Padded && r.Level == l.Rank && r.Station == l.pattern.Station && r.Needs[l.Cloth] == 2 && r.Needs[l.Honey] == 1
	}) || f.material(d.Padded).Use != "Bandage" || f.rules.Supplies[d.Padded].Seconds != 6 {
		return fmt.Errorf("invalid hayloft recipe")
	}
	for i, a := range d.Cases {
		if a.Item != []string{d.Padded, l.pattern.Output}[i] || len(a.Choices) != 2 || a.Right < 0 || a.Right >= len(a.Choices) || slices.Contains([]string{a.Call, a.Clue, a.Cast, a.Retry, a.Choices[0], a.Choices[1]}, "") {
			return fmt.Errorf("invalid hayloft case %d", i)
		}
	}
	return nil
}

func (f *fieldSession) hayloftClaims(add func(string, questDef, string, int)) {
	l := &f.studiesB.aid
	if l.Quest.Level > len(f.rules.Levels) {
		return
	}
	order := l.rounds()
	for _, h := range f.heroes {
		q := order.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		for i, a := range l.Clinic.Cases {
			if i >= f.Marks[q.Event] {
				add(a.Item, q, "", 1)
			}
		}
	}
}

func (f *fieldSession) appendHayloft(book []questDef) []questDef {
	l := &f.studiesB.aid
	order := l.rounds()
	q, ok := f.tradeOrderQuest(&order)
	if !ok {
		return book
	}
	n := f.Marks[q.Event]
	if f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		a := l.Clinic.Cases[n]
		cloth := 1
		if a.Item == l.Clinic.Padded {
			cloth = 2
		}
		switch {
		case f.count(a.Item) > 0:
			q.To, q.Objective = order.Post, a.Call
		case f.count(l.Honey) == 0:
			q.To, q.Objective = l.Source, l.Missing
		case f.count(l.Cloth) < cloth:
			q.To, q.Objective = l.Vendor, l.Missing
		default:
			q.lessonRecipe = a.Item
		}
	}
	return append(book, q)
}

func (f *fieldSession) hayloftPatient() (questDef, hayloftCase, bool) {
	l := &f.studiesB.aid
	order := l.rounds()
	if f.near(f.place(order.Post)) {
		if q, ok := f.tradeOrderAt(&order); ok {
			return q, l.Clinic.Cases[f.Marks[q.Event]], true
		}
	}
	return questDef{}, hayloftCase{}, false
}

func (f *fieldSession) hayloftCard(q questDef, a hayloftCase) *councilCard {
	l := &f.studiesB.aid
	c := &councilCard{Name: f.place(l.Extra[1]).Name, Quest: q.Name, HeroID: f.Lineup[f.Leader], Clue: a.Clue}
	if f.count(a.Item) == 0 {
		c.Clue = a.Call + " " + l.Missing
		return c
	}
	if f.Marks["retry:"+q.ID] == f.Marks[q.Event]+1 {
		c.Clue = a.Retry
	}
	c.Clue += " " + l.Clinic.Wait
	token, w := f.supplyRisk(q.ID, map[string]int{a.Item: 1})
	c.Question = w
	for i, label := range a.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:%s:%d:%d%s", q.Event, a.Item, i, f.count(a.Item), token), Label: label})
	}
	return c
}

func (f *fieldSession) finishHayloft(q questDef, a hayloftCase) {
	l := &f.studiesB.aid
	if !f.take(a.Item, 1) {
		f.Progress.Message = a.Call
		return
	}
	f.questItem(q.Event, 1)
	if n := f.Marks[q.Event]; n < q.Goal {
		f.Progress.Message = l.Clinic.Cases[n].Call
		return
	}
	profession := l.pattern.Profession
	manual := f.school.Secondary[profession].Manual
	note := l.Clinic.Manual
	if f.training(profession).Cap >= f.school.Ranks[2].Cap || f.count(manual) > 0 {
		f.give(l.Clinic.Padded, 2)
		note = l.Clinic.Spares
	} else {
		f.give(manual, 1)
	}
	f.Progress.Message = note + " " + q.ReturnNote
}

const rueBaskets = "rue:baskets"

type hayloftStores struct {
	Title, Hint, Offer, Status, Trade, Thanks string
	Apples, Jars, Baskets                     int
}

func (f *fieldSession) rueOpen() bool {
	l := &f.studiesB.aid
	q, _ := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" || f.inBattle() || !f.hasProfession(l.pattern.Profession) || f.Marks[rueBaskets] >= l.Stores.Baskets {
		return false
	}
	order := l.rounds()
	_, busy := f.tradeOrderAt(&order)
	_, escort := f.tradeOrderAt(&l.tradeOrder)
	return !busy && !escort
}

func (f *fieldSession) rueCard() *councilCard {
	l := &f.studiesB.aid
	d := l.Stores
	apples := f.count(l.Fruit)
	left := d.Baskets - f.Marks[rueBaskets]
	c := &councilCard{Name: f.place(l.Extra[1]).Name, Quest: d.Title, HeroID: f.Lineup[f.Leader], Clue: d.Offer, Question: fmt.Sprintf(d.Status, apples, d.Apples, left)}
	if apples >= d.Apples {
		token, w := f.supplyRisk("", map[string]int{l.Fruit: d.Apples})
		if w != "" {
			c.Question += "\n" + w
		}
		c.Replies = []answer{{ID: fmt.Sprintf("work_order:rue:%s:%d:%d%s", c.HeroID, left, apples, token), Label: d.Trade}}
	}
	return c
}
