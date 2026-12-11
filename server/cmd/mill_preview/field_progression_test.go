package main

import (
	"path/filepath"
	"testing"
)

func TestFieldCurveMigration(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	f.Gold = 144
	f.give("iron", 3)
	f.rollGear("stonecut", 2)
	p := filepath.Join(t.TempDir(), "old-preview.json")
	for _, xp := range []int{0, 12, 24, 32, 100, 211, 216, 456} {
		f.Progress.XP = xp
		f.fieldGrowth = fieldGrowth{}
		f.game.rest(&f.Progress)
		level := f.Progress.level()
		if err := f.save(p); err != nil {
			t.Fatal(err)
		}
		b, err := f.newField(fieldShared, p)
		if err != nil {
			t.Fatal(err)
		}
		if b.level() != level || b.Progress != f.Progress || b.Gold != 144 || b.count("iron") != 3 || len(b.Equipment) != 1 {
			t.Fatalf("lost progress, xp=%d", xp)
		}
		if err = b.save(p); err != nil {
			t.Fatal(err)
		}
		again, err := f.newField(fieldShared, p)
		if err != nil || again.level() != level || again.XPCredit != b.XPCredit {
			t.Fatal("migration repeated")
		}
		if level < 10 {
			delta := b.nextLevelXP() - xp
			if delta <= 0 {
				t.Fatal("invalid next level")
			}
			before := b.Progress.HP[0]
			b.awardXP(delta)
			if b.level() != level+1 || b.Progress.HP[0] != before+hpPerLevel {
				t.Fatal("migration blocked advancement")
			}
		}
	}
}
