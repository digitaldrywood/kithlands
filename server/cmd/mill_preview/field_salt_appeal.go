package main

import (
	"fmt"
	"slices"
)

const (
	appealQuest  = "salt_appeal"
	appealBell   = divePrefix + "clapper"
	appealBench  = divePrefix + "bench"
	appealFactor = "dive_factor"
	appealDog    = "dive_lurcher"
	appealRung   = "dive:appeal_rung"
)

type saltAppeal struct {
	Quest                                                                   questDef
	Slot, Offer, Warning, Ring, Wait, Dismiss, Attack, Retrieve, Clue, Take string
}

func (f *fieldSession) checkAppeal() error {
	d := &f.secondToll.dive.Appeal
	q := &d.Quest
	if q.ID != appealQuest || q.Level != 11 || q.XP != 0 || q.Gold != 0 || q.Quality != 2 || f.place(q.NPC).Kind != "npc" || f.place(appealBench).Kind != "toll" || f.place(appealBell).Kind != "toll" || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Offer, d.Warning, d.Ring, d.Wait, d.Dismiss, d.Attack, d.Retrieve, d.Clue, d.Take}, "") {
		return fmt.Errorf("invalid appeal terms")
	}
	slots := f.economy.Drops.QuestSlots
	if d.Slot != "feet" || slots[q.ID] != "" && slots[q.ID] != d.Slot || q.Keepsake == nil || q.Keepsake.Name == "" || q.Keepsake.Icon == "" || len(q.Keepsake.Affixes) != 2 || q.Keepsake.Affixes[0] == q.Keepsake.Affixes[1] {
		return fmt.Errorf("invalid appeal boots")
	}
	for _, name := range q.Keepsake.Affixes {
		if !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
			return fmt.Errorf("invalid appeal boot affix %q", name)
		}
	}
	group := ""
	for _, id := range []string{appealFactor, appealDog} {
		i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if i < 0 {
			return fmt.Errorf("absent collector %s", id)
		}
		p := f.world.Patrols[i]
		if p.Level != q.Level || p.Group == "" || group != "" && p.Group != group || p.Opener == nil || p.dist(f.place(appealBench).point) > 4 || guideClearance(p.point, point{p.ToX, p.ToZ}, f.place(appealBell).point) <= f.rules.Foes[p.Kind].Aggro+2 {
			return fmt.Errorf("invalid appeal patrol %s", id)
		}
		group = p.Group
	}
	slots[q.ID] = d.Slot
	q.After, q.Goal, q.Event = "salt_oath", 3, "dive:"+q.ID
	return nil
}

func (f *fieldSession) appealActive() bool {
	return f.Marks[appealRung] > 0 && f.Marks["accepted:"+appealQuest] > 0 && !f.done(appealQuest)
}

func (f *fieldSession) appealBook(book []questDef) []questDef {
	d := &f.secondToll.dive.Appeal
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch n := f.progress(q); {
	case f.done(q.ID) || n >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case n == 2:
		q.To, q.Objective = appealBench, d.Retrieve
	case f.appealActive():
		q.To, q.Objective = appealBench, d.Attack
	default:
		q.To, q.Objective = appealBell, d.Offer
	}
	return append(book, q)
}

func (f *fieldSession) appealCard(site string, c *councilCard, add func(string, string)) bool {
	if site != appealBell && site != appealBench || f.Marks["accepted:"+appealQuest] == 0 || f.done(appealQuest) {
		return false
	}
	d := &f.secondToll.dive.Appeal
	c.Quest = d.Quest.Name
	n := f.progress(d.Quest)
	switch {
	case site == appealBench && n == 2:
		c.Question, c.Clue = d.Retrieve, d.Clue
		add("appeal:take", d.Take)
	case site == appealBell && n < 2:
		c.Question, c.Clue = d.Offer, d.Warning
		if f.appealActive() {
			c.Question = d.Attack
			add("leave", f.secondToll.dive.Leave)
			add("appeal:stand", d.Dismiss)
		} else {
			add("leave", d.Wait)
			add("appeal:ring", d.Ring)
		}
	default:
		return false
	}
	return true
}

func (f *fieldSession) appealReply(site, verb string) {
	d := &f.secondToll.dive.Appeal
	if f.Marks["accepted:"+appealQuest] == 0 || f.done(appealQuest) || f.inBattle() {
		return
	}
	n := f.progress(d.Quest)
	switch {
	case site == appealBell && verb == "appeal:ring" && !f.appealActive() && n < 2:
		f.questItem(appealRung, 1)
		for _, id := range []string{appealFactor, appealDog} {
			if f.Marks["cleared:"+id] == 0 {
				f.revivePatrol(id)
			}
		}
		f.Progress.Message = d.Attack
	case site == appealBell && verb == "appeal:stand" && f.appealActive() && n < 2:
		delete(f.Marks, appealRung)
		f.prepareSaltCeasefire()
		f.Progress.Message = d.Offer
		f.dirty = true
	case site == appealBench && verb == "appeal:take" && n == 2:
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Quest.ReturnNote
	}
}

func (f *fieldSession) appealKill(id string) bool {
	if id != appealFactor && id != appealDog {
		return false
	}
	if f.appealActive() && f.Marks["cleared:"+id] == 0 {
		q := f.secondToll.dive.Appeal.Quest
		f.questItem("cleared:"+id, 1)
		f.questItem(q.Event, 1)
		if f.progress(q) == 2 {
			delete(f.Marks, appealRung)
		}
	}
	return true
}
