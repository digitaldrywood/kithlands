package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type smithLesson struct {
	Quest                                            questDef
	Recipe, Ore, Vendor, Fitting, Training, Purchase string
	pattern                                          fieldRecipe
}

func (f *fieldSession) initSmithLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_smith_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.smithLesson
	if err := json.Unmarshal(data, l); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Name == "" || q.Goal != 1 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Campaign || q.XP <= 0 || q.Gold < 0 || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || !strings.Contains(l.Fitting, "%s") || l.Training == "" || l.Purchase == "" {
		return fmt.Errorf("invalid smith lesson %q", q.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("unknown smith pattern %q", l.Recipe)
	}
	l.pattern = f.economy.Recipes[i]
	r := l.pattern
	if r.fittedOutput == nil || len(r.Needs) != 1 || r.Needs[l.Ore] != 2 || f.place(q.To).Kind != r.Station || r.Level != 1 || len(f.economy.valeSources[l.Ore]) < 2 {
		return fmt.Errorf("invalid smith pattern %q", l.Recipe)
	}
	if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], l.Ore); !ok {
		return fmt.Errorf("no smith supplier %q", l.Vendor)
	}
	return f.checkSmithFits(r)
}

func (f *fieldSession) checkSmithFits(r fieldRecipe) error {
	for _, h := range f.heroes {
		for _, path := range h.Paths {
			hero := f.specialize(h, path)
			base := f.classPiece(hero, r.fittedOutput.Slot)
			if base.ID == "" || f.proficiency(hero, base) != "" {
				return fmt.Errorf("missing smith fitting %s for %s/%s", r.ID, h.ID, path)
			}
		}
	}
	return nil
}

func (l *smithLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "smith_lesson:" + q.ID
	return q
}

func (f *fieldSession) smithEligible() bool {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return false
	}
	r := f.smithLesson.pattern
	return f.activeLevel() >= f.smithLesson.Quest.Level && f.tradeLevel(r.Profession) >= r.Level
}

func (f *fieldSession) appendSmithLesson(book []questDef) []questDef {
	if f.Leader < 0 || f.Leader >= f.Progress.Size || f.homelandID() != "" || f.Initiate != "" {
		return book
	}
	l := &f.smithLesson
	h := f.hero(f.Lineup[f.Leader])
	q := l.forHero(h.ID)
	eligible := f.smithEligible()
	if !eligible && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	r := l.pattern
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !eligible:
		q.To, q.Objective = l.Vendor, l.Training
	default:
		base := f.classPiece(h, r.fittedOutput.Slot)
		q.Description += " " + fmt.Sprintf(l.Fitting, f.fittedFor(base, h).Name)
		if f.stocked(r) {
			q.lessonRecipe = r.ID
			if len(f.craftOrders("craft:"+r.ID)) > 0 {
				q.Objective = "Choose Craft for self at Emberforge."
			}
		} else if site := f.ingredientSite(l.Ore); site.ID != "" && f.Refill[site.ID] <= f.Elapsed {
			q.To = site.ID
			q.Objective = f.harvestHint(site, l.Ore, r.Needs[l.Ore]-f.count(l.Ore)) + " · " + site.Name
		} else {
			q.To, q.Objective, q.lessonIngredient = l.Vendor, l.Purchase, l.Ore
		}
	}
	return append(book, q)
}

func (f *fieldSession) smithClaims(add func(string, questDef, string, int)) {
	l := &f.smithLesson
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= q.Goal {
			continue
		}
		recipe := ""
		if f.smithEligible() && f.Lineup[f.Leader] == h.ID && f.near(f.place(l.Quest.To)) {
			recipe = l.Recipe
			if len(f.craftOrders("craft:"+recipe)) > 0 {
				recipe = "keep:" + recipe
			}
		}
		add(l.Ore, q, recipe, l.pattern.Needs[l.Ore])
	}
}

func (f *fieldSession) smithFit(r *fieldRecipe) string {
	if (r.teacher != nil || r.bridle != 0) && r.fittedOutput != nil && f.Leader >= 0 && f.Leader < f.Progress.Size {
		h := f.hero(f.Lineup[f.Leader])
		base := f.classPiece(h, r.fittedOutput.Slot)
		r.Output, r.Icon, r.fittedOutput = base.ID, base.Icon, &base
		r.Description = fmt.Sprintf("%s · %s · %s", f.slotLabel(base.Slot), h.Title, r.Description)
		return ""
	}
	if r.pattern != nil && r.pattern.Lesson == f.kiln.Quest.ID && f.Leader >= 0 && f.Leader < f.Progress.Size {
		h := f.hero(f.Lineup[f.Leader])
		base := f.classPiece(h, r.fittedOutput.Slot)
		r.Output, r.Icon, r.fittedOutput = base.ID, base.Icon, &base
		r.Description = fmt.Sprintf("Waist · %s · %s · bonus %s", h.Title, base.ArmorType, r.pattern.Bonus.label())
		return ""
	}
	l := &f.smithLesson
	if r.ID != l.Recipe || !f.smithEligible() || !f.near(f.place(l.Quest.To)) {
		return ""
	}
	h := f.hero(f.Lineup[f.Leader])
	q := l.forHero(h.ID)
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= q.Goal {
		return ""
	}
	base := f.classPiece(h, l.pattern.fittedOutput.Slot)
	r.Output, r.Icon, r.fittedOutput = base.ID, base.Icon, &base
	r.Description = fmt.Sprintf(l.Fitting, f.fittedFor(base, h).Name)
	return q.Event
}
