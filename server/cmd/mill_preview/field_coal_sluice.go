package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	sluiceQuest  = "coal_sluice"
	sluicePins   = "sluice:pins"
	sluiceRetry  = "sluice:retry"
	sluiceFeed   = 1
	sluiceReturn = 2
	sluiceSpill  = 4
	sluiceReady  = sluiceFeed | sluiceReturn
)

type secondSluice struct {
	Quest                                                                                   questDef
	Lead, Divider, Start, Wrong, Riggers, Bypass, Gauge, Target, Test, Miss, Kitchen, Stock string
	Pins, States, Handles                                                                   []string
	Branches                                                                                []struct{ Site, Line, Task, Scene, Result string }
}

func (f *fieldSession) initSluice(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, "field_coal_sluice.json"))
	if err != nil {
		return err
	}
	d := new(secondSluice)
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	q := &d.Quest
	if q.ID != sluiceQuest || q.Level != 20 || q.XP != 0 || q.Gold != 0 || len(d.Branches) != 2 || len(d.Pins) != 2 || len(d.States) != 2 || len(d.Handles) != 4 || strings.Count(d.Gauge, "%s") != 3 || strings.Count(d.Stock, "%s") != 1 || strings.Count(d.Stock, "%d") != 1 || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Lead, d.Start, d.Wrong, d.Riggers, d.Bypass, d.Target, d.Test, d.Miss, d.Kitchen}, "") || slices.Contains(d.Pins, "") || slices.Contains(d.States, "") || slices.Contains(d.Handles, "") {
		return fmt.Errorf("invalid second sluice")
	}
	for _, b := range d.Branches {
		if b.Site == d.Divider || b.Line == "" || b.Task == "" || b.Scene == "" || b.Result == "" {
			return fmt.Errorf("missing sluice work at %s", b.Site)
		}
	}
	q.Goal, q.After, q.Event = 2, "coal_orr", "work:"+q.ID
	f.secondToll.coal.sluice = d
	return nil
}

func (f *fieldSession) checkSluice() error {
	d := f.secondToll.coal.sluice
	if d == nil {
		return nil
	}
	if f.place(d.Quest.NPC).Kind != "npc" || d.Branches[0].Site == d.Branches[1].Site {
		return fmt.Errorf("invalid second sluice route")
	}
	for _, id := range []string{d.Divider, d.Branches[0].Site, d.Branches[1].Site} {
		if f.place(id).Kind != "toll" || !f.inCoal(f.place(id).point) {
			return fmt.Errorf("missing sluice stop %q", id)
		}
	}
	return nil
}

func (f *fieldSession) secondSluice() *secondSluice {
	d := f.secondToll.coal.sluice
	if d == nil || !f.done(d.Quest.After) || !f.done("coal_water") || f.Marks[coalWater] < 1 || f.Marks[coalWater] > 2 {
		return nil
	}
	return d
}

func (f *fieldSession) sluiceBook(book []questDef) []questDef {
	d := f.secondSluice()
	if d == nil {
		return book
	}
	q := d.Quest
	if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	b := d.Branches[f.shoalIndex(coalWater)]
	switch {
	case f.done(q.ID) || f.progress(q) >= q.Goal:
		q.To, q.Objective, q.Coda = q.NPC, q.ReturnNote, b.Result
		q.ReadyLine += " " + q.Coda
	case f.progress(q) == 1:
		q.To, q.Objective = b.Site, b.Task
		q.Description += " " + b.Scene + " " + d.Target
	default:
		q.To, q.Objective = d.Divider, d.Start
		q.Description += " " + b.Line
	}
	return append(book, q)
}

func (f *fieldSession) sluiceWork(site string) *secondSluice {
	d := f.secondSluice()
	if d == nil || f.done(sluiceQuest) || f.Marks["accepted:"+sluiceQuest] == 0 {
		return nil
	}
	switch f.progress(d.Quest) {
	case 0:
		if site == d.Divider {
			return d
		}
	case 1:
		if site == d.Branches[f.shoalIndex(coalWater)].Site {
			return d
		}
	}
	return nil
}

func (f *fieldSession) sluiceHandles() []int {
	if f.Marks[choirRescueWon] == 1 {
		return []int{3, 1}
	}
	return []int{0, 1, 2}
}

func (f *fieldSession) sluiceCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.sluiceWork(site)
	if d == nil {
		return false
	}
	b := d.Branches[f.shoalIndex(coalWater)]
	c.Quest = d.Quest.Name
	if site == d.Divider {
		c.Question, c.Clue = d.Start, b.Line
		if f.Marks[sluiceRetry] > 0 {
			c.Question = d.Wrong
		}
		for i, label := range d.Pins {
			add(fmt.Sprintf("sluice:pin:%d", i), label)
		}
		return true
	}
	mask := f.Marks[sluicePins]
	state := func(bit int) string {
		if mask&bit != 0 {
			return d.States[1]
		}
		return d.States[0]
	}
	c.Question = fmt.Sprintf(d.Gauge, state(sluiceFeed), state(sluiceReturn), state(sluiceSpill))
	c.Clue = d.Bypass
	if f.Marks[choirRescueWon] == 1 {
		c.Clue = d.Riggers
	}
	if mask == 0 && f.Marks[sluiceRetry] == 0 {
		c.Clue = b.Scene + " " + c.Clue
	}
	c.Clue += " " + d.Target
	if f.Marks[sluiceRetry] > 0 {
		c.Clue = d.Miss + " " + c.Clue
	}
	for _, i := range f.sluiceHandles() {
		add(fmt.Sprintf("sluice:%d:%d", mask, i), d.Handles[i])
	}
	add(fmt.Sprintf("sluice:%d:test", mask), d.Test)
	return true
}

func (f *fieldSession) sluiceReply(site, verb string) {
	if !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if site == coalStall && verb == f.secondOrder() {
		f.buyShiftSupply(true)
		return
	}
	d := f.sluiceWork(site)
	if d == nil {
		return
	}
	side := f.shoalIndex(coalWater)
	b := d.Branches[side]
	if site == d.Divider {
		if verb == fmt.Sprintf("sluice:pin:%d", side) {
			delete(f.Marks, sluiceRetry)
			f.questItem(d.Quest.Event, 1)
			f.Progress.Message = b.Task
		} else if verb == fmt.Sprintf("sluice:pin:%d", 1-side) {
			f.Marks[sluiceRetry] = 1
			f.dirty = true
			f.detourHost = site
		}
		return
	}
	mask := f.Marks[sluicePins]
	if verb == fmt.Sprintf("sluice:%d:test", mask) {
		if mask != sluiceReady {
			f.Marks[sluiceRetry] = 1
			f.dirty = true
			f.detourHost = site
			return
		}
		delete(f.Marks, sluiceRetry)
		delete(f.Marks, sluicePins)
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Quest.ReturnNote
		return
	}
	for _, i := range f.sluiceHandles() {
		if verb == fmt.Sprintf("sluice:%d:%d", mask, i) {
			delete(f.Marks, sluiceRetry)
			f.Marks[sluicePins] = mask ^ [4]int{sluiceFeed | sluiceSpill, sluiceReturn, sluiceSpill, sluiceFeed}[i]
			f.dirty = true
			f.detourHost = site
			return
		}
	}
}

func (f *fieldSession) secondOrder() string { return fmt.Sprintf("sluice:buy:%d", f.Gold) }
