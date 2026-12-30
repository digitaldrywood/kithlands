package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	bridleQuest  = "salt_pin"
	bridleChoice = "works:bridle"
)

type bridleRepair struct {
	Label, Result string
	Recipe        fieldRecipe
	Bonus         gearStats
	Heats         []struct {
		Task, Clue string
		Choices    []string
		Correct    int
	}
}

type bridleJob struct {
	Quest                                                                            questDef
	Trade, Ore, Stone, Vein, Forge, Swage                                            string
	Lead, Training, Spare, Short, Choose, Offer, Leave, Retry, Practice, Glass, Make string
	Seams                                                                            []struct{ Site, Task string }
	Repairs                                                                          []bridleRepair
}

func (f *fieldSession) initBridle(dir string) error {
	var data struct{ Pin bridleJob }
	if err := f.loadLocalJobs(dir, "salt_pin", "bridle", &data); err != nil {
		return err
	}
	d := data.Pin
	q := &d.Quest
	if q.ID != bridleQuest || q.NPC != "salt_ren" || q.After != worksEnd || q.Level != 13 || q.XP != 0 || q.Gold != 0 || len(d.Seams) != 2 || len(d.Repairs) != 2 || d.Trade != "Blacksmithing" || d.Ore != "iron" || d.Stone != "crystal" || !strings.HasPrefix(d.Swage, worksPrefix) || strings.Count(d.Make, "%s") != 1 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.Benefit, q.ReadyLine, q.ReturnNote, d.Lead, d.Training, d.Spare, d.Short, d.Choose, d.Offer, d.Leave, d.Retry, d.Practice, d.Glass}, "") {
		return fmt.Errorf("invalid bridle order")
	}
	for _, s := range d.Seams {
		if s.Site == "" || s.Task == "" || f.wild.Resources[s.Site] != "" {
			return fmt.Errorf("invalid rail %s", s.Site)
		}
		f.wild.Resources[s.Site] = d.Ore
	}
	q.Goal, q.Event, q.To = 6, "works:"+bridleQuest, d.Seams[0].Site
	f.secondToll.works.bridle = d
	return nil
}

func (f *fieldSession) registerBridle() error {
	d := &f.secondToll.works.bridle
	for id, kind := range map[string]string{d.Swage: "toll", d.Forge: "forge", d.Vein: "mine", d.Seams[0].Site: "mine", d.Seams[1].Site: "mine"} {
		s := f.place(id)
		if s.Kind != kind || s.Prop == "" || !f.wild.Reach.inside(s.point) || kind == "mine" && f.economy.Nodes[f.wild.Resources[id]].Profession != "Mining" {
			return fmt.Errorf("invalid pin site %s", id)
		}
	}
	for i := range d.Repairs {
		v := &d.Repairs[i]
		r := v.Recipe
		if v.Label == "" || v.Result == "" || len(v.Heats) != 2 || v.Bonus != ([2]gearStats{{Armor: 2}, {Power: 2}})[i] || r.ID == "" || r.Name == "" || r.Description == "" || r.Source == "" || r.Station != "forge" || r.Profession != d.Trade || r.Level != 2 || r.Quality != 3 || len(r.Needs) != 2 || r.Needs[d.Ore] != 1 || r.Needs[d.Stone] != 1 || slices.ContainsFunc(f.economy.Recipes, func(v fieldRecipe) bool { return v.ID == r.ID }) {
			return fmt.Errorf("invalid bridle pattern %s", r.ID)
		}
		for _, h := range v.Heats {
			if h.Task == "" || h.Clue == "" || len(h.Choices) != 2 || slices.Contains(h.Choices, "") || h.Correct < 0 || h.Correct >= len(h.Choices) {
				return fmt.Errorf("invalid heat %s", r.ID)
			}
		}
		j := slices.IndexFunc(f.economy.Equipment, func(g fieldItem) bool { return g.ID == r.Output && g.Slot == "wrists" })
		if j < 0 {
			return fmt.Errorf("missing wrist guard %s", r.ID)
		}
		r.fittedOutput = &f.economy.Equipment[j]
		r.bridle = i + 1
		f.economy.Recipes = append(f.economy.Recipes, r)
	}
	return nil
}

func (f *fieldSession) bridleStage() int {
	if f.Marks["accepted:"+bridleQuest] == 0 || f.done(bridleQuest) {
		return -1
	}
	return f.progress(f.secondToll.works.bridle.Quest)
}

func (f *fieldSession) bridleFit() *bridleRepair {
	d := &f.secondToll.works.bridle
	n := f.Marks[bridleChoice]
	if n < 1 || n > len(d.Repairs) {
		return nil
	}
	return &d.Repairs[n-1]
}

func (f *fieldSession) bridleBook(book []questDef) []questDef {
	d := &f.secondToll.works.bridle
	q := d.Quest
	if !f.done(q.After) {
		return book
	}
	n := f.progress(q)
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (f.activeLevel() < q.Level || !f.hasProfession(d.Trade)) {
		return book
	}
	v := f.bridleFit()
	if v != nil {
		q.Coda = v.Result
		q.Benefit = v.Recipe.Description
	}
	switch {
	case n >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !f.hasProfession(d.Trade):
		q.To, q.Objective = q.NPC, d.Training
	case n < 2:
		for _, s := range d.Seams {
			if f.Marks["pin:"+s.Site] == 0 {
				q.To, q.Objective = s.Site, s.Task
				break
			}
		}
	case f.count(d.Ore) == 0:
		q.Objective = d.Short
		for _, s := range d.Seams {
			if f.Refill[s.Site] <= f.Elapsed {
				q.To = s.Site
				break
			}
		}
	case n == 2 || v == nil:
		q.To, q.Objective = d.Swage, d.Choose
	case n < 5:
		q.To, q.Objective = d.Swage, v.Heats[n-3].Task
	case f.tradeLevel(d.Trade) < v.Recipe.Level:
		q.To, q.Objective, q.lessonRecipe = d.Forge, d.Practice, "oreblade"
	case f.count(d.Stone) == 0:
		q.To, q.Objective = d.Vein, d.Glass
	default:
		q.To, q.Objective, q.lessonRecipe = d.Forge, fmt.Sprintf(d.Make, v.Recipe.Name), v.Recipe.ID
	}
	return append(book, q)
}

func (f *fieldSession) bridleMine(site string) {
	d := &f.secondToll.works.bridle
	for _, s := range d.Seams {
		if site != s.Site || f.Marks["pin:"+site] != 0 {
			continue
		}
		if n := f.bridleStage(); n < 0 || n >= 2 || !f.hasProfession(d.Trade) {
			return
		}
		f.questItem("pin:"+site, 1)
		f.questItem(d.Quest.Event, 1)
		f.give(d.Ore, 2)
		f.Progress.Message += " · " + d.Spare
	}
}

func (f *fieldSession) bridleCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works.bridle
	n := f.bridleStage()
	if n < 2 || n > 4 {
		return nil
	}
	c.Quest, c.Question = d.Quest.Name, f.place(d.Swage).Name
	switch {
	case !f.hasProfession(d.Trade):
		c.Clue = d.Training
	case f.count(d.Ore) <= f.ingredientClaims().needed(d.Ore):
		c.Clue = d.Short
	case n == 2:
		c.Clue = d.Offer
		for i, r := range d.Repairs {
			add(fmt.Sprintf("pin:%d:%d", n, i), r.Label)
		}
	default:
		v := f.bridleFit()
		if v == nil {
			return nil
		}
		h := v.Heats[n-3]
		c.Clue = h.Clue
		if f.Marks["pin:retry"] == n {
			c.Question = d.Retry
		}
		for i, label := range h.Choices {
			add(fmt.Sprintf("pin:%d:%d", n, i), label)
		}
	}
	add("pin:leave", d.Leave)
	return c
}

func (f *fieldSession) bridleReply(verb string) {
	d := &f.secondToll.works.bridle
	n := f.bridleStage()
	if n < 2 || n > 4 || !f.near(f.place(d.Swage)) || f.inBattle() || !f.hasProfession(d.Trade) || f.count(d.Ore) <= f.ingredientClaims().needed(d.Ore) {
		return
	}
	for i := range 2 {
		if verb != fmt.Sprintf("pin:%d:%d", n, i) {
			continue
		}
		v := f.bridleFit()
		if n > 2 {
			if v == nil {
				return
			}
			if v.Heats[n-3].Correct != i {
				f.Marks["pin:retry"] = n
				f.detourHost = d.Swage
				return
			}
		}
		if !f.take(d.Ore, 1) {
			return
		}
		if n == 2 {
			f.Marks[bridleChoice] = i + 1
		}
		f.questItem(d.Quest.Event, 1)
		f.practice(d.Trade, 2)
		f.craftEvent(d.Trade)
		if n < 4 {
			f.detourHost = d.Swage
		} else {
			f.Progress.Message = v.Result
		}
		return
	}
}

func (f *fieldSession) finishBridle(r fieldRecipe, g *fieldItem) {
	v := f.bridleFit()
	if v == nil || r.ID != v.Recipe.ID {
		return
	}
	(&gearPattern{Bonus: v.Bonus}).applyBonus(g)
	g.Source, g.Name, g.Description = bridleQuest, r.Name+" of the "+g.Affix, r.Description
	f.Progress.Message = g.Name
	if f.bridleStage() == 5 {
		f.questItem(f.secondToll.works.bridle.Quest.Event, 1)
	}
}
