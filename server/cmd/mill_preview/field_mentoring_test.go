package main

import (
	"path/filepath"
	"testing"
)

func mentoringParty(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	for _, id := range []string{"rook", "mira", "brin", "kest"} {
		f.unlock(id)
	}
	if f.Lineup != [3]string{"alden", "rook", "mira"} {
		t.Fatal("invalid training party", f.Lineup)
	}
	return f
}

func TestFieldMentoringOverflowAndReload(t *testing.T) {
	f := mentoringParty(t)
	capXP := f.rules.Levels[len(f.rules.Levels)-1]
	f.awardXP(capXP - 1)
	if f.Masteries["brin"].Training != 0 {
		t.Fatal("training before any mentor reached the cap")
	}
	f.awardXP(20)
	for _, id := range []string{"brin", "kest"} {
		if track := f.Masteries[id]; !track.Trained || track.Training != 19 || track.XP != 0 {
			t.Fatal("expected one shared lesson and no path mastery", id, track)
		}
	}
	if f.Masteries["fenn"].Training != 0 || f.Progress.XP != capXP+19 || f.Masteries["alden"].Training != f.Progress.XP {
		t.Fatal("training leaked to locked heroes, stacked, or changed active earnings")
	}
	path := filepath.Join(t.TempDir(), "mentoring.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Masteries["brin"].Training != 19 {
		t.Fatal("lesson changed on reload")
	}
	loaded.unlock("fenn")
	loaded.awardXP(1)
	if loaded.Masteries["brin"].Training != 20 || loaded.Masteries["fenn"].Training != 1 {
		t.Fatal("retroactive or duplicated training")
	}
	loaded.awardXP(capXP)
	ceiling := loaded.rules.Mastery.Mentoring.Ceiling
	if loaded.heroLevel("brin") != ceiling || loaded.Masteries["brin"].Training != loaded.rules.Levels[ceiling-1] {
		t.Fatal("mentoring exceeded reserve ceiling")
	}
	loaded.swap("brin")
	loaded.awardXP(10)
	if loaded.Masteries["brin"].Training != loaded.rules.Levels[ceiling-1]+10 || loaded.Masteries["alden"].Training != capXP*2+20 {
		t.Fatal("swapped hero did not retain training and earn normal XP")
	}
}

func TestFieldMentoringFractionalRate(t *testing.T) {
	f := mentoringParty(t)
	f.rules.Mastery.Mentoring.Percent = 35
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	for range 100 {
		f.awardXP(1)
	}
	if f.Masteries["brin"].Training != 35 {
		t.Fatal("lost fractional lessons")
	}
	for _, bad := range []mentorRules{{0, 12}, {101, 12}, {80, 10}, {80, len(f.rules.Levels)}} {
		f.rules.Mastery.Mentoring = bad
		if f.checkMastery() == nil {
			t.Fatal("accepted invalid mentoring", bad)
		}
	}
}

func TestFieldMentoringStatus(t *testing.T) {
	f := mentoringParty(t)
	if f.masteryView("brin").Mentoring != nil {
		t.Fatal("veteran training shown during shared levels")
	}
	capXP := f.rules.Levels[len(f.rules.Levels)-1]
	f.awardXP(capXP - 1)
	if m := f.masteryView("brin").Mentoring; m == nil || m.Sharing || m.Next != f.rules.Levels[10] {
		t.Fatal("missing veteran training preview", m)
	}
	f.awardXP(9)
	if m := f.masteryView("brin").Mentoring; m == nil || !m.Sharing || m.Level != 10 || m.XP != 8 || m.Ceiling != 12 {
		t.Fatal("incorrect reserve progress", m)
	}
	if m := f.masteryView("alden").Mentoring; m == nil || !m.Sharing || m.Level != m.Cap || m.Next != 0 {
		t.Fatal("incorrect mentor progress", m)
	}
	if f.masteryView("fenn").Mentoring != nil {
		t.Fatal("mentoring shown on locked hero")
	}
}

func TestFieldReserveLevelHealth(t *testing.T) {
	for _, tc := range []struct {
		name           string
		level, missing int
	}{
		{"shared", 2, 0},
		{"mentored", 11, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := mentoringParty(t)
			f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP - tc.missing
			f.Mana[0] = 99
			f.swap("brin")
			if f.Lineup[0] != "brin" {
				t.Fatal("failed to bench Alden")
			}
			xp := f.rules.Levels[tc.level-1]
			if tc.level > 10 {
				xp += f.rules.Levels[len(f.rules.Levels)-1]
			}
			f.awardXP(xp)
			f.awardXP(1)
			if got := f.heroLevel("alden"); got != tc.level {
				t.Fatalf("reserve reached level %d, want %d", got, tc.level)
			}
			path := filepath.Join(t.TempDir(), "reserve.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			g.swap("alden")
			want := g.member(g.Progress, 0).MaxHP - tc.missing
			if g.Lineup[0] != "alden" || g.Progress.HP[0] != want || g.Mana[0] != 99 {
				t.Fatalf("%s rejoined at %d HP, %g mana, want Alden at %d HP, 99 mana", g.Lineup[0], g.Progress.HP[0], g.Mana[0], want)
			}
		})
	}
}

func TestFieldMentoringTalentReturn(t *testing.T) {
	f := mentoringParty(t)
	f.swap("brin")
	capXP := f.rules.Levels[len(f.rules.Levels)-1]
	f.awardXP(capXP * 2)
	f.swap("alden")
	v := f.masteryView("alden").Talents
	if f.Lineup[tank] != "alden" || f.heroLevel("alden") != 12 || v == nil || v.Available != 33 {
		t.Fatalf("expected 33 points at the reserve ceiling, got %+v", v)
	}
	for range 5 {
		trainNode(t, f, "alden", 2)
	}
	f.swap("brin")
	f.awardXP(100)
	path := filepath.Join(t.TempDir(), "talents.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.swap("alden")
	v = g.masteryView("alden").Talents
	if v == nil || v.Available != 28 || v.Spent != 5 || v.Choices[2].Rank != 5 {
		t.Fatalf("reserve lost or duplicated talent points on rejoining, got %+v", v)
	}
	if hit := g.attackImpact(&g.Foes[0], tank, 100, "slash"); hit != 110 {
		t.Fatalf("rejoined with %d damage, want 110", hit)
	}
}
