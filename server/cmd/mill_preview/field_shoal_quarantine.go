package main

import (
	"fmt"
	"slices"
)

const (
	flagQuest     = "shoal_flag"
	flagActive    = "tidal:watch-flag"
	flagBrake     = "tidal:watch-brake"
	flagCommander = "shoal_weylock"
	flagGunner    = "shoal_ink"
)

type flagWatch struct {
	Quest                                                                                                                 questDef
	Site, Mirror, Slot, Lead, Terms, Ready, Call, Walk, Set, Brake, Fight, Ida, Rig, Locked, Escape, Alone, Clear, Rescue string
	Seconds                                                                                                               float64
}

func flagBit(id string) int {
	switch id {
	case flagCommander:
		return 1
	case flagGunner:
		return 2
	}
	return 0
}

func (f *fieldSession) checkFlag() error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.shoals.Flag
	q := &d.Quest
	if d.Seconds <= 0 || q.ID != flagQuest || q.After != "shoal_light" || q.NPC != "shoal_carpenter" || q.Level != 20 || q.XP != 0 || q.Gold != 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Lead, d.Terms, d.Ready, d.Call, d.Walk, d.Set, d.Brake, d.Fight, d.Ida, d.Rig, d.Locked, d.Escape, d.Alone, d.Clear, d.Rescue}, "") {
		return fmt.Errorf("incomplete quarantine crossing")
	}
	q.Goal, q.Event = 1, "tidal:"+flagQuest
	winch := f.place(d.Site)
	mirror := f.place(d.Mirror)
	if winch.Kind != "toll" || mirror.Kind != "toll" || winch.ID == mirror.ID || f.shoalIsland(winch.point) != 4 || f.shoalIsland(mirror.point) != 4 {
		return fmt.Errorf("lost quarantine station")
	}
	for _, id := range []string{flagCommander, flagGunner} {
		i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if i < 0 {
			return fmt.Errorf("missing quarantine watch %s", id)
		}
		p := f.world.Patrols[i]
		if p.Level != q.Level || !p.OwnPace || p.Opener == nil || p.dist(winch.point) > musterRadius-interactionReach || !f.mesh.clear(p.point, winch.point) || id == flagCommander && !p.Opener.FollowOnCrowd {
			return fmt.Errorf("invalid quarantine watch %s", id)
		}
	}
	return f.registerSaltFitting(*q, d.Slot, "neck")
}

func (f *fieldSession) flagBook(book []questDef) []questDef {
	d := &f.secondToll.shoals.Flag
	q := d.Quest
	if q.Goal == 0 || !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	q.To = d.Site
	switch {
	case f.progress(q) > 0:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if f.done(holdRescue) {
			q.ReadyLine = d.Rescue
		}
	case f.Marks[flagBrake] == 1:
		q.To, q.Objective = d.Mirror, d.Walk
	case f.Marks[flagBrake] == 2:
		q.Objective = d.Ready
	}
	return append(book, q)
}

func (f *fieldSession) flagCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals.Flag
	if site != d.Site && site != d.Mirror || d.Quest.Goal == 0 || f.Marks["accepted:"+flagQuest] == 0 || !f.done(d.Quest.After) || f.done(flagQuest) || f.progress(d.Quest) > 0 || f.Marks[flagActive] != 0 {
		return false
	}
	if site == d.Mirror && f.Marks[flagBrake] != 1 {
		return false
	}
	c.Quest, c.Question, c.Clue = d.Quest.Name, d.Call, d.Terms
	switch {
	case site == d.Mirror:
		c.Question, c.Clue = d.Walk, d.Ready
		add("flag:set", d.Set)
	case f.Marks[flagBrake] == 2:
		c.Question = d.Ready
		add("flag:brake", d.Brake)
	default:
		if f.done(holdRescue) {
			add("flag:ida", d.Ida)
		} else if f.Marks[flagBrake] == 0 {
			add("flag:rig", d.Rig)
		} else {
			c.Question = d.Walk
		}
		add("flag:fight", d.Fight)
	}
	add("leave", f.secondToll.shoals.Leave)
	return true
}

func (f *fieldSession) flagReply(site, verb string) {
	if f.inBattle() || !f.near(f.place(site)) {
		return
	}
	valid := false
	f.flagCard(site, &councilCard{}, func(id, _ string) {
		if id == verb {
			valid = true
		}
	})
	if !valid {
		return
	}
	d := &f.secondToll.shoals.Flag
	switch verb {
	case "flag:rig":
		f.questItem(flagBrake, 1)
		f.Progress.Message = d.Walk
	case "flag:set":
		f.questItem(flagBrake, 1)
		f.Progress.Message = d.Ready
	case "flag:fight", "flag:brake", "flag:ida":
		f.Marks[flagActive] = 3
		f.Progress.Message = d.Terms
		for _, id := range []string{flagCommander, flagGunner} {
			f.revivePatrol(id)
			e := f.foe(id)
			if e == nil {
				f.resetFlag()
				return
			}
			e.Chasing, e.Muster = true, d.Site
			if id == flagCommander && verb != "flag:fight" {
				e.Stun = d.Seconds
				f.Progress.Message = d.Locked
			}
		}
		f.Target = flagGunner
		f.dirty = true
	}
}

func (f *fieldSession) resetFlag() {
	if f.Marks[flagActive] == 0 {
		return
	}
	delete(f.Marks, flagActive)
	f.prepareLightship()
	f.Progress.Message = f.secondToll.shoals.Flag.Escape
	f.dirty = true
}

func (f *fieldSession) checkFlagWatch() {
	for _, id := range []string{flagCommander, flagGunner} {
		if f.Marks[flagActive]&flagBit(id) != 0 {
			if e := f.foe(id); e == nil || !e.Chasing {
				f.resetFlag()
				return
			}
		}
	}
}

func (f *fieldSession) flagDown(e *foeState, bit int) {
	if f.Marks[flagActive]&bit == 0 {
		return
	}
	e.Muster = ""
	f.Marks[flagActive] &^= bit
	d := &f.secondToll.shoals.Flag
	f.dirty = true
	if f.Marks[flagActive] == 0 {
		delete(f.Marks, flagActive)
		delete(f.Marks, flagBrake)
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Clear
	} else if bit == 2 {
		f.Progress.Message = d.Alone
	}
}

func (f *fieldSession) fireFlagShot(e *foeState, p patrol) bool {
	if e.Timer > 0 || p.Opener == nil {
		return false
	}
	target, dist := -1, -1.0
	for i := range f.Progress.Size {
		if d := e.dist(f.Members[i]); f.Progress.HP[i] > 0 && d > dist && d <= p.Opener.Reach && f.mesh.clear(e.point, f.Members[i]) {
			target, dist = i, d
		}
	}
	if target < 0 {
		return false
	}
	e.Hits = 2
	s := p.Opener
	f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[target])
	return true
}
