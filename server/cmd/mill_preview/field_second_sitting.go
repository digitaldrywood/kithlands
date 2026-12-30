package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	sittingQuest = "shoal_sitting"
	sittingPan   = "sitting:pan"
	sittingOpen  = "sitting:open"
	sittingCrate = "sitting:fruit"
	sittingBait  = "sitting:bait"
	sittingNet   = "sitting:net"
	sittingClear = "sitting:clear"
)

type sittingCrew struct {
	Site, Offer, Task, Clue, Answer, Ending, Guard, Alarm string
	Recipe                                                fieldRecipe
	Effect                                                recipeEffect
}

type secondSitting struct {
	Quest                                                                                       questDef
	Crate, Bank, Stream, Bait, Fetch, Sort, Soaked, Drying, BaitOffer, BaitTask, Fishing, Share string
	School                                                                                      shoalRule
	Pick                                                                                        []string
	Dry                                                                                         int
	Pool, Source, Stove, Galley, Recipe, Trade, Drum, Finish                                    string
	Water                                                                                       shoalRule
	Lead, Learn, Practice, Cook, Missing, Order, Poor, Question, Wrong                          string
	Served, Choose, Hold, Kiln, Note, Retry, Take                                               string
	Stores, Answers                                                                             []string
	Correct                                                                                     int
	Endings                                                                                     []sittingCrew
}

func (f *fieldSession) initSitting(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct{ Order secondSitting }
	if err := f.loadLocalJobs(dir, "second_sitting", "sitting", &data); err != nil {
		return err
	}
	d := &data.Order
	q := &d.Quest
	q.Goal, q.Event, q.To = 6, "tidal:"+sittingQuest, d.Pool
	f.secondToll.shoals.sitting = d
	return nil
}

func (f *fieldSession) registerSitting() error {
	d := f.secondToll.shoals.sitting
	if d == nil {
		return nil
	}
	e := &f.economy
	q := d.Quest
	source := e.Nodes[d.Source]
	galley := f.place(d.Galley)
	if q.ID != sittingQuest || q.Level != 20 || q.XP != 0 || q.Gold != 0 || q.After != "shoal_hold" || f.place(q.NPC).Kind != "npc" || galley.Kind != "toll" || f.place(d.Stove).Kind != "cook" || f.place(d.Pool).Kind != "fish" || source.Profession != "Fishing" || e.Nodes[d.Pool].Item != "" || f.place(d.Drum).Kind != "toll" || d.Finish != "coal_orr" || len(d.Endings) != 2 || len(d.Stores) != 4 || len(d.Answers) != 3 || d.Correct < 0 || d.Correct >= len(d.Answers) || slices.Contains(d.Answers, "") {
		return fmt.Errorf("invalid second sitting commission")
	}
	if f.place(d.Crate).Kind != "toll" || f.place(d.Bank).Kind != "fish" || d.Bank == d.Pool || e.Nodes[d.Bank].Item != "" || e.Nodes[d.Stream].Item != d.Stores[1] || len(d.Pick) < 2 || slices.Contains(d.Pick, "") || d.Dry < 0 || d.Dry >= len(d.Pick) || f.material(d.Bait).ID == "" {
		return fmt.Errorf("invalid drydock stores")
	}
	for _, id := range []string{d.Crate, d.Bank, d.Pool, d.Stove, d.Galley, d.Endings[0].Site, d.Endings[1].Site} {
		site := f.place(id)
		if site.Prop == "" || site.Kind == "fish" && site.Prop != "Reeds" {
			return fmt.Errorf("invalid galley prop at %s", id)
		}
	}
	if slices.Contains([]string{d.Fetch, d.Sort, d.Soaked, d.Drying, d.BaitOffer, d.BaitTask, d.Fishing, d.Share, q.Name, q.Description, q.ReadyLine, q.Objective, q.ReturnNote, q.Benefit, d.Lead, d.Learn, d.Practice, d.Cook, d.Missing, d.Order, d.Poor, d.Question, d.Wrong, d.Served, d.Choose, d.Hold, d.Kiln, d.Note, d.Retry, d.Take}, "") {
		return fmt.Errorf("missing second sitting instructions")
	}
	for _, id := range d.Stores {
		if e.Vendor[id] <= f.material(id).Value {
			return fmt.Errorf("invalid galley price for %s", id)
		}
	}
	if !slices.ContainsFunc(e.Recipes, func(r fieldRecipe) bool {
		return r.ID == d.Recipe && r.Profession == d.Trade && r.Station == "cook" && r.Level == 3 && r.Needs[source.Item] == 1 && r.Needs[d.Stores[0]] == 1 && e.Effects[r.Output].Armor == 6
	}) {
		return fmt.Errorf("missing second sitting demonstration")
	}
	e.Nodes[d.Pool] = source
	e.Nodes[d.Bank] = e.Nodes[d.Stream]
	for i, o := range d.Endings {
		r := o.Recipe
		if slices.Contains([]string{o.Site, o.Answer, o.Offer, o.Task, o.Clue, o.Alarm, o.Ending, r.Name, r.Source, r.ID, r.Output}, "") || !strings.HasPrefix(o.Guard, "mess_") || f.place(o.Site).Kind != "toll" || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == o.Guard && p.Level == q.Level && p.point.dist(f.place(o.Site).point) < 5
		}) || o.Site == d.Endings[1-i].Site || o.Guard == d.Endings[1-i].Guard || r.Level != 3 || r.Profession != d.Trade || r.Station != "cook" || !r.Provision || r.Needs[source.Item] != 1 || o.Effect.Duration <= 0 || e.Effects[r.Output].Duration != 0 || slices.ContainsFunc(e.Recipes, func(other fieldRecipe) bool { return r.ID == other.ID }) {
			return fmt.Errorf("invalid galley recipe %q", r.ID)
		}
		r.Pattern, r.sittingPan = true, i+1
		e.Effects[r.Output] = o.Effect
		e.Recipes = append(e.Recipes, r)
		e.Provisions[r.ID] = r
	}
	return nil
}

func (f *fieldSession) sittingCrew() *sittingCrew {
	d := f.secondToll.shoals.sitting
	k := f.Marks[sittingPan]
	if d == nil || k < 1 || k > len(d.Endings) {
		return nil
	}
	return &d.Endings[k-1]
}

func (f *fieldSession) sittingGuard(id string) bool {
	o := f.sittingCrew()
	return o != nil && o.Guard == id && f.Marks[sittingOpen] == 1 && f.Marks[sittingClear] == 0 && f.progress(f.secondToll.shoals.sitting.Quest) == 4
}

func (f *fieldSession) sittingNeeds(d *secondSitting) (int, int) {
	skill := f.secondarySkill(d.Trade)
	apples := max(0, (25-skill+4)/5)
	brook := max(0, (50-skill-5*apples+4)/5)
	return max(0, apples+1-f.count(d.Stores[0])), max(0, brook-f.count(d.Stores[1]))
}

func (f *fieldSession) canBaitNet(d *secondSitting) bool {
	if !f.sittingStep(1) || f.Marks[sittingBait] != 0 || f.Marks[sittingNet] != 0 || f.secondarySkill(d.Trade) < 25 {
		return false
	}
	_, fish := f.sittingNeeds(d)
	return fish > 0 && f.count(d.Bait) > f.ingredientClaims().needed(d.Bait)
}

func (f *fieldSession) sittingPrep(d *secondSitting) (string, string) {
	skill := f.secondarySkill(d.Trade)
	fruit, fish := f.sittingNeeds(d)
	switch {
	case !f.hasProfession(d.Trade):
		return "shoal_bunk", d.Learn
	case f.count(f.economy.Nodes[d.Pool].Item) == 0:
		return d.Pool, d.Missing
	case fruit > 0 && skill < 25 && f.Marks[sittingCrate] == 0:
		return d.Crate, fmt.Sprintf(d.Fetch, skill)
	case fruit > 0:
		return d.Galley, d.Missing
	case skill < 25:
		return d.Stove, fmt.Sprintf(d.Drying, skill)
	case fish > 0:
		if !f.hasProfession(f.economy.Nodes[d.Bank].Profession) {
			return "shoal_bunk", d.Learn
		}
		if f.canBaitNet(d) {
			return d.Galley, fmt.Sprintf(d.BaitTask, skill)
		}
		return d.Bank, fmt.Sprintf(d.Fishing, skill)
	case skill < 50:
		return d.Stove, fmt.Sprintf(d.Practice, skill)
	default:
		return d.Stove, d.Cook
	}
}

func (f *fieldSession) landSittingSchool(id string, steady bool) {
	d := f.secondToll.shoals.sitting
	if d == nil || d.Bank != id || !f.sittingStep(1) || f.Marks[sittingNet] != 0 || !steady && f.Marks[sittingBait] == 0 || f.secondarySkill(d.Trade) < 25 {
		return
	}
	_, fish := f.sittingNeeds(d)
	if fish > 0 {
		f.questItem(sittingNet, 1)
		f.setCount(d.Stores[1], f.count(d.Stores[1])+fish)
		f.Progress.Message += " · " + fmt.Sprintf(d.Share, fish)
	}
}

func (f *fieldSession) openAppleCrate(d *secondSitting) bool {
	fruit, _ := f.sittingNeeds(d)
	return f.sittingStep(1) && f.Marks[sittingCrate] == 0 && f.hasProfession(d.Trade) && f.secondarySkill(d.Trade) < 25 && fruit > 0
}

func (f *fieldSession) sittingBook(book []questDef) []questDef {
	d := f.secondToll.shoals.sitting
	if d == nil || !f.done(d.Quest.After) || f.activeLevel() < d.Quest.Level && f.Marks["accepted:"+sittingQuest] == 0 && !f.done(sittingQuest) {
		return book
	}
	q := d.Quest
	switch n := f.progress(q); n {
	case 0:
		if !f.hasProfession(f.economy.Nodes[d.Pool].Profession) {
			q.To, q.Objective = "shoal_bunk", d.Learn
		}
	case 1:
		q.To, q.Objective = f.sittingPrep(d)
	case 2:
		q.To, q.Objective = d.Galley, d.Question
	case 3:
		q.To, q.Objective = d.Galley, d.Choose
	case 4, 5:
		o := f.sittingCrew()
		if o == nil {
			return book
		}
		q.To, q.Objective = o.Site, o.Task
		if !f.done(d.Finish) {
			q.To, q.Objective = "choir_pell", d.Hold
		} else if n == 5 {
			q.To, q.Objective = d.Drum, d.Kiln
			q.Description += " " + o.Clue
		}
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if o := f.sittingCrew(); o != nil {
			q.Coda = o.Ending
			q.ReadyLine += " " + q.Coda
			q.Benefit = o.Recipe.Name
		}
	}
	return append(book, q)
}

func (f *fieldSession) sittingStep(n int) bool {
	d := f.secondToll.shoals.sitting
	return d != nil && f.Marks["accepted:"+sittingQuest] != 0 && !f.done(sittingQuest) && f.progress(d.Quest) == n
}

func (f *fieldSession) advanceSitting() {
	f.questItem(f.secondToll.shoals.sitting.Quest.Event, 1)
	if book := f.sittingBook(nil); len(book) > 0 {
		f.Progress.Message = book[0].Objective
	}
}

func (f *fieldSession) landSittingFish(site string) {
	if f.sittingStep(0) && site == f.secondToll.shoals.sitting.Pool {
		f.advanceSitting()
	}
}

func (f *fieldSession) sittingCraft(r fieldRecipe) {
	if f.sittingStep(1) && r.ID == f.secondToll.shoals.sitting.Recipe {
		f.advanceSitting()
	}
}

func (f *fieldSession) sittingCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.shoals.sitting
	if d == nil || !f.done(d.Quest.After) {
		return false
	}
	if site == d.Crate && f.openAppleCrate(d) {
		c.Quest, c.Question, c.Clue = d.Quest.Name, c.Name, d.Sort
		for i, option := range d.Pick {
			add(fmt.Sprintf("sitting:sort:%d", i), option)
		}
		return true
	}
	if site == d.Galley {
		c.Quest, c.Question, c.Clue = d.Quest.Name, c.Name, d.Lead
		switch {
		case f.sittingStep(2):
			c.Clue = d.Question
			for i, a := range d.Answers {
				add(fmt.Sprintf("sitting:serve:%d", i), a)
			}
		case f.sittingStep(3):
			c.Clue = d.Choose
			for i, o := range d.Endings {
				add(fmt.Sprintf("sitting:pan:%d", i), o.Offer)
			}
		default:
			if f.sittingStep(0) {
				c.Clue = d.Learn
			} else if f.sittingStep(1) {
				_, c.Clue = f.sittingPrep(d)
			} else if o := f.sittingCrew(); o != nil {
				c.Clue = o.Task
				if f.done(sittingQuest) {
					c.Clue = o.Ending
				}
			}
			if f.canBaitNet(d) {
				add(sittingBait, d.BaitOffer)
			}
			for _, id := range d.Stores {
				if id == d.Stores[1] {
					continue
				}
				price := f.economy.Vendor[id]
				add(fmt.Sprintf("sitting:buy:%s:%d", id, f.Gold), fmt.Sprintf(d.Order, f.material(id).Name, price))
			}
		}
		return true
	}
	o := f.sittingCrew()
	if o == nil || !f.done(d.Finish) {
		return false
	}
	if f.sittingStep(4) && site == o.Site {
		c.Quest, c.Question, c.Clue = d.Quest.Name, c.Name, o.Clue
		if f.Marks[sittingClear] == 0 {
			add("sitting:open", o.Alarm)
		} else {
			add("sitting:take", d.Take)
		}
		return true
	}
	if f.sittingStep(5) && site == d.Drum {
		c.Quest, c.Question, c.Clue = d.Quest.Name, d.Note, o.Clue
		for i, a := range d.Endings {
			add(fmt.Sprintf("sitting:seal:%d", i), a.Answer)
		}
		return true
	}
	return false
}

func (f *fieldSession) sittingReply(site, verb string) {
	d := f.secondToll.shoals.sitting
	if d == nil || !f.done(d.Quest.After) || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if site == d.Crate && f.openAppleCrate(d) {
		if verb != fmt.Sprintf("sitting:sort:%d", d.Dry) {
			f.Progress.Message = d.Soaked
			return
		}
		fruit, _ := f.sittingNeeds(d)
		f.questItem(sittingCrate, 1)
		f.setCount(d.Stores[0], f.count(d.Stores[0])+fruit)
		_, f.Progress.Message = f.sittingPrep(d)
		return
	}
	if site == d.Galley {
		switch {
		case f.sittingStep(2):
			for i := range d.Answers {
				if verb == fmt.Sprintf("sitting:serve:%d", i) {
					if i == d.Correct {
						f.advanceSitting()
						f.Progress.Message = d.Served
					} else {
						f.Progress.Message = d.Wrong
					}
					return
				}
			}
		case f.sittingStep(3):
			for i := range d.Endings {
				if verb == fmt.Sprintf("sitting:pan:%d", i) {
					f.Marks[sittingPan] = i + 1
					f.advanceSitting()
					return
				}
			}
		default:
			if verb == sittingBait && f.canBaitNet(d) && f.take(d.Bait, 1) {
				f.questItem(sittingBait, 1)
				_, f.Progress.Message = f.sittingPrep(d)
				return
			}
			for _, id := range d.Stores {
				if id == d.Stores[1] {
					continue
				}
				if verb == fmt.Sprintf("sitting:buy:%s:%d", id, f.Gold) {
					price := f.economy.Vendor[id]
					if f.Gold < price {
						f.Progress.Message = d.Poor
						return
					}
					f.Gold -= price
					f.setCount(id, f.count(id)+1)
					f.Progress.Message = f.material(id).Name
					f.dirty = true
					return
				}
			}
		}
		return
	}
	o := f.sittingCrew()
	if o == nil || !f.done(d.Finish) {
		return
	}
	if f.sittingStep(4) && site == o.Site {
		if verb == "sitting:take" && f.Marks[sittingClear] == 1 {
			f.advanceSitting()
		}
		if verb == "sitting:open" && f.Marks[sittingClear] == 0 {
			if f.Marks[sittingOpen] != 1 {
				f.Marks[sittingOpen] = 1
				f.dirty = true
				f.revivePatrol(o.Guard)
			}
			if e := f.foe(o.Guard); e != nil {
				e.Chasing, e.Muster, f.Target = true, site, e.ID
			}
		}
	} else if f.sittingStep(5) && site == d.Drum {
		for i := range d.Endings {
			if verb == fmt.Sprintf("sitting:seal:%d", i) {
				if i+1 != f.Marks[sittingPan] {
					f.Progress.Message = d.Retry
					return
				}
				f.advanceSitting()
				return
			}
		}
	}
}
