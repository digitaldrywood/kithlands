package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	stitchQuest  = "salt_stitch"
	stitchRecipe = "tide_stitch"
	stitchPrefix = worksPrefix + "stitch_"
	stitchNet    = "stitch:net"
	stitchSplit  = "stitch:split"
	stitchWolf   = "stitch_wolf"
	stitchWing   = "stitch_wing"
)

type sailRescue struct {
	Quest                                                      questDef
	Recipe                                                     fieldRecipe
	Bench, Stores, Net, Line, Lookout, Item, Cloth             string
	Lead, Collect, Offer, Salvage, Buy, Own, Return            string
	Fetch, Inspect, Retry, Practice, Make, Lack, Bring         string
	Alarm, Alone, Both, Short, Fight, Diverted, Danger         string
	Aid, Voice, Dress, Cast, Stay, Thanks, Finish, First, Fast string
	Stock, Price, Correct                                      int
	Pick                                                       []string
}

func (f *fieldSession) initStitch(dir string) error {
	var data struct{ Rescue sailRescue }
	if err := f.loadLocalJobs(dir, "salt_stitch", "stitch", &data); err != nil {
		return err
	}
	d := data.Rescue
	d.Recipe.benchLessons = []string{stitchQuest}
	d.Quest.Goal, d.Quest.Event, d.Quest.To = 4, "stitch:steps", d.Stores
	f.secondToll.works.rescue = d
	return nil
}

func (f *fieldSession) registerStitch() error {
	d := &f.secondToll.works.rescue
	q, r := d.Quest, d.Recipe
	if q.ID != stitchQuest || q.Level != 12 || q.After != "salt_roof" || q.XP != 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Pick) != 2 || d.Correct < 0 || d.Correct >= len(d.Pick) || slices.Contains(d.Pick, "") {
		return fmt.Errorf("invalid sail rescue")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, q.ReadyLine, d.Lead, d.Collect, d.Offer, d.Salvage, d.Buy, d.Own, d.Return, d.Fetch, d.Inspect, d.Retry, d.Practice, d.Make, d.Lack, d.Bring, d.Alarm, d.Alone, d.Both, d.Short, d.Fight, d.Diverted, d.Danger, d.Aid, d.Voice, d.Dress, d.Cast, d.Stay, d.Thanks, d.Finish, d.First, d.Fast, r.Name, r.Source, r.Description}, "") || strings.Count(d.Buy, "%d") != 1 {
		return fmt.Errorf("incomplete sail rescue")
	}
	for _, id := range []string{d.Bench, d.Net, d.Line, d.Lookout, d.Stores} {
		s := f.place(id)
		if s.Prop == "" || !f.wild.Reach.inside(s.point) || id == d.Bench && s.Kind != "craft" || id != d.Bench && (s.Kind != "toll" || !strings.HasPrefix(id, stitchPrefix)) {
			return fmt.Errorf("missing sail station %s", id)
		}
	}
	for _, id := range []string{stitchWolf, stitchWing} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == q.Level && p.OwnPace && p.Group == stitchQuest && p.AssistRange >= 10 && p.Opener != nil && p.dist(f.place(d.Lookout).point) < 10
		}) {
			return fmt.Errorf("missing sail guard %s", id)
		}
	}
	rule := f.rules.Supplies[r.Output]
	if d.Item != "bandage" || d.Cloth != "flax" || d.Stock < 6 || d.Price <= d.Stock*f.material(d.Cloth).Value || r.ID != stitchRecipe || r.Output != stitchRecipe || f.material(r.Output).Use != "Bandage" || r.Profession != "First Aid" || r.Level != 2 || r.Station != "craft" || len(r.Needs) != 3 || r.Needs[d.Cloth] != 1 || r.Needs["mint"] != 1 || r.Needs["water"] != 1 || rule.Seconds != 4 || rule.Percent != 32 || rule.ManaPercent != 20 || rule.Cooldown != 60 || slices.ContainsFunc(f.economy.Recipes, func(v fieldRecipe) bool { return v.ID == r.ID }) {
		return fmt.Errorf("invalid tide stitch")
	}
	f.economy.Recipes = append(f.economy.Recipes, r)
	return nil
}

func (f *fieldSession) stitchStep() int {
	if f.Marks["accepted:"+stitchQuest] == 0 || f.done(stitchQuest) {
		return -1
	}
	return f.progress(f.secondToll.works.rescue.Quest)
}

func (f *fieldSession) stitchDormant(id string) bool {
	return f.stitchStep() != 3 || f.Marks["down:"+id] != 0 || id == stitchWing && f.Marks[stitchSplit] != 0 && f.Marks["down:"+stitchWolf] == 0
}

func (f *fieldSession) stitchClear() bool {
	return f.Marks["down:"+stitchWolf] != 0 && f.Marks["down:"+stitchWing] != 0
}

func (f *fieldSession) stitchDrop(id string) {
	if f.stitchDormant(id) {
		return
	}
	f.questItem("down:"+id, 1)
	if id == stitchWolf && f.Marks[stitchSplit] != 0 {
		f.revivePatrol(stitchWing)
		if e := f.foe(stitchWing); e != nil && e.dist(f.anchor()) < 12 && f.mesh.clear(e.point, f.anchor()) {
			e.Chasing = true
		}
	}
}

func (f *fieldSession) stitchBook(book []questDef) []questDef {
	d := &f.secondToll.works.rescue
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	switch n := f.progress(q); n {
	case 0:
		q.To, q.Objective = d.Stores, d.Collect
		if f.Marks[stitchNet] > 0 {
			q.To, q.Objective = d.Net, d.Fetch
		}
	case 1, 2, 3:
		switch {
		case n == 3 && !f.stitchClear():
			q.To, q.Objective = d.Lookout, d.Fight
			if f.Marks[stitchSplit] != 0 {
				q.Objective += " " + d.Diverted
			} else {
				q.Objective += " " + d.Danger
			}
		case f.secondarySkill(d.Recipe.Profession) < secondaryRequirement(d.Recipe.Level) || n == 1 || f.count(d.Item) == 0:
			q.To, q.Objective, q.lessonRecipe = d.Bench, d.Make, d.Item
			if f.secondarySkill(d.Recipe.Profession) < secondaryRequirement(d.Recipe.Level) {
				q.Objective = d.Practice
			}
			if f.count(d.Cloth) == 0 {
				q.To, q.Objective, q.lessonRecipe = d.Stores, d.Lack, ""
			}
		case n == 2:
			q.To, q.Objective = d.Line, d.Bring
		default:
			q.To, q.Objective = d.Lookout, d.Aid
		}
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Fast
		if f.Marks[stitchSplit] != 0 {
			q.Coda = d.First
		}
		q.Coda += " " + d.Finish
		q.ReadyLine += " " + q.Coda
	}
	return append(book, q)
}

func (f *fieldSession) stitchCraft(r fieldRecipe) {
	d := &f.secondToll.works.rescue
	if r.ID == d.Item && f.stitchStep() == 1 {
		f.questItem(d.Quest.Event, 1)
	}
}

func (f *fieldSession) stitchReady() bool {
	d := &f.secondToll.works.rescue
	return f.secondarySkill(d.Recipe.Profession) >= secondaryRequirement(d.Recipe.Level)
}

func (f *fieldSession) spareDressings() int {
	d := &f.secondToll.works.rescue
	spare := f.count(d.Item)
	for _, claim := range f.ingredientClaims()[d.Item] {
		if claim.id != stitchQuest {
			spare -= claim.quantity
		}
	}
	return spare
}

func (f *fieldSession) stitchCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works.rescue
	n := f.stitchStep()
	if n < 0 || n >= d.Quest.Goal {
		return nil
	}
	c.Quest, c.Question = d.Quest.Name, site.Name
	switch {
	case site.ID == d.Stores:
		c.Clue = d.Offer
		if n == 0 {
			add("rescue:net", d.Salvage)
			if f.count(d.Cloth) >= 5 {
				add("rescue:own", d.Own)
			}
		} else if f.count(d.Cloth) > 0 {
			return nil
		}
		if f.Gold >= d.Price {
			add(fmt.Sprintf("rescue:buy:%d:%d", n, f.Gold), fmt.Sprintf(d.Buy, d.Price))
		}
	case site.ID == d.Net && n == 0 && f.Marks[stitchNet] > 0:
		c.Clue = d.Inspect
		if f.Marks["stitch:retry"] != 0 {
			c.Question = d.Retry
		}
		for i, label := range d.Pick {
			add(fmt.Sprintf("rescue:pick:%d", i), label)
		}
	case site.ID == d.Line && n == 2:
		c.Clue = d.Alarm
		if !f.stitchReady() {
			c.Clue = d.Practice
			break
		}
		count := f.spareDressings()
		if count > 1 {
			add("rescue:split", d.Alone)
		} else {
			c.Clue += " " + d.Short
		}
		if count > 0 {
			add("rescue:pair", d.Both)
		}
	case site.ID == d.Lookout && n == 3:
		if !f.stitchClear() {
			c.Clue = d.Fight
			break
		}
		c.Clue = d.Voice
		if f.stitchReady() && f.spareDressings() > 0 {
			add("rescue:dress", d.Dress)
		} else {
			c.Clue = d.Practice
		}
	default:
		return nil
	}
	add("rescue:leave", d.Return)
	return c
}

func (f *fieldSession) stitchReply(site, verb string) {
	d := &f.secondToll.works.rescue
	n := f.stitchStep()
	if n < 0 || n >= d.Quest.Goal || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	switch {
	case site == d.Stores && verb == "net" && n == 0:
		f.Marks[stitchNet] = 1
		f.dirty = true
		f.Progress.Message = d.Fetch
		return
	case site == d.Stores && verb == fmt.Sprintf("buy:%d:%d", n, f.Gold) && f.Gold >= d.Price && (n == 0 || f.count(d.Cloth) == 0):
		f.Gold -= d.Price
		f.give(d.Cloth, d.Stock)
		if n > 0 {
			return
		}
	case site == d.Stores && n == 0 && verb == "own" && f.count(d.Cloth) >= 5:
	case site == d.Net && n == 0 && f.Marks[stitchNet] > 0:
		if verb != fmt.Sprintf("pick:%d", d.Correct) {
			if strings.HasPrefix(verb, "pick:") {
				f.detourHost = site
				f.Marks["stitch:retry"] = 1
			}
			return
		}
		f.give(d.Cloth, d.Stock)
	case site == d.Line && n == 2 && f.stitchReady():
		switch verb {
		case "split":
			if f.spareDressings() < 2 || !f.take(d.Item, 1) {
				return
			}
			f.Marks[stitchSplit] = 1
			f.Progress.Message = d.Diverted
		case "pair":
			if f.spareDressings() < 1 {
				return
			}
			f.revivePatrol(stitchWing)
			f.Progress.Message = d.Danger
		default:
			return
		}
		f.revivePatrol(stitchWolf)
	case verb == "dress" && site == d.Lookout && f.stitchPatient(d.Item) && f.spareDressings() > 0:
		f.startDressing(d.Item, f.Lineup[f.Leader], d.Cast, d.Stay)
		return
	default:
		return
	}
	if n == 0 {
		f.Progress.Message = d.Practice
	}
	f.questItem(d.Quest.Event, 1)
}

func (f *fieldSession) stitchPatient(id string) bool {
	d := &f.secondToll.works.rescue
	return id == d.Item && f.stitchStep() == 3 && f.stitchClear() && f.stitchReady() && f.near(f.place(d.Lookout))
}

func (f *fieldSession) finishStitch() {
	d := &f.secondToll.works.rescue
	if f.spareDressings() < 1 || !f.take(d.Item, 1) {
		f.Progress.Message = d.Short
		return
	}
	for item, qty := range d.Recipe.Needs {
		f.give(item, qty)
	}
	f.questItem(d.Quest.Event, 1)
	f.Progress.Message = d.Thanks
}
