package main

import (
	"fmt"
	"slices"
)

type farmOrder struct {
	Crop, Recipe, Sow, Feed, Grow, Clear, Train, Make, Recover string
	dressing                                                   fieldRecipe
}

func (l *workshopLesson) handoffStage() int {
	if l.Farm != nil {
		return 3
	}
	return l.craftStage() + 1
}

func (l *workshopLesson) delivery() string {
	if l.Farm != nil {
		return l.Farm.dressing.Output
	}
	return l.pattern.Output
}

func (f *fieldSession) checkFarmOrder(l *workshopLesson) error {
	a := l.Farm
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == a.Recipe })
	seed := f.seed(a.Crop)
	if i < 0 || l.Source != "" || l.Recovery != nil || seed.ID == "" || seed.Stock != "" || a.Sow == "" || a.Feed == "" || a.Grow == "" || a.Clear == "" || a.Train == "" || a.Make == "" || a.Recover == "" {
		return fmt.Errorf("invalid farm order %q", l.Quest.ID)
	}
	a.dressing = f.economy.Recipes[i]
	r := a.dressing
	if _, ok := f.school.Secondary[r.Profession]; !ok || r.Level != 1 || r.Station != f.place(l.Quest.To).Kind || r.Needs[a.Crop] != 1 || f.material(r.Output).ID == "" {
		return fmt.Errorf("invalid dressing %q", a.Recipe)
	}
	return nil
}

func (f *fieldSession) cropOrder(crop string) string {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Farm == nil || l.Farm.Crop != crop {
			continue
		}
		q, ok := f.workshopQuest(l)
		if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 1 {
			return q.Event
		}
	}
	return ""
}

func (f *fieldSession) harvestOrder(b farmBed) {
	if b.Order == "" || f.Marks[b.Order] != 1 {
		return
	}
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Farm == nil || l.Farm.Crop != b.ID {
			continue
		}
		for _, h := range f.heroes {
			q := l.forHero(h.ID)
			if q.Event == b.Order && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) {
				f.questItem(q.Event, 1)
				return
			}
		}
	}
}

func (f *fieldSession) farmOrderDirections(l *workshopLesson, q *questDef) bool {
	a := l.Farm
	switch f.Marks[q.Event] {
	case 1:
		var fresh, empty, soon string
		for _, site := range f.world.Sites {
			if site.Kind != "plant" {
				continue
			}
			b := f.Beds[site.ID]
			if b.Order == q.Event {
				q.To, q.Objective = site.ID, a.Grow
				return true
			}
			if b.ID == "" && empty == "" {
				empty = site.ID
			}
			if b.ID == a.Crop && !b.Fed && !b.Watered && b.Due > f.Elapsed {
				fresh = site.ID
			}
			if soon == "" || b.Due < f.Beds[soon].Due {
				soon = site.ID
			}
		}
		if f.count(l.pattern.Output) < 1 {
			return false
		}
		switch {
		case fresh != "":
			q.To, q.Objective = fresh, a.Feed
		case empty != "":
			q.To, q.Objective = empty, a.Sow
		default:
			q.To, q.Objective = soon, a.Clear
		}
		return true
	case 2, 3:
		r := a.dressing
		switch {
		case f.Marks[q.Event] == 3 && f.count(r.Output) > 0:
			q.To, q.Objective = l.Post, l.Direction
		case f.count(a.Crop) == 0:
			q.To, q.Objective, q.lessonIngredient = l.Vendor, a.Recover, a.Crop
		case !f.hasProfession(r.Profession):
			q.Objective = a.Train
		default:
			q.Objective, q.lessonRecipe = a.Make, r.ID
		}
		return true
	}
	return false
}

func (f *fieldSession) farmOrderClaims(l *workshopLesson, q questDef, owner string, add func(string, questDef, string, int)) bool {
	switch f.Marks[q.Event] {
	case 1:
		for _, b := range f.Beds {
			if b.Order == q.Event {
				return true
			}
		}
		if f.count(l.pattern.Output) > 0 {
			add(l.pattern.Output, q, "", 1)
			return true
		}
	case 2, 3:
		r := l.Farm.dressing
		if f.Marks[q.Event] == 3 && f.count(r.Output) > 0 {
			add(r.Output, q, "", 1)
		} else {
			recipe := ""
			if owner == q.ID {
				recipe = r.ID
			}
			add(l.Farm.Crop, q, recipe, 1)
		}
		return true
	}
	return false
}
