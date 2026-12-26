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

func TestRecruitCombatCatchUp(t *testing.T) {
	f := fresh(t)
	f.awardXP(18)
	if !f.beginSolo("mira") {
		t.Fatal("missing recruit")
	}
	track := f.Masteries["mira"]
	track.Rested = 3 * restUnit
	f.Masteries["mira"] = track
	xp, bonus := f.grantXP(10, 1)
	if xp != 10 || bonus != 3 || f.Progress.XP != 18 || f.Masteries["mira"].Training != 13 || f.Masteries["mira"].Rested != 0 {
		t.Fatal("rested recruit", xp, bonus, f.Progress.XP, f.Masteries["mira"])
	}
	path := filepath.Join(t.TempDir(), "recruit.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.grantXP(10, 1)
	if g.Progress.XP != 23 || g.Masteries["mira"].Training != 23 || g.Masteries["alden"].Training != 18 {
		t.Fatal("crossing the company total", g.Progress.XP, g.Masteries)
	}
	g.endSolo()
	g.grantXP(10, 1)
	if g.Progress.XP != 33 || g.Masteries["alden"].Training != 28 {
		t.Fatal("ordinary adventure", g.Progress.XP, g.Masteries)
	}
}

func TestRecruitRescueCatchUp(t *testing.T) {
	for _, initial := range []int{1, 65} {
		f := fresh(t)
		f.awardXP(initial)
		if !f.beginSolo("mira") {
			t.Fatal("missing recruit")
		}
		d := f.story("mira")
		f.questItem("approach:"+d.ID, offerAid)
		want := f.rescueXP(d)
		f.resolveAccord(d)
		f.resolveAccord(d)
		if want <= 1 || f.Masteries[d.ID].Training != want || f.Progress.XP != max(initial, want) {
			t.Fatal("rescue training", initial, want, f.Masteries[d.ID], f.Progress.XP)
		}
	}
}
