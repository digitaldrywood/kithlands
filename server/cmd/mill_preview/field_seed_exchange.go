package main

import (
	"fmt"
	"slices"
)

const (
	rootQuest  = "shoal_roots"
	rootRecipe = "root_cordial"
	rootPress  = "roots:"
	rootStock  = 1
	rootFlasks = 2
)

type rootPlot struct {
	NPC, Bed, Press, Base, Crop, Hint, Place                string
	Intro, Start, Swap, Bring, Offer, Pick, Renewed, Served string
}

type rootExchange struct {
	Quest                                                       questDef
	Recipe                                                      fieldRecipe
	Dose                                                        fieldItem
	Plots                                                       [2]rootPlot
	Voyage, Training                                            string
	Minimum, Portions                                           int
	Grow, Clear, Reserve, Trade, Plant, Supply, Save, Low, Used string
}

func (f *fieldSession) initRoots(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct{ Exchange rootExchange }
	if err := f.loadLocalJobs(dir, "seed_exchange", "roots", &data); err != nil {
		return err
	}
	d := &data.Exchange
	d.Quest.Goal, d.Quest.Event, d.Quest.To = 2, "work:"+rootQuest, d.Plots[0].Bed
	f.secondToll.coal.roots = d
	return nil
}

func (f *fieldSession) registerRoots() error {
	d := f.secondToll.coal.roots
	if d == nil {
		return nil
	}
	q, r, m := d.Quest, d.Recipe, d.Dose
	e := &f.economy
	if q.ID != rootQuest || q.Level != 16 || q.After != "salt_wages" || q.Gold != 0 || q.XP != 0 || q.NPC != d.Plots[0].NPC || d.Plots[0].Crop == d.Plots[1].Crop || d.Plots[0].Bed == d.Plots[1].Bed || d.Plots[0].Press == d.Plots[1].Press ||
		r.ID != rootRecipe || r.Level != 3 || r.Profession != "Farming" || r.Station != "cook" || r.Output != m.ID || m.ID != rootRecipe || m.Value <= 0 || m.RestoreMana < d.Minimum || d.Minimum < 1 || d.Portions < 1 || len(r.Needs) != 2 || f.material(m.ID).ID != "" || slices.ContainsFunc(e.Recipes, func(old fieldRecipe) bool { return old.ID == r.ID }) {
		return fmt.Errorf("invalid garden exchange")
	}
	for i, p := range d.Plots {
		bed := f.place(p.Bed)
		press := f.place(p.Press)
		if i == 0 && !f.inCoal(bed.point) || i == 1 && f.shoalIsland(bed.point) != 2 {
			return fmt.Errorf("misplaced bed %s at %v", p.Bed, bed.point)
		}
		if press.Prop == "" || bed.Prop == "" || bed.dist(press.point) > 10 {
			return fmt.Errorf("press %s %q %v far from %s %q %v", press.ID, press.Prop, press.point, bed.ID, bed.Prop, bed.point)
		}
		if f.place(p.NPC).Kind != "npc" || f.place(p.NPC).Prop != "npc" || bed.Kind != "plant" || press.Kind != "toll" ||
			f.seed(p.Base).Level != 1 || f.seed(p.Crop).Level != i+2 || r.Needs[p.Crop] != 1 || e.Plots[p.Bed] != "" {
			return fmt.Errorf("garden exchange plot %q: %q/%q/%q, %d/%d/%d, default %q", p.Bed, f.place(p.NPC).Kind, bed.Kind, f.place(p.Press).Kind, f.seed(p.Base).Level, f.seed(p.Crop).Level, r.Needs[p.Crop], e.Plots[p.Bed])
		}
		if missing := slices.Index([]string{q.Name, q.Benefit, q.ReturnNote, q.ReadyLine, r.Description, r.Source, r.Name, m.Name, m.Use, m.Description, p.Place, p.Hint, p.Intro, p.Start, p.Swap, p.Bring, p.Offer, p.Pick, p.Renewed, p.Served, d.Grow, d.Clear, d.Reserve, d.Trade, d.Plant, d.Supply, d.Save, d.Low, d.Used, d.Voyage, d.Training}, ""); missing >= 0 {
			return fmt.Errorf("missing garden exchange instruction %d for %q", missing, p.Bed)
		}
		e.Plots[p.Bed] = p.Base
		e.PlotGuides[p.Bed] = struct{ Landmark, Hint string }{p.NPC, p.Hint}
	}
	r.Pattern = true
	e.Recipes = append(e.Recipes, r)
	e.Materials = append(e.Materials, m)
	return nil
}

func (f *fieldSession) rootHarvest(plot, crop string) {
	d := f.secondToll.coal.roots
	if d == nil || f.Marks["accepted:"+rootQuest] == 0 || f.done(rootQuest) {
		return
	}
	for _, p := range d.Plots {
		if p.Bed == plot && crop == p.Crop && f.Marks[rootPress+p.Press] == 0 {
			f.questItem(rootPress+p.Bed, 1)
		}
	}
}

func (f *fieldSession) rootBook(book []questDef) []questDef {
	d := f.secondToll.coal.roots
	if d == nil || !f.done(d.Quest.After) || f.activeLevel() < d.Quest.Level && f.Marks["accepted:"+rootQuest] == 0 && !f.done(rootQuest) {
		return book
	}
	q := d.Quest
	i := 0
	if from := f.anchor(); from.dist(f.place(d.Plots[1].NPC).point) < from.dist(f.place(d.Plots[0].NPC).point) {
		i = 1
	}
	if f.Marks[rootPress+d.Plots[i].Press] != 0 && f.Marks[rootPress+d.Plots[1-i].Press] == 0 {
		i = 1 - i
	}
	p := d.Plots[i]
	q.NPC, q.Description = p.NPC, p.Intro
	for _, plot := range d.Plots {
		switch f.Marks[rootPress+plot.Press] {
		case rootStock:
			q.Coda += " " + plot.Renewed
		case rootFlasks:
			q.Coda += " " + plot.Served
		}
	}
	b := f.Beds[p.Bed]
	switch {
	case f.progress(q) >= q.Goal || f.done(q.ID):
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.ReadyLine += q.Coda
	case i == 1 && !f.done("shoal_chain") && f.Marks["accepted:"+rootQuest] != 0:
		for _, j := range f.secondToll.shoals.Jobs[:3] {
			if !f.done(j.Quest.ID) {
				q.To, q.Objective = j.Quest.NPC, fmt.Sprintf(d.Voyage, j.Quest.Name)
				break
			}
		}
	case f.Marks[rootPress+p.Bed] > 0 && f.count(p.Crop) > 0:
		q.To, q.Objective = p.Press, p.Bring
	case b.ID == p.Crop:
		q.To, q.Objective = p.Bed, fmt.Sprintf(d.Grow, f.seed(b.ID).Name)
	case b.ID != "":
		q.To, q.Objective = p.Bed, fmt.Sprintf(d.Clear, f.seed(b.ID).Name)
	case f.tradeLevel(d.Recipe.Profession) >= f.seed(p.Crop).Level && f.count(p.Base) > 0:
		q.To, q.Objective = p.Press, p.Swap
	default:
		q.To, q.Objective = p.Bed, p.Start
		if f.Studies != nil && f.tradeLevel(d.Recipe.Profession) < f.seed(p.Crop).Level {
			best := f.tradeXP(d.Recipe.Profession)
			for index, id := range f.Lineup[:f.Progress.Size] {
				if practice := f.Studies[id].Practice[d.Recipe.Profession]; practice > best && f.Progress.HP[index] > 0 {
					best = practice
					q.Description = p.Intro + " " + fmt.Sprintf(d.Training, f.hero(id).Name, best)
				}
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) rootPlotAt(id string) *rootPlot {
	if d := f.secondToll.coal.roots; d != nil {
		for i := range d.Plots {
			if d.Plots[i].Press == id {
				return &d.Plots[i]
			}
		}
	}
	return nil
}

func (f *fieldSession) rootCard(p *rootPlot, c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.coal.roots
	state := f.Marks[rootPress+p.Press]
	if !f.done(rootQuest) && f.Marks["accepted:"+rootQuest] == 0 {
		return nil
	}
	s := f.seed(p.Crop)
	c.Place, c.Question, c.Clue = p.Place, p.Start, p.Offer
	if state == rootStock {
		c.Question = p.Renewed
	} else if state == rootFlasks {
		c.Question = p.Served
	}
	switch {
	case state == 0 && f.Marks[rootPress+p.Bed] > 0 && f.count(p.Crop) > 0:
		c.Question, c.Clue = p.Bring, p.Pick
		if f.count(p.Crop) <= f.ingredientClaims().needed(p.Crop) {
			c.Clue = d.Reserve
			break
		}
		add("roots:save", fmt.Sprintf(d.Save, s.Name))
		add("roots:press", fmt.Sprintf(d.Supply, s.Name, d.Portions))
	case f.Beds[p.Bed].ID != "":
		c.Clue = fmt.Sprintf(d.Grow, f.seed(f.Beds[p.Bed].ID).Name)
	case f.tradeLevel(d.Recipe.Profession) < s.Level:
		c.Clue = p.Start
	case state == rootStock:
		add("roots:plant", fmt.Sprintf(d.Plant, s.Name))
	case f.count(p.Base) > f.ingredientClaims().needed(p.Base):
		add("roots:trade", fmt.Sprintf(d.Trade, s.Name, f.seed(p.Base).Name))
	case f.count(p.Base) > 0:
		c.Clue = d.Reserve
	}
	return c
}

func (f *fieldSession) rootReply(p *rootPlot, verb string) {
	d := f.secondToll.coal.roots
	f.detourHost = ""
	switch verb {
	case "roots:trade", "roots:plant":
		if verb == "roots:trade" && !f.take(p.Base, 1) {
			return
		}
		f.startCrop(p.Bed, f.seed(p.Crop))
	case "roots:save", "roots:press":
		if !f.take(p.Crop, 1) {
			return
		}
		result := rootStock
		f.Progress.Message = p.Renewed
		if verb == "roots:press" {
			result = rootFlasks
			f.give(d.Dose.ID, d.Portions)
			f.Progress.Message = p.Served
		}
		f.questItem(rootPress+p.Press, result)
		f.questItem(d.Quest.Event, 1)
	}
}

func (f *fieldSession) cordialMana(m fieldItem, drink bool) float64 {
	var total float64
	for i := 0; i < f.Progress.Size; i++ {
		if f.Progress.HP[i] <= 0 {
			continue
		}
		gain := min(float64(m.RestoreMana), max(0, fieldMaxMana-f.Mana[i]))
		total += gain
		if drink {
			f.Mana[i] += gain
		}
	}
	return total
}
