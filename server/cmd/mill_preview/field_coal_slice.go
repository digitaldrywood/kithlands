package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	sliceQuest  = "coal_slice"
	sliceRecipe = "coal_griddle_pie"
	sliceCrew   = "slice:crew"
	sliceSpent  = "slice:spent"
)

type sliceOrder struct {
	Quest                                     questDef
	Recipe                                    fieldRecipe
	Lead, Pan, Basket, Grate, Guard           string
	Fruit, Herb, Crust                        string
	Apples, Replace, Bonus, Correct           int
	Hunt, Search, Blocked, Clue, Wrong, Learn string
	Practice, Cook, Dry, Missing, Share       string
	Choose, Parts, Buy, Poor, Served          string
	Pick                                      []string
	Crews                                     []struct{ Label, Coda, Help, Warning string }
}

func (f *fieldSession) initSlice(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct{ Order sliceOrder }
	if err := f.loadLocalJobs(dir, "coal_slice", "slice", &data); err != nil {
		return err
	}
	d := &data.Order
	d.Quest.Goal, d.Quest.Event, d.Quest.To = 3, "work:"+sliceQuest, d.Grate
	f.secondToll.coal.slice = d
	return nil
}

func (f *fieldSession) registerSlice() error {
	d := f.secondToll.coal.slice
	if d == nil {
		return nil
	}
	q, r := d.Quest, d.Recipe
	if q.ID != sliceQuest || q.Level != 16 || q.After != "coal_water" || q.XP != 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Crews) != 2 || len(d.Pick) != 2 || d.Correct < 0 || d.Correct >= len(d.Pick) || d.Bonus <= 0 || d.Bonus+f.secondToll.coal.Yard.Cage.Fracture >= 100 {
		return fmt.Errorf("invalid griddle order")
	}
	for id, kind := range map[string]string{d.Grate: "toll", d.Basket: "toll", d.Pan: "cook"} {
		at := f.place(id)
		if at.Kind != kind || at.Prop == "" || !f.inCoal(at.point) {
			return fmt.Errorf("missing pie station %s", id)
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == d.Guard && p.point.dist(f.place(d.Grate).point) < 6 }) {
		return fmt.Errorf("missing nursery guard")
	}
	if r.ID != sliceRecipe || r.Output != "watch_pie" || r.Level != 2 || r.Profession != "Cooking" || r.Station != "cook" || d.Apples < 6 || d.Fruit != "apple" || d.Herb != "sage" || d.Crust != "ration" || len(r.Needs) != 3 || r.Needs[d.Fruit] != 1 || r.Needs[d.Herb] != 1 || r.Needs[d.Crust] != 1 || d.Replace <= d.Apples*f.material(d.Fruit).Value+f.material(d.Herb).Value+f.material(d.Crust).Value || slices.ContainsFunc(f.economy.Recipes, func(o fieldRecipe) bool { return o.ID == r.ID }) {
		return fmt.Errorf("invalid griddle recipe")
	}
	for _, crew := range d.Crews {
		if slices.Contains([]string{q.Name, q.Benefit, q.Description, q.ReturnNote, q.ReadyLine, r.Name, r.Description, r.Source, d.Lead, d.Hunt, d.Search, d.Blocked, d.Clue, d.Wrong, d.Learn, d.Practice, d.Cook, d.Dry, d.Missing, d.Share, d.Choose, d.Parts, d.Buy, d.Poor, d.Served, crew.Label, crew.Coda, crew.Help, crew.Warning}, "") || slices.Contains(d.Pick, "") {
			return fmt.Errorf("missing griddle instructions")
		}
	}
	r.Pattern = true
	f.economy.Recipes = append(f.economy.Recipes, r)
	return nil
}

func (f *fieldSession) sliceStage() int {
	d := f.secondToll.coal.slice
	if d == nil || !f.done(d.Quest.After) || f.done(sliceQuest) || f.Marks["accepted:"+sliceQuest] == 0 {
		return -1
	}
	return f.progress(d.Quest)
}

func (d *sliceOrder) guarded(f *fieldSession) bool {
	return slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == d.Guard && e.HP > 0 })
}

func (d *sliceOrder) needs(f *fieldSession, claims ingredientClaims) bool {
	available := func(id string) int {
		n := f.count(id)
		for _, c := range claims[id] {
			if c.id != sliceQuest {
				n -= c.quantity
			}
		}
		return n
	}
	if f.sliceStage() == 2 && available(d.Recipe.Output) > 0 {
		return false
	}
	trainee := f.training(d.Recipe.Profession)
	trainee.Skill = max(1, trainee.Skill)
	practice := 0
	for trainee.Skill < secondaryRequirement(d.Recipe.Level) {
		_, gain := trainee.grade(1)
		if gain == 0 {
			break
		}
		trainee.Skill += gain
		practice++
	}
	if available(d.Crust) < 1 {
		practice = max(1, practice)
	}
	return available(d.Fruit) < 1+practice || available(d.Herb) < 1
}

func (f *fieldSession) sliceBook(book []questDef) []questDef {
	d := f.secondToll.coal.slice
	if d == nil || !f.done(d.Quest.After) || f.activeLevel() < d.Quest.Level && !f.done(sliceQuest) && f.Marks["accepted:"+sliceQuest] == 0 {
		return book
	}
	q := d.Quest
	switch f.progress(q) {
	case 0:
		q.To, q.Objective = d.Grate, d.Search
		if d.guarded(f) {
			q.Objective = d.Hunt
		}
	case 1, 2:
		q.To, q.Objective = d.Pan, d.Cook
		if f.progress(q) == 2 && f.count(d.Recipe.Output) > 0 {
			q.To, q.Objective = d.Basket, d.Share
		} else if d.needs(f, nil) {
			q.To, q.Objective = d.Basket, d.Missing
		} else if f.secondarySkill(d.Recipe.Profession) < secondaryRequirement(d.Recipe.Level) {
			q.Objective = d.Practice
		} else if f.count(d.Crust) == 0 {
			q.Objective = d.Dry
		}
		if q.To == d.Pan {
			q.lessonRecipe = d.Recipe.ID
			if f.secondarySkill(d.Recipe.Profession) < secondaryRequirement(d.Recipe.Level) || f.count(d.Crust) == 0 {
				q.lessonRecipe = d.Crust
			}
		}
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks[sliceCrew]; n > 0 && n <= len(d.Crews) {
			q.Coda = d.Crews[n-1].Coda
			q.ReadyLine += " " + q.Coda
		}
	}
	return append(book, q)
}

func (f *fieldSession) sliceCraft(r fieldRecipe) {
	if r.ID == sliceRecipe && f.sliceStage() == 1 {
		f.questItem(f.secondToll.coal.slice.Quest.Event, 1)
	}
}

func (f *fieldSession) sliceCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.coal.slice
	if d == nil || site != d.Grate && site != d.Basket {
		return false
	}
	n := f.sliceStage()
	switch {
	case n == 0 && site == d.Grate:
		c.Question, c.Clue = d.Search, d.Clue
		if d.guarded(f) {
			c.Clue = d.Blocked
		} else {
			if f.Marks["slice:retry"] != 0 {
				c.Question = d.Wrong
			}
			for i, label := range d.Pick {
				add(fmt.Sprintf("slice:pick:%d", i), label)
			}
		}
	case (n == 1 || n == 2) && site == d.Basket:
		c.Question, c.Clue = d.Share, d.Cook
		if n == 2 && f.count(d.Recipe.Output) > 0 {
			c.Clue = d.Choose
			for i, o := range d.Crews {
				add(fmt.Sprintf("slice:eat:%d", i+1), o.Label)
			}
		} else if d.needs(f, f.ingredientClaims()) {
			c.Clue = d.Parts
			if f.Gold >= d.Replace {
				add(fmt.Sprintf("slice:buy:%d", f.Gold), fmt.Sprintf(d.Buy, d.Replace))
			} else {
				c.Clue += " " + fmt.Sprintf(d.Poor, d.Replace)
			}
		}
	default:
		return false
	}
	c.Quest = d.Quest.Name
	add("leave", f.secondToll.coal.Leave)
	return true
}

func (f *fieldSession) sliceReply(site, verb string) {
	d := f.secondToll.coal.slice
	if d == nil || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	n := f.sliceStage()
	switch {
	case n == 0 && site == d.Grate && !d.guarded(f):
		if verb != fmt.Sprintf("pick:%d", d.Correct) {
			f.Marks["slice:retry"] = 1
			f.detourHost = site
			return
		}
		delete(f.Marks, "slice:retry")
		f.give(d.Fruit, d.Apples)
		f.give(d.Herb, 1)
		f.Progress.Message = d.Learn
	case (n == 1 || n == 2) && site == d.Basket:
		if verb == fmt.Sprintf("buy:%d", f.Gold) && f.Gold >= d.Replace && d.needs(f, f.ingredientClaims()) {
			f.Gold -= d.Replace
			f.give(d.Fruit, d.Apples)
			f.give(d.Herb, 1)
			f.give(d.Crust, 1)
			f.Progress.Message = d.Cook
			return
		}
		if n != 2 || !strings.HasPrefix(verb, "eat:") {
			return
		}
		crew := 0
		for i := range d.Crews {
			if verb == fmt.Sprintf("eat:%d", i+1) {
				crew = i + 1
			}
		}
		if crew == 0 || f.count(d.Recipe.Output) == 0 {
			return
		}
		if _, warning := f.supplyRisk(sliceQuest, map[string]int{d.Recipe.Output: 1}); warning != "" {
			f.Progress.Message = warning
			return
		}
		f.take(d.Recipe.Output, 1)
		f.Marks[sliceCrew] = crew
		f.Progress.Message = d.Served
	default:
		return
	}
	f.questItem(d.Quest.Event, 1)
}

func (f *fieldSession) sliceShift() int {
	if f.secondToll.coal.slice == nil || f.Marks[sliceSpent] != 0 || !f.done(sliceQuest) {
		return 0
	}
	n := f.Marks[sliceCrew]
	if n < 1 || n > len(f.secondToll.coal.slice.Crews) {
		return 0
	}
	return n
}

func (f *fieldSession) sliceWarning(e *foeState, strike *patrolStrike) string {
	n := f.sliceShift()
	if n == 0 && f.Progress.Size > 1 && f.cageKite() != nil {
		return f.secondToll.coal.Yard.Cage.Spread
	}
	if n == 0 || strike == nil {
		return ""
	}
	cage := f.place(f.secondToll.coal.Yard.Jobs[3].Steps[1].Site)
	if cage.dist(point{e.AOEX, e.AOEZ}) > e.Radius || n == 2 && cage.dist(e.point) > strike.Radius {
		return ""
	}
	return f.secondToll.coal.slice.Crews[n-1].Warning
}

func (f *fieldSession) sliceHelp(crew int) *sliceOrder {
	if f.sliceShift() != crew {
		return nil
	}
	f.questItem(sliceSpent, 1)
	return f.secondToll.coal.slice
}
