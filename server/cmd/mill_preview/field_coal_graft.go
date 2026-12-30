package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	graftQuest  = "coal_graft"
	graftCrew   = "sow:frameCrew"
	graftPack   = "sow:framePack"
	graftSplit  = "sow:frameSplit"
	graftDouble = "sow:frameDouble"
	graftPaid   = "sow:framePaid"
)

var graftFoes = [...]string{"sow_splitter", "sow_loper", "sow_flask"}

type winterFrame struct {
	Quest                                                                         questDef
	Slot, Release, Hound, Lead, Reset, Served, Start, Paired, Single, Wait, Extra string
	Board, Fork, Wagon, Finish                                                    riverStep
	Parts                                                                         [2]riverStep
	Results, Stock                                                                [2]string
}

func (f *fieldSession) checkFrameCrew() error {
	if len(f.rules.Levels) < 18 {
		return nil
	}
	d := &f.secondToll.coal.Sounding.Frame
	q := &d.Quest
	if q.ID != graftQuest || q.Level != 18 || q.NPC != "coal_beryl" || q.After != sowFinish || q.Gold != 0 || q.XP != 0 || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Release, d.Hound, d.Lead, d.Reset, d.Start, d.Paired, d.Single, d.Wait, d.Extra, d.Results[0], d.Results[1]}, "") || strings.Count(d.Served, "%s") != 1 || strings.Count(d.Served, "%d") != 1 {
		return fmt.Errorf("invalid winter frame")
	}
	for i, s := range []riverStep{d.Board, d.Parts[0], d.Parts[1], d.Fork, d.Wagon, d.Finish} {
		count := 2
		if i == 3 || i == 5 {
			count = 1
		}
		if f.place(s.Site).Kind != "toll" || !strings.HasPrefix(s.Site, sowPrefix) || s.Task == "" || s.Line == "" || len(s.Choices) != count || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= count {
			return fmt.Errorf("invalid frame station %s", s.Site)
		}
	}
	for i, s := range d.Parts {
		if s.Retry == "" || f.material(d.Stock[i]).ID == "" {
			return fmt.Errorf("missing frame supply %d", i)
		}
	}
	for i, id := range graftFoes {
		site := d.Wagon.Site
		if i == 0 {
			site = d.Fork.Site
		}
		at := f.place(site).point
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == q.Level && p.Opener != nil && p.OwnPace && at.dist(p.point) < musterRadius-interactionReach && f.mesh.clear(at, p.point)
		}) {
			return fmt.Errorf("invalid camp foe %s", id)
		}
	}
	q.Event, q.Goal = "sow:"+q.ID, 5
	return f.registerSaltFitting(*q, d.Slot, "body")
}

func (f *fieldSession) graftStep() riverStep {
	d := &f.secondToll.coal.Sounding.Frame
	switch f.progress(d.Quest) {
	case 0:
		return d.Board
	case 1:
		return d.Parts[f.shoalIndex(graftCrew)]
	case 2:
		return d.Fork
	case 3:
		if f.Marks[graftSplit] != 0 {
			s := d.Wagon
			s.Task, s.Line, s.Choices = d.Wait, d.Single, []string{d.Release}
			return s
		}
		return d.Wagon
	default:
		return d.Finish
	}
}

func (f *fieldSession) graftBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Sounding.Frame
	q := d.Quest
	if q.Goal == 0 || !f.done(sowFinish) || f.activeLevel() < q.Level && !f.graftOpen() && !f.done(q.ID) {
		return book
	}
	s := f.graftStep()
	q.To, q.Objective = s.Site, s.Task
	if f.progress(q) >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Results[f.shoalIndex(graftCrew)]
		if f.Marks[graftDouble] != 0 {
			q.Coda += " " + d.Extra
		}
		q.ReadyLine += " " + q.Coda
	}
	return append(book, q)
}

func (f *fieldSession) graftOpen() bool {
	d := &f.secondToll.coal.Sounding.Frame
	return d.Quest.Goal > 0 && f.Marks["accepted:"+graftQuest] > 0 && !f.done(graftQuest) && f.done(sowFinish) && f.progress(d.Quest) < d.Quest.Goal && f.Marks[graftPack] == 0
}

func (f *fieldSession) graftCard(site string, c *councilCard, add func(string, string)) bool {
	if !f.graftOpen() {
		return false
	}
	s := f.graftStep()
	if s.Site != site {
		return false
	}
	d := &f.secondToll.coal.Sounding.Frame
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Line, s.Task
	if f.Marks["retry:"+site] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("frame:%d:%d", f.progress(d.Quest), i), label)
	}
	add("leave", f.secondToll.coal.Sounding.Away)
	return true
}

func (f *fieldSession) graftReply(site, verb string) {
	if !f.graftOpen() || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	s := f.graftStep()
	if site != s.Site {
		return
	}
	d := &f.secondToll.coal.Sounding.Frame
	n := f.progress(d.Quest)
	for i := range s.Choices {
		if verb != fmt.Sprintf("frame:%d:%d", n, i) {
			continue
		}
		switch n {
		case 0:
			f.Marks[graftCrew] = i + 1
		case 1:
			if i != s.Correct {
				f.Marks["retry:"+site] = 1
				f.Progress.Message = s.Retry
				f.dirty = true
				return
			}
			delete(f.Marks, "retry:"+site)
		case 2:
			f.callGraftPack(site, 1, d.Start)
			return
		case 3:
			switch {
			case f.Marks[graftSplit] != 0:
				f.callGraftPack(site, 4, d.Single)
			case i == 0:
				f.callGraftPack(site, 2, d.Hound)
			default:
				f.Marks[graftDouble] = 1
				f.callGraftPack(site, 6, d.Paired)
			}
			return
		}
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = f.graftStep().Task
		if n == 4 {
			f.Progress.Message = d.Quest.ReturnNote
		}
		return
	}
}

func graftBit(id string) int {
	for i, name := range graftFoes {
		if id == name {
			return 1 << i
		}
	}
	return 0
}

func (f *fieldSession) callGraftPack(site string, mask int, message string) {
	f.Marks[graftPack] = mask
	for i, id := range graftFoes {
		if mask&(1<<i) == 0 {
			continue
		}
		f.revivePatrol(id)
		e := f.foe(id)
		if e == nil {
			f.resetGraft()
			return
		}
		e.Muster, e.Chasing = site, true
		f.Target = id
	}
	f.Progress.Message = message
	f.dirty = true
}

func (f *fieldSession) resetGraft() {
	if f.Marks[graftPack] == 0 {
		return
	}
	delete(f.Marks, graftPack)
	delete(f.Marks, graftDouble)
	f.prepareSow()
	f.Progress.Message = f.secondToll.coal.Sounding.Frame.Reset
	if f.Marks[pigletWire] == pigletTrapped {
		f.Progress.Message = f.secondToll.coal.Sounding.Leaf.Snare.Retreat
	}
	f.dirty = true
}

func (f *fieldSession) watchGraft() {
	for i, id := range graftFoes {
		if f.Marks[graftPack]&(1<<i) != 0 {
			if e := f.foe(id); e == nil || !e.Chasing {
				f.resetGraft()
				return
			}
		}
	}
}

func (f *fieldSession) graftDefeat(e *foeState, bit int) {
	e.Muster = ""
	d := &f.secondToll.coal.Sounding.Frame
	if f.Marks[graftPack]&bit == 0 {
		return
	}
	f.Marks[graftPack] &^= bit
	f.dirty = true
	if f.Marks[graftPack] != 0 {
		return
	}
	delete(f.Marks, graftPack)
	if f.Marks[pigletWire] == pigletTrapped {
		f.freePiglet(pigletCoil)
		return
	}
	if f.progress(d.Quest) == 3 {
		if f.Marks[graftDouble] == 0 && bit == 2 {
			f.Marks[graftSplit] = 1
			f.Progress.Message = d.Wait
			return
		}
	}
	f.questItem(d.Quest.Event, 1)
	f.Progress.Message = f.graftStep().Task
}

func (f *fieldSession) frameDelivery() (string, int) {
	if !f.done(graftQuest) {
		return "", 0
	}
	d := &f.secondToll.coal.Sounding.Frame
	count := 1 + f.Marks[graftDouble] - f.Marks[graftPaid]
	for _, job := range f.secondToll.coal.Choir.Jobs {
		if f.done(job.Quest.ID) {
			count++
		}
	}
	return d.Stock[f.shoalIndex(graftCrew)], count
}

func (f *fieldSession) collectFrame(site string) {
	if site != choirReturn || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	item, left := f.frameDelivery()
	if left <= 0 || !f.roomFor(item) {
		return
	}
	f.give(item, 1)
	f.questItem(graftPaid, 1)
	f.Progress.Message = f.material(item).Name
}
