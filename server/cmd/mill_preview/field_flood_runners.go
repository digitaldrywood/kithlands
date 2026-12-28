package main

import (
	"fmt"
	"slices"
	"strings"
)

type runnerOrder struct {
	tradeOrder
	Ore, Wax, Clue, Wrong, Right, Retry, Visit, Supply, Guide, Lend, Return, Passage, Open string
}

func (l *tradeOrder) owns(id string) bool {
	return id != "" && (id == l.Post || slices.Contains(l.Extra, id))
}

func (f *fieldSession) checkRunners() error {
	l := &f.studiesB.boots
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	if len(l.Extra) != 1 || r.fittedOutput.Slot != "feet" || r.fittedOutput.ArmorType != "Leather" || l.Rank != 3 || len(r.Needs) != 3 || r.Needs[f.leatherLesson.cure.Output] != 1 || r.Needs[l.Ore] != 1 || r.Needs[l.Wax] != 1 || len(f.economy.valeSources[l.Ore]) == 0 || len(f.economy.valeSources[l.Wax]) == 0 || l.Clue == "" || l.Wrong == "" || l.Right == "" || l.Retry == "" || l.Visit == "" || l.Supply == "" || l.Guide == "" || l.Return == "" || !strings.Contains(l.Lend, "%s") || !strings.Contains(l.Passage, "%s") || l.Open == "" {
		return fmt.Errorf("invalid runners trail")
	}
	return nil
}

func (f *fieldSession) trailBoots() *fieldItem {
	l := &f.studiesB.boots
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.Slot == l.pattern.fittedOutput.Slot && g.ArmorType == l.pattern.fittedOutput.ArmorType && !g.protected() && f.oneTimeReward(*g) == "" {
			return g
		}
	}
	return nil
}
func (f *fieldSession) appendRunners(book []questDef) []questDef {
	l := &f.studiesB.boots
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] == 0:
		q.To = l.Post
	case f.trailBoots() == nil:
		q.Objective = l.Supply
		switch {
		case f.count(f.leatherLesson.cure.Output) < 1:
			q.lessonRecipe = f.leatherLesson.Recipe
		case f.count(l.Ore) == 0:
			q.To = f.ingredientSite(l.Ore).ID
		case f.count(l.Wax) == 0:
			q.To = f.ingredientSite(l.Wax).ID
		default:
			q.lessonRecipe = l.Recipe
		}
	default:
		q.To, q.Objective = l.Extra[0], l.Visit
	}
	return append(book, q)
}
func (f *fieldSession) runnerDest(id string) string {
	l := &f.studiesB.boots
	if f.inBattle() || f.departed() || f.homelandID() != "" || len(f.rules.Levels) < l.Quest.Level {
		return ""
	}
	for _, h := range f.heroes {
		if f.done(l.Quest.ID + "_" + h.ID) {
			if id == l.Post {
				return l.Extra[0]
			}
			return l.Post
		}
	}
	return ""
}
func (f *fieldSession) runnerOption(site fieldSite) (option, bool) {
	l := &f.studiesB.boots
	if q, ok := f.tradeOrderAt(&l.tradeOrder); ok && (f.Marks[q.Event] == 0) == (site.ID == l.Post) {
		return option{ID: site.ID, Label: q.Name}, true
	}
	if d := f.runnerDest(site.ID); d != "" {
		return option{ID: site.ID, Label: fmt.Sprintf(l.Passage, f.place(d).Name)}, true
	}
	return option{}, false
}
func (f *fieldSession) runnerCard() *councilCard {
	l := &f.studiesB.boots
	s := f.place(f.detourHost)
	if _, ok := f.runnerOption(s); !ok || !f.near(s) {
		return nil
	}
	h := f.Lineup[f.Leader]
	c := &councilCard{Name: s.Name, Quest: l.Quest.Name, HeroID: h}
	if q, ok := f.tradeOrderAt(&l.tradeOrder); ok && (f.Marks[q.Event] == 0) == (s.ID == l.Post) {
		if s.ID == l.Post {
			c.Clue = l.Clue
			if f.Marks["smear:"+q.ID] > 0 {
				c.Question = l.Retry
			}
			c.Replies = []answer{{ID: q.Event + ":west", Label: l.Wrong}, {ID: q.Event + ":east", Label: l.Right}}
		} else {
			c.Clue = l.Guide
			if g := f.trailBoots(); g != nil {
				c.Replies = []answer{{ID: q.Event + ":lend:" + g.ID, Label: fmt.Sprintf(l.Lend, g.Name)}}
			} else {
				c.Question = l.Supply
			}
		}
	}
	if d := f.runnerDest(s.ID); d != "" {
		c.Replies = append(c.Replies, answer{ID: "ford:" + s.ID, Label: fmt.Sprintf(l.Passage, f.place(d).Name)})
		if c.Clue == "" {
			c.Clue = l.Open
		}
	}
	return c
}
func (f *fieldSession) runnerReply(action string) {
	c := f.runnerCard()
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action }) {
		return
	}
	l := &f.studiesB.boots
	q := l.forHero(c.HeroID)
	if action == "reply:ford:"+f.detourHost {
		dest := f.runnerDest(f.detourHost)
		f.detourHost = ""
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = l.Open
		return
	}
	if action == "reply:"+q.Event+":west" {
		f.questItem("smear:"+q.ID, 1)
		return
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Visit
	if f.Marks[q.Event] == q.Goal {
		f.Progress.Message = l.Return + " " + q.ReturnNote
	}
}
