package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	whiteSeam  = "shoal_seam"
	lightThief = "shoal_wrecker"
	sailCut    = "sail:cut"
	sailStock  = "sail:stock"
	sailMiss   = "sail:miss"
)

type sailSignal struct {
	Choice, Task, Clue, Right, Wrong, Retry, Warning, Guard, Boat, Decoy, Home, Ending string
}

type seamOrder struct {
	Quest                                    questDef
	Trade, Recipe, Roll, Herb, Fiber         string
	Hem, Bale, Light, Bench                  string
	Practice                                 int
	Invite, Leave, Locked, Legacy            string
	HemClue, Wrong, Matched, Unload, Fetch   string
	BaleClue, Salvage, Rig, Spin, Short, Fit string
	Choose, Tiller, Answer, False, Land      string
	Sample                                   [2]string
	Routes                                   [2]sailSignal
}

func (f *fieldSession) initWhiteSeam(dir string) error {
	if len(f.rules.Levels) < 19 {
		return nil
	}
	var data struct{ Seam seamOrder }
	if err := f.loadLocalJobs(dir, "shoal_seam", "whiteseam", &data); err != nil {
		return err
	}
	d := &data.Seam
	d.Quest.To, d.Quest.Goal, d.Quest.Event = d.Hem, 5, "tidal:"+whiteSeam
	f.secondToll.shoals.seam = d
	return nil
}

func (d *seamOrder) check(f *fieldSession) error {
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != whiteSeam || q.Level != 18 || q.NPC != "shoal_carpenter" || q.After != "shoal_post" || q.XP != 0 || q.Gold != 0 || d.Trade != "Tailoring" || d.Practice <= 0 || slices.Contains([]string{q.Name, q.Objective, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Invite, d.Leave, d.Locked, d.Legacy, d.HemClue, d.Sample[0], d.Sample[1], d.Wrong, d.Matched, d.Unload, d.Fetch, d.BaleClue, d.Salvage, d.Rig, d.Spin, d.Short, d.Fit, d.Choose, d.Tiller, d.Answer, d.False, d.Land}, "") {
		return fmt.Errorf("invalid white seam order")
	}
	for _, r := range d.Routes {
		if slices.Contains([]string{r.Choice, r.Task, r.Clue, r.Right, r.Wrong, r.Retry, r.Warning, r.Guard, r.Boat, r.Decoy, r.Home, r.Ending}, "") {
			return fmt.Errorf("incomplete sail signal")
		}
	}
	for _, id := range []string{d.Hem, d.Bale, d.Light, d.Bench} {
		s := f.place(id)
		if !strings.HasPrefix(id, shoalPrefix) || s.Kind != "toll" || f.shoalIsland(s.point) != 4 {
			return fmt.Errorf("missing sail station %q", id)
		}
	}
	if f.place(d.Bench).BenchAfter != "shoal_rig" || !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
		return r.ID == d.Recipe && r.Output == d.Roll && r.Profession == d.Trade && r.Needs[d.Fiber] == 1 && r.Needs[d.Herb] == 1 && r.Station == "craft" && r.Level <= 2
	}) {
		return fmt.Errorf("invalid sail recipe")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == lightThief && p.Level == 19 && p.OwnPace && p.Opener != nil && p.FollowUp != nil && p.dist(f.place(d.Light).point) < musterRadius && f.mesh.clear(p.point, f.place(d.Light).point)
	}) {
		return fmt.Errorf("missing light thief")
	}
	return nil
}

func (f *fieldSession) sailReady(d *seamOrder) bool {
	return f.Marks["craft:"+d.Recipe] >= f.Marks[sailStock] && f.count(d.Roll) > 0
}

func (f *fieldSession) sailTask(d *seamOrder) (string, string) {
	switch f.progress(d.Quest) {
	case 0:
		return d.Hem, d.Quest.Objective
	case 1:
		if !f.done("shoal_hold") {
			return d.Quest.NPC, d.Unload
		}
		return d.Bale, d.Fetch
	case 2:
		if !f.done("shoal_rig") {
			return d.Quest.NPC, d.Rig
		}
		if !f.sailReady(d) {
			return d.Bench, d.Spin
		}
		return d.Light, d.Fit
	case 3:
		if !f.done("shoal_tiller") {
			return d.Quest.NPC, d.Tiller
		}
		return d.Light, d.Routes[f.shoalIndex(sailCut)].Task
	case 4:
		return d.Light, d.Answer
	}
	return d.Quest.NPC, d.Quest.ReturnNote
}

func (f *fieldSession) whiteSeamBook(book []questDef) []questDef {
	d := f.secondToll.shoals.seam
	if d == nil || !f.done(d.Quest.After) {
		return book
	}
	q := d.Quest
	if f.done("shoal_light") {
		q.Benefit = d.Legacy
	}
	switch {
	case f.done(q.ID) || f.progress(q) >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if !f.done("shoal_light") {
			q.ReadyLine += " " + d.Routes[f.shoalIndex(sailCut)].Home
		}
	case f.tradeLevel(d.Trade) < 2 || f.activeLevel() < q.Level:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = q.NPC, d.Locked
	default:
		q.To, q.Objective = f.sailTask(d)
		if q.To == d.Bench {
			q.lessonRecipe = d.Recipe
			q.Description += " " + d.Short
		}
		if f.progress(q) >= 2 {
			q.Description += " " + d.BaleClue
		}
	}
	return append(book, q)
}

func (f *fieldSession) seamCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.shoals.seam
	if d == nil || site != d.Hem && site != d.Bale && site != d.Light {
		return false
	}
	q := d.Quest
	c.Quest, c.Clue = q.Name, d.Locked
	defer add("leave", d.Leave)
	if f.Marks["accepted:"+q.ID] == 0 || f.tradeLevel(d.Trade) < 2 {
		return true
	}
	stop, task := f.sailTask(d)
	c.Clue = task
	if stop != site {
		return true
	}
	route := &d.Routes[f.shoalIndex(sailCut)]
	switch f.progress(q) {
	case 0:
		c.Clue = d.HemClue
		add("hem:one", d.Sample[0])
		add("hem:two", d.Sample[1])
	case 1:
		c.Clue = d.BaleClue
		add("hem:bale", d.Salvage)
	case 2:
		if f.count(d.Roll) <= f.ingredientClaims().needed(d.Roll) {
			c.Clue = d.Short
			return true
		}
		c.Clue = d.Choose
		add("hem:hood", d.Routes[0].Choice)
		add("hem:flag", d.Routes[1].Choice)
	case 3:
		c.Clue = route.Clue
		add("hem:wrong", route.Wrong)
		add("hem:signal", route.Right)
	case 4:
		c.Clue = d.Answer
		add("hem:boat", route.Boat)
		add("hem:decoy", route.Decoy)
	}
	if f.Marks[sailMiss] != 0 {
		switch f.progress(q) {
		case 0:
			c.Clue = d.Wrong
		case 3:
			c.Clue = route.Retry
		case 4:
			c.Clue = d.False
		}
	}
	return true
}

func (f *fieldSession) seamReply(site, verb string) {
	d := f.secondToll.shoals.seam
	if d == nil || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	allowed := false
	f.seamCard(site, &councilCard{}, func(k, _ string) {
		if k == verb {
			allowed = true
		}
	})
	if !allowed {
		return
	}
	switch verb {
	case "hem:one", "hem:wrong", "hem:decoy":
		f.Marks[sailMiss] = 1
		f.detourHost = site
		f.dirty = true
		return
	case "hem:two":
		if !f.roomFor(d.Herb) {
			return
		}
		f.give(d.Herb, 1)
		f.Progress.Message = d.Matched
	case "hem:bale":
		if !f.roomFor(d.Fiber) {
			return
		}
		f.give(d.Fiber, 1)
		f.Marks[sailStock] = f.Marks["craft:"+d.Recipe] + 1
		f.Progress.Message = d.BaleClue
	case "hem:hood", "hem:flag":
		if !f.take(d.Roll, 1) {
			return
		}
		f.Marks[sailCut] = 1
		if verb == "hem:flag" {
			f.Marks[sailCut] = 2
		}
		f.practice(d.Trade, d.Practice)
		f.Progress.Message = d.Tiller
	case "hem:signal":
		f.revivePatrol(lightThief)
		e := f.foe(lightThief)
		e.Muster, e.Chasing, e.Timer = site, true, 1
		f.Target = e.ID
		f.path = nil
		f.rider, f.Scouting, f.pending, f.engaging = "", "", "", ""
		f.Progress.Message = d.Routes[f.shoalIndex(sailCut)].Warning
		delete(f.Marks, sailMiss)
		f.dirty = true
		return
	case "hem:boat":
		f.Progress.Message = d.Land
	default:
		return
	}
	delete(f.Marks, sailMiss)
	f.questItem(d.Quest.Event, 1)
}

func (f *fieldSession) seamDown(e *foeState) {
	e.Muster = ""
	d := f.secondToll.shoals.seam
	if d != nil && f.progress(d.Quest) == 3 && f.Marks[sailCut] != 0 {
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Answer
	}
}

func (f *fieldSession) sailGuard(id string) bool {
	protected := id == eastSlinger && f.Marks[sailCut] == 1 || id == westMastiff && f.Marks[sailCut] == 2
	return protected && f.done(whiteSeam) && f.Marks[lightGuards]&lightGuardBit(id) != 0 && f.helmGuard() != id
}

func (f *fieldSession) seamPatrol(p *patrol) {
	d := f.secondToll.shoals.seam
	if d == nil || p.Opener == nil || f.Marks[sailCut] == 0 || p.ID != lightThief && !f.sailGuard(p.ID) {
		return
	}
	route := d.Routes[f.shoalIndex(sailCut)]
	s := *p.Opener
	s.Warning = route.Guard
	if p.ID == lightThief {
		s.Warning = route.Warning
		if f.Marks[sailCut] == 2 {
			s.VolleyBeyond = 0
			p.FollowUp = nil
		}
	}
	p.Opener = &s
}

func (f *fieldSession) sailAim(e *foeState, aim point) point {
	if f.Marks[sailCut] == 2 {
		if e.ID == westMastiff && f.sailGuard(e.ID) {
			return f.place(f.secondToll.shoals.Lightship.Sights.Pegs[1]).point
		}
		if e.ID == lightThief {
			return f.place(f.secondToll.shoals.seam.Light).point.add(point{X: -4})
		}
	}
	return aim
}
