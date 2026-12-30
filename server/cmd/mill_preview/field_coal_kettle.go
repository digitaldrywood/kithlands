package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	kettleQuest = "coal_kettle"
	brothRecipe = "steam_broth"
	kettleBed   = "kettle:bed"
	kettleRetry = "kettle:retry"
	kettlePaid  = "kettle:paid"
)

type bankedFire struct {
	Batches, Correct                                                               [2]int
	Quest                                                                          questDef
	Recipe                                                                         fieldRecipe
	Wheel, Pan, Hot, Cool                                                          string
	Price                                                                          int
	Shifts                                                                         [3]string
	Lead, Start, Offer, West, East, Guard, Learn, Practice, Cook                   string
	Lost, Spares, Buy, Poor, Feed, Share, Serve, Thanks, Waiting, Empty, Pot, Paid string
	Pick, Clue, Again, End                                                         [2]string
	Cut                                                                            [2][2]string
}

func (f *fieldSession) registerKettle() error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.coal.Sounding.Kettle
	q, r := &d.Quest, d.Recipe
	if q.ID != kettleQuest || q.Level != 17 || q.After != "coal_pitch" || q.XP != 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || d.Shifts != [3]string{draftQuest, sowFinish, "coal_roof"} {
		return fmt.Errorf("invalid pipe tenders")
	}
	rule := f.rules.Supplies[r.Output]
	if r.ID != brothRecipe || r.Output != brothRecipe || r.Profession != "Cooking" || r.Level != 1 || r.Station != "cook" || f.material(r.Output).Use != "Eat" || rule.Percent <= 0 || rule.ManaPercent <= 0 || rule.Seconds <= 0 || len(r.Needs) != 2 || r.Needs["mint"] != 1 || r.Needs["sunroot"] != 1 || d.Price <= f.material("mint").Value+f.material("sunroot").Value || slices.ContainsFunc(f.economy.Recipes, func(other fieldRecipe) bool { return other.ID == r.ID }) {
		return fmt.Errorf("invalid steam broth recipe")
	}
	for _, id := range []string{d.Wheel, d.Cool, d.Hot, d.Pan} {
		s := f.place(id)
		if s.Prop == "" || !f.inCoal(s.point) || id == d.Pan && s.Kind != r.Station || id != d.Pan && (s.Kind != "toll" || !strings.HasPrefix(id, sowPrefix)) {
			return fmt.Errorf("invalid steam bed %s", id)
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == boilerLouse && p.dist(f.place(d.Hot).point) < 6 }) {
		return fmt.Errorf("missing hot bed patrol")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, q.ReadyLine, r.Name, r.Description, r.Source, d.Lead, d.Start, d.Offer, d.West, d.East, d.Guard, d.Learn, d.Practice, d.Cook, d.Lost, d.Feed, d.Share, d.Serve, d.Thanks, d.Waiting, d.Empty, d.Paid}, "") || strings.Count(d.Spares, "%d") != 2 || strings.Count(d.Buy, "%d") != 1 || strings.Count(d.Poor, "%d") != 1 || strings.Count(d.Pot, "%d") != 1 {
		return fmt.Errorf("missing pipe directions")
	}
	for i := range d.Pick {
		if d.Batches[i] < 1 || d.Batches[i] > len(d.Shifts) || d.Correct[i] < 0 || d.Correct[i] >= len(d.Cut[i]) {
			return fmt.Errorf("invalid steam harvest")
		}
		if slices.Contains([]string{d.Clue[i], d.Pick[i], d.End[i], d.Again[i], d.Cut[i][0], d.Cut[i][1]}, "") {
			return fmt.Errorf("empty flue choice")
		}
	}
	q.Goal, q.Event, q.To = 4, "work:"+kettleQuest, d.Wheel
	r.Pattern = true
	f.economy.Recipes = append(f.economy.Recipes, r)
	return nil
}

func (f *fieldSession) kettleStage() int {
	q := &f.secondToll.coal.Sounding.Kettle.Quest
	if q.Goal == 0 || f.Marks["accepted:"+kettleQuest] == 0 || f.done(kettleQuest) || !f.done(q.After) {
		return -1
	}
	return f.progress(*q)
}

func (f *fieldSession) kettleBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Sounding.Kettle
	q := d.Quest
	if q.Goal == 0 || !f.done(q.After) || f.activeLevel() < q.Level && f.kettleStage() < 0 && !f.done(q.ID) {
		return book
	}
	q.To, q.Objective = d.Wheel, d.Start
	switch f.progress(q) {
	case 1:
		q.To, q.Objective = d.Cool, d.West
		if f.Marks[kettleBed] == 2 {
			q.To, q.Objective = d.Hot, d.East
			if f.foe(boilerLouse) != nil {
				q.Objective = d.Guard
			}
		}
	case 2, 3:
		switch {
		case f.progress(q) == 3 && f.count(brothRecipe) > 0:
			q.Objective = d.Feed
		case !f.stocked(d.Recipe):
			q.Objective = d.Lost
		default:
			q.To, q.Objective, q.lessonRecipe = d.Pan, d.Cook, brothRecipe
			if !f.hasProfession(d.Recipe.Profession) {
				q.Objective = d.Practice
			}
		}
	case q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.End[f.shoalIndex(kettleBed)]
		q.ReadyLine += " " + q.Coda
	}
	return append(book, q)
}

func (f *fieldSession) kettlePots() int {
	if !f.done(kettleQuest) || f.Marks[kettleBed] != 1 {
		return 0
	}
	n := 0
	for _, id := range f.secondToll.coal.Sounding.Kettle.Shifts {
		if f.done(id) {
			n++
		}
	}
	return max(0, n-f.Marks[kettlePaid])
}

func (f *fieldSession) kettleBedOpen(site string) bool {
	d := &f.secondToll.coal.Sounding.Kettle
	return f.Marks[kettleBed] == 1 && site == d.Cool || f.Marks[kettleBed] == 2 && site == d.Hot
}

func (f *fieldSession) kettleShort() bool {
	d := &f.secondToll.coal.Sounding.Kettle
	claims := f.ingredientClaims()
	for id, n := range d.Recipe.Needs {
		for _, claim := range claims[id] {
			if claim.id != kettleQuest {
				n += claim.quantity
			}
		}
		if f.count(id) < n {
			return true
		}
	}
	return false
}

func (f *fieldSession) kettleCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.coal.Sounding.Kettle
	if d.Quest.Goal == 0 || site != d.Wheel && site != d.Cool && site != d.Hot {
		return false
	}
	stage := f.kettleStage()
	switch {
	case stage == 1 && f.kettleBedOpen(site):
		side := f.shoalIndex(kettleBed)
		c.Question, c.Clue = f.place(site).Name, d.Clue[side]
		if side == 1 && f.foe(boilerLouse) != nil {
			c.Clue = d.Guard
		} else {
			if f.Marks[kettleRetry] != 0 {
				c.Question = d.Again[side]
			}
			for k, label := range d.Cut[side] {
				add(fmt.Sprintf("kettle:dig:%d", k), label)
			}
		}
	case site != d.Wheel:
		return false
	case stage == 0 || stage == 1:
		c.Question, c.Clue = d.Start, d.Offer
		for k, label := range d.Pick {
			if k+1 != f.Marks[kettleBed] {
				add(fmt.Sprintf("kettle:vent:%d", k+1), label)
			}
		}
	case stage == 3 && f.count(brothRecipe) > 0:
		c.Question, c.Clue = d.Feed, d.Share
		add("kettle:serve", d.Serve)
	case stage == 2 || stage == 3:
		c.Question, c.Clue = d.Cook, d.Learn
		if f.kettleShort() {
			c.Clue = fmt.Sprintf(d.Spares, d.Price, f.Gold)
			if f.Gold >= d.Price {
				add(fmt.Sprintf("kettle:buy:%d", f.Gold), fmt.Sprintf(d.Buy, d.Price))
			} else {
				c.Question = fmt.Sprintf(d.Poor, d.Price)
			}
		}
	case f.done(kettleQuest):
		c.Clue = d.Empty
		if f.Marks[kettleBed] == 1 && f.Marks[kettlePaid] < len(d.Shifts) {
			c.Clue = d.Waiting
		}
		if n := f.kettlePots(); n > 0 {
			add(fmt.Sprintf("kettle:pot:%d", f.Marks[kettlePaid]), fmt.Sprintf(d.Pot, n))
		}
	default:
		return false
	}
	c.Quest = d.Quest.Name
	add("leave", f.secondToll.coal.Leave)
	return true
}

func (f *fieldSession) kettleReply(site, action string) {
	d := &f.secondToll.coal.Sounding.Kettle
	if d.Quest.Goal == 0 || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	stage := f.kettleStage()
	switch {
	case stage == 1 && f.kettleBedOpen(site):
		side := f.shoalIndex(kettleBed)
		if side == 1 && f.foe(boilerLouse) != nil || action != "dig:0" && action != "dig:1" {
			return
		}
		if action != fmt.Sprintf("dig:%d", d.Correct[side]) {
			f.Marks[kettleRetry] = 1
			f.Progress.Message = d.Again[side]
			f.detourHost = site
			f.dirty = true
			return
		}
		delete(f.Marks, kettleRetry)
		for id, n := range d.Recipe.Needs {
			f.give(id, n*d.Batches[side])
		}
		f.Progress.Message = d.Learn
	case site != d.Wheel:
		return
	case stage == 0 || stage == 1:
		if action != "vent:1" && action != "vent:2" {
			return
		}
		delete(f.Marks, kettleRetry)
		f.Marks[kettleBed] = 1
		f.Progress.Message = d.West
		if action == "vent:2" {
			f.Marks[kettleBed] = 2
			f.Progress.Message = d.East
		}
		f.dirty = true
		if stage == 1 {
			return
		}
	case stage == 3 && action == "serve" && f.count(brothRecipe) > 0:
		if _, warning := f.supplyRisk(kettleQuest, map[string]int{brothRecipe: 1}); warning != "" {
			f.Progress.Message = warning
			return
		}
		f.take(brothRecipe, 1)
		f.Progress.Message = d.Thanks
	case (stage == 2 || stage == 3 && f.count(brothRecipe) == 0) && f.Gold >= d.Price && action == fmt.Sprintf("buy:%d", f.Gold) && f.kettleShort():
		f.Gold -= d.Price
		for id, n := range d.Recipe.Needs {
			f.give(id, n)
		}
		f.Progress.Message = d.Cook
		return
	case action == fmt.Sprintf("pot:%d", f.Marks[kettlePaid]) && f.kettlePots() > 0:
		f.questItem(kettlePaid, 1)
		f.give(brothRecipe, 1)
		f.Progress.Message = d.Paid
		return
	default:
		return
	}
	f.questItem(d.Quest.Event, 1)
}
