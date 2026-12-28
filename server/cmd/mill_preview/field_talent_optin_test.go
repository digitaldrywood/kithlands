package main

import (
	"fmt"
	"maps"
	"testing"
)

func TestTalentCampOptIn(t *testing.T) {
	for _, sample := range []struct{ level, credit, overflow int }{{1, 0, 0}, {9, 0, 0}, {10, 4, 0}, {14, 0, 0}, {15, 0, 0}, {15, 0, 2301}, {15, 0, 15000}} {
		t.Run(fmt.Sprintf("%d/%d", sample.level, sample.overflow), func(t *testing.T) {
			f := marchingTrio(t)
			f.unlock("brin")
			f.XPCredit = sample.credit
			f.awardXP(f.rules.Levels[sample.level-1] - sample.credit + sample.overflow)
			id := "alden"
			old := f.rules.Mastery.Trees
			points := old.points(f.Masteries[id].Training)
			for n := range min(7, points) {
				takeJourneyPoint(t, f, id, 0, n)
				takeJourneyPoint(t, f, "rook", 1, n)
			}
			f.Gold = 80
			track := f.Masteries[id]
			track.ResetCount, track.ResetTier, track.ResetAt = 3, 2, 1
			track.Rested = restUnit + 45
			f.Masteries[id] = track
			f = reloadOrders(t, f)
			old = proposeTwentyFromSave(t, f)
			next, levels := f.rules.Mastery.Trees, f.rules.Levels
			f.rules.Levels = levels[:15]
			f.rules.Mastery.Trees = old
			save, err := beginTalentConversion(f, old)
			if err != nil {
				t.Fatal(err)
			}
			frame := func(id string) *talentView { return save.career(f, old, next, id).talentFrame(id) }
			act := func(action string) bool { return save.talentAction(f, old, next, id, save.Sequence, action) }
			respond := func(action string) bool { return save.reply(f, old, next, action) }
			offer := func(mode string) *talentPreview {
				t.Helper()
				p := save.preview(f, old, next, id)
				if p == nil || p.Hero != id || p.Mode != mode || p.Class != f.hero(id).ClassID {
					t.Fatal("missing preview", mode, p)
				}
				return p
			}
			confirm := func(mode string) {
				t.Helper()
				p := offer(mode)
				if !respond(p.Confirm) || respond(p.Confirm) {
					t.Fatal("confirmation not single-use", mode)
				}
				save.roundTrip(t, f, old)
				if err := save.validateConversion(f, old, next); err != nil {
					t.Fatal(err)
				}
			}
			if f.level() != sample.level || frame("mira").Available != points || save.preview(f, old, next, "brin") != nil {
				t.Fatal("lost level or reserve became available")
			}
			start := maps.Clone(f.Masteries)
			p := offer("rebuild")
			if p.Before.Spent+p.Before.Available != points || p.After.Spent != 0 || p.After.Available != max(0, sample.level-9) || p.Before.ResetCost != p.After.ResetCost || p.Before.TechniqueRank != old.Techniques.rank(track.Training) || p.After.TechniqueRank != 0 {
				t.Fatal("incorrect conversion preview")
			}
			if !respond(p.Cancel) || respond(p.Confirm) || !maps.Equal(start, f.Masteries) {
				t.Fatal("cancelled command applied")
			}
			p = offer("rebuild")
			save.roundTrip(t, f, old)
			if err := save.validateConversion(f, old, next); err != nil {
				t.Fatal(err)
			}
			if respond(p.Confirm) {
				t.Fatal("pending decision survived reload")
			}
			q := offer("rebuild")
			if respond(p.Confirm) || !respond(q.Cancel) {
				t.Fatal("stale approval accepted")
			}
			p = offer("rebuild")
			f.Foes[0].Chasing = true
			if respond(p.Confirm) {
				t.Fatal("changed while in combat")
			}
			f.Foes[0].Chasing = false
			if respond(p.Confirm) || !maps.Equal(f.Masteries, start) {
				t.Fatal("stale confirmation changed a build")
			}
			previous := frame(id).Reset
			revision := save.Sequence
			confirm("rebuild")
			changed := f.Masteries[id]
			if changed.Training != track.Training || changed.Rested != track.Rested || changed.ResetCount != track.ResetCount || changed.ResetTier != track.ResetTier || changed.ResetAt != track.ResetAt || f.Gold != 80 || save.talentAction(f, old, next, id, revision, previous) {
				t.Fatal("free rebuild changed history")
			}
			if frame("mira").Available != points || frame("rook").Spent != min(7, points) {
				t.Fatal("mixed budgets leaked")
			}
			for other, initial := range start {
				if other != id && f.Masteries[other] != initial {
					t.Fatal("changed unrelated career", other)
				}
			}
			if points >= 7 {
				if _, rank := save.career(f, old, next, "rook").activeTechnique(1); rank != old.Techniques.rank(f.Masteries["rook"].Training) {
					t.Fatal("other hero lost technique")
				}
			}
			if sample.level == 15 {
				save.OpenThrough = 20
				f.rules.Levels = levels
				save.roundTrip(t, f, old)
				if err := save.validateConversion(f, old, next); err != nil {
					t.Fatal(err)
				}
				if frame(id).Available != f.heroLevel(id)-9 || f.Progress.XP != track.Training || f.Masteries[id].Rested != track.Rested {
					t.Fatal("double-counted overflow or lost rested XP")
				}
			}
			if frame(id).Available > 0 {
				p = offer("restore")
				if !act(frame(id).Choices[0].Action) || respond(p.Confirm) {
					t.Fatal("stale rank decision")
				}
				v := frame(id)
				if v.Reset == "" || !act(v.Reset) || act(v.Reset) || frame(id).ResetCost != v.NextResetCost || f.Gold != 80-v.ResetCost {
					t.Fatal("paid reset did not advance exactly once")
				}
			}
			paid := f.Masteries[id]
			gold := f.Gold
			confirm("restore")
			if frame(id).Spent != min(points, 7) || frame(id).Available != points-min(points, 7) {
				t.Fatal("original unspent points not restored")
			}
			restored := f.Masteries[id]
			if restored.ResetTier != paid.ResetTier || restored.ResetCount != paid.ResetCount || restored.ResetAt != paid.ResetAt || f.Gold != gold {
				t.Fatal("rollback undid paid reset")
			}
			confirm("resume")
			if save.preview(f, old, next, id) != nil || f.Masteries[id] != paid || f.Gold != gold {
				t.Fatal("trial replay or reset exploit")
			}
			t.Logf("camp level=%d credit=%d overflow=%d old=%d trial=%d fee=%d", sample.level, sample.credit, sample.overflow, points, frame(id).Available, 80-gold)
		})
	}
}

func TestTalentDormantConversion(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[13])
	id := "alden"
	takeJourneyPoint(t, f, id, 0, 0)
	f.changeClass(id + ":chain")
	for n := range 7 {
		takeJourneyPoint(t, f, id, 1, n)
	}
	f = reloadOrders(t, f)
	old := proposeTwentyFromSave(t, f)
	next := f.rules.Mastery.Trees
	f.rules.Levels = f.rules.Levels[:15]
	f.rules.Mastery.Trees = old
	save, err := beginTalentConversion(f, old)
	if err != nil {
		t.Fatal(err)
	}
	initial := save.preview(f, old, next, id)
	if initial == nil || initial.Class != "chain" || initial.Before.Reset != "" || initial.After.Choices[0].Action != "" {
		t.Fatal("invalid dormant class preview")
	}
	f.changeClass(id + ":cleave")
	if save.reply(f, old, next, initial.Confirm) {
		t.Fatal("wrong class accepted")
	}
	p := save.preview(f, old, next, id)
	if p == nil || p.Before.Spent != 1 || !save.reply(f, old, next, p.Confirm) {
		t.Fatal("could not convert first career")
	}
	f.changeClass(id + ":chain")
	save.roundTrip(t, f, old)
	if err := save.validateConversion(f, old, next); err != nil {
		t.Fatal(err)
	}
	p = save.preview(f, old, next, id)
	if p == nil || p.Before.Spent != 7 || p.Before.Available != 38 || p.Mode != "rebuild" || !save.reply(f, old, next, p.Confirm) {
		t.Fatal("lost second career")
	}
	save.roundTrip(t, f, old)
	if err := save.validateConversion(f, old, next); err != nil {
		t.Fatal(err)
	}
	f.changeClass(id + ":cleave")
	p = save.preview(f, old, next, id)
	if p == nil || p.Mode != "restore" || p.After.Spent != 1 || !save.reply(f, old, next, p.Confirm) {
		t.Fatal("cross-career loss")
	}
	f.changeClass(id + ":chain")
	p = save.preview(f, old, next, id)
	if p == nil || p.Mode != "restore" || p.After.Spent != 7 {
		t.Fatal("free rebuild replay across careers")
	}
	stored := save.Trial[id]
	stored[old.Classes["chain"].Slot].Class = "song"
	save.Trial[id] = stored
	if save.validateConversion(f, old, next) == nil || save.reply(f, old, next, p.Confirm) {
		t.Fatal("wrong class restored into shared slot")
	}
}
