package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	shelfBell  = "shelf_bell"
	shelfMast  = "shelf:mast"
	shelfFlash = "shelf:flash"
	shelfKey   = "shelf:key"
	shelfBoard = shelfPrefix + "shutters"
	shelfTable = shelfPrefix + "table"
)

type shelfBellDef struct {
	Slot, Signal, Miss, Wait, Lift                    string
	Stock                                             []pierGood
	Opening, Charts, Sources, Notes, Results, Rewards []string
	Guards                                            map[string]string
}

func (f *fieldSession) checkShelfBell() error {
	d := &f.secondToll.shelf
	b := d.Bell
	q := d.Jobs[7].Quest
	if q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || len(b.Guards) != 8 || len(b.Stock) != 2 || f.place("shelf_hut").Kind != "rest" || slices.Contains([]string{b.Slot, b.Signal, b.Miss, b.Wait, b.Lift}, "") {
		return fmt.Errorf("missing bell services")
	}
	for _, pair := range [][]string{b.Opening, b.Charts, b.Sources, b.Notes, b.Results, b.Rewards} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("incomplete lantern decision")
		}
	}
	for site, id := range b.Guards {
		h := f.place(site)
		if h.Kind != "toll" || !f.inShelf(h.point) || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.Level == 20 && p.ID == id && p.dist(h.point) < 5 }) {
			return fmt.Errorf("missing shelf watch %s", id)
		}
	}
	for _, g := range b.Stock {
		if m := f.material(g.ID); m.ID == "" || g.Price <= m.Value {
			return fmt.Errorf("bad shelf price %s", g.ID)
		}
	}
	f.economy.Drops.QuestSlots[q.ID] = b.Slot
	return nil
}

func (f *fieldSession) shelfGrave(body point) fieldSite {
	south := f.place("shelf_hut")
	north := f.place("shelf_inn")
	yard := f.place("shelf_tallow")
	if lodge := f.place("shelf_lodge"); lodge.dist(body) < min(yard.dist(body), south.dist(body), north.dist(body)) {
		return lodge
	}
	if yard.dist(body) < min(south.dist(body), north.dist(body)) {
		return yard
	}
	if south.dist(body) < north.dist(body) {
		return south
	}
	return north
}

func (f *fieldSession) shelfCall() [4]int {
	first, second := f.shoalIndex(shelfNight), f.shoalIndex(shelfMast)
	return [4]int{first, second, 1 - second, 1 - first}
}

func (f *fieldSession) bellStep(i, n int) riverStep {
	d := &f.secondToll.shelf
	j := d.Jobs[i]
	s := j.Steps[n]
	switch {
	case i == 3 && f.Marks[shelfNight] == 2:
		return j.Reverse[n]
	case i == 5 && n > 0 && f.Marks[shelfMast] == 2:
		return j.Steps[3-n]
	case i == 6 && n == 0:
		b := d.Bell
		call := f.shelfCall()
		count := f.Marks[shelfFlash]
		notes := make([]string, 0, len(call))
		reply := make([]string, 0, len(call))
		for k, v := range call {
			notes = append(notes, b.Notes[v])
			if k < count {
				reply = append(reply, b.Notes[call[len(call)-1-k]])
			}
		}
		s.Line = fmt.Sprintf(b.Signal, b.Sources[f.shoalIndex(shelfRope)], strings.Join(notes, " "), strings.Join(reply, " "))
		s.Retry = b.Miss
		s.Correct = call[len(call)-1-count]
	}
	return s
}

func (f *fieldSession) bellOffer(site string, c *councilCard, add func(string, string)) bool {
	if !f.done(shelfBell) {
		return false
	}
	d := f.secondToll.shelf.Bell
	if f.Marks[shelfKey] == 1 && site == shelfPrefix+"cargo" {
		c.Clue = d.Rewards[0]
		for _, g := range d.Stock {
			add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
		}
		return true
	}
	if dest := f.shelfPass(site, "lift"); dest != "" {
		c.Clue = d.Rewards[1]
		add("lift", fmt.Sprintf(d.Lift, f.place(dest).Name))
		return true
	}
	return false
}

func (f *fieldSession) shelfToken(i, n int) string {
	key := fmt.Sprintf("%d:%d:", i, n)
	if i == decoyJob && n >= 2 {
		key += fmt.Sprintf("%d:%d:%d:", f.Marks[launchMode], f.Marks[launchActive], f.Marks[launchDown])
	}
	if i == havenTrim && n == 0 {
		key += fmt.Sprintf("%d:", f.launchTrim())
	}
	if i == yardScreen && n == 0 {
		key += fmt.Sprintf("%d:", f.yardPanes())
	}
	if i == 6 && n == 0 {
		key += fmt.Sprintf("%d:", f.Marks[shelfFlash])
	}
	return key
}

func (f *fieldSession) answerCutter(s riverStep, k int) bool {
	if k != s.Correct {
		delete(f.Marks, shelfFlash)
		return false
	}
	next := f.Marks[shelfFlash] + 1
	if next == len(f.shelfCall()) {
		delete(f.Marks, shelfFlash)
		return false
	}
	delete(f.Marks, "retry:"+s.Site)
	f.Marks[shelfFlash] = next
	f.Progress.Message = f.bellStep(6, 0).Line
	f.detourHost = s.Site
	f.dirty = true
	return true
}
