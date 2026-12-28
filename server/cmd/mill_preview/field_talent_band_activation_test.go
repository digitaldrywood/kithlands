package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTalentBandActivation(t *testing.T) {
	dir := trialBandDir(t)
	source := fresh(t)
	proposeTwentyFromSave(t, source)
	book := source.rules.Mastery.Trees
	g := testGame(t)
	g.talentBand = &book
	g.chooseFounder = true
	load := func(root, path string) *fieldSession {
		t.Helper()
		f, err := g.newField(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if f.TalentPlan == nil || f.TalentPlan.OpenThrough != len(f.rules.Levels) {
			t.Fatal("missing opt-in plan")
		}
		return f
	}
	freshHero := load(dir, "")
	pulse(freshHero, fieldCommand{Action: "create:alden:cleave"})
	if freshHero.creating || freshHero.careerBook("alden").points(book.Steps[0]-1) != 0 || freshHero.TalentPlan.Protected["alden"] != [9]bool{} {
		t.Fatal("founder inherited legacy route")
	}
	path := filepath.Join(t.TempDir(), "band.json")
	save := func(f *fieldSession) {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	save(freshHero)
	if f := load(dir, path); f.heroLevel("alden") != 1 || f.TalentPlan.Protected["alden"] != [9]bool{} {
		t.Fatal("fresh founder changed")
	}
	if _, err := g.newField(fieldShared, path); err == nil {
		t.Fatal("downlevel load accepted")
	}
	g.chooseFounder = false
	trial := load(fieldShared, "")
	trial.awardXP(7321)
	if trial.level() != 15 || trial.talentFrame("alden").Available != 6 {
		t.Fatal("cap leaked before opening")
	}
	buy := func(f *fieldSession, index int) string {
		t.Helper()
		choice := f.masteryView("alden").Talents.Choices[journeyTalentNode(0, index)]
		f.chooseMastery(strings.TrimPrefix(choice.Action, "mastery:"))
		if f.talentFrame("alden").Spent != index+1 {
			t.Fatal("rank lost", choice.Reason)
		}
		return choice.Action
	}
	for i := range 6 {
		buy(trial, i)
	}
	save(trial)
	promoted := load(dir, path)
	if promoted.level() != 16 || promoted.talentFrame("alden").Available != 1 || promoted.talentFrame("alden").Spent != 6 || promoted.Progress.XP != 7321 {
		t.Fatal("lost trial progress")
	}
	buy(promoted, 6)
	save(promoted)
	if f := load(dir, path); f.talentFrame("alden").Spent != 7 {
		t.Fatal("lost new rank")
	}
	legacy := marchingTrio(t)
	legacy.awardXP(7321)
	for n := range 7 {
		takeJourneyPoint(t, legacy, "alden", 0, n)
	}
	legacy.Gold = 39
	save(legacy)
	for _, throughFifteen := range []bool{false, true} {
		if throughFifteen {
			save(load(fieldShared, path))
		}
		up := load(dir, path)
		panel := func() *talentView { return up.masteryView("alden").Talents }
		if panel().Spent != 7 || !panel().Techniques[0].Learned || panel().Conversion == nil {
			t.Fatal("lost legacy allocation")
		}
		choose := func(action string) { up.chooseMastery(strings.TrimPrefix(action, "mastery:")) }
		choose(panel().Conversion.Open)
		confirm := panel().Conversion.Confirm
		choose(confirm)
		choose(confirm)
		if panel().Available != 7 || panel().Spent != 0 || up.Gold != 39 {
			t.Fatal("free rebuild misapplied", panel().Spent, panel().Available)
		}
		buy(up, 0)
		choose(panel().Reset)
		choose(panel().Conversion.Open)
		choose(panel().Conversion.Confirm)
		if panel().Spent != 7 || up.Gold != 38 || panel().ResetCost != 5 {
			t.Fatal("legacy restoration lost fees or points")
		}
	}
	if _, err := testGame(t).newField(fieldShared, path); err == nil {
		t.Fatal("production loaded private book")
	}
	bad := book
	bad.Steps = slices.Clone(book.Steps)
	bad.Steps[4]++
	g.talentBand = &bad
	if _, err := g.newField(dir, ""); err == nil {
		t.Fatal("mismatched schedule")
	}
	bad.Steps = book.Steps[:6]
	if _, err := g.newField(dir, path); err == nil {
		t.Fatal("undersized book")
	}
}
