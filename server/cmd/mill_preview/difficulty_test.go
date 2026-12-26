package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTempestOptIn(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{Action: "difficulty:tempest"})
	if v.Difficulty.Tempest || v.Difficulty.Blocked == "" {
		t.Fatal("founder started without a full party")
	}
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil || bytes.Contains(raw, []byte("\"Tempest\"")) {
		t.Fatal("expected legacy shape", err)
	}
	legacy, err := testGame(t).newField(fieldShared, file)
	if err != nil || legacy.Tempest {
		t.Fatal("old save changed difficulty", err)
	}
	v = pulse(f, fieldCommand{Action: "difficulty:tempest"})
	if !v.Difficulty.Tempest || v.Difficulty.Blocked != "" || !f.tempestActive() {
		t.Fatal(v.Difficulty)
	}
	f.setDifficulty("unknown")
	if !f.tempestActive() {
		t.Fatal("invalid command")
	}
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil || !f.tempestActive() {
		t.Fatal("lost difficulty", err)
	}
	f.warp(f.place("iron").point)
	f.setDifficulty("normal")
	if !f.tempestActive() {
		t.Fatal("remote toggle")
	}
	f.warp(f.rules.Spawn)
	f.Foes[0].Chasing = true
	f.setDifficulty("normal")
	if !f.tempestActive() {
		t.Fatal("combat toggle")
	}
	f.Foes[0].Chasing = false
	f.Rescue.Active = true
	f.setDifficulty("normal")
	if !f.tempestActive() {
		t.Fatal("active rescue toggle")
	}
	f.Rescue.Active = false
	f.setDifficulty("normal")
	if f.Tempest {
		t.Fatal("could not return to normal")
	}
}

func TestTempestPressureAndRewards(t *testing.T) {
	f := contractParty(t, "alden")
	f.AutoLoot = true
	d := f.contract("alden")
	xp, gold, quality := f.contractReward(d, 1)
	center := f.anchor()
	f.Members = [3]point{center, center, center}
	if f.overlapBonus(f.impactCount(center, 2), 0) != 0 {
		t.Fatal("normal mode pressure")
	}
	f.setDifficulty("tempest")
	r := f.rules.Tempest
	x, g, q := f.contractReward(d, 1)
	if x != xp || g != gold+gold*r.Gold/100 || q != quality+r.Rarity {
		t.Fatal("contract bonus")
	}
	if f.overlapBonus(f.impactCount(center, 2), 0) != 2*r.Overlap {
		t.Fatal("stacked group")
	}
	f.Members[1].X += 3
	if f.overlapBonus(f.impactCount(center, 2), 0) != r.Overlap {
		t.Fatal("escaped hero counted")
	}
	f.Progress.HP[2] = 0
	if f.overlapBonus(f.impactCount(center, 2), 0) != 0 {
		t.Fatal("downed hero counted")
	}
	f.rest(&f.Progress)
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.Kind == "boss" })
	e := &f.Foes[i]
	e.HP = 1
	f.warp(e.point)
	before, mat := f.Gold, f.count(r.Material)
	f.hit(e, 0, 100, "hit")
	f.hit(e, 0, 100, "hit")
	if e.LootID == "" || f.Gold != before || f.count(r.Material) != mat {
		t.Fatal("boss reward collected without a click")
	}
	f.takeLoot(e.LootID + ":all")
	if f.Gold != before+f.tempestGold(f.rules.Foes[e.Kind].Gold) || f.count(r.Material) != mat+r.Amount || slices.Index(f.economy.Rarities, f.Equipment[len(f.Equipment)-1].Rarity) < 3+r.Rarity {
		t.Fatal("missing or repeated boss reward")
	}
	f.Home = &homeTeam{}
	if f.tempestActive() || f.overlapBonus(f.impactCount(center, 2), 0) != 0 {
		t.Fatal("solo campaign difficulty")
	}
}

func TestTempestConfig(t *testing.T) {
	f := fresh(t)
	f.rules.Tempest.Material = "unknown"
	if f.checkTempest() == nil {
		t.Fatal("bad incentive accepted")
	}
}
