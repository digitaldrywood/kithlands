package main

import (
	"fmt"
	"slices"
	"strings"
)

type geodeOrder struct {
	tradeOrder
	Guard, Stone, Amber, Shallow, Deep, Blocked, Cost, Brace, Dig, Shop, Buy, Ink, Find, Replace, Forge, ShallowReward, DeepReward string
	Price                                                                                                                          int
}

func (f *fieldSession) checkGeode() error {
	l := &f.studiesB.geode
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	if len(l.Extra) != 1 || l.Rank != 3 || r.ID != f.economy.Projects[r.Profession].Recipe.ID || r.Needs[l.Stone] != 1 || r.Needs[l.Amber] != 1 || r.Needs[f.inkLesson.ink.Output] != 1 || f.economy.Nodes[l.Stone].Profession != r.Profession || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == l.Guard }) || l.Price <= f.economy.Exchange.floors[f.inkLesson.ink.Output] || l.Shallow == "" || l.Deep == "" || l.Blocked == "" || l.Cost == "" || l.Brace == "" || l.Dig == "" || l.Shop == "" || !strings.Contains(l.Buy, "%d") || !strings.Contains(l.Ink, "%d") || l.Find == "" || l.Replace == "" || l.Forge == "" || l.ShallowReward == "" || l.DeepReward == "" {
		return fmt.Errorf("invalid quarry crew order")
	}
	return nil
}
func (f *fieldSession) appendGeode(book []questDef) []questDef {
	l := &f.studiesB.geode
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	route := f.Marks["crew:"+q.ID]
	if route == 1 {
		q.Benefit = l.ShallowReward
	} else if route == 2 {
		q.Benefit = l.DeepReward
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case route == 0:
		q.To = l.Post
		q.Description += " " + l.ShallowReward + " " + l.DeepReward
	case f.count(l.Stone) == 0:
		q.To, q.Objective = l.Stone, l.Replace
	case f.count(f.inkLesson.ink.Output) == 0:
		q.To, q.Objective = l.Post, fmt.Sprintf(l.Ink, l.Price)
		if route == 2 {
			q.To = l.Extra[0]
		}
	case f.count(l.Amber) == 0:
		q.To, q.Objective = f.ingredientSite(l.Amber).ID, l.Find
	default:
		q.lessonRecipe, q.Objective = l.Recipe, l.Forge
	}
	return append(book, q)
}
func (f *fieldSession) geodeOption(s fieldSite) (option, bool) {
	l := &f.studiesB.geode
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok {
		return option{}, false
	}
	n := f.Marks["crew:"+q.ID]
	if n == 0 {
		return option{ID: s.ID, Label: q.Name}, true
	}
	return option{ID: s.ID, Label: fmt.Sprintf(l.Buy, l.Price)}, (n == 1) == (s.ID == l.Post) && f.count(f.inkLesson.ink.Output) == 0
}
func (f *fieldSession) geodeCard() *councilCard {
	l := &f.studiesB.geode
	s := f.place(f.detourHost)
	if _, ok := f.geodeOption(s); !ok || !f.near(s) {
		return nil
	}
	h := f.Lineup[f.Leader]
	q := l.forHero(h)
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: h}
	if f.Marks[q.Event] == 1 {
		c.Clue = l.Shop
		buy := fmt.Sprintf(l.Buy, l.Price)
		if f.Gold >= l.Price {
			c.Replies = []answer{{ID: fmt.Sprintf("%s:ink:%d:%d:%d", q.Event, l.Price, f.Gold, f.Marks["inks:"+q.ID]), Label: buy}}
		} else {
			c.Question = buy
		}
	} else if s.ID == l.Post {
		c.Clue = l.Shallow
		ore := f.miningLesson.Ore
		if f.count(ore) < 2 {
			c.Question = l.Cost
			return c
		}
		token, w := f.supplyRisk(q.ID, map[string]int{ore: 2})
		c.Question = w
		c.Replies = []answer{{ID: fmt.Sprintf("%s:brace:%d%s", q.Event, f.count(ore), token), Label: l.Brace}}
	} else {
		c.Clue = l.Deep
		if slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == l.Guard && e.HP > 0 }) {
			c.Question = l.Blocked
			return c
		}
		c.Replies = []answer{{ID: q.Event + ":deep", Label: l.Dig}}
	}
	return c
}
func (f *fieldSession) geodeReply(action string) {
	c := f.geodeCard()
	if c == nil || len(c.Replies) != 1 || action != "reply:"+c.Replies[0].ID {
		return
	}
	l := &f.studiesB.geode
	q := l.forHero(c.HeroID)
	if f.Marks[q.Event] == 1 {
		f.Gold -= l.Price
		f.give(f.inkLesson.ink.Output, 1)
		f.questItem("inks:"+q.ID, 1)
		f.questItem("buy", 1)
		f.tradeEvent("trade")
	} else {
		n := 2
		if f.detourHost == l.Post {
			if !f.take(f.miningLesson.Ore, 2) {
				return
			}
			n = 1
		}
		f.questItem("crew:"+q.ID, n)
		f.give(l.Stone, 1)
		f.questItem(q.Event, 1)
	}
	if book := f.appendGeode(nil); len(book) != 0 {
		f.Progress.Message = book[0].Objective
		if book[0].To == f.detourHost {
			return
		}
	}
	f.detourHost = ""
}
func (f *fieldSession) geodeBonus(id string) {
	l := &f.studiesB.geode
	if len(f.rules.Levels) < l.Quest.Level || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return
	}
	q := l.forHero(f.Lineup[f.Leader])
	if !f.done(q.ID) || f.Marks["cutday:"+q.ID] >= f.provisionDay() {
		return
	}
	spec := f.economy.Specialties[l.pattern.Profession]
	item := ""
	switch f.Marks["crew:"+q.ID] {
	case 1:
		if slices.Contains(f.miningLesson.Cuts[0].Nodes, id) {
			item = spec.Preparation
		}
	case 2:
		if id == l.Stone {
			item = spec.Find
		}
	}
	if item != "" {
		f.Marks["cutday:"+q.ID] = f.provisionDay()
		f.give(item, 1)
		f.Progress.Message += " · +1 " + f.material(item).Name
	}
}
