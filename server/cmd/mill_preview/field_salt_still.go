package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	glassQuest  = "salt_condense"
	glassChoice = "works:mould"
)

type glassCut struct{ Site, Source, Task string }
type glassMould struct {
	Label  string
	Recipe fieldRecipe
}
type saltStill struct {
	Quest                                                                 questDef
	Trade, Bench, Glass, Resin, Practice                                  string
	Learn, Train, Bundle, Test, Clue, Retry, Choose, Offer, Recover, Make string
	Ready, Wait, Absent                                                   string
	Samples                                                               []glassCut
	Answers                                                               []string
	Moulds                                                                []glassMould
	Rank, Extra, Correct                                                  int
}

func (f *fieldSession) initSaltStill(dir string) error {
	var data struct{ Glass saltStill }
	if err := f.loadLocalJobs(dir, "salt_still", "still", &data); err != nil {
		return err
	}
	d := &data.Glass
	q := &d.Quest
	if q.ID != glassQuest || q.Level != 12 || q.XP != 0 || q.Gold != 0 || q.NPC != f.secondToll.works.Jobs[0].Quest.NPC || q.After != f.secondToll.works.Jobs[0].Quest.ID || len(d.Samples) != 3 || d.Rank != 2 || d.Extra != 2 || len(d.Moulds) != 3 || len(d.Answers) != 3 || d.Correct < 0 || d.Correct >= len(d.Answers) || slices.Contains(d.Answers, "") || !strings.HasPrefix(d.Glass, worksPrefix) {
		return fmt.Errorf("invalid pan still")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, q.ReadyLine, q.Objective, d.Test, d.Clue, d.Bundle, d.Retry, d.Choose, d.Offer, d.Recover, d.Make, d.Learn, d.Train, d.Ready, d.Wait, d.Absent}, "") {
		return fmt.Errorf("missing pan still directions")
	}
	q.Goal, q.To, q.Event = 6, d.Samples[0].Site, "works:"+q.ID
	for i, s := range d.Samples {
		if s.Site == "" || s.Source == "" || s.Task == "" || i > 0 && f.wild.Resources[s.Site] != "" || i == 0 && f.wild.Resources[s.Site] != s.Source {
			return fmt.Errorf("invalid cutting at %s", s.Site)
		}
		f.wild.Resources[s.Site] = s.Source
	}
	f.secondToll.works.still = *d
	return nil
}

func (f *fieldSession) registerStill() error {
	d := &f.secondToll.works.still
	e := &f.economy
	if f.place(d.Glass).Kind != "toll" || f.place(d.Bench).Kind != "alchemy" || f.place(d.Glass).Prop == "" || f.place(d.Bench).Prop == "" || f.material(d.Resin).ID == "" {
		return fmt.Errorf("invalid still stations")
	}
	items := []string{}
	for _, sample := range d.Samples {
		n := e.Nodes[sample.Source]
		if f.place(sample.Site).Prop == "" || f.place(sample.Site).Kind != "herbs" || e.Specialties[n.Profession].Rare != d.Resin || slices.Contains(items, n.Item) {
			return fmt.Errorf("invalid pan still sample %s", sample.Site)
		}
		items = append(items, n.Item)
	}
	if !slices.ContainsFunc(e.Recipes, func(r fieldRecipe) bool {
		return r.ID == d.Practice && r.Profession == d.Trade && r.Level == 1 && r.Needs[items[1]] == 1 && r.Needs[items[2]] == 1
	}) {
		return fmt.Errorf("missing practice recipe")
	}
	roles := []string{}
	for i, m := range d.Moulds {
		r := m.Recipe
		j := slices.IndexFunc(e.Equipment, func(g fieldItem) bool { return g.ID == r.Output && g.Slot == "charm" })
		if j < 0 || slices.Contains(roles, e.Equipment[j].Role) || m.Label == "" || r.ID == "" || r.Name == "" || r.Description == "" || r.Source == "" || r.Station != f.place(d.Bench).Kind || r.Profession != d.Trade || r.Level != d.Rank || r.Quality != 3 || r.Needs[d.Resin] != 1 || r.Needs[items[0]] != 1 || len(r.Needs) != 2 || slices.ContainsFunc(e.Recipes, func(old fieldRecipe) bool { return r.ID == old.ID }) {
			return fmt.Errorf("invalid mould %s", r.ID)
		}
		roles = append(roles, e.Equipment[j].Role)
		d.Moulds[i].Recipe.fittedOutput = &e.Equipment[j]
		r.glassMould = i + 1
		e.Recipes = append(e.Recipes, r)
	}
	return nil
}

func (f *fieldSession) stillActive() bool {
	return f.Marks["accepted:"+glassQuest] > 0 && !f.done(glassQuest)
}

func (f *fieldSession) mould() *glassMould {
	d := &f.secondToll.works.still
	k := f.Marks[glassChoice]
	if k < 1 || k > len(d.Moulds) {
		return nil
	}
	return &d.Moulds[k-1]
}

func (f *fieldSession) stillTask(d *saltStill) (string, string) {
	n := f.progress(d.Quest)
	if n >= d.Quest.Goal {
		return d.Quest.NPC, d.Quest.ReturnNote
	}
	if !f.hasProfession(d.Trade) {
		return d.Quest.NPC, d.Learn
	}
	for _, s := range d.Samples {
		if f.Marks["still:"+s.Site] == 0 {
			return s.Site, s.Task
		}
	}
	if n == 3 {
		return d.Glass, d.Test
	}
	if f.tradeLevel(d.Trade) < d.Rank {
		return d.Bench, d.Train
	}
	if n == 4 || f.mould() == nil {
		return d.Glass, d.Choose
	}
	if f.count(f.economy.Nodes[d.Samples[0].Source].Item) == 0 {
		return d.Samples[0].Site, d.Samples[0].Task
	}
	if f.count(d.Resin) == 0 {
		for _, s := range d.Samples {
			node := f.economy.Nodes[s.Source]
			if !slices.Contains(f.Samples[node.Profession], node.Item) && f.Refill[s.Site] <= f.Elapsed {
				return s.Site, d.Recover
			}
		}
		return d.Samples[0].Site, d.Recover
	}
	return d.Bench, fmt.Sprintf(d.Make, f.mould().Recipe.Name)
}

func (f *fieldSession) stillBook(book []questDef) []questDef {
	d := &f.secondToll.works.still
	q := d.Quest
	if !f.done(q.After) || !f.stillActive() && !f.done(q.ID) && (f.activeLevel() < q.Level || !f.hasProfession(d.Trade)) {
		return book
	}
	q.To, q.Objective = f.stillTask(d)
	if m := f.mould(); m != nil {
		q.Coda = m.Label
		q.Benefit = m.Recipe.Description
	}
	return append(book, q)
}

func (f *fieldSession) stillSample(site string) {
	if !f.stillActive() || f.Marks["still:"+site] > 0 {
		return
	}
	d := &f.secondToll.works.still
	if !f.hasProfession(d.Trade) || f.progress(d.Quest) >= len(d.Samples) {
		return
	}
	for i, s := range d.Samples {
		if s.Site != site {
			continue
		}
		f.questItem("still:"+site, 1)
		f.questItem(d.Quest.Event, 1)
		if i > 0 && f.tradeLevel(d.Trade) < d.Rank {
			id := f.economy.Nodes[s.Source].Item
			f.setCount(id, f.count(id)+d.Extra)
			f.Progress.Message += " · " + fmt.Sprintf(d.Bundle, f.material(id).Name, d.Extra)
		}
		_, task := f.stillTask(d)
		f.Progress.Message += " · " + task
		return
	}
}

func (f *fieldSession) stillCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.works.still
	if site != d.Glass || !f.stillActive() {
		return false
	}
	c.Quest, c.Question = d.Quest.Name, c.Name
	to, task := f.stillTask(d)
	c.Clue = task
	if to != site {
		return true
	}
	if f.progress(d.Quest) == 3 {
		c.Clue = d.Clue
		for i, opt := range d.Answers {
			add(fmt.Sprintf("glass:test:%d", i), opt)
		}
	} else {
		c.Clue = d.Offer
		for _, m := range d.Moulds {
			recipient := f.wearer(*m.Recipe.fittedOutput)
			minimum := f.wearTier(f.craftedLevel(m.Recipe)).Minimum
			label := fmt.Sprintf(d.Absent, m.Label, minimum)
			if recipient != "" {
				name := f.hero(recipient).Name
				label = fmt.Sprintf(d.Ready, m.Label, name, minimum)
				if f.heroLevel(recipient) < minimum {
					label = fmt.Sprintf(d.Wait, m.Label, name, f.heroLevel(recipient), minimum)
				}
			}
			add("glass:choose:"+m.Recipe.ID, label)
		}
	}
	return true
}

func (f *fieldSession) stillReply(site, verb string) {
	d := &f.secondToll.works.still
	if site != d.Glass || !f.stillActive() || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	if to, _ := f.stillTask(d); to != site {
		return
	}
	n := f.progress(d.Quest)
	if n == 3 {
		if verb != fmt.Sprintf("glass:test:%d", d.Correct) {
			f.Progress.Message = d.Retry
			return
		}
	} else {
		k := slices.IndexFunc(d.Moulds, func(m glassMould) bool { return verb == "glass:choose:"+m.Recipe.ID })
		if k < 0 {
			return
		}
		f.Marks[glassChoice] = k + 1
	}
	if n == 3 || n == 4 {
		f.questItem(d.Quest.Event, 1)
	}
	_, f.Progress.Message = f.stillTask(d)
}

func (f *fieldSession) castGlass(r fieldRecipe, piece *fieldItem) {
	piece.Name = r.Name + " of the " + piece.Affix
	piece.Description = r.Source
	f.Progress.Message = piece.Name
	d := &f.secondToll.works.still
	if f.stillActive() && f.progress(d.Quest) == 5 && r.glassMould == f.Marks[glassChoice] {
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message += " · " + d.Quest.ReturnNote
	}
}
