package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type fishingLesson struct {
	Quest                                                      questDef
	Recipe, Vendor, Shopping, Replace, Pack, Cast, Play, Retry string
	Materials, Banks                                           []string
	fly                                                        fieldRecipe
}

func (f *fieldSession) initFishingLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_fishing_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.fishingLesson
	if err = json.Unmarshal(data, l); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Goal != 3 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.XP <= 0 || q.Gold < 0 || q.Campaign || q.Name == "" || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || f.place(l.Vendor).Kind != "merchant" || l.Shopping == "" || l.Replace == "" || l.Pack == "" || l.Cast == "" || l.Play == "" || l.Retry == "" {
		return fmt.Errorf("invalid fishing lesson %q", q.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("missing fly pattern %q", l.Recipe)
	}
	l.fly = f.economy.Recipes[i]
	r := l.fly
	if r.Level != 1 || !slices.Contains(f.school.Common, r.Profession) || f.economy.Specialties[r.Profession].Preparation != r.Output || f.place(q.To).Kind != r.Station || len(l.Materials) != 2 || l.Materials[0] == l.Materials[1] || len(r.Needs) != 2 || len(l.Banks) != 2 || l.Banks[0] == l.Banks[1] {
		return fmt.Errorf("invalid fly pattern %q", l.Recipe)
	}
	for _, id := range l.Materials {
		if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], id); !ok || r.Needs[id] != 1 {
			return fmt.Errorf("missing fly material %q", id)
		}
	}
	for _, id := range l.Banks {
		n := f.economy.Nodes[id]
		if n.Profession != r.Profession || f.economy.Husbandry.Waters[id].Land < 1 || !slices.ContainsFunc(f.economy.Recipes, func(c fieldRecipe) bool { return c.Station == "cook" && c.Level == 1 && c.Needs[n.Item] == 1 }) {
			return fmt.Errorf("missing edible catch at %q", id)
		}
	}
	return nil
}

func (l *fishingLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "angling:" + q.ID
	return q
}

func (f *fieldSession) fishingQuest() (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	l := &f.fishingLesson
	q := l.forHero(f.Lineup[f.Leader])
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.fly.Profession) >= l.fly.Level
}

func (f *fieldSession) appendFishingLesson(book []questDef) []questDef {
	q, ok := f.fishingQuest()
	if !ok {
		return book
	}
	l := &f.fishingLesson
	stage := f.Marks[q.Event]
	switch {
	case f.done(q.ID) || stage >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case stage == 2 || stage == 1 && f.Prepared[l.fly.Profession]:
		q.Objective = l.Cast
		if stage == 2 {
			q.Objective = l.Retry
		}
		q.To = l.Banks[0]
		for _, bank := range l.Banks {
			if line := f.Lines[bank]; line.Lesson == q.ID {
				q.To, q.Objective = bank, l.Play
				break
			}
			if f.Refill[q.To] > f.Elapsed && f.Refill[bank] < f.Refill[q.To] {
				q.To = bank
			}
		}
	case stage == 1 && f.count(l.fly.Output) > 0:
		q.To, q.Objective = "", l.Pack
	default:
		q.lessonRecipe = l.Recipe
		for _, item := range l.Materials {
			if f.count(item) < l.fly.Needs[item] {
				q.To, q.Objective, q.lessonIngredient, q.lessonRecipe = l.Vendor, l.Shopping, item, ""
				break
			}
		}
		if stage == 1 {
			q.Description = l.Replace + " " + q.Description
		}
	}
	return append(book, q)
}

func (f *fieldSession) fishingClaims(add func(string, questDef, string, int)) {
	l := &f.fishingLesson
	owner, _ := f.fishingQuest()
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= 2 {
			continue
		}
		if f.Marks[q.Event] == 1 {
			if f.Prepared[l.fly.Profession] {
				continue
			}
			if f.count(l.fly.Output) > 0 {
				add(l.fly.Output, q, "", 1)
				continue
			}
		}
		recipe := ""
		if q.ID == owner.ID {
			recipe = l.Recipe
			if len(f.craftOrders("craft:"+recipe)) > 0 {
				recipe = "keep:" + recipe
			}
		}
		for item, n := range l.fly.Needs {
			add(item, q, recipe, n)
		}
	}
}

func (f *fieldSession) fishingCraft(r fieldRecipe) {
	if r.ID != f.fishingLesson.Recipe {
		return
	}
	q, ok := f.fishingQuest()
	if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
		f.questItem(q.Event, 1)
	}
}

func (f *fieldSession) lessonLine(site string) string {
	l := &f.fishingLesson
	if !slices.Contains(l.Banks, site) {
		return ""
	}
	q, ok := f.fishingQuest()
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return ""
	}
	if f.Marks[q.Event] == 1 && f.Prepared[l.fly.Profession] {
		f.questItem(q.Event, 1)
	}
	if f.Marks[q.Event] == 2 {
		return q.ID
	}
	return ""
}

func (f *fieldSession) landLessonFish(owner, site string) {
	if owner == "" || !slices.Contains(f.fishingLesson.Banks, site) {
		return
	}
	q, ok := f.fishingQuest()
	if ok && q.ID == owner && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 2 {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + q.ReturnNote
	}
}
