package main

import (
	"fmt"
	"slices"
	"strings"
)

type crookOrder struct {
	tradeOrder
	Pitch, Turn, Split, Sample, Carve string
	Choices                           []struct{ Label, Lead, Clue, Take, Grant, At, Bonus, Benefit string }
	plank                             fieldRecipe
}

func (f *fieldSession) checkCrook() error {
	l := &f.studiesB.crook
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	for _, a := range f.workshopLessons.Orders {
		if a.Quest.ID == l.Prior {
			l.plank = a.pattern
		}
	}
	r := l.pattern
	if len(l.Extra) != 2 || len(l.Choices) != 2 || l.Rank != 3 || r.ID != f.economy.Projects[f.economy.Woodlot.Trade].Recipe.ID || r.Needs[l.plank.Output] != 1 || r.Needs[f.economy.Specialties[r.Profession].Rare] != 1 || l.Pitch == "" || l.Turn == "" || l.Split == "" || l.Carve == "" || strings.Count(l.Sample, "%d") != 2 || strings.Count(l.Sample, "%s") != 1 || l.Choices[0].Grant == l.Choices[1].Grant {
		return fmt.Errorf("invalid crook order")
	}
	for _, v := range l.Choices {
		if v.Label == "" || v.Lead == "" || v.Clue == "" || v.Take == "" || v.Benefit == "" || !f.woodSource(v.At) || r.Needs[v.Grant] != 1 || f.material(v.Bonus).ID == "" {
			return fmt.Errorf("invalid timber track")
		}
	}
	return nil
}
func (f *fieldSession) appendCrook(book []questDef) []questDef {
	l := &f.studiesB.crook
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	n := f.Marks["pitch:"+q.ID]
	if n > 0 && n <= len(l.Choices) {
		q.Benefit = l.Choices[n-1].Benefit
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case n <= 0 || n > len(l.Choices):
		q.To = l.Post
	case f.Marks[q.Event] == 0:
		q.To, q.Objective = l.Extra[n-1], l.Choices[n-1].Lead
	case f.count(f.economy.Specialties[l.pattern.Profession].Rare) == 0:
		tr := l.pattern.Profession
		q.Objective = fmt.Sprintf(l.Sample, len(f.Samples[tr]), f.discoveryGoal(tr), l.Split)
		f.crookLead(&q, true)
	case f.count(l.plank.Output) == 0:
		q.Objective = l.Split
		if f.stocked(l.plank) {
			q.lessonRecipe = l.plank.ID
		} else {
			f.crookLead(&q, false)
		}
	default:
		q.Objective, q.lessonRecipe = l.Carve, l.Recipe
	}
	return append(book, q)
}
func (f *fieldSession) crookLead(q *questDef, distinct bool) {
	tr := f.economy.Woodlot.Trade
	var pick fieldSite
	for _, id := range f.economy.Specialties[tr].Sources {
		if distinct && slices.Contains(f.Samples[tr], id) {
			continue
		}
		for _, s := range f.economy.valeSources[id] {
			if pick.ID == "" || f.Refill[s.ID] < f.Refill[pick.ID] {
				pick = s
			}
		}
	}
	if pick.ID != "" {
		q.To = pick.ID
		if distinct {
			q.Objective = fmt.Sprintf(f.studiesB.crook.Sample, len(f.Samples[tr]), f.discoveryGoal(tr), pick.Name)
		}
	}
}
func (f *fieldSession) crookOption(site fieldSite) (option, bool) {
	l := &f.studiesB.crook
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok || f.Marks[q.Event] != 0 {
		return option{}, false
	}
	n := f.Marks["pitch:"+q.ID]
	return option{ID: site.ID, Label: q.Name}, site.ID == l.Post || n > 0 && n <= len(l.Extra) && site.ID == l.Extra[n-1]
}
func (f *fieldSession) crookCard() *councilCard {
	l := &f.studiesB.crook
	s := f.place(f.detourHost)
	if _, ok := f.crookOption(s); !ok || !f.near(s) {
		return nil
	}
	h := f.Lineup[f.Leader]
	q := l.forHero(h)
	c := &councilCard{Name: s.Name, HeroID: h, Quest: q.Name}
	n := f.Marks["pitch:"+q.ID]
	key := fmt.Sprintf("%s:%s:%d:", q.Event, s.ID, n)
	if s.ID == l.Post {
		c.Clue = l.Pitch
		for i, v := range l.Choices {
			c.Replies = append(c.Replies, answer{ID: key + l.Extra[i], Label: v.Label})
		}
	} else {
		v := l.Choices[n-1]
		c.Clue = v.Clue
		c.Replies = []answer{{ID: key + "take", Label: v.Take}, {ID: key + "turn", Label: l.Turn}}
	}
	return c
}
func (f *fieldSession) crookReply(action string) {
	c := f.crookCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.crook
	q := l.forHero(c.HeroID)
	k := "pitch:" + q.ID
	n := f.Marks[k]
	switch {
	case f.detourHost == l.Post:
		n = i + 1
	case i == 1:
		n = 3 - n
	default:
		f.give(l.Choices[n-1].Grant, 1)
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = l.Carve
		return
	}
	f.Marks[k] = n
	f.dirty = true
	f.Progress.Message = l.Choices[n-1].Lead
	f.detourHost = ""
}
func (f *fieldSession) crookBonus(id string) {
	l := &f.studiesB.crook
	if l.Quest.Level > len(f.rules.Levels) || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return
	}
	q := l.forHero(f.Lineup[f.Leader])
	n := f.Marks["pitch:"+q.ID]
	key := "woodday:" + q.ID
	if n < 1 || n > len(l.Choices) || !f.done(q.ID) || f.Marks[key] >= f.provisionDay() {
		return
	}
	if v := l.Choices[n-1]; v.At == id {
		f.Marks[key] = f.provisionDay()
		f.give(v.Bonus, 1)
		f.Progress.Message += " · +1 " + f.material(v.Bonus).Name
	}
}
