package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type antitoxinOrder struct {
	tradeOrder
	Herbs, Hive, Sample, Visit, Quote, Buy, Poor                  string
	Diagnose, Healthy, Sick, Retry, Replace, Result, Clean, Cured string
	Price                                                         int
	Dose                                                          fieldItem
}

func (f *fieldSession) checkAntitoxin() error {
	l := &f.studiesB.medicine
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	s := f.economy.Specialties[l.Herbs]
	hive := f.economy.Nodes[l.Hive]
	if l.Price <= 0 || r.Needs[s.Rare] != 1 || r.Needs[hive.Item] != 1 || !slices.Contains(f.school.Primary[r.Profession], l.Herbs) || !slices.Contains(f.school.Common, hive.Profession) || f.place(l.Hive).ID == "" || l.Dose.ID == "" || l.Dose.Use == "" || l.Dose.Name == "" || f.material(l.Dose.ID).ID != "" {
		return fmt.Errorf("invalid antitoxin supply for %q", l.Quest.ID)
	}
	if l.Visit == "" || l.Quote == "" || !strings.Contains(l.Buy, "%d") || !strings.Contains(l.Poor, "%d") || strings.Count(l.Sample, "%d") != 2 || !strings.Contains(l.Sample, "%s") || l.Diagnose == "" || l.Healthy == "" || l.Sick == "" || l.Retry == "" || l.Replace == "" || l.Result == "" || l.Clean == "" || !strings.Contains(l.Cured, "%s") {
		return fmt.Errorf("missing directions for %q", l.Quest.ID)
	}
	return nil
}

func (f *fieldSession) antitoxinReady(q questDef) bool {
	return f.Marks[q.Event] == 1 && (f.Marks["base:"+q.ID] > 0 || f.count(f.studiesB.medicine.pattern.Output) > 0)
}

func (f *fieldSession) appendAntitoxin(book []questDef) []questDef {
	l := &f.studiesB.medicine
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || ok && f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 || f.Marks[q.Event] >= q.Goal {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.antitoxinReady(q):
		q.To, q.Objective = l.Post, l.Visit
	default:
		if f.Marks[q.Event] > 0 {
			q.Description = l.Replace + " " + q.Description
		}
		q.Description += " " + fmt.Sprintf(l.Buy, l.Price) + "."
		switch {
		case f.count(f.economy.Specialties[l.Herbs].Rare) == 0:
			f.tradeOrderLead(&q, l.Herbs, l.Sample)
		case f.count(f.economy.Nodes[l.Hive].Item) == 0:
			q.To = l.Hive
			q.Objective = f.harvestHint(f.place(l.Hive), f.economy.Nodes[l.Hive].Item, 1) + " · " + f.place(l.Hive).Name
		default:
			q.lessonRecipe = l.Recipe
		}
	}
	return append(book, q)
}

func (f *fieldSession) antitoxinOption(site fieldSite) (option, bool) {
	l := &f.studiesB.medicine
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok {
		return option{}, false
	}
	label := l.Visit
	if !f.antitoxinReady(q) {
		label = fmt.Sprintf(l.Buy, l.Price)
	}
	return option{ID: site.ID, Label: label}, true
}

func (f *fieldSession) antitoxinReview() *councilCard {
	l := &f.studiesB.medicine
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok || f.detourHost != l.Post || !f.near(f.place(l.Post)) {
		return nil
	}
	c := &councilCard{Name: f.place(l.Post).Name, HeroID: f.Lineup[f.Leader], Quest: q.Name}
	if !f.antitoxinReady(q) {
		c.Clue = l.Quote
		if f.Gold < l.Price {
			c.Question = fmt.Sprintf(l.Poor, l.Price)
			return c
		}
		c.Replies = []answer{{ID: fmt.Sprintf("%s:buy:%d:%d", q.Event, l.Price, f.Gold), Label: fmt.Sprintf(l.Buy, l.Price)}}
		return c
	}
	c.Clue = l.Diagnose
	id := q.Event + ":prepared"
	if f.Marks["base:"+q.ID] == 0 {
		id, c.Question = f.tradeOrderReview(&l.tradeOrder, q)
	}
	if f.Marks["retry:"+q.ID] > 0 {
		c.Question = strings.TrimSpace(l.Retry + " " + c.Question)
	}
	c.Replies = []answer{{ID: id + ":pip", Label: l.Healthy}, {ID: id + ":ned", Label: l.Sick}}
	return c
}

func (f *fieldSession) antitoxinReply(action string) {
	card := f.antitoxinReview()
	if card == nil || !slices.ContainsFunc(card.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	l := &f.studiesB.medicine
	q := l.forHero(card.HeroID)
	if !f.antitoxinReady(q) {
		f.Gold -= l.Price
		f.questItem("base:"+q.ID, 1)
		if f.Marks[q.Event] == 0 {
			f.questItem(q.Event, 1)
		}
		f.Progress.Message = l.Visit
		return
	}
	if strings.HasSuffix(action, ":pip") {
		f.Marks["retry:"+q.ID] = 1
		f.Progress.Message = l.Retry
		f.dirty = true
		return
	}
	if f.Marks["base:"+q.ID] == 0 && !f.take(l.pattern.Output, 1) {
		return
	}
	delete(f.Marks, "base:"+q.ID)
	f.questItem(q.Event, 1)
	f.practice(l.pattern.Profession, 1)
	f.detourHost = ""
	f.Progress.Message = l.Result + " " + q.ReturnNote
}

func (f *fieldSession) antitoxinOwner() (string, int) {
	l := &f.studiesB.medicine
	if len(f.rules.Levels) < l.Quest.Level {
		return "", 0
	}
	first, n := "", 0
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if !f.done(q.ID) || f.Marks["used:"+q.ID] > 0 {
			continue
		}
		if first == "" {
			first = q.ID
		}
		n++
	}
	return first, n
}

func (f *fieldSession) antitoxinCard(v *fieldFrame) {
	if _, n := f.antitoxinOwner(); n > 0 {
		item := f.studiesB.medicine.Dose
		item.Quantity = n
		v.Inventory = append(v.Inventory, item)
	}
}

func (f *fieldSession) useAntitoxin(id string) bool {
	l := &f.studiesB.medicine
	if id == "" || id != l.Dose.ID {
		return false
	}
	owner, n := f.antitoxinOwner()
	if n == 0 || f.departed() || f.Leader < 0 || f.Leader >= f.Progress.Size || f.Progress.HP[f.Leader] <= 0 || f.rider != "" || f.channeling(f.Leader) || f.gathering != "" || f.helping != "" {
		return true
	}
	j, key := f.dispelTarget(f.Leader, []string{"poison"})
	if j < 0 {
		f.Progress.Message = l.Clean
		return true
	}
	delete(f.Cooldowns, key)
	f.questItem("used:"+owner, 1)
	f.events = append(f.events, fieldEvent{Kind: "ward", Actor: strconv.Itoa(f.Leader), Target: strconv.Itoa(j)})
	f.Progress.Message = fmt.Sprintf(l.Cured, f.hero(f.Lineup[j]).Name)
	return true
}
