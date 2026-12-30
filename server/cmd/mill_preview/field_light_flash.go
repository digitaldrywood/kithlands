package main

import (
	"fmt"
	"slices"
)

const flashStage = "tidal:flash"

const (
	flashCall = iota + 1
	flashBait
	flashReleased
)

type lanternFlash struct {
	Site, Item, Choice, Walk, Call, Bait, Start, Fed, Rush, Lost, Adjust string
	Watch                                                                [2]point
	CallAt                                                               int
	Pair                                                                 [2]string
}

func (d *lanternFlash) check(f *fieldSession) error {
	j := f.secondToll.shoals.Jobs[15]
	if len(j.Steps) != 4 || d.Site != j.Steps[2].Site || d.CallAt <= 0 || d.CallAt >= 100 || f.material(d.Item).Use != "Eat" || slices.Contains([]string{d.Choice, d.Walk, d.Call, d.Bait, d.Start, d.Fed, d.Rush, d.Lost, d.Adjust, d.Pair[0], d.Pair[1]}, "") {
		return fmt.Errorf("invalid paired lantern sight")
	}
	at := f.place(d.Site).point
	for _, p := range d.Watch {
		if p.dist(at) > 8 || p.dist(at) < 3 || !f.mesh.clear(p, at) || f.shoalIsland(p) != 4 {
			return fmt.Errorf("unreachable lantern patrol %v", p)
		}
	}
	return nil
}

func (f *fieldSession) flashStep(stage int) riverStep {
	d := &f.secondToll.shoals.Lightship.Sights.Flash
	task := d.Adjust
	if f.Marks[lightGuards] != 0 {
		switch stage {
		case flashCall:
			task = d.Start
		case flashBait:
			task = d.Fed
		case flashReleased:
			task = d.Rush
			if f.Marks[lightGuards] == lightGuardBit(eastSlinger) {
				task = f.secondToll.shoals.Lightship.Sights.Watch[1]
			}
		}
	}
	return riverStep{Site: d.Site, Task: task}
}

func (f *fieldSession) flashBaitReady() bool {
	item := f.secondToll.shoals.Lightship.Sights.Flash.Item
	return f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) flashChoices(c *councilCard, add func(string, string)) {
	d := &f.secondToll.shoals.Lightship.Sights.Flash
	c.Clue = d.Choice
	if plan := f.cranePlan(); plan != "" {
		c.Question = plan
	}
	if f.Marks[lightPending] == 0 {
		s := f.shoalStep(15, 2)
		add(f.shoalAnswer(15, 2, s.Correct, s), d.Walk)
	} else {
		add("leave", d.Walk)
	}
	add("flash:call", d.Call)
	if f.dockRigAssist() {
		c.Clue = f.secondToll.shoals.Lightship.Cradle.Signal
		add("flash:crew", f.secondToll.shoals.Lightship.Cradle.Call)
	} else if f.flashBaitReady() {
		add("flash:bait", d.Bait+" · 1 "+f.material(d.Item).Name)
	}
}

func (f *fieldSession) flashCard(site string, c *councilCard, add func(string, string)) bool {
	h := &f.secondToll.shoals
	d := &h.Lightship.Sights
	if site != d.Flash.Site || f.progress(h.Jobs[15].Quest) != 3 || f.done(h.Jobs[15].Quest.ID) {
		return false
	}
	pending := f.Marks[lightPending]
	c.Quest, c.Question = h.Jobs[15].Quest.Name, f.place(site).Name
	if f.Marks[flashStage] == 0 {
		if pending != 3 || f.Marks[lightGuards] != 3 {
			return false
		}
		for _, id := range []string{westMastiff, eastSlinger} {
			if e := f.foe(id); e == nil || e.Chasing || e.HP != e.MaxHP {
				return false
			}
		}
		f.flashChoices(c, add)
		return true
	}
	if f.Marks[lightGuards] != 0 || pending < 2 || pending > 3 {
		return false
	}
	side := 3 - pending
	c.Question, c.Clue = d.Flash.Pair[side], d.Readings[side]
	if f.Marks["retry:"+site] > 0 {
		c.Clue += " " + d.Retry
	}
	for i, label := range d.Adjust {
		add(fmt.Sprintf("flash:%d:%d", pending, i), label)
	}
	return true
}

func (f *fieldSession) flashReply(site, verb string) {
	h := &f.secondToll.shoals
	d := &h.Lightship.Sights
	q := h.Jobs[15].Quest
	if site != d.Flash.Site || f.done(q.ID) {
		return
	}
	pending := f.Marks[lightPending]
	if f.Marks[flashStage] == 0 {
		if verb != "flash:call" && verb != "flash:bait" && verb != "flash:crew" {
			return
		}
		n := f.progress(q)
		if !(n == 2 && pending == 0 || n == 3 && pending == 3 && f.Marks[lightGuards] == 3) {
			return
		}
		stage := flashCall
		if verb == "flash:crew" {
			if !f.dockRigAssist() {
				return
			}
			stage = flashBait
		} else if verb == "flash:bait" {
			if f.dockRigAssist() || !f.flashBaitReady() || !f.take(d.Flash.Item, 1) {
				return
			}
			stage = flashBait
		}
		if n == 2 {
			f.questItem(q.Event, 1)
		}
		f.Marks[lightPending] = 3
		f.Marks[lightGuards] = 2
		f.Marks[flashStage] = stage
		f.prepareLightship()
		f.rider = ""
		f.callFlashGuard(eastSlinger)
		f.Target = eastSlinger
		f.Progress.Message = f.flashStep(stage).Task
		f.dirty = true
		return
	}
	if f.Marks[lightGuards] != 0 || pending < 2 || pending > 3 {
		return
	}
	f.dirty = true
	if verb != fmt.Sprintf("flash:%d:%d", pending, pending-2) {
		f.Marks["retry:"+site] = 1
		f.Progress.Message = d.Retry
		f.detourHost = site
		return
	}
	delete(f.Marks, "retry:"+site)
	if pending == 3 {
		f.Marks[lightPending] = 2
		f.Progress.Message = d.Flash.Pair[1]
		return
	}
	delete(f.Marks, flashStage)
	delete(f.Marks, lightPending)
	f.Progress.Message = d.Finish
}

func (f *fieldSession) callFlashGuard(id string) {
	f.revivePatrol(id)
	i, e := f.liveFoe(id)
	if e == nil {
		return
	}
	e.point = f.currentPatrol(i).point
	e.Chasing, e.Timer = true, 1.25
}

func (f *fieldSession) releaseFlashHound() {
	if stage := f.Marks[flashStage]; stage != flashCall && stage != flashBait {
		return
	}
	f.Marks[flashStage] = flashReleased
	f.Marks[lightGuards] |= 1
	f.callFlashGuard(westMastiff)
	f.Progress.Message = f.secondToll.shoals.Lightship.Sights.Flash.Rush
	f.dirty = true
}

func (f *fieldSession) breakFlash() {
	if f.Marks[lightGuards] == 0 {
		return
	}
	if f.Marks[flashStage] != flashReleased {
		f.Marks[lightGuards] |= 1
	}
	delete(f.Marks, flashStage)
	for _, id := range []string{westMastiff, eastSlinger} {
		if f.Marks[lightGuards]&lightGuardBit(id) == 0 {
			continue
		}
		f.revivePatrol(id)
		if f.Target == id {
			f.Target = ""
		}
	}
	f.Progress.Message = f.secondToll.shoals.Lightship.Sights.Flash.Lost
	f.dirty = true
}

func (f *fieldSession) advanceFlash() {
	if f.Marks[lightGuards] == 0 {
		return
	}
	for _, id := range []string{eastSlinger, westMastiff} {
		if f.Marks[lightGuards]&lightGuardBit(id) == 0 {
			continue
		}
		e := f.foe(id)
		if e == nil || !e.Chasing || e.Returning {
			f.breakFlash()
			return
		}
		if id == eastSlinger && f.Marks[flashStage] == flashCall && e.HP*100 <= e.MaxHP*f.secondToll.shoals.Lightship.Sights.Flash.CallAt {
			f.releaseFlashHound()
		}
	}
}
