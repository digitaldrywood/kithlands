package main

import (
	"fmt"
	"slices"
)

const (
	holdRescue  = "shoal_names"
	namesWatch  = "tidal:below"
	namesCanvas = "tidal:canvas-burn"
	namesBar    = "shoal_sledge"
	namesFlame  = "shoal_pitchman"
)

type namesBelow struct {
	Quest                                  questDef
	Slot, Site, Water, Lead, Witness       string
	Call, Door, Escape, Open, Risk         string
	Douse, Bucket, Soaked, Ready, Clear    string
	Saved, Reset, Warn, WetWarning, Pinned string
	Cargo, Keep, Ending                    [2]string
	ThrowAt                                int
}

func (f *fieldSession) checkNames() error {
	if len(f.rules.Levels) < 19 {
		return nil
	}
	d := &f.secondToll.shoals.Names
	q := &d.Quest
	if d.ThrowAt <= 0 || d.ThrowAt >= 100 || q.ID != holdRescue || q.Level != 19 || q.NPC != "shoal_carpenter" || q.After != "shoal_tiller" || q.XP != 0 || q.Gold != 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Lead, d.Witness, d.Call, d.Door, d.Escape, d.Open, d.Risk, d.Douse, d.Bucket, d.Soaked, d.Ready, d.Clear, d.Saved, d.Reset, d.Warn, d.WetWarning, d.Pinned}, "") {
		return fmt.Errorf("missing hold rescue terms")
	}
	q.Goal, q.Event = 3, "tidal:"+q.ID
	for i, id := range []string{namesBar, namesFlame} {
		site := f.place([]string{d.Site, d.Water}[i])
		if site.Kind != "toll" || f.shoalIsland(site.point) != 4 || d.Keep[i] == "" || d.Ending[i] == "" || f.material(d.Cargo[i]).ID == "" {
			return fmt.Errorf("incomplete hold crossing %s", id)
		}
		j := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if j < 0 {
			return fmt.Errorf("missing guard %s", id)
		}
		p := f.world.Patrols[j]
		hold := f.place(d.Site)
		if p.Level != q.Level || !p.OwnPace || p.Opener == nil || p.FollowUp == nil || p.dist(hold.point) > p.Opener.Reach-interactionReach || !f.mesh.clear(p.point, hold.point) || i == 1 && p.Opener.VolleyBeyond <= 0 {
			return fmt.Errorf("invalid hold guard %s", id)
		}
	}
	return f.registerSaltFitting(*q, d.Slot, "wrists")
}

func (f *fieldSession) namesBook(book []questDef) []questDef {
	d := &f.secondToll.shoals.Names
	q := d.Quest
	if q.Goal == 0 || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.To = d.Site
	if f.Marks[falseBell] >= 4 {
		q.Description += " " + d.Witness
	}
	switch f.progress(q) {
	case 1:
		q.Objective = d.Door
		f.linenRoute(&q)
		if f.Marks[namesCanvas] == 1 {
			q.To, q.Objective = d.Water, d.Bucket
		}
		if f.Marks[namesCanvas] == 2 {
			q.Objective = d.Soaked
		}
	case 2:
		q.Objective = d.Clear
	case 3:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Ending[f.shoalIndex(shoalFirst)]
		if f.Marks[linenBound] != 0 {
			q.Coda += " " + f.secondToll.shoals.linen.Ending
		}
		q.ReadyLine += " " + q.Coda
	}
	return append(book, q)
}

func (f *fieldSession) namesCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals.Names
	if site != d.Site && site != d.Water && site != f.secondToll.shoals.linen.Stretcher || d.Quest.Goal == 0 || !f.done(d.Quest.After) || f.Marks["accepted:"+holdRescue] == 0 || f.done(holdRescue) || f.Marks[namesWatch] != 0 {
		return false
	}
	n := f.progress(d.Quest)
	c.Quest = d.Quest.Name
	if n == 1 && f.linenCard(site, c, add) {
		add("leave", f.secondToll.shoals.Leave)
		return true
	}
	if site == f.secondToll.shoals.linen.Stretcher {
		return false
	}
	if site == d.Water {
		if n != 1 || f.Marks[namesCanvas] != 1 {
			return false
		}
		c.Question, c.Clue = d.Bucket, d.Soaked
		add("names:soak", d.Douse)
	} else {
		switch n {
		case 0:
			c.Question, c.Clue = d.Call, d.Warn
			add("names:bar", d.Open)
		case 1:
			c.Question = d.Escape
			switch f.Marks[namesCanvas] {
			case 1:
				c.Clue = d.Bucket
			case 2:
				c.Clue = d.WetWarning
				add("names:ladder", d.Ready)
			default:
				c.Clue = d.Risk
				add("names:run", d.Keep[f.shoalIndex(shoalFirst)])
				if f.Marks[linenBound] != 0 {
					c.Question, c.Clue = f.secondToll.shoals.linen.Ready, f.secondToll.shoals.linen.Warning
				} else {
					add("names:water", d.Douse)
					add("names:linen", f.secondToll.shoals.linen.Rescue)
				}
			}
		case 2:
			c.Question, c.Clue = d.Saved, d.Quest.ReturnNote
			add("names:out", d.Clear)
		default:
			return false
		}
	}
	add("leave", f.secondToll.shoals.Leave)
	return true
}

func (f *fieldSession) namesReply(site, verb string) {
	d := &f.secondToll.shoals.Names
	if f.inBattle() || !f.near(f.place(site)) {
		return
	}
	valid := false
	if !f.namesCard(site, &councilCard{}, func(id, _ string) {
		if id == verb {
			valid = true
		}
	}) || !valid {
		return
	}
	switch verb {
	case "names:linen", "names:fetch", "names:back", "names:cut:0", "names:cut:1", "names:bind":
		f.linenReply(verb)
	case "names:water":
		f.questItem(namesCanvas, 1)
		f.Progress.Message = d.Bucket
	case "names:soak":
		f.questItem(namesCanvas, 1)
		f.Progress.Message = d.Soaked
	case "names:out":
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Quest.ReturnNote
	case "names:bar", "names:run", "names:ladder":
		stage := f.progress(d.Quest)
		id := []string{namesBar, namesFlame}[stage]
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			f.Marks[namesWatch] = stage + 1
			e.Chasing, e.Muster = true, d.Site
			f.Target = e.ID
			f.Progress.Message = d.Warn
			if stage == 1 {
				f.Progress.Message = d.Risk
				if f.Marks[linenBound] != 0 {
					f.Progress.Message = f.secondToll.shoals.linen.Warning
				}
				if f.Marks[namesCanvas] == 2 {
					f.Progress.Message = d.WetWarning
				}
			}
			f.dirty = true
		}
	}
}

func (f *fieldSession) holdThreat() string {
	switch f.Marks[namesWatch] {
	case 1:
		return namesBar
	case 2:
		return namesFlame
	}
	return ""
}

func (f *fieldSession) resetHoldThreat() {
	if f.Marks[namesWatch] == 0 {
		return
	}
	delete(f.Marks, namesWatch)
	f.prepareLightship()
	f.Progress.Message = f.secondToll.shoals.Names.Reset
	f.dirty = true
}

func (f *fieldSession) holdGuardDown(e *foeState, p *lootPile) {
	if f.holdThreat() != e.ID {
		return
	}
	d := &f.secondToll.shoals.Names
	delete(f.Marks, namesWatch)
	e.Muster = ""
	f.questItem(d.Quest.Event, 1)
	f.Progress.Message = d.Door
	if e.ID == namesFlame {
		if f.Marks[namesCanvas] == 0 {
			p.Items = append(p.Items, f.lootMaterial(d.Cargo[f.shoalIndex(shoalFirst)], 2))
		}
		f.Progress.Message = d.Clear
	}
}

func (f *fieldSession) lastTorch(e *foeState, p patrol) bool {
	d := &f.secondToll.shoals.Names
	if e.CrewBeat != 0 || e.Hits == 0 || e.Timer > 0 || e.HP*100 > e.MaxHP*d.ThrowAt || p.FollowUp == nil {
		return false
	}
	e.CrewBeat++
	if f.Marks[linenBound] != 0 {
		f.Progress.Message = f.secondToll.shoals.linen.Caught
		return true
	}
	target := f.volleyTarget(e, p.Opener)
	if target < 0 {
		f.Progress.Message = d.Pinned
		return false
	}
	s := p.FollowUp
	f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[target])
	return true
}
