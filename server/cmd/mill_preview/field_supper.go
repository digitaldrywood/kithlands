package main

import (
	"fmt"
	"slices"
)

type reliefOrder struct {
	tradeOrder
	Fruit, Job string
}

func (f *fieldSession) needsRank(l *reliefOrder) bool {
	return f.training(l.pattern.Profession).Cap < f.school.Ranks[1].Cap
}
func (f *fieldSession) reliefLead(l *reliefOrder, q *questDef) {
	q.Objective = l.Training
	if f.Gold < f.school.Ranks[1].Cost && f.Marks["shift:"+q.ID] == 0 {
		q.Objective = l.Job
		q.To = l.Post
		if f.count(l.Fruit) < 2 {
			growing, free := f.sowPlot(l.Fruit)
			q.To = free
			if growing != "" {
				q.To = growing
			}
		}
	}
}
func (f *fieldSession) reliefCard(l *reliefOrder, q questDef, c *councilCard) {
	f.reliefLead(l, &q)
	c.Clue = q.Objective
	if q.To != l.Post {
		return
	}
	token, w := f.supplyRisk(q.ID, map[string]int{l.Fruit: 2})
	c.Question = w
	c.Replies = []answer{{ID: fmt.Sprintf("%s:shift:%d:%d%s", q.Event, f.count(l.Fruit), f.Gold, token), Label: fmt.Sprintf("Deliver 2 %s · %dg", f.material(l.Fruit).Name, f.school.Ranks[1].Cost)}}
}
func (f *fieldSession) reliefShift(l *reliefOrder, q questDef) {
	if f.Marks["shift:"+q.ID] == 0 && f.take(l.Fruit, 2) {
		f.questItem("shift:"+q.ID, 1)
		f.Gold += f.school.Ranks[1].Cost
		f.Progress.Message = l.Training
		f.detourHost = ""
	}
}

type supperOrder struct {
	reliefOrder
	Spice, Shop, Missing, Offer, Confirm, Retry string
	Dishes                                      []struct{ Item, Sample, Send, Call, Hint string }
}

func (f *fieldSession) checkSupper() error {
	l := &f.studiesB.supper
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	if len(l.Dishes) != 2 || l.Dishes[0].Item != l.pattern.Output || l.Dishes[0].Item == l.Dishes[1].Item || l.Job == "" || l.Offer == "" || l.Confirm == "" || l.Retry == "" || l.Missing == "" || f.seed(l.Fruit).Yield < 2 || f.economy.Vendor[l.Spice] <= 0 || f.place(l.Shop).Kind != "merchant" {
		return fmt.Errorf("invalid ferry menu")
	}
	for _, d := range l.Dishes {
		if !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
			return r.Output == d.Item && r.Profession == l.pattern.Profession && r.Level <= l.Rank
		}) || d.Send == "" || d.Call == "" || d.Hint == "" || f.material(d.Sample).Use != "Eat" || f.economy.Effects[f.rules.Supplies[d.Sample].Buff].Duration <= 0 {
			return fmt.Errorf("invalid ferry dish %s", d.Item)
		}
	}
	return nil
}

func (f *fieldSession) appendSupper(book []questDef) []questDef {
	l := &f.studiesB.supper
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok {
		return book
	}
	selected := f.Marks["pot:"+q.ID]
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case f.needsRank(&l.reliefOrder):
		f.reliefLead(&l.reliefOrder, &q)
	case f.count(l.Spice) == 0:
		q.To, q.Objective = l.Shop, l.Missing
	case selected > 0 && selected <= len(l.Dishes) && f.count(l.Dishes[selected-1].Item) > 0:
		q.To, q.Objective = l.Post, l.Confirm
	case f.count(l.Dishes[0].Item) > 0 || f.count(l.Dishes[1].Item) > 0:
		q.To, q.Objective = l.Post, l.Offer
	default:
		q.lessonRecipe = l.Recipe
		q.Description += " " + l.Missing
	}
	return append(book, q)
}
func (f *fieldSession) supperClaims(add func(string, questDef, string, int)) {
	l := &f.studiesB.supper
	if l.Quest.Level > len(f.rules.Levels) {
		return
	}
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] < q.Goal {
			add(l.Spice, q, "", 1)
			if i := f.Marks["pot:"+q.ID]; i > 0 && i <= len(l.Dishes) {
				add(l.Dishes[i-1].Item, q, "", 1)
			}
		}
	}
}
func (f *fieldSession) supperCraft(r fieldRecipe) {
	l := &f.studiesB.supper
	if l.Quest.Level > len(f.rules.Levels) || r.Profession != l.pattern.Profession {
		return
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || !f.done(q.ID) {
		return
	}
	i, key := f.Marks["pot:"+q.ID], "rationday:"+q.ID
	if i > 0 && i <= len(l.Dishes) && r.Output == l.Dishes[i-1].Item && f.Marks[key] < f.provisionDay() {
		f.give(l.Spice, 1)
		f.Marks[key] = f.provisionDay()
		f.Progress.Message += " · +1 " + f.material(l.Spice).Name
	}
}
func (f *fieldSession) supperCard() *councilCard {
	l := &f.studiesB.supper
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	s := f.place(l.Post)
	if !ok || f.detourHost != l.Post || !f.near(s) {
		return nil
	}
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: f.Lineup[f.Leader]}
	if f.needsRank(&l.reliefOrder) {
		f.reliefCard(&l.reliefOrder, q, c)
		return c
	}
	selected := f.Marks["pot:"+q.ID]
	if selected > 0 && selected <= len(l.Dishes) {
		d := l.Dishes[selected-1]
		if f.count(d.Item) > 0 && f.count(l.Spice) > 0 {
			token, w := f.supplyRisk(q.ID, map[string]int{d.Item: 1, l.Spice: 1})
			c.Clue = d.Hint + " " + l.Confirm
			if f.Marks["miss:"+q.ID] > 0 {
				c.Clue = l.Retry
			}
			c.Question = w
			for i, v := range l.Dishes {
				buff := f.rules.Supplies[v.Sample].Buff
				e := f.economy.Effects[buff]
				c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:serve:%d:%d:%d:%d%s", q.Event, selected, i, f.count(d.Item), f.count(l.Spice), token), Label: v.Call + " · " + (gearStats{e.Power, e.Armor, e.Mana}).label()})
			}
			return c
		}
	}
	c.Clue = l.Offer
	for i, d := range l.Dishes {
		if f.count(d.Item) > 0 && f.count(l.Spice) > 0 {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:pot:%d", q.Event, i), Label: d.Send})
		}
	}
	if len(c.Replies) == 0 {
		c.Clue = q.Objective + " " + l.Missing
	}
	return c
}
func (f *fieldSession) supperReply(action string) {
	c := f.supperCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.supper
	q := l.forHero(c.HeroID)
	if f.needsRank(&l.reliefOrder) {
		f.reliefShift(&l.reliefOrder, q)
		return
	}
	for j, d := range l.Dishes {
		if action == fmt.Sprintf("reply:%s:pot:%d", q.Event, j) {
			f.Marks["pot:"+q.ID] = j + 1
			if f.Marks[q.Event] == 0 {
				f.questItem(q.Event, 1)
			}
			f.Progress.Message = d.Hint
			f.dirty = true
			return
		}
	}
	if f.Marks["pot:"+q.ID] != i+1 {
		f.questItem("miss:"+q.ID, 1)
		f.Progress.Message = l.Retry
		return
	}
	d := l.Dishes[i]
	f.take(d.Item, 1)
	f.take(l.Spice, 1)
	f.give(d.Sample, 1)
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote + " · +1 " + f.material(d.Sample).Name
	f.detourHost = ""
}
