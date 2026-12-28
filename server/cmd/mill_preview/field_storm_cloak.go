package main

import (
	"fmt"
	"slices"
	"strings"
)

type stormCloakOrder struct {
	tradeOrder
	Linen, Herbalism, Spin, Sample, Buy, Quote, Visit, Forecast, Result, Spare string
	Price                                                                      int
	Routes                                                                     []struct {
		Site, Name string
		Forecast   []string
	}
}

func (f *fieldSession) checkStormCloak() error {
	l := &f.studiesB.cloak
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	if r.fittedOutput == nil || r.fittedOutput.Slot != "cloak" || len(r.Needs) != 2 || r.Needs[l.Linen] != 2 || r.Needs[f.economy.Specialties[l.Herbalism].Rare] != 1 || !slices.Contains(f.school.Primary[r.Profession], l.Herbalism) || l.Price <= f.material(f.economy.Specialties[l.Herbalism].Rare).Value {
		return fmt.Errorf("invalid storm cloak recipe")
	}
	if l.Spin == "" || strings.Count(l.Sample, "%d") != 2 || !strings.Contains(l.Sample, "%s") || !strings.Contains(l.Buy, "%d") || !strings.Contains(l.Forecast, "%s") || l.Visit == "" || l.Quote == "" || l.Result == "" || l.Spare == "" || len(l.Routes) != 2 || l.Routes[0].Site == l.Routes[1].Site {
		return fmt.Errorf("invalid storm cloak")
	}
	for _, route := range l.Routes {
		if f.place(route.Site).ID == "" || route.Name == "" || len(route.Forecast) == 0 {
			return fmt.Errorf("invalid watch shelter")
		}
	}
	for _, sky := range f.almanac.Places["vale"].Weather {
		if slices.Contains(l.Routes[0].Forecast, sky) == slices.Contains(l.Routes[1].Forecast, sky) {
			return fmt.Errorf("unmatched forecast %q", sky)
		}
	}
	return nil
}
func (f *fieldSession) appendStormCloak(book []questDef) []questDef {
	l := &f.studiesB.cloak
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks["shelter:"+q.ID]; n > 0 && n <= len(l.Routes) {
			q.Benefit = l.Routes[n-1].Name
		}
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] > 0:
		q.To, q.Objective = l.Post, l.Visit
	case f.count(l.Linen) < l.pattern.Needs[l.Linen]:
		q.Objective = l.Spin
		for _, lesson := range f.workshopLessons.Orders {
			if lesson.Quest.ID == l.Prior {
				q.lessonRecipe = lesson.Recipe
				break
			}
		}
	case f.count(f.economy.Specialties[l.Herbalism].Rare) == 0:
		q.To, q.Objective = l.Post, fmt.Sprintf(l.Buy, l.Price)
		f.tradeOrderLead(&q, l.Herbalism, l.Sample)
		q.Description += " " + l.Quote + " " + fmt.Sprintf(l.Buy, l.Price)
	default:
		q.lessonRecipe = l.Recipe
	}
	return append(book, q)
}
func (f *fieldSession) stormCraft(r fieldRecipe) {
	l := &f.studiesB.cloak
	if r.ID != l.Recipe || len(f.Equipment) == 0 {
		return
	}
	item := &f.Equipment[len(f.Equipment)-1]
	if item.TemplateID != r.Output {
		return
	}
	item.Name = r.Name + " of the " + item.Affix
	item.Description = r.Description
	f.Progress.Message = item.Name
	f.tradeOrderCraft(&l.tradeOrder, r)
}
func (f *fieldSession) stormOption(site fieldSite) (option, bool) {
	l := &f.studiesB.cloak
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok {
		return option{}, false
	}
	if f.Marks[q.Event] > 0 {
		return option{ID: site.ID, Label: l.Visit}, true
	}
	return option{ID: site.ID, Label: fmt.Sprintf(l.Buy, l.Price)}, true
}
func (f *fieldSession) stormCard() *councilCard {
	l := &f.studiesB.cloak
	post := f.place(l.Post)
	if _, ok := f.stormOption(post); !ok || f.detourHost != l.Post || !f.near(post) {
		return nil
	}
	hero := f.Lineup[f.Leader]
	q := l.forHero(hero)
	c := &councilCard{Name: post.Name, Quest: q.Name, HeroID: hero}
	if f.Marks[q.Event] == 0 {
		c.Clue = l.Quote
		c.Question = fmt.Sprintf(l.Buy, l.Price)
		n := l.pattern.Needs[l.Linen]
		if f.count(l.Linen) < n {
			c.Question = l.Spin
			return c
		}
		if f.Gold < l.Price {
			return c
		}
		token, warning := f.supplyRisk(q.ID, map[string]int{l.Linen: n})
		c.Replies = []answer{{ID: fmt.Sprintf("%s:commission:%d:%d%s", q.Event, f.Gold, f.count(l.Linen), token), Label: c.Question}}
		c.Question = warning
		return c
	}
	sky := f.skyReport().Next
	c.Clue = fmt.Sprintf(l.Forecast, sky)
	for _, route := range l.Routes {
		c.Replies = append(c.Replies, answer{ID: q.Event + ":" + sky + ":" + route.Site, Label: route.Name})
	}
	return c
}
func (f *fieldSession) stormReply(action string) {
	c := f.stormCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.cloak
	q := l.forHero(c.HeroID)
	if f.Marks[q.Event] == 0 {
		if !f.roomFor(companyBag) || !f.take(l.Linen, l.pattern.Needs[l.Linen]) {
			return
		}
		f.Gold -= l.Price
		f.keepBatch(l.pattern)
		f.stormCraft(l.pattern)
		f.practice(l.pattern.Profession, 1)
		f.Progress.Message += " · " + l.Visit
	} else {
		f.questItem("shelter:"+q.ID, i+1)
		f.Progress.Message = l.Result
		if slices.Contains(l.Routes[i].Forecast, f.skyReport().Next) {
			f.give(l.Linen, 1)
			f.Progress.Message += " " + l.Spare
		}
		f.Progress.Message += " " + q.ReturnNote
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
}
func (f *fieldSession) stormRest() string {
	l := &f.studiesB.cloak
	if len(f.rules.Levels) < l.Quest.Level {
		return ""
	}
	for _, h := range f.heroes {
		id := l.Quest.ID + "_" + h.ID
		n := f.Marks["shelter:"+id]
		if n <= 0 || n > len(l.Routes) || !f.done(id) {
			continue
		}
		route := l.Routes[n-1]
		p := f.place(route.Site).point
		if f.anchor().dist(p) <= f.rules.Rested.Radius && f.mesh.clear(f.anchor(), p) {
			return route.Name
		}
	}
	return ""
}
