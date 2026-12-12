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
	if f.Cooldowns["spark"] > 0 || f.Support[healer].Remaining <= 0 || f.Cooldowns["guard"] > 0 {
		t.Fatal("mana reserve, healer, leader", f.Cooldowns, f.Support)
	}
	f.Mana[1] = 100
	f.assist(.1, e)
	if f.Support[striker].Remaining <= 0 || f.tacticCard(striker).Channel == nil {
		t.Fatal("no attack cast")
	}
	// Restart while both spells are in flight, after paying their mana costs.
	file := filepath.Join(t.TempDir(), "inflight.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	resumed, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Support != f.Support {
		t.Fatal("lost pending spell on restart")
	}
	f = resumed
	e = &f.Foes[0]
	// Save reconciliation clamps test enemies to their authored maximum.
	e.HP, e.MaxHP = 900, 900
	before := e.HP
	f.assist(2, e)
	if e.HP >= before || f.Progress.HP[0] <= 1 || f.Target != "" {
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

func TestTacticsFinishHealAfterCombat(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	f.Progress.HP[0] = 1
	f.cyclePlan(healer)
	f.assist(.1, e)
	e.Chasing = false
	f.assist(2, nil)
	if f.Progress.HP[0] <= 1 {
		t.Fatal("lost pending heal when the last enemy fell")
	}
}

func TestSentinelCoversAlly(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	f.warp(f.Foes[0].point)
	f.Leader = striker
	f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "tactics"})
	focus := &f.Foes[0]
	f.Target = focus.ID
	for k := range 4 {
		e := &f.Foes[k]
		e.HP, e.MaxHP, e.Chasing = 900, 900, true
		e.point = f.Members[tank]
		e.AOEX, e.AOEZ, e.Radius = f.Members[healer].X, f.Members[healer].Z, 1
		e.Remaining = 1 / float64(k+1)
	}
	f.Foes[2].X += 12
	f.Foes[3].AOEX += 20
	f.assist(.1, focus)
	if f.Foes[1].Remaining != 0 || f.Foes[1].Stun <= 0 || focus.Remaining == 0 || f.Target != focus.ID {
		t.Fatalf("missed second caster or changed target: %v %v %v", f.Foes[1].Remaining, f.Target, f.Cooldowns)
	}
	if f.Foes[2].Remaining == 0 || f.Foes[3].Remaining == 0 {
		t.Fatal("interrupted a distant or harmless attack")
	}
	f.assist(.1, focus)
	if focus.Remaining == 0 {
		t.Fatal("ignored interrupt cooldown")
	}
}
