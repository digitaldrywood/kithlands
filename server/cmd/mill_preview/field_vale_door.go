package main

import (
	"fmt"
	"slices"
)

const (
	doorQuest   = "vale_door"
	doorStep    = "raft:stage"
	doorHard    = "raft:winch"
	doorFeet    = "raft:feet"
	doorRaft    = "toll_chart_raft"
	doorCleat   = "toll_chart_cleat"
	doorWinch   = "toll_chart_winch"
	winchKeeper = "vale_bale"
)

type doorRig struct {
	Site, Task, Line, Take string
	Length                 int
}

type doorRescue struct {
	Quest                                           questDef
	Rigs                                            []doorRig
	Raft, Song, Quiet, Hard, Choice                 string
	Lead, Wind, Two, Three, Slip                    string
	Clear, Ready, Call, Ring, Risk, Retreat, Battle string
	Loose, Free, Back, Arrived, Home                string
	Rope, Wheel, East, West                         string
	Bonus                                           float64
	Phases                                          []fieldPhase
}

func (f *fieldSession) checkDoorRescue() error {
	d := &f.secondToll.survey.Door
	q := &d.Quest
	if q.ID != doorQuest || q.NPC != "winter_pilot" || q.After != lineQuest || q.Level != 6 || q.XP != 0 || len(d.Rigs) != 2 || len(d.Phases) != 2 || d.Bonus <= 0 || d.Bonus > 1.5 {
		return fmt.Errorf("invalid Moonrush rescue")
	}
	if slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Raft, d.Song, d.Quiet, d.Hard, d.Choice, d.Lead, d.Wind, d.Two, d.Three, d.Slip, d.Clear, d.Ready, d.Call, d.Ring, d.Risk, d.Retreat, d.Battle, d.Loose, d.Free, d.Back, d.Arrived, d.Home, d.Rope, d.Wheel, d.East, d.West}, "") {
		return fmt.Errorf("missing raft instructions")
	}
	for _, s := range d.Rigs {
		if s.Length < 6 || s.Length > 10 || s.Take == "" || s.Task == "" || s.Line == "" || f.place(s.Site).Kind != "toll" {
			return fmt.Errorf("invalid haul from %s", s.Site)
		}
	}
	for _, site := range []string{doorRaft, doorCleat, doorWinch} {
		if f.place(site).Kind != "toll" {
			return fmt.Errorf("missing %s", site)
		}
	}
	if d.Phases[0].Threshold != 100 || d.Phases[1].Threshold <= 0 || d.Phases[1].Threshold >= 100 || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == winchKeeper && p.Level == q.Level+1 && p.Opener != nil && p.FollowUp != nil && f.mesh.clear(p.point, f.place(doorWinch).point)
	}) {
		return fmt.Errorf("invalid keeper of the winch")
	}
	q.Event, q.Goal = doorStep, 6
	return nil
}

func (f *fieldSession) baleActive() bool {
	return f.Marks["accepted:"+doorQuest] > 0 && f.Marks[doorHard] > 0 && f.Marks[doorStep] == 3 && !f.done(doorQuest)
}

func (f *fieldSession) prepareBale() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != winchKeeper {
			continue
		}
		if !f.baleActive() {
			e.HP, e.Chasing, e.Returning = 0, false, false
		} else if e.HP == 0 {
			f.revivePatrol(winchKeeper)
		}
		return
	}
}

func (f *fieldSession) raftRig() doorRig {
	i := 0
	if f.Marks[lineHelp] > 0 {
		i = 1
	}
	return f.secondToll.survey.Door.Rigs[i]
}

func (f *fieldSession) winchClear() bool {
	return !f.saltGuardAlive("bog") && !f.saltGuardAlive("shrine_thief")
}

func (f *fieldSession) doorJob() questDef {
	d := &f.secondToll.survey.Door
	q := d.Quest
	s := f.raftRig()
	q.To = doorWinch
	switch f.Marks[doorStep] {
	case 0:
		q.To, q.Objective = s.Site, s.Task
	case 1:
		q.To, q.Objective = doorRaft, d.Raft
	case 2:
		if f.Marks[doorHard] == 0 {
			q.To, q.Objective = doorCleat, d.Lead
		} else {
			q.Objective = d.Clear
			if f.winchClear() {
				q.Objective = d.Ready
			}
		}
	case 3:
		q.Objective = d.Battle
	case 4:
		q.Objective = d.Loose
	case 5:
		q.To, q.Objective = doorRaft, d.Back
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Benefit = d.Rope
		if f.Marks[doorHard] > 0 {
			q.Benefit = d.Wheel
		}
		q.ReadyLine += "\n\n" + q.Benefit
	}
	return q
}

func (f *fieldSession) appendDoorRescue(book []questDef) []questDef {
	q := f.secondToll.survey.Door.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	return append(book, f.doorJob())
}

func (f *fieldSession) valeDoorCard(site string, c *councilCard, add func(string, string)) bool {
	if f.Marks["accepted:"+doorQuest] == 0 || f.done(doorQuest) || !f.tollAvailable() {
		return false
	}
	q := f.doorJob()
	if q.To != site {
		return false
	}
	d := &f.secondToll.survey.Door
	s := f.raftRig()
	c.Quest, c.Question = q.Name, q.Objective
	switch f.Marks[doorStep] {
	case 0:
		c.Clue = s.Line
		add("rig", s.Take)
	case 1:
		c.Question, c.Clue = d.Song, d.Choice
		add("cleat", d.Quiet)
		add("winch", d.Hard)
	case 2:
		if site == doorCleat {
			c.Question = fmt.Sprintf(d.Wind, f.Marks[doorFeet], s.Length)
			if f.Marks[doorFeet] < 0 {
				c.Question = fmt.Sprintf(d.Wind, 0, s.Length)
				c.Clue = d.Slip
			}
			add("ted", d.Two)
			add("hal", d.Three)
		} else {
			if f.winchClear() {
				c.Question, c.Clue = d.Call, d.Risk
				add("ring", d.Ring)
			}
			add("quiet", d.Retreat)
		}
	case 3:
		c.Clue = d.Risk
		add("quiet", d.Retreat)
	case 4:
		add("lower", d.Free)
	case 5:
		c.Clue = d.Arrived
		add("carry", d.Home)
	default:
		return false
	}
	return true
}

func (f *fieldSession) valeDoorReply(verb string) bool {
	d := &f.secondToll.survey.Door
	switch verb {
	case "rig":
		f.Progress.Message = d.Raft
	case "cleat":
		f.Progress.Message = d.Lead
	case "winch":
		f.Marks[doorHard] = 1
		f.Progress.Message = d.Clear
	case "quiet":
		delete(f.Marks, doorHard)
		f.Marks[doorStep] = 2
		f.prepareBale()
		f.Progress.Message = d.Lead
		f.dirty = true
		return true
	case "ted", "hal":
		length := f.raftRig().Length
		feet := max(0, f.Marks[doorFeet]) + 2
		if verb == "hal" {
			feet++
		}
		if feet != length {
			if feet > length {
				feet = -1
			}
			f.Marks[doorFeet] = feet
			f.detourHost = doorCleat
			f.dirty = true
			return true
		}
		delete(f.Marks, doorFeet)
		f.questItem(doorStep, 3)
		f.Progress.Message = d.Back
		return true
	case "ring":
		f.revivePatrol(winchKeeper)
		f.Progress.Message = d.Battle
	case "lower":
		f.Progress.Message = d.Back
	case "carry":
		f.Progress.Message = d.Quest.ReturnNote
	default:
		return false
	}
	f.questItem(doorStep, 1)
	return true
}

func (f *fieldSession) doorHelp(id string) string {
	switch id {
	case "load_sieve_1":
		if f.done(doorQuest) {
			return f.secondToll.survey.Door.East
		}
	case "load_pump_1":
		if f.Marks[doorHard] > 0 && f.done(doorQuest) {
			return f.secondToll.survey.Door.West
		}
	}
	return ""
}
