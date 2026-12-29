package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type releaseLesson struct {
	Quest                              questDef
	Recipe, Play, Choice, Retry, Heard string
	unlock                             fieldRecipe
}

type fishingLesson struct {
	Release                                                    releaseLesson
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
	return f.bindReleaseLesson()
}

func (l *releaseLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "angling:" + q.ID
	return q
}

func (l *releaseLesson) discoverySteps(f *fieldSession) []string {
	q := l.Quest
	return []string{f.place(q.NPC).Name + " · " + q.PartyGuide, "First, " + f.fishingLesson.Quest.Name, fmt.Sprintf("Level %d · %s", q.Level, q.Name)}
}

func (f *fieldSession) bindReleaseLesson() error {
	l := &f.fishingLesson.Release
	q := l.Quest
	prior := &f.fishingLesson
	if q.ID == "" || q.ID == prior.Quest.ID || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.Benefit == "" || q.Objective == "" || q.ReturnNote == "" || q.Goal != 1 || q.Level <= prior.Quest.Level || q.Level > len(f.rules.Levels) || q.XP <= 0 || q.Gold < 0 || q.NPC != prior.Quest.NPC || l.Play == "" || l.Choice == "" || l.Retry == "" || l.Heard == "" {
		return fmt.Errorf("invalid release lesson %q", q.ID)
	}
	idx := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if idx < 0 {
		return fmt.Errorf("missing release pattern %q", l.Recipe)
	}
	r := &f.economy.Recipes[idx]
	node := f.economy.Nodes[q.To]
	scale := f.economy.Specialties[r.Profession].Find
	m := f.material(r.Output)
	if r.teacher != nil || r.pattern != nil || r.Level <= prior.fly.Level || r.Profession != prior.fly.Profession || r.Station != prior.fly.Station || node.Profession != r.Profession || f.economy.Husbandry.Waters[q.To].Marks < 1 || slices.Contains(prior.Banks, q.To) || len(r.Needs) != 2 || r.Needs[node.Item] != 1 || r.Needs[scale] != 1 {
		return fmt.Errorf("invalid release pattern %q", r.ID)
	}
	if !slices.Contains(ailments[:], m.Dispel) || m.Use == "" || m.Value <= 0 || m.Value >= f.material(node.Item).Value+f.material(scale).Value || f.economy.Vendor[m.ID] != 0 {
		return fmt.Errorf("invalid release reward %q", r.Output)
	}
	r.Source = strings.Join(l.discoverySteps(f), " · ")
	r.teacher = l
	l.unlock = *r
	return nil
}

func (f *fieldSession) releaseQuest() (questDef, bool) {
	prior, ok := f.fishingQuest()
	if !ok || !f.done(prior.ID) {
		return questDef{}, false
	}
	l := &f.fishingLesson.Release
	q := l.forHero(f.Lineup[f.Leader])
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.unlock.Profession) >= l.unlock.Level
}

func (f *fieldSession) releaseOwner(site string) string {
	if site == f.fishingLesson.Release.Quest.To {
		if q, ok := f.releaseQuest(); ok && f.Marks["accepted:"+q.ID] != 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
			return q.ID
		}
	}
	return ""
}

func (f *fieldSession) releaseProof(site string, r lineRun, released bool) {
	if r.ReleaseFor == "" || f.releaseOwner(site) != r.ReleaseFor {
		return
	}
	l := &f.fishingLesson.Release
	if released && r.Marks >= f.economy.Husbandry.Waters[site].Marks {
		q, _ := f.releaseQuest()
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + l.Heard
	} else {
		f.Progress.Message += " · " + l.Retry
	}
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
	book = append(book, q)
	if follow, ok := f.releaseQuest(); ok {
		if f.done(follow.ID) || f.Marks[follow.Event] >= follow.Goal {
			follow.To, follow.Objective = follow.NPC, follow.ReturnNote
		} else if f.Lines[follow.To].ReleaseFor == follow.ID {
			follow.Objective = l.Release.Play
		}
		book = append(book, follow)
	}
	return book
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
