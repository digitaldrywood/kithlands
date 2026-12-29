package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type leatherLesson struct {
	Sling                                                                    millSling
	Quest                                                                    questDef
	Recipe, Vendor, Purchase, Training, Patch, Instructions, Replace, Result string
	Ingredients                                                              []string
	cure                                                                     fieldRecipe
}

func (f *fieldSession) initLeatherLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_leather_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.leatherLesson
	if err = json.Unmarshal(data, l); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Goal != 2 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.XP <= 0 || q.Gold < 0 || q.Campaign || q.Name == "" || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || f.place(l.Vendor).Kind != "merchant" || l.Purchase == "" || l.Training == "" || l.Patch == "" || l.Instructions == "" || l.Replace == "" || l.Result == "" {
		return fmt.Errorf("invalid leather lesson %q", q.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("missing leather cure %q", l.Recipe)
	}
	l.cure = f.economy.Recipes[i]
	r := l.cure
	if r.Level != 1 || r.Profession == "" || r.Station != "craft" || f.place(q.To).Kind != r.Station || len(r.Needs) != 2 || len(l.Ingredients) != 2 || l.Ingredients[0] == l.Ingredients[1] || f.material(r.Output).ID == "" {
		return fmt.Errorf("invalid leather cure %q", l.Recipe)
	}
	for _, id := range l.Ingredients {
		if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], id); !ok || r.Needs[id] != 1 || len(f.economy.valeSources[id]) == 0 {
			return fmt.Errorf("missing leather supplier for %q", id)
		}
	}
	return f.checkSling()
}

func (l *leatherLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "leather_lesson:" + q.ID
	return q
}

func (f *fieldSession) leatherQuest() (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	l := &f.leatherLesson
	q := l.forHero(f.Lineup[f.Leader])
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.cure.Profession) >= l.cure.Level
}

func (f *fieldSession) appendLeatherLesson(book []questDef) []questDef {
	q, eligible := f.leatherQuest()
	if q.Event == "" || !eligible && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	l := &f.leatherLesson
	r := l.cure
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !eligible:
		q.To, q.Objective = l.Vendor, l.Training
	case f.Marks[q.Event] == 1 && f.count(r.Output) > 0:
		q.lessonRecipe = "quest_" + q.ID
		q.Objective = l.Patch + " · " + f.place(q.To).Name
		q.Description = l.Instructions
	default:
		q.lessonRecipe = r.ID
		for _, item := range l.Ingredients {
			if f.count(item) >= r.Needs[item] {
				continue
			}
			q.lessonRecipe = ""
			site := f.ingredientSite(item)
			if f.hasProfession(f.economy.Nodes[site.ID].Profession) && f.Refill[site.ID] <= f.Elapsed {
				q.To = site.ID
				q.Objective = f.harvestHint(site, item, 1) + " · " + site.Name
			} else {
				q.To, q.lessonIngredient, q.Objective = l.Vendor, item, f.material(item).Name
			}
			q.Objective += " · " + l.Purchase
			break
		}
		if f.Marks[q.Event] == 1 {
			q.Description = l.Replace + " " + q.Description
		}
	}
	return f.appendSling(append(book, q))
}

func (f *fieldSession) leatherClaims(add func(string, questDef, string, int)) {
	l := &f.leatherLesson
	owner, eligible := f.leatherQuest()
	for _, h := range f.heroes {
		s := l.Sling.forHero(h.ID)
		if f.Marks["accepted:"+s.ID] > 0 && !f.done(s.ID) && f.progress(s) == 0 {
			add(l.cure.Output, s, "", 1)
		}
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= q.Goal {
			continue
		}
		if f.Marks[q.Event] == 1 && f.count(l.cure.Output) > 0 {
			add(l.cure.Output, q, "quest_"+q.ID, 1)
			continue
		}
		recipe := ""
		if eligible && q.ID == owner.ID {
			recipe = l.Recipe
			if len(f.craftOrders("craft:"+recipe)) > 0 {
				recipe = "keep:" + recipe
			}
		}
		for item, n := range l.cure.Needs {
			add(item, q, recipe, n)
		}
	}
}

func (f *fieldSession) leatherCraft(r fieldRecipe) {
	if r.ID != f.leatherLesson.Recipe {
		return
	}
	q, eligible := f.leatherQuest()
	if eligible && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
		f.questItem(q.Event, 1)
	}
}

func (f *fieldSession) leatherPatch(site fieldSite) (fieldRecipe, bool) {
	l := &f.leatherLesson
	if site.ID != l.Quest.To {
		return fieldRecipe{}, false
	}
	q, eligible := f.leatherQuest()
	hide := l.cure.Output
	if !eligible || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] != 1 || f.count(hide) < 1 {
		return fieldRecipe{}, false
	}
	r := fieldRecipe{ID: "quest_" + q.ID, Name: l.Patch, Level: l.cure.Level, Profession: l.cure.Profession, Station: site.Kind, StationName: site.Name, Icon: q.Icon, Description: l.Instructions, Ingredients: f.material(hide).Name + " ×1", Needs: map[string]int{hide: 1}, Stocked: true, CanMake: !f.inBattle()}
	if token, warning := f.supplyRisk(q.ID, r.Needs); warning != "" {
		r.BatchReview = &guildLot{Command: "make:" + r.ID + token, Label: l.Patch, Detail: r.Name + "\n\n" + warning}
	}
	return r, true
}

func (f *fieldSession) patchBoots(command string, site fieldSite) bool {
	id, _, _ := strings.Cut(command, ":review:")
	r, ok := f.leatherPatch(site)
	if !ok || r.ID != id {
		return false
	}
	expected := "make:" + id
	if r.BatchReview != nil {
		expected = r.BatchReview.Command
	}
	if expected != "make:"+command {
		f.Progress.Message = "Review quest supplies before crafting."
		return true
	}
	if r.CanMake && f.take(f.leatherLesson.cure.Output, 1) {
		q, _ := f.leatherQuest()
		f.questItem(q.Event, 1)
		f.practice(r.Profession, 2)
		f.craftEvent(r.Profession)
		f.Progress.Message = f.leatherLesson.Result + " " + q.ReturnNote
	}
	return true
}
