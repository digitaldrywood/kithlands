package main

import (
	"fmt"
	"slices"
)

const (
	dockRigPlan  = "rig:plan"
	dockRigMiss  = "rig:slip"
	dockRigSaved = "rig:saved"
	dockRigRetry = "rig:wrong"
	dockRigTie   = 1
	dockRigSlow  = 2
	dockRigRun   = 3
)

type dockRigTracker struct {
	Approach, Single, Pair string
	Posts                  [3]string
}

type dockRigPlanDef struct {
	Tracker                                                                                                              [2]dockRigTracker
	Question, Lead, Station, Running, Ready, Lost, Prepped, Reward, Call, Back, Retry, Return, Forfeit, Signal, Dispatch string
	Wear, Pin, Set, Alert, Watch, Relief, Helpers                                                                        [2]string
}

func (d *dockRigPlanDef) check(f *fieldSession) error {
	if slices.Contains([]string{d.Question, d.Lead, d.Station, d.Running, d.Ready, d.Lost, d.Prepped, d.Reward, d.Call, d.Back, d.Retry, d.Return, d.Forfeit, d.Signal, d.Dispatch}, "") || d.Helpers[0] == d.Helpers[1] {
		return fmt.Errorf("invalid dockRig plan")
	}
	for i, id := range d.Helpers {
		if slices.Contains([]string{id, d.Wear[i], d.Pin[i], d.Set[i], d.Alert[i], d.Watch[i], d.Relief[i]}, "") {
			return fmt.Errorf("missing dockRig instructions")
		}
		t := &d.Tracker[i]
		if slices.Contains([]string{t.Approach, t.Single, t.Pair}, "") || slices.Contains(t.Posts[:], "") {
			return fmt.Errorf("missing winch directions for %s", id)
		}
		if len(f.rules.Levels) < 19 {
			continue
		}
		guard := f.secondToll.shoals.Lightship.Belay.Lines[i].Guard
		a := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == guard })
		b := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if a < 0 || b < 0 || f.world.Patrols[a].Group == "" || f.world.Patrols[b].Group != f.world.Patrols[a].Group || f.world.Patrols[b].Level > 19 {
			return fmt.Errorf("invalid dockRig partner %s", id)
		}
	}
	return nil
}

func (f *fieldSession) dockRigEnd() int { return int((f.Seed >> 6) & 1) }

func (f *fieldSession) dockRigCard(c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals.Lightship.Cradle
	if f.Marks[lightPort]+f.Marks[lightStarboard] != 0 {
		return false
	}
	switch f.Marks[dockRigPlan] {
	case 0:
		c.Question, c.Clue = d.Question, d.Lead
		add("dockRig:tie", d.Station)
		add("dockRig:run", d.Running)
	case dockRigTie:
		c.Question, c.Clue = d.Station, d.Wear[f.dockRigEnd()]
		if f.Marks[dockRigRetry] != 0 {
			c.Question = d.Retry
		}
		add("dockRig:port", d.Pin[0])
		add("dockRig:starboard", d.Pin[1])
		add("dockRig:back", d.Back)
	default:
		return false
	}
	return true
}

func (f *fieldSession) dockRigReply(site, verb string) {
	d := &f.secondToll.shoals.Lightship.Cradle
	switch verb {
	case "dockRig:tie":
		f.Marks[dockRigPlan] = dockRigTie
	case "dockRig:run":
		f.Marks[dockRigPlan] = dockRigRun
	case "dockRig:port", "dockRig:starboard":
		if (verb == "dockRig:port") != (f.dockRigEnd() == 0) {
			f.Marks[dockRigRetry] = 1
			f.Progress.Message = d.Retry
		} else {
			delete(f.Marks, dockRigRetry)
			f.Marks[dockRigPlan] = dockRigSlow
			f.Progress.Message = d.Prepped
			if f.done("shoal_rig") {
				if side := f.belayMark(belayFirst); side != 0 {
					f.Progress.Message = f.secondToll.shoals.Lightship.Belay.Lines[side-1].Result
				}
				site = ""
			}
		}
	case "dockRig:back":
		delete(f.Marks, dockRigPlan)
		delete(f.Marks, dockRigRetry)
	}
	f.detourHost = site
	f.dirty = true
}

func (f *fieldSession) dockRigRescue(site string) bool {
	return f.Marks[dockRigPlan] == dockRigRun && len(f.secondToll.shoals.Jobs) > 14 && site == f.secondToll.shoals.Jobs[12].Steps[2].Site && f.done("shoal_rig") && !f.done("shoal_optic") && f.Marks[dockRigSaved] != 3
}

func (f *fieldSession) dockRigRetie(site string, c *councilCard, add func(string, string)) bool {
	if !f.dockRigRescue(site) {
		return false
	}
	d := &f.secondToll.shoals.Lightship.Cradle
	c.Question, c.Clue = d.Wear[f.dockRigEnd()], d.Forfeit
	if f.Marks[dockRigRetry] != 0 {
		c.Clue = d.Retry
	}
	add("dockRig:port", d.Pin[0])
	add("dockRig:starboard", d.Pin[1])
	add("leave", f.secondToll.shoals.Leave)
	return true
}

func (f *fieldSession) dockRigAssist() bool {
	return f.Marks[dockRigPlan] == dockRigRun && f.Marks[dockRigSaved] == 3 && f.Marks[dockRigMiss] == 0
}

func (f *fieldSession) dockRigAlarm(e *foeState) {
	d := &f.secondToll.shoals.Lightship
	side := f.belayMark(belayFirst)
	if side == 0 || e.ID != d.Belay.Lines[2-side].Guard || f.Marks["rig:clear:"+e.ID] != 0 || f.done("shoal_optic") {
		return
	}
	i := 2 - side
	post := f.secondToll.shoals.Jobs[14-i].Steps[i].Site
	if f.anchor().dist(f.place(post).point) > musterRadius {
		return
	}
	ally := f.foe(d.Cradle.Helpers[i])
	if ally == nil || ally.Chasing || ally.Returning || ally.Muster != "" || f.Contract.owns(ally.ID) {
		return
	}
	ally.Chasing, ally.Muster, ally.Timer = true, post, 1.25
	f.Progress.Message = d.Cradle.Alert[i]
}

func (f *fieldSession) dockRigPinned(id string) bool {
	side := f.belayMark(belayFirst)
	if side == 0 {
		return false
	}
	d := &f.secondToll.shoals.Lightship
	if id != d.Cradle.Helpers[side-1] || f.done("shoal_optic") {
		return false
	}
	guard := d.Belay.Lines[side-1].Guard
	return f.Marks["rig:clear:"+guard] == 0 && f.foe(guard) != nil
}
