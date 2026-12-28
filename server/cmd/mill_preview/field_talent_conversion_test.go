package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type talentRehearsal struct {
	Version     int
	Sequence    uint64
	pending     *talentConfirmation
	OpenThrough int
	State       expedition
	Protected   map[string][9]bool
	Trial       map[string][9]talentAllocation
	Credit      map[string]int
	Held        map[string]int64
}

func (save *talentRehearsal) adopt(old talentBook) {
	if save.Trial == nil {
		save.Trial = map[string][9]talentAllocation{}
	}
	if save.Version != 0 {
		return
	}
	save.Version = 1
	save.OpenThrough = 15
	save.Protected = map[string][9]bool{}
	save.Credit = map[string]int{}
	save.Held = map[string]int64{}
	for id, track := range save.State.Masteries {
		if track.Training == save.State.Progress.XP {
			save.Credit[id] = save.State.XPCredit
		}
		var existing [9]bool
		for slot := range track.Builds {
			existing[slot] = track.Ranks[slot] != "" || track.Builds[slot] != 0 || track.LegacyRanks[slot] != ""
		}
		if existing != [9]bool{} && old.points(track.Training) > 0 {
			save.Protected[id] = existing
		}
	}
}

func (save *talentRehearsal) rebuild(f *fieldSession, id, class string, confirmed bool) bool {
	if !confirmed || !f.canSwap() || !slices.Contains(f.Lineup[:f.Progress.Size], id) || f.hero(id).ClassID != class {
		return false
	}
	slot := f.rules.Mastery.Trees.Classes[class].Slot
	protected := save.Protected[id]
	if !protected[slot] || save.Trial[id][slot].Class != "" {
		return false
	}
	track := f.Masteries[id]
	stored := save.Trial[id]
	stored[slot] = talentSelection(class, track, slot)
	save.Trial[id] = stored
	track.Ranks[slot], track.LegacyRanks[slot] = "", ""
	track.Builds[slot] = 0
	track.Fractions[slot] = talentFractions{}
	track.Forks[slot] = true
	f.Masteries[id] = track
	protected[slot] = false
	save.Protected[id] = protected
	return true
}

func (save *talentRehearsal) bookFor(old, next talentBook, id string, slot int) talentBook {
	if save.Protected[id][slot] {
		return old
	}
	return save.proposedBook(next, id)
}

func (save *talentRehearsal) proposedBook(next talentBook, id string) talentBook {
	next.Steps = slices.Clone(next.Steps[:save.OpenThrough-9])
	through := next.Steps[len(next.Steps)-1]
	ranks := next.Techniques.rank(through)
	next.Techniques.Steps = slices.Clone(next.Techniques.Steps[:ranks])
	for _, steps := range [][]int{next.Steps, next.Techniques.Steps} {
		for i := range steps {
			steps[i] -= save.Credit[id]
		}
	}
	return next
}

type talentAllocation struct {
	Class         string
	Ranks, Legacy string
	Build         uint8
	Fork          bool
	Fractions     talentFractions
}

func talentSelection(class string, track masteryTrack, slot int) talentAllocation {
	return talentAllocation{Class: class, Ranks: track.Ranks[slot], Legacy: track.LegacyRanks[slot], Build: track.Builds[slot], Fork: track.Forks[slot], Fractions: track.Fractions[slot]}
}

func (a talentAllocation) apply(track masteryTrack, slot int) masteryTrack {
	track.Ranks[slot], track.LegacyRanks[slot] = a.Ranks, a.Legacy
	track.Builds[slot], track.Forks[slot], track.Fractions[slot] = a.Build, a.Fork, a.Fractions
	return track
}

func (save *talentRehearsal) changeAllocation(f *fieldSession, old, next talentBook, id, class string, restoreOld, confirmed bool) bool {
	if !confirmed || !f.canSwap() || !slices.Contains(f.Lineup[:f.Progress.Size], id) || f.hero(id).ClassID != class {
		return false
	}
	slot := old.Classes[class].Slot
	protected, stored := save.Protected[id], save.Trial[id]
	if stored[slot].Class != class || protected[slot] == restoreOld {
		return false
	}
	previous := f.Masteries[id]
	candidate := stored[slot].apply(previous, slot)
	book := old
	if !restoreOld {
		book = save.proposedBook(next, id)
	}
	for _, fraction := range candidate.Fractions[slot] {
		if fraction < -talentScale/2 || fraction >= talentScale/2 {
			return false
		}
	}
	if !book.validBuild(&candidate, slot) {
		return false
	}
	if restoreOld {
		stored[slot] = talentSelection(class, previous, slot)
	} else {
		stored[slot] = talentAllocation{}
	}
	protected[slot] = restoreOld
	save.Trial[id], save.Protected[id] = stored, protected
	f.Masteries[id] = candidate
	return true
}

type talentConfirmation struct {
	hero, class, mode, confirm, cancel string
	cap, credit                        int
	track                              masteryTrack
	stored                             talentAllocation
}

type talentPreview struct {
	Hero, Class, Mode, Confirm, Cancel string
	Before, After                      *talentView
}

func beginTalentConversion(f *fieldSession, old talentBook) (talentRehearsal, error) {
	state := f.expedition
	state.Masteries = maps.Clone(state.Masteries)
	legacy := *f
	legacy.rules.Mastery.Trees = old
	if err := legacy.checkTraining(&state); err != nil {
		return talentRehearsal{}, err
	}
	if err := legacy.checkRest(&state); err != nil {
		return talentRehearsal{}, err
	}
	save := talentRehearsal{State: state}
	save.adopt(old)
	for id, open := range state.Unlocked {
		if open {
			protected := save.Protected[id]
			for _, class := range f.hero(id).Paths {
				protected[old.Classes[class].Slot] = true
			}
			save.Protected[id] = protected
		}
	}
	return save, nil
}

func (save *talentRehearsal) career(f *fieldSession, old, next talentBook, id string) *fieldSession {
	local := *f
	local.rules.Mastery.Trees = save.bookFor(old, next, id, old.Classes[f.hero(id).ClassID].Slot)
	return &local
}

func (save *talentRehearsal) conversion(f *fieldSession, old, next talentBook, id string) (talentConfirmation, bool) {
	if save.Version != 1 || save.OpenThrough < 15 || save.OpenThrough != len(f.rules.Levels) || save.OpenThrough-9 > len(next.Steps) || !f.canSwap() || !f.unlocked(id) || !slices.Contains(f.Lineup[:f.Progress.Size], id) || slices.Contains(f.Progress.HP[:f.Progress.Size], 0) {
		return talentConfirmation{}, false
	}
	class := f.hero(id).ClassID
	slot := old.Classes[class].Slot
	stored := save.Trial[id][slot]
	mode := "rebuild"
	if save.Protected[id][slot] {
		if stored.Class != "" {
			mode = "resume"
		}
	} else if stored.Class != "" {
		mode = "restore"
	} else {
		return talentConfirmation{}, false
	}
	if stored.Class != "" && stored.Class != class {
		return talentConfirmation{}, false
	}
	key := fmt.Sprintf("%d:%s:%s:%s", save.Sequence, id, class, mode)
	return talentConfirmation{hero: id, class: class, mode: mode, cap: save.OpenThrough, credit: save.Credit[id], track: f.Masteries[id], stored: stored, confirm: "confirm:" + key, cancel: "cancel:" + key}, true
}

func (save *talentRehearsal) transition(f *fieldSession, old, next talentBook, p talentConfirmation) bool {
	if p.mode == "rebuild" {
		return save.rebuild(f, p.hero, p.class, true)
	}
	return save.changeAllocation(f, old, next, p.hero, p.class, p.mode == "restore", true)
}

func (save *talentRehearsal) preview(f *fieldSession, old, next talentBook, id string) *talentPreview {
	save.pending = nil
	save.Sequence++
	p, ok := save.conversion(f, old, next, id)
	if !ok {
		return nil
	}
	trial := *save
	trial.Protected, trial.Trial = maps.Clone(save.Protected), maps.Clone(save.Trial)
	local := *f
	local.Masteries = maps.Clone(f.Masteries)
	if !trial.transition(&local, old, next, p) {
		return nil
	}
	save.pending = &p
	f.dirty = true
	return &talentPreview{Hero: id, Class: p.class, Mode: p.mode, Confirm: p.confirm, Cancel: p.cancel, Before: conversionView(save.career(f, old, next, id), id), After: conversionView(trial.career(&local, old, next, id), id)}
}

func (save *talentRehearsal) reply(f *fieldSession, old, next talentBook, action string) bool {
	p := save.pending
	if p == nil || action != p.confirm && action != p.cancel {
		return false
	}
	save.pending = nil
	if action == p.cancel {
		return true
	}
	current, ok := save.conversion(f, old, next, p.hero)
	if !ok || *p != current || !save.transition(f, old, next, current) {
		return false
	}
	save.Sequence++
	f.dirty = true
	return true
}

func (save *talentRehearsal) talentAction(f *fieldSession, old, next talentBook, id string, sequence uint64, action string) bool {
	if save.Version != 1 || save.Sequence != sequence || !strings.HasPrefix(action, "mastery:"+id+":talent:") {
		return false
	}
	local := save.career(f, old, next, id)
	local.Masteries = maps.Clone(f.Masteries)
	local.chooseMastery(strings.TrimPrefix(action, "mastery:"))
	if local.Masteries[id] == f.Masteries[id] {
		return false
	}
	save.pending = nil
	save.Sequence++
	f.expedition = local.expedition
	f.dirty = true
	return true
}

func (save *talentRehearsal) validateConversion(f *fieldSession, old, next talentBook) error {
	if save.Version != 1 || save.OpenThrough != len(f.rules.Levels) || save.OpenThrough < 15 || save.OpenThrough-9 > len(next.Steps) || save.Protected == nil || save.Trial == nil {
		return fmt.Errorf("invalid talent migration")
	}
	for id, credit := range save.Credit {
		if credit < 0 || credit != f.XPCredit || f.hero(id).ID == "" {
			return fmt.Errorf("invalid talent level credit for %s", id)
		}
	}
	legacy := *f
	legacy.rules.Mastery.Trees = old
	state := f.expedition
	state.Masteries = maps.Clone(state.Masteries)
	if err := legacy.checkTraining(&state); err != nil {
		return err
	}
	if err := f.checkRest(&state); err != nil {
		return err
	}
	for id := range save.Trial {
		if f.hero(id).ID == "" {
			return fmt.Errorf("unknown reserve allocation %s", id)
		}
	}
	for _, origin := range f.heroes {
		id := origin.ID
		active := state.Masteries[id]
		for slot, other := range save.Trial[id] {
			if !save.bookFor(old, next, id, slot).validBuild(&active, slot) {
				return fmt.Errorf("invalid active allocation for %s/%d", id, slot)
			}
			if other == (talentAllocation{}) {
				continue
			}
			if !slices.Contains(origin.Paths, other.Class) || old.Classes[other.Class].Slot != slot {
				return fmt.Errorf("invalid career for %s/%d", id, slot)
			}
			held := other.apply(active, slot)
			book := old
			if save.Protected[id][slot] {
				book = save.proposedBook(next, id)
			}
			for _, v := range other.Fractions {
				if v < -talentScale/2 || v >= talentScale/2 {
					return fmt.Errorf("invalid talent fraction for %s/%d", id, slot)
				}
			}
			if !book.validBuild(&held, slot) {
				return fmt.Errorf("invalid stored allocation for %s/%d", id, slot)
			}
		}
	}
	return nil
}

func conversionView(f *fieldSession, id string) *talentView {
	v := f.talentFrame(id)
	v.Reset = ""
	for _, choices := range [][]talentChoice{v.Choices, v.Techniques} {
		for i := range choices {
			choices[i].Action = ""
		}
	}
	return v
}
