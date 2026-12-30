package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	vaneQuest = "shoal_vane"
	vaneRoute = "vane:route"
	vaneTurn  = "vane:turn"
	vaneVisit = "vane:visit"
)

type stormOrder struct {
	Quest                                                                         questDef
	Trade, Lesson, Recipe, Plank, Pitch, Core, Coat, Bench, Mast, Apple           string
	Cuts                                                                          []struct{ Site, Source, Task, Clue string }
	Seconds                                                                       float64
	Lead, Train, Carve, Split, Find, Raise, Assign, Aim, West, East, Retry        string
	Signal, Helm, Yard, HelmResult, YardResult, Hook, Apply, Active, Short, Leave string
	bird                                                                          string
}

func (f *fieldSession) initVane(dir string) error {
	if len(f.rules.Levels) < 19 {
		return nil
	}
	var data struct{ Vane stormOrder }
	if err := f.loadLocalJobs(dir, "shoal_vane", "weatherbird", &data); err != nil {
		return err
	}
	d := &data.Vane
	if len(d.Cuts) != 2 || d.Apple == "" || f.wild.Resources[d.Apple] != "" {
		return fmt.Errorf("invalid vane timber")
	}
	f.wild.Resources[d.Apple] = "apple"
	for _, cut := range d.Cuts {
		if cut.Site == "" || cut.Source == "" || f.wild.Resources[cut.Site] != "" || cut.Task == "" || cut.Clue == "" {
			return fmt.Errorf("invalid vane cut %s", cut.Site)
		}
		f.wild.Resources[cut.Site] = cut.Source
	}
	d.Quest.To, d.Quest.Goal, d.Quest.Event = d.Cuts[0].Site, 4, "tidal:"+vaneQuest
	f.secondToll.shoals.vane = d
	return nil
}

func (f *fieldSession) checkVane() error {
	d := f.secondToll.shoals.vane
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != vaneQuest || q.NPC != "shoal_carpenter" || q.Level != 19 || q.After != "shoal_tiller" || q.Gold != 0 || q.XP != 0 || d.Trade != "Logging" || d.Lesson != "keelbird" || d.Recipe != "cut_keelbird" || d.Plank != "plank" || d.Core != "heartwood" || d.Pitch != "pitch" || f.economy.Effects[d.Coat].Duration <= 0 || d.Seconds <= 0 || d.Seconds > 3 || !strings.HasPrefix(d.Mast, shoalPrefix) || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Lead, d.Train, d.Carve, d.Split, d.Find, d.Raise, d.Assign, d.Aim, d.West, d.East, d.Retry, d.Signal, d.Helm, d.Yard, d.HelmResult, d.YardResult, d.Hook, d.Apply, d.Active, d.Short, d.Leave}, "") {
		return fmt.Errorf("invalid weatherbird commission")
	}
	for id, kind := range map[string]string{d.Mast: "toll", d.Bench: "craft", d.Apple: "gather", d.Cuts[0].Site: "gather", d.Cuts[1].Site: "herbs"} {
		s := f.place(id)
		if s.Kind != kind || s.Prop == "" || f.shoalIsland(s.point) != 4 || kind != "toll" && kind != "craft" && !f.woodSource(f.economy.Nodes[f.wild.Resources[id]].Item) {
			return fmt.Errorf("invalid weatherbird stop %s", id)
		}
	}
	for _, r := range f.economy.Recipes {
		if r.ID == d.Recipe && r.Profession == d.Trade {
			d.bird = r.Name
			return nil
		}
	}
	return fmt.Errorf("missing weatherbird pattern")
}

func (f *fieldSession) vaneCarver(d *stormOrder) bool {
	return f.tradeLevel(d.Trade) >= 2 && f.done(d.Lesson+"_"+f.Lineup[f.Leader])
}

func (f *fieldSession) vanePendant(d *stormOrder) bool {
	return slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.Slot == "neck" && (g.Name == d.bird || strings.HasPrefix(g.Name, d.bird+" of "))
	})
}

func (f *fieldSession) vaneCut(site string) {
	d := f.secondToll.shoals.vane
	if d == nil || f.Marks["accepted:"+vaneQuest] == 0 || f.done(vaneQuest) || f.Marks["bird:"+site] != 0 || !f.vaneCarver(d) {
		return
	}
	for _, s := range d.Cuts {
		if s.Site == site {
			f.questItem("bird:"+site, 1)
			f.questItem(d.Quest.Event, 1)
			f.Progress.Message += " · " + s.Clue
			return
		}
	}
}

func (f *fieldSession) vaneBook(book []questDef) []questDef {
	d := f.secondToll.shoals.vane
	if d == nil || !f.done(d.Quest.After) {
		return book
	}
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.vaneCarver(d) || f.activeLevel() < q.Level) {
		return book
	}
	switch n := f.progress(q); {
	case n >= q.Goal || f.done(q.ID):
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.YardResult
		if f.Marks[vaneRoute] == 1 {
			q.Coda = d.HelmResult
		}
		q.ReadyLine += " " + q.Coda
	case !f.vaneCarver(d):
		q.To, q.Objective = q.NPC, d.Train
	case n < 2:
		for _, s := range d.Cuts {
			if f.Marks["bird:"+s.Site] == 0 {
				q.To, q.Objective = s.Site, s.Task
				break
			}
		}
	case !f.vanePendant(d):
		q.To, q.Objective, q.lessonRecipe = d.Bench, d.Carve, d.Recipe
	case f.count(d.Plank) == 0:
		q.To, q.Objective, q.lessonRecipe = d.Bench, d.Split, "split_plank"
	case f.count(d.Pitch)+f.count(d.Core) == 0:
		q.To, q.Objective = d.Apple, d.Find
	case n == 3:
		q.To, q.Objective = d.Mast, d.Assign
	default:
		q.To, q.Objective = d.Mast, d.Raise
	}
	return append(book, q)
}

func (f *fieldSession) vaneWood(d *stormOrder) string {
	claims := f.ingredientClaims()
	if f.count(d.Plank) > claims.needed(d.Plank) {
		for _, item := range []string{d.Pitch, d.Core} {
			if f.count(item) > claims.needed(item) {
				return item
			}
		}
	}
	return ""
}

func (f *fieldSession) vaneOptions(d *stormOrder) (string, map[string]string) {
	label := func(key string) string { return fmt.Sprintf("vane:%d:%s", f.Marks[vaneVisit], key) }
	q := d.Quest
	switch {
	case f.done(q.ID) && f.Marks[vaneRoute] == 2:
		if f.Buffs[d.Coat] > f.Elapsed {
			return d.Active, nil
		}
		if f.count(d.Plank) <= f.ingredientClaims().needed(d.Plank) {
			return d.Short, nil
		}
		return d.YardResult, map[string]string{label("coat"): d.Apply}
	case f.done(q.ID) || f.progress(q) >= q.Goal:
		if f.Marks[vaneRoute] == 1 {
			return d.HelmResult, nil
		}
		return d.YardResult, nil
	case f.Marks["accepted:"+q.ID] == 0:
		return d.Lead, nil
	case !f.vaneCarver(d):
		return d.Train, nil
	case f.progress(q) < 2:
		return q.Objective, nil
	case !f.vanePendant(d):
		return d.Carve, nil
	case f.progress(q) == 2:
		clue := d.Aim
		if f.Marks[vaneTurn] > 0 {
			clue = d.Retry
		}
		return clue, map[string]string{label("west"): d.West, label("east"): d.East}
	}
	wood := f.vaneWood(d)
	if wood == "" {
		if f.count(d.Plank) <= f.ingredientClaims().needed(d.Plank) {
			return d.Short, nil
		}
		return d.Find, nil
	}
	options := map[string]string{label("yard:" + wood): d.Yard}
	if boss := f.secondToll.shoals.Jobs[16].Quest; !f.done(boss.ID) && f.progress(boss) == 0 && f.Marks[lightActive] == 0 {
		options[label("helm:"+wood)] = fmt.Sprintf(d.Helm, d.Seconds)
	}
	return fmt.Sprintf(d.Signal, f.material(wood).Name), options
}

func (f *fieldSession) vaneCard(c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.shoals.vane
	clue, options := f.vaneOptions(d)
	c.Quest, c.Clue = d.Quest.Name, clue
	for _, key := range slices.Sorted(maps.Keys(options)) {
		add(key, options[key])
	}
	add("leave", d.Leave)
	return c
}

func (f *fieldSession) vaneReply(site, verb string) {
	d := f.secondToll.shoals.vane
	if d == nil || site != d.Mast || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	clue, options := f.vaneOptions(d)
	if options[verb] == "" {
		f.Progress.Message = clue
		return
	}
	f.questItem(vaneVisit, 1)
	action := strings.SplitN(verb, ":", 3)[2]
	switch action {
	case "east":
		if f.Marks[vaneTurn] == 0 {
			f.questItem(vaneTurn, 1)
		}
		f.Progress.Message = d.Retry
		return
	case "west":
		f.Progress.Message = d.Assign
	case "coat":
		if !f.take(d.Plank, 1) {
			return
		}
		f.Buffs[d.Coat] = f.Elapsed + f.boonDuration(d.Trade, f.economy.Effects[d.Coat])
		f.Progress.Message = d.Active
		return
	default:
		route, item, _ := strings.Cut(action, ":")
		if !f.take(d.Plank, 1) || !f.take(item, 1) {
			return
		}
		mark := 2
		if route == "helm" {
			mark = 1
		}
		f.questItem(vaneRoute, mark)
		f.Progress.Message = d.Quest.ReturnNote
	}
	f.questItem(d.Quest.Event, 1)
}
