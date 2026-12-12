package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReworkInvestment(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("bench").point)
	f.rollGear("weirguard_head", 3)
	g := &f.Equipment[0]
	f.commerce("equip:" + g.ID)
	f.commerce("lock:" + g.ID + ":1")
	f.Gold = 2000
	for _, key := range []string{"filings", "iron", "amber", "blossom", "sage"} {
		f.give(key, 6)
	}
	for _, op := range []string{"upgrade", "enchant", "socket"} {
		f.commerce(op + ":" + g.ID)
	}
	if !g.Equipped || !g.Locked || g.Upgrade != 1 || g.Gem == "" || g.Enchant == "" {
		t.Fatal("investment setup", g)
	}
	e := &f.economy
	f.Trades[e.Artificer] = 30
	f.give(e.Rework.Ink, 10)
	for _, a := range e.Affixes {
		f.give(a.Material, 2)
	}
	first := ""
	for j, next := range e.Affixes {
		if g.Affix == next.Name {
			continue
		}
		old := e.Affixes[slices.IndexFunc(e.Affixes, func(a itemAffix) bool { return a.Name == g.Affix })]
		choice := f.frame(false).Rework[j]
		if choice.Blocked != "" {
			t.Fatal(choice)
		}
		command := fmt.Sprintf("rework:%s:%s:%d:%s", g.ID, old.Name, g.Reworks, choice.Token)
		if first == "" {
			first = command
		}
		want := *g
		want.Name = strings.TrimSuffix(g.Name, old.Name) + next.Name
		want.Affix = next.Name
		want.Reworks++
		want.Power += next.Power - old.Power
		want.Armor += next.Armor - old.Armor
		want.Mana += next.Mana - old.Mana
		gold, ink, mat := f.Gold, f.count(e.Rework.Ink), f.count(next.Material)
		f.commerce(command)
		f.commerce(command)
		f.commerce(first)
		if *g != want || f.Gold != gold-e.Rework.Gold || f.count(e.Rework.Ink) != ink-1 || f.count(next.Material) != mat-1 {
			t.Fatalf("rework changed wrong fields or billed twice: %+v vs %+v", g, want)
		}
	}
	path := filepath.Join(t.TempDir(), "rework.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Equipment[0] != *g {
		t.Fatal("lost investment on reload", loaded.Equipment[0], *g)
	}
}

func TestReworkGuardrails(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("bench").point)
	f.rollGear("stonecut", 1)
	g := &f.Equipment[0]
	e := &f.economy
	j := slices.IndexFunc(e.Affixes, func(a itemAffix) bool { return a.Name != g.Affix })
	next := e.Affixes[j]
	g.PackID = "alden"
	before := *g
	choice := f.frame(false).Rework[j]
	command := fmt.Sprintf("rework:%s:%s:0:%s", g.ID, g.Affix, choice.Token)
	reject := func(order string) {
		t.Helper()
		gold, ink, mat := f.Gold, f.count(e.Rework.Ink), f.count(next.Material)
		f.commerce(order)
		if *g != before || f.Gold != gold || f.count(e.Rework.Ink) != ink || f.count(next.Material) != mat {
			t.Fatalf("invalid order consumed goods: %s", order)
		}
	}
	f.Gold = e.Rework.Gold
	f.give(e.Rework.Ink, 1)
	f.give(next.Material, 1)
	reject(command)
	f.Trades[e.Artificer] = 30
	f.Gold--
	reject(command)
	f.Gold++
	f.take(next.Material, 1)
	reject(command)
	f.give(next.Material, 1)
	f.Foes[0].Chasing = true
	reject(command)
	f.Foes[0].Chasing = false
	f.warp(f.place("smith").point)
	reject(command)
	f.warp(f.place("bench").point)
	reject(command + "x")
	reject("rework:" + g.ID)
	f.commerce(command)
	if g.PackID != "alden" || g.Affix != next.Name || f.Gold != 0 {
		t.Fatal("pack rework", g, f.Progress.Message)
	}
	g.PackID = ""
	if !g.protected() || g.disposalKey() == before.disposalKey() {
		t.Fatal("reworked item unprotected from bulk disposal or stale sale")
	}
}
