package main

import (
	"path/filepath"
	"testing"
)

func TestFieldMastery(t *testing.T) {
	f := fresh(t)
	base := f.frame(false).Party[0]
	f.chooseMastery("alden:valor")
	if f.Masteries["alden"].Path != "" {
		t.Fatal("mastery before qualification")
	}
	f.awardXP(40)
	v := pulse(f, fieldCommand{Action: "mastery:alden:valor"})
	if v.Roster[0].XP != 40 || v.Roster[0].Next != 120 || v.Party[0].Power != base.Power+2 || v.Party[0].Armor != base.Armor+1 {
		t.Fatal("missing first-rank valor", v.Roster[0])
	}
	if f.Masteries["rook"].XP != 0 {
		t.Fatal("inactive hero gained mastery")
	}
	f.awardXP(300)
	if f.masteryRank("alden") != 3 || f.masteryView("alden").Next != 0 {
		t.Fatal("missing mastery cap")
	}
	f.warp(f.place("farm").point)
	f.chooseMastery("alden:guild")
	if f.Masteries["alden"].Path != "valor" {
		t.Fatal("changed mastery away from camp")
	}
	f.warp(f.rules.Spawn)
	f.chooseMastery("alden:guild")
	use(t, f, "plot")
	f.Elapsed += 30
	use(t, f, "plot")
	if f.Progress.Crops != 2 || f.Trades["Farming"] != 6 {
		t.Fatal("missing guild or River calendar bonus")
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if b.Masteries["alden"] != f.Masteries["alden"] {
		t.Fatal("lost mastery")
	}
	f.Masteries = nil
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err = f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if b.masteryRank("alden") != 1 || b.Masteries["alden"].Path != "" {
		t.Fatal("missing migration")
	}
}
