package main

import (
	"fmt"
	"slices"
)

const (
	linenPlan   = "linen:plan"
	linenFound  = "linen:cut"
	linenRetry  = "linen:tar"
	linenBound  = "linen:bound"
	linenRecipe = "ida_sling"
)

type shoalLinen struct {
	Name, Stretcher, Bench, Rescue, Ask, Terms, Follow, Back       string
	Lead, Inspect, Test, Retry, Practice, Wind, Craft, Bring, Bind string
	Cast, Wait, Ready, Warning, Caught, Ending                     string
	Pick                                                           []string
	Correct                                                        int
	Bundle                                                         map[string]int
	Recipe                                                         fieldRecipe
}

func (f *fieldSession) registerLinen() error {
	if len(f.rules.Levels) < 19 {
		return nil
	}
	d := &f.secondToll.shoals.linen
	r := d.Recipe
	if f.place(d.Stretcher).Kind != "toll" || f.place(d.Bench).BenchAfter != "shoal_rig" || len(d.Pick) != 2 || d.Correct < 0 || d.Correct >= len(d.Pick) || slices.Contains(d.Pick, "") || slices.Contains([]string{d.Name, d.Rescue, d.Ask, d.Terms, d.Follow, d.Back, d.Lead, d.Inspect, d.Test, d.Retry, d.Practice, d.Wind, d.Craft, d.Bring, d.Bind, d.Cast, d.Wait, d.Ready, d.Warning, d.Caught, d.Ending, r.Source, r.Name, r.Description}, "") {
		return fmt.Errorf("incomplete stretcher lesson")
	}
	rule := f.rules.Supplies[r.Output]
	if len(d.Bundle) != 3 || d.Bundle["flax"] != 5 || d.Bundle["sunfibre"] != 1 || d.Bundle["water"] != 1 || r.ID != linenRecipe || r.Output != r.ID || r.Level != 2 || r.Profession != "First Aid" || r.Station != "craft" || len(r.Needs) != 3 || r.Needs["bandage"] != 1 || r.Needs["water"] != 1 || r.Needs["sunfibre"] != 1 || f.material(r.Output).Use != "Bandage" || rule.Seconds != 2 || rule.Percent != 30 || rule.ManaPercent != 10 || rule.Cooldown != 60 || slices.ContainsFunc(f.economy.Recipes, func(v fieldRecipe) bool { return v.ID == r.ID }) {
		return fmt.Errorf("invalid cold sling")
	}
	f.economy.Recipes = append(f.economy.Recipes, r)
	return nil
}

func (f *fieldSession) linenLesson() bool {
	d := &f.secondToll.shoals.Names
	return d.Quest.Goal != 0 && f.Marks[linenPlan] == 2 && f.Marks[linenBound] == 0 && f.Marks[namesCanvas] == 0 && f.Marks[namesWatch] == 0 && f.Marks["accepted:"+holdRescue] != 0 && !f.done(holdRescue) && f.done(d.Quest.After) && f.progress(d.Quest) == 1
}

func (f *fieldSession) linenRoute(q *questDef) {
	d := &f.secondToll.shoals.linen
	switch {
	case f.Marks[linenBound] != 0:
		q.Objective = d.Warning
	case !f.linenLesson():
		return
	case f.Marks[linenFound] == 0:
		q.To, q.Objective = d.Stretcher, d.Lead
	case f.tradeLevel(d.Recipe.Profession) < d.Recipe.Level:
		q.To, q.Objective, q.lessonRecipe = d.Bench, d.Practice, "bandage"
	case f.count(linenRecipe) == 0 && f.count("bandage") == 0:
		q.To, q.Objective, q.lessonRecipe = d.Bench, d.Wind, "bandage"
	case f.count(linenRecipe) == 0:
		q.To, q.Objective, q.lessonRecipe = d.Bench, d.Craft, linenRecipe
	default:
		q.Objective = d.Bring
	}
}

func (f *fieldSession) linenPatient(id string) bool {
	return id == linenRecipe && f.linenLesson() && f.Marks[linenFound] != 0 && f.tradeLevel("First Aid") >= 2 && f.count(id) > 0 && f.near(f.place(f.secondToll.shoals.Names.Site))
}

func (f *fieldSession) linenCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals.linen
	switch {
	case site == d.Stretcher && f.linenLesson() && f.Marks[linenFound] == 0:
		c.Question, c.Clue = d.Inspect, d.Test
		if f.Marks[linenRetry] != 0 {
			c.Question = d.Retry
		}
		for i, label := range d.Pick {
			add(fmt.Sprintf("names:cut:%d", i), label)
		}
	case site == f.secondToll.shoals.Names.Site && f.Marks[linenPlan] > 0 && f.Marks[linenBound] == 0 && f.Marks[namesCanvas] == 0:
		c.Question, c.Clue = d.Ask, d.Terms
		if f.Marks[linenPlan] == 1 {
			add("names:fetch", d.Follow)
		} else {
			q := f.secondToll.shoals.Names.Quest
			f.linenRoute(&q)
			c.Clue = q.Objective
			if f.linenPatient(linenRecipe) {
				add("names:bind", d.Bind)
			}
		}
		add("names:back", d.Back)
	default:
		return false
	}
	c.Quest = d.Name
	return true
}

func (f *fieldSession) linenReply(verb string) {
	d := &f.secondToll.shoals.linen
	switch verb {
	case "names:linen":
		f.Marks[linenPlan] = 1
		f.Progress.Message = d.Terms
	case "names:fetch":
		f.Marks[linenPlan] = 2
		f.Progress.Message = d.Lead
	case "names:back":
		delete(f.Marks, linenPlan)
		f.Progress.Message = f.secondToll.shoals.Names.Door
	case "names:cut:0", "names:cut:1":
		if verb != fmt.Sprintf("names:cut:%d", d.Correct) {
			f.Marks[linenRetry] = 1
			f.Progress.Message = d.Retry
		} else {
			f.Marks[linenFound] = 1
			for item, n := range d.Bundle {
				f.give(item, n)
			}
			q := f.secondToll.shoals.Names.Quest
			f.linenRoute(&q)
			f.Progress.Message = q.Objective
		}
	case "names:bind":
		f.startDressing(linenRecipe, f.Lineup[f.Leader], d.Cast, d.Wait)
		return
	}
	f.dirty = true
}

func (f *fieldSession) finishLinen() {
	if !f.linenPatient(linenRecipe) || !f.take(linenRecipe, 1) {
		return
	}
	f.questItem(linenBound, 1)
	f.questItem("linen:pattern:"+f.Lineup[f.Leader], 1)
	f.Progress.Message = f.secondToll.shoals.linen.Warning
}
