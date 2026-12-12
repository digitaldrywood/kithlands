package main

import (
	"path/filepath"
	"testing"
)

func TestTactics(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.HP = 900
	e.MaxHP = 900
	f.Progress.HP[0] = 1
	f.assist(.1, e)
	if f.Cooldowns["mend"] > 0 || f.Cooldowns["spark"] > 0 {
		t.Fatal("defaults should be manual")
	}
	for _, hero := range f.Lineup {
		f.command(fieldOrder{Hero: hero, Mode: "tactics"})
	}
	f.Mana[1] = 40
	f.assist(.1, e)
	if f.Cooldowns["spark"] > 0 || f.support[healer].Remaining <= 0 || f.Cooldowns["guard"] > 0 {
		t.Fatal("mana reserve, healer, leader", f.Cooldowns, f.support)
	}
	f.Mana[1] = 100
	f.assist(.1, e)
	if f.support[striker].Remaining <= 0 || f.tacticCard(striker).Channel == nil {
		t.Fatal("no attack cast")
	}
	f.assist(2, e)
	if e.HP == 900 || f.Progress.HP[0] <= 1 || f.Target != "" {
		t.Fatal("concurrent actions", e.HP, f.Progress.HP, f.Target)
	}
	f.Leader = 1
	e.Remaining = 1
	f.assist(.1, e)
	if e.Remaining != 0 || f.Cooldowns["interrupt"] <= 0 {
		t.Fatal("did not interrupt", f.Cooldowns)
	}
	f.command(fieldOrder{Hero: "rook", Mode: "tactics"})
	path := filepath.Join(t.TempDir(), "plans.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.tacticCard(striker).Mode != 2 || g.tacticCard(healer).Mode != 1 {
		t.Fatal(g.Doctrine)
	}
}
