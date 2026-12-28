package main

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

type talentRehearsal struct {
	Version     int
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

func (save *talentRehearsal) roundTrip(t *testing.T, f *fieldSession, old talentBook) {
	t.Helper()
	save.State = f.expedition
	raw, err := json.Marshal(save)
	if err != nil {
		t.Fatal(err)
	}
	var loaded talentRehearsal
	if err = json.Unmarshal(raw, &loaded); err != nil {
		t.Fatal(err)
	}
	loaded.adopt(old)
	if loaded.Version != save.Version || loaded.OpenThrough != save.OpenThrough || !maps.Equal(loaded.Protected, save.Protected) || !maps.Equal(loaded.Trial, save.Trial) || !maps.Equal(loaded.Credit, save.Credit) || !maps.Equal(loaded.Held, save.Held) {
		t.Fatal("rehearsal reload changed eligibility or escrow")
	}
	if !maps.Equal(loaded.State.Masteries, save.State.Masteries) || loaded.State.Progress.XP != save.State.Progress.XP || loaded.State.XPCredit != save.State.XPCredit || loaded.State.RestedAt != save.State.RestedAt || loaded.State.Gold != save.State.Gold || loaded.State.Lineup != save.State.Lineup {
		t.Fatal("rehearsal reload changed state")
	}
	*save = loaded
	f.expedition = loaded.State
	if err = f.loadRoster(&f.fieldRoster, f.Progress.Size); err != nil {
		t.Fatal(err)
	}
	if err = f.checkRest(&f.expedition); err != nil {
		t.Fatal(err)
	}
}

func (save *talentRehearsal) holdCappedRest(f *fieldSession) {
	for id, track := range f.Masteries {
		if f.heroLevel(id) >= save.OpenThrough {
			save.Held[id] += track.Rested
			track.Rested = 0
		} else {
			track.Rested += save.Held[id]
			delete(save.Held, id)
		}
		f.Masteries[id] = track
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
	next.Techniques.Steps = slices.Clone(next.Techniques.Steps)
	for _, steps := range [][]int{next.Steps, next.Techniques.Steps} {
		for i := range steps {
			steps[i] -= save.Credit[id]
		}
	}
	return next
}

func rehearseTalentSwitch(t *testing.T, f *fieldSession, old talentBook, snapshot expedition, level int) {
	t.Helper()
	levels, next := f.rules.Levels, f.rules.Mastery.Trees
	save := talentRehearsal{State: snapshot}
	save.adopt(old)
	f.expedition = snapshot
	f.rules.Levels = levels[:save.OpenThrough]
	save.roundTrip(t, f, old)
	if f.level() != level {
		t.Fatal("migrating unlocked levels", f.level(), level)
	}
	lead := f.Lineup[0]
	class := f.hero(lead).ClassID
	slot := old.Classes[class].Slot
	original := maps.Clone(f.Masteries)
	initial := original[lead]
	for id, track := range original {
		for i := range track.Builds {
			book := save.bookFor(old, next, id, i)
			if !book.validBuild(&track, i) {
				t.Fatalf("invalid protected build %s/%d", id, i)
			}
		}
	}
	f.rules.Mastery.Trees = save.bookFor(old, next, lead, slot)
	v := f.talentFrame(lead)
	if v.Spent != old.points(initial.Training) || v.Available != 0 {
		t.Fatal("lost grandfathered allocation")
	}
	if save.rebuild(f, lead, class, false) || save.rebuild(f, lead, "unknown", true) || !maps.Equal(f.Masteries, original) {
		t.Fatal("changed build without confirmation")
	}
	if level == 1 {
		if save.rebuild(f, lead, class, true) {
			t.Fatal("empty build generated free reset")
		}
		return
	}
	if !save.rebuild(f, lead, class, true) {
		t.Fatal("could not accept free rebuild")
	}
	f.rules.Mastery.Trees = save.bookFor(old, next, lead, slot)
	v = f.talentFrame(lead)
	if v.Spent != 0 || v.Available != max(0, level-9) {
		t.Fatalf("new budget at %d: %d spent, %d left", level, v.Spent, v.Available)
	}
	for i := range v.Available {
		takeJourneyPoint(t, f, lead, 2, i)
	}
	save.roundTrip(t, f, old)
	rebuilt := f.Masteries[lead]
	if save.rebuild(f, lead, class, true) || rebuilt.ResetTier != initial.ResetTier || rebuilt.ResetCount != initial.ResetCount || rebuilt.ResetAt != initial.ResetAt || rebuilt.Rested != initial.Rested || rebuilt.Training != initial.Training || f.Gold != snapshot.Gold || !f.rules.Mastery.Trees.validBuild(&rebuilt, slot) {
		t.Fatal("rebuild replay, invalid training, fee or lost credit")
	}
	for id, track := range original {
		if id != lead && track != f.Masteries[id] {
			t.Fatal("rebuilding modified another hero", id)
		}
	}
	if level != 15 {
		save.verifyReversal(t, f, old, next, initial)
		return
	}
	save.holdCappedRest(f)
	if earned, rest := f.grantXP(1, 15); earned != 1 || rest != 0 || save.Held[lead] != initial.Rested {
		t.Fatal("capped kill consumed rested bank", earned, rest)
	}
	training := initial.Training + 1
	for _, capLevel := range []int{15, 16, 17, 20} {
		save.OpenThrough = capLevel
		f.rules.Levels = levels[:capLevel]
		save.holdCappedRest(f)
		for id, track := range original {
			if f.Masteries[id].Rested+save.Held[id] != track.Rested {
				t.Fatal("lost fractional rested units", id, capLevel)
			}
		}
		f.rules.Mastery.Trees = save.bookFor(old, next, lead, slot)
		save.roundTrip(t, f, old)
		want := 15
		for want < capLevel && levels[want] <= training {
			want++
		}
		v = f.talentFrame(lead)
		if f.level() != want || v.Spent+v.Available != want-9 || f.Masteries[lead].Training != training {
			t.Fatal("staged cap lost or doubled overflow")
		}
		bonus, _ := f.restAfterKill(lead, 1, 1)
		if (bonus > 0) != (want < capLevel) {
			t.Fatal("rested XP awarded at wrong cap", capLevel)
		}
		if capLevel == 20 {
			earned, rest := f.grantXP(1, want)
			if earned != 1 || rest != 1 || f.Masteries[lead].Rested != initial.Rested-restUnit {
				t.Fatal("rested XP lost after reopening", earned, rest, f.Masteries[lead].Rested)
			}
			save.roundTrip(t, f, old)
		}
	}
	save.verifyReversal(t, f, old, next, initial)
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

func (save *talentRehearsal) verifyReversal(t *testing.T, f *fieldSession, old, next talentBook, original masteryTrack) {
	t.Helper()
	id := f.Lineup[0]
	class := f.hero(id).ClassID
	slot := old.Classes[class].Slot
	before := maps.Clone(f.Masteries)
	xp, gold := f.Progress.XP, f.Gold
	held := maps.Clone(save.Held)
	change := func(class string, legacy, confirm bool) bool {
		return save.changeAllocation(f, old, next, id, class, legacy, confirm)
	}
	if change(class, true, false) || change("unknown", true, true) || change(class, false, true) {
		t.Fatal("unconfirmed or mismatched restoration")
	}
	pending := save.Trial[id]
	corrupt := pending
	corrupt[slot].Ranks = "x"
	save.Trial[id] = corrupt
	if change(class, true, true) || !maps.Equal(before, f.Masteries) {
		t.Fatal("invalid rollback changed active hero")
	}
	corrupt = pending
	corrupt[slot].Fractions[strikeDamage] = talentScale / 2
	save.Trial[id] = corrupt
	if change(class, true, true) || !maps.Equal(before, f.Masteries) {
		t.Fatal("invalid fractional effect accepted")
	}
	save.Trial[id] = pending
	if !change(class, true, true) || change(class, true, true) || save.rebuild(f, id, class, true) {
		t.Fatal("rollback missing or replayable")
	}
	f.rules.Mastery.Trees = save.bookFor(old, next, id, slot)
	save.roundTrip(t, f, old)
	restored := talentSelection(class, original, slot).apply(before[id], slot)
	if f.Masteries[id] != restored || f.talentFrame(id).Spent != old.points(original.Training) {
		t.Fatal("lost allocation or subsequent progress")
	}
	if !change(class, false, true) || change(class, true, true) || save.rebuild(f, id, class, true) {
		t.Fatal("trial cannot resume exactly once")
	}
	f.rules.Mastery.Trees = save.bookFor(old, next, id, slot)
	save.roundTrip(t, f, old)
	if !maps.Equal(f.Masteries, before) || !maps.Equal(held, save.Held) || f.Progress.XP != xp || f.Gold != gold {
		t.Fatal("resuming trial changed career, XP, reserve, or gold")
	}
}
