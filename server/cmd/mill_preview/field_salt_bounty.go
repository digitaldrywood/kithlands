package main

import (
	"fmt"
	"slices"
)

const (
	bountyQuest  = "salt_bounty"
	bountyBucket = housePrefix + "wash"
	bountyCradle = housePrefix + "cradle"
	bountyHound  = "bounty_lurcher"
	bountyDriver = "bounty_driver"
	bountyMaster = "bounty_gant"
	bountyTrail  = "writ:trail"
	bountyBait   = "writ:bait"
)

type saltBounty struct {
	Quest                                                                               questDef
	Slot, Food, Plan, Terms, Short, Bait, Pack, Wait, Rest, Resume, Shelter, Off, Watch string
	Alone, Pair, Hound, Shot, Final, Master, Taken                                      string
}

func (f *fieldSession) initSaltBounty(dir string) error {
	var data struct{ Bounty saltBounty }
	if err := f.loadLocalJobs(dir, "salt_bounty", "saltbounty", &data); err != nil {
		return err
	}
	d := &data.Bounty
	q := &d.Quest
	if q.ID != bountyQuest || q.Level != 11 || q.NPC != f.secondToll.house.Jobs[0].Quest.NPC || q.After != "salt_berth" || q.Quality != 2 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.Benefit, q.ReturnNote, q.ReadyLine, q.Coda, d.Food, d.Plan, d.Terms, d.Short, d.Bait, d.Pack, d.Wait, d.Rest, d.Resume, d.Shelter, d.Off, d.Watch, d.Alone, d.Pair, d.Hound, d.Shot, d.Final, d.Master, d.Taken}, "") {
		return fmt.Errorf("incomplete Lanternhook bounty")
	}
	q.Goal, q.Event, q.To = 3, "lanternhook:"+q.ID, bountyBucket
	f.secondToll.house.bounty = *d
	return nil
}

func (f *fieldSession) checkSaltBounty() error {
	d := &f.secondToll.house.bounty
	if f.material(d.Food).Use != "Eat" || f.place(bountyBucket).Kind != "toll" || f.place(bountyCradle).Kind != "toll" {
		return fmt.Errorf("invalid bounty trail")
	}
	for _, id := range []string{bountyHound, bountyDriver, bountyMaster} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			if p.ID != id || !p.OwnPace {
				return false
			}
			if id == bountyMaster {
				return p.Level == d.Quest.Level+1 && p.Trap != nil && p.dist(f.place(bountyCradle).point) < 3
			}
			return p.Level == d.Quest.Level && p.Group != "" && p.Opener != nil && p.dist(f.place(bountyBucket).point) > 10
		}) {
			return fmt.Errorf("invalid bounty patrol %q", id)
		}
	}
	return f.registerSaltFitting(d.Quest, d.Slot, "shoulders")
}

func (f *fieldSession) bountyTask() string {
	d := &f.secondToll.house.bounty
	switch {
	case f.Marks[d.Quest.Event] == d.Quest.Goal:
		return d.Taken
	case f.Marks[bountyTrail] == 0:
		return d.Off
	case f.Marks[d.Quest.Event] == 2:
		return d.Final
	case f.Marks["cleared:"+bountyHound] > 0:
		return d.Shot
	case f.Marks["cleared:"+bountyDriver] > 0:
		return d.Hound
	case f.Marks[bountyBait] > 0:
		return d.Alone
	default:
		return d.Pair
	}
}

func (f *fieldSession) bountyBook(book []questDef) []questDef {
	d := &f.secondToll.house.bounty
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level {
		return book
	}
	if f.done(q.ID) || f.Marks[q.Event] == q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if f.Marks[bountyTrail] != 0 {
		q.To, q.Objective = bountyCradle, f.bountyTask()
		q.Description = d.Watch
		if f.Marks[q.Event] == 2 {
			q.Description = d.Master
		}
	} else if f.Marks[bountyBait] > 0 || f.Marks[q.Event] > 0 {
		q.Objective = d.Off
	}
	return append(book, q)
}

func (f *fieldSession) bountyAtBucket() bool {
	return f.Marks["accepted:"+bountyQuest] != 0 && !f.done(bountyQuest) && f.Marks[f.secondToll.house.bounty.Quest.Event] < 3
}

func (f *fieldSession) bountyCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.house.bounty
	c.Quest, c.Question, c.Clue = d.Quest.Name, d.Plan, d.Terms
	switch {
	case f.Marks[bountyTrail] > 0:
		c.Question, c.Clue = f.bountyTask(), d.Watch
		add("writ:rest", d.Rest)
	case f.Marks[bountyBait] != 0 || f.Marks[d.Quest.Event] > 0:
		c.Question, c.Clue = d.Off, d.Watch
		add("writ:resume", d.Resume)
	default:
		if (huntBait{Food: d.Food}).available(f) {
			add("writ:bait", d.Bait)
		} else {
			c.Clue = d.Short
		}
		add("writ:pack", d.Pack)
	}
	add("writ:leave", d.Wait)
}

func (f *fieldSession) bountyReply(site, verb string) {
	if site != bountyBucket || !f.bountyAtBucket() || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	d := &f.secondToll.house.bounty
	active := f.Marks[bountyTrail] != 0
	committed := f.Marks[bountyBait] != 0 || f.Marks[d.Quest.Event] > 0
	switch verb {
	case "writ:leave":
		f.detourHost = ""
		return
	case "writ:rest":
		if !active {
			return
		}
		delete(f.Marks, bountyTrail)
	case "writ:resume":
		if active || !committed {
			return
		}
		f.questItem(bountyTrail, 1)
	case "writ:pack", "writ:bait":
		if active || committed {
			return
		}
		if verb == "writ:bait" {
			if !(huntBait{Food: d.Food}).available(f) {
				return
			}
			f.take(d.Food, 1)
			f.questItem(bountyBait, 1)
		}
		f.questItem(bountyTrail, 1)
	default:
		return
	}
	f.detourHost = ""
	f.dirty = true
	f.prepareBounty()
	f.Progress.Message = f.bountyTask()
	if active {
		f.Progress.Message = d.Shelter
	}
}

func bountyPatrol(id string) bool {
	return id == bountyHound || id == bountyDriver || id == bountyMaster
}

func (f *fieldSession) bountyActive(id string) bool {
	if f.Marks[bountyTrail] == 0 || f.Marks["cleared:"+id] > 0 {
		return false
	}
	switch id {
	case bountyMaster:
		return f.Marks[f.secondToll.house.bounty.Quest.Event] == 2
	case bountyDriver:
		return f.Marks[bountyBait] == 0 || f.Marks["cleared:"+bountyHound] > 0
	default:
		return id == bountyHound
	}
}

func (f *fieldSession) prepareBounty() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if !bountyPatrol(e.ID) {
			continue
		}
		if f.bountyActive(e.ID) {
			if e.HP <= 0 {
				f.revivePatrol(e.ID)
			}
		} else if e.HP > 0 {
			e.disengage()
			e.HP, e.Returning, e.Status = 0, false, ""
			if f.Target == e.ID {
				f.Target, f.Scouting = "", ""
			}
		}
	}
}

func (f *fieldSession) bountyDrop(id string) string {
	if !f.bountyActive(id) {
		return ""
	}
	d := &f.secondToll.house.bounty
	f.questItem("cleared:"+id, 1)
	f.questItem(d.Quest.Event, 1)
	if id == bountyMaster {
		delete(f.Marks, bountyTrail)
	}
	f.prepareBounty()
	if f.Marks[d.Quest.Event] == 2 {
		return d.Master
	}
	return f.bountyTask()
}
