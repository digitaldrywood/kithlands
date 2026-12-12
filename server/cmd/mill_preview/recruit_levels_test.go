package main

import (
	"path/filepath"
	"testing"
)

func TestRecruitPersonalOpening(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[5])
	home := f.Progress.HP
	if f.unlocked("mira") || !f.beginSolo("mira") {
		t.Fatal("expected new solo recruitment")
	}
	v := f.frame(true)
	if v.Level != 1 || v.XP != 0 || v.NextLevelXP != f.rules.Levels[1] || v.Party[0].Level != 1 || f.level() != 6 {
		t.Fatalf("recruit opening %d xp %d party %d company %d", v.Level, v.XP, v.Party[0].Level, f.level())
	}
	for _, a := range v.Skills {
		if a.Learned && (a.Unlock > 1 || a.AOE) {
			t.Fatal(a.Name)
		}
	}
	f.awardXP(7)
	path := filepath.Join(t.TempDir(), "initiate.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.frame(false); got.Level != 1 || got.XP != 7 {
		t.Fatal(got.Level, got.XP)
	}
	g.endSolo()
	if g.Initiate != "" || g.level() != 6 || g.Progress.HP != home {
		t.Fatal(g.Initiate, g.level(), g.Progress.HP, home)
	}
	if !g.beginSolo("mira") {
		t.Fatal("resume")
	}
	g.awardXP(f.rules.Levels[1] - 7)
	if got := g.frame(false); got.Level != 2 || got.Party[0].Level != 2 {
		t.Fatal(got.Level, got.Party[0].Level)
	}
	g.unlock("mira")
	g.endSolo()
	if g.heroLevel("mira") != g.level() || g.Masteries["mira"].Training != f.rules.Levels[1] {
		t.Fatal("lost training at recruitment")
	}
}

// Legacy files have no initiate marker. A hero already adventuring at
// company strength must retain their HP and powers until they return.
func TestRecruitLegacyInProgress(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[5])
	if !f.beginSolo("mira") {
		t.Fatal("recruit")
	}
	f.Initiate = ""
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP
	path := filepath.Join(t.TempDir(), "old-company.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if v := g.frame(false); v.Level != 6 || v.Party[0].Level != 6 || g.Progress.HP != f.Progress.HP {
		t.Fatal("changed existing story")
	}
	g.endSolo()
	if !g.beginSolo("mira") || g.frame(false).Level != 1 {
		t.Fatal("new recruit opening")
	}
}

func TestRosterStoryLevels(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[5])
	check := func(want int) {
		t.Helper()
		for _, hero := range f.frame(false).Roster {
			if hero.ID == "mira" {
				if hero.StoryLevel != want {
					t.Fatalf("Mira preview level %d, want %d", hero.StoryLevel, want)
				}
				return
			}
		}
		t.Fatal("missing recruit")
	}
	check(1)
	if !f.beginSolo("mira") {
		t.Fatal("recruit")
	}
	f.awardXP(f.rules.Levels[1])
	check(2)
	f.endSolo()
	check(2)
	f.unlock("mira")
	check(6)
}
