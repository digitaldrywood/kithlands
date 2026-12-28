package main

import (
	"fmt"
	"slices"
)

type currentOrder struct {
	tradeOrder
	Jetty, Shallow, Deep, Play, Again, Delivery string
	Choices                                     []struct{ Item, Clue, Take, Source, Benefit, Bonus string }
}

func (f *fieldSession) checkCurrent() error {
	l := &f.studiesB.current
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	if l.Rank != 3 || r.ID != f.economy.Projects[r.Profession].Recipe.ID || len(l.Extra) != 1 || len(l.Choices) != 2 || l.Shallow == "" || l.Deep == "" || l.Play == "" || l.Again == "" || l.Delivery == "" || f.economy.Husbandry.Waters[l.Jetty].Land < 1 || l.Choices[0].Item != f.economy.Nodes[l.Jetty].Item || l.Choices[1].Item != f.economy.Specialties[r.Profession].Rare {
		return fmt.Errorf("invalid current study")
	}
	for _, v := range l.Choices {
		if v.Clue == "" || v.Take == "" || v.Source == "" || v.Benefit == "" || f.material(v.Bonus).ID == "" || r.Needs[v.Item] != 1 {
			return fmt.Errorf("invalid current supply")
		}
	}
	return nil
}
func (f *fieldSession) currentWater(site string) int {
	if site == f.studiesB.current.Jetty {
		return 2
	}
	if slices.Contains(f.fishingLesson.Banks, site) {
		return 1
	}
	return 0
}
func (f *fieldSession) currentLine(site string) string {
	l := &f.studiesB.current
	if l.Quest.Level <= len(f.rules.Levels) && f.currentWater(site) != 0 {
		if q, ok := f.tradeOrderAt(&l.tradeOrder); ok && f.Marks[q.Event] == 0 {
			return q.ID
		}
	}
	return ""
}
func (f *fieldSession) landCurrent(owner, id string) {
	l := &f.studiesB.current
	if l.Quest.Level > len(f.rules.Levels) {
		return
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok {
		return
	}
	if f.done(q.ID) {
		n, key := f.Marks["partner:"+q.ID], "catchday:"+q.ID
		if n > 0 && n <= len(l.Choices) && f.Marks[key] < f.provisionDay() {
			item := l.Choices[n-1].Bonus
			f.give(item, 1)
			f.Marks[key] = f.provisionDay()
			f.Progress.Message += " · +1 " + f.material(item).Name
		}
		return
	}
	if owner == "" || owner != f.currentLine(id) {
		return
	}
	key := "water:" + q.ID
	f.Marks[key] |= f.currentWater(id)
	f.dirty = true
	if f.Marks[key] == 3 {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + l.Delivery
	}
}
func (f *fieldSession) appendCurrent(book []questDef) []questDef {
	l := &f.studiesB.current
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks["partner:"+q.ID]; n > 0 && n <= len(l.Choices) {
			q.Benefit = l.Choices[n-1].Benefit
		}
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] == 1:
		q.To, q.Objective = l.Post, l.Delivery
		if f.count(l.Choices[0].Item) == 0 && f.count(l.Choices[1].Item) > 0 {
			q.To = l.Extra[0]
		}
		for _, v := range l.Choices {
			q.Description += " " + v.Benefit + "."
		}
	default:
		seen := f.Marks["water:"+q.ID]
		if seen == 1 {
			q.Objective = l.Deep
		} else if seen == 2 {
			q.Objective = l.Shallow
		}
		q.To = ""
		for _, id := range append(slices.Clone(f.fishingLesson.Banks), l.Jetty) {
			if seen&f.currentWater(id) != 0 {
				continue
			}
			if f.Lines[id].Lesson == q.ID {
				q.To, q.Objective = id, l.Play
				break
			}
			if q.To == "" || f.Refill[id] < f.Refill[q.To] {
				q.To = id
			}
		}
		q.Description += " " + l.Play
	}
	return append(book, q)
}
func (f *fieldSession) currentOption(site fieldSite) (option, bool) {
	l := &f.studiesB.current
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	return option{ID: site.ID, Label: q.Name}, ok && f.Marks[q.Event] == 1
}
func (f *fieldSession) currentCard() *councilCard {
	l := &f.studiesB.current
	s := f.place(f.detourHost)
	if _, ok := f.currentOption(s); !ok || !f.near(s) {
		return nil
	}
	i := 0
	if s.ID == l.Extra[0] {
		i = 1
	}
	v := l.Choices[i]
	h := f.Lineup[f.Leader]
	q := l.forHero(h)
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: h, Clue: v.Clue + " " + v.Benefit}
	if f.count(v.Item) == 0 {
		c.Question = v.Source
		return c
	}
	token, w := f.supplyRisk(q.ID, map[string]int{v.Item: 1})
	c.Question = w
	c.Replies = []answer{{ID: fmt.Sprintf("%s:%s:%d%s", q.Event, v.Item, f.count(v.Item), token), Label: v.Take}}
	return c
}
func (f *fieldSession) currentReply(action string) {
	c := f.currentCard()
	if c == nil || len(c.Replies) != 1 || action != "reply:"+c.Replies[0].ID {
		return
	}
	l := &f.studiesB.current
	i := 0
	if f.detourHost == l.Extra[0] {
		i = 1
	}
	if !f.take(l.Choices[i].Item, 1) {
		return
	}
	q := l.forHero(c.HeroID)
	f.questItem("partner:"+q.ID, i+1)
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = q.ReturnNote
}
