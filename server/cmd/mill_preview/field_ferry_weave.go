package main

import (
	"fmt"
	"slices"
	"strings"
)

type ferryWeaveOrder struct {
	tradeOrder
	Farming, Fibre, Bed, Plant, Fishing, Pearl, Linen                                          string
	Price                                                                                      int
	Quote, Restock, Woven, Buy, Poor, Lead, Visit, Replace, Fit, Cord, Lining, Claimed, Result string
}

func (f *fieldSession) checkFerryWeave() error {
	l := &f.studiesB.weave
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	for trade, text := range map[string]string{l.Farming: l.Fibre, l.Fishing: l.Pearl} {
		if !slices.Contains(f.school.Common, trade) || l.pattern.Needs[f.economy.Specialties[trade].Rare] != 1 || strings.Count(text, "%d") != 2 || !strings.Contains(text, "%s") {
			return fmt.Errorf("invalid supply route for %q", trade)
		}
	}
	if f.place(l.Bed).Kind != "plant" || l.Plant == "" || l.pattern.Needs[l.Linen] != 1 || l.Price <= f.material(l.Linen).Value || !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.Output == l.Linen && r.Profession != l.pattern.Profession }) {
		return fmt.Errorf("invalid guild supply for %q", l.Quest.ID)
	}
	if l.Quote == "" || l.Restock == "" || l.Woven == "" || !strings.Contains(l.Buy, "%d") || !strings.Contains(l.Poor, "%d") || !strings.Contains(l.Lead, "%d") || l.Visit == "" || l.Replace == "" || l.Fit == "" || l.Cord == "" || l.Lining == "" || l.Claimed == "" || l.Result == "" {
		return fmt.Errorf("missing fitting directions for %q", l.Quest.ID)
	}
	return nil
}

func (f *fieldSession) cordClaim() string {
	l := &f.studiesB.weave
	for _, h := range f.heroes {
		id := l.Quest.ID + "_" + h.ID
		if f.Marks["cord:"+id] > 0 {
			return id
		}
	}
	return ""
}

func (f *fieldSession) weaverSpace(id string) int {
	l := &f.studiesB.weave
	if l.Quest.ID == "" || id == "" {
		return 0
	}
	if id == companyBag {
		if q := f.cordClaim(); q != "" && f.done(q) {
			return 1
		}
		return 0
	}
	q := l.Quest.ID + "_" + id
	if f.Marks["lining:"+q] > 0 && f.done(q) {
		return 1
	}
	return 0
}

func (f *fieldSession) appendFerryWeave(book []questDef) []questDef {
	l := &f.studiesB.weave
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	if f.Marks["cord:"+q.ID] > 0 {
		q.Benefit = l.Cord
	} else if f.Marks["lining:"+q.ID] > 0 || f.cordClaim() != "" {
		q.Benefit = l.Lining
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] > 0 && f.count(l.pattern.Output) > 0:
		q.To, q.Objective = l.Post, l.Visit
	default:
		if f.Marks[q.Event] > 0 {
			q.Description = l.Replace + " " + q.Description
		}
		switch {
		case f.count(f.economy.Specialties[l.Farming].Rare) == 0:
			q.To, q.Objective = l.Bed, l.Plant
			f.tradeOrderLead(&q, l.Farming, l.Fibre)
		case f.count(f.economy.Specialties[l.Fishing].Rare) == 0:
			f.tradeOrderLead(&q, l.Fishing, l.Pearl)
		case f.count(l.Linen) == 0:
			q.To, q.Objective = l.Post, fmt.Sprintf(l.Lead, l.Price)
		default:
			q.lessonRecipe = l.Recipe
		}
	}
	return append(book, q)
}

func (f *fieldSession) ferryWeaveOption(site fieldSite) (option, bool) {
	l := &f.studiesB.weave
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || f.inBattle() {
		return option{}, false
	}
	if !f.done(q.ID) {
		if f.Marks["accepted:"+q.ID] == 0 || f.Marks[q.Event] >= q.Goal {
			return option{}, false
		}
		if f.Marks[q.Event] == 1 && f.count(l.pattern.Output) > 0 {
			return option{ID: site.ID, Label: l.Visit}, true
		}
	}
	if f.count(l.Linen) == 0 {
		return option{ID: site.ID, Label: fmt.Sprintf(l.Buy, l.Price)}, true
	}
	return option{}, false
}

func (f *fieldSession) ferryWeaveCard() *councilCard {
	l := &f.studiesB.weave
	site := f.place(l.Post)
	if _, ok := f.ferryWeaveOption(site); !ok || f.detourHost != l.Post || !f.near(site) {
		return nil
	}
	hero := f.Lineup[f.Leader]
	q := l.forHero(hero)
	c := &councilCard{Name: site.Name, HeroID: hero, Quest: q.Name}
	if f.done(q.ID) || f.Marks[q.Event] == 0 || f.count(l.pattern.Output) == 0 {
		c.Clue = l.Quote
		if f.done(q.ID) {
			c.Clue = l.Restock
		}
		if f.Gold < l.Price {
			c.Question = fmt.Sprintf(l.Poor, l.Price)
			return c
		}
		c.Replies = []answer{{ID: fmt.Sprintf("%s:linen:%d:%d:%d:%d", q.Event, l.Price, f.Gold, f.Marks[q.Event], f.Marks["linen:"+q.ID]), Label: fmt.Sprintf(l.Buy, l.Price)}}
		return c
	}
	c.Clue = l.Fit
	id, warning := f.tradeOrderReview(&l.tradeOrder, q)
	c.Question = warning
	if f.cordClaim() == "" {
		c.Replies = append(c.Replies, answer{ID: id + ":cord", Label: l.Cord})
	} else {
		c.Question = strings.TrimSpace(l.Claimed + " " + warning)
	}
	c.Replies = append(c.Replies, answer{ID: id + ":lining", Label: l.Lining})
	return c
}

func (f *fieldSession) ferryWeaveReply(action string) {
	c := f.ferryWeaveCard()
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	l := &f.studiesB.weave
	q := l.forHero(c.HeroID)
	if strings.HasPrefix(action, "reply:"+q.Event+":linen:") {
		f.Gold -= l.Price
		f.give(l.Linen, 1)
		f.questItem("linen:"+q.ID, 1)
		if f.done(q.ID) {
			f.Progress.Message = l.Woven
		} else if book := f.appendFerryWeave(nil); len(book) > 0 {
			f.Progress.Message = book[0].Objective
		}
		f.detourHost = ""
		return
	}
	if !f.take(l.pattern.Output, 1) {
		return
	}
	if strings.HasSuffix(action, ":cord") {
		f.questItem("cord:"+q.ID, 1)
	} else {
		f.questItem("lining:"+q.ID, 1)
	}
	f.questItem(q.Event, 1)
	f.practice(l.pattern.Profession, 1)
	f.detourHost = ""
	f.Progress.Message = l.Result + " " + q.ReturnNote
}
