package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestPersonalPacks(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	for range 2 {
		f.rollGear("weirguard_head", 1)
	}
	a, b := f.Equipment[0].ID, f.Equipment[1].ID
	f.commerce("equip:" + a)
	f.commerce("pack:alden:" + a)
	f.commerce("pack:brin:" + b)
	if f.Equipment[0].PackID != "" || f.Equipment[1].PackID != "" {
		t.Fatal("packed worn gear or assigned to reserve")
	}
	f.commerce("pack:alden:" + b)
	f.commerce("equip:" + b)
	if f.Equipment[0].PackID != "alden" || !f.Equipment[1].Equipped || f.Equipment[1].PackID != "" {
		t.Fatal("failed to exchange gear")
	}
	f.swap("brin")
	path := filepath.Join(t.TempDir(), "packs.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.commerce("equip:" + a)
	g.commerce("salvage:" + a)
	g.commerce("sell:" + a)
	g.commerce("unpack:brin:" + a)
	if len(g.Equipment) != 2 || g.Equipment[0].PackID != "alden" || g.Equipment[0].Equipped || slices.Contains(g.surplus(), a) {
		t.Fatal("pack protection failed")
	}
	g.commerce("unpack:alden:" + a)
	g.commerce("equip:" + a)
	if g.Equipment[0].OwnerID != "brin" || g.Equipment[0].PackID != "" {
		t.Fatal("transfer failed", g.Progress.Message)
	}
}

func TestPackedKit(t *testing.T) {
	f := fresh(t)
	for _, slot := range []string{"head", "feet"} {
		for i := range 2 {
			f.rollGear("weirguard_"+slot, 1)
			action := []string{"equip:", "pack:alden:"}[i]
			f.commerce(action + f.Equipment[len(f.Equipment)-1].ID)
		}
	}
	kit := "kit:alden:" + f.Equipment[1].ID + "," + f.Equipment[3].ID
	before := slices.Clone(f.Equipment)
	f.commerce(kit + "-stale")
	if !slices.Equal(before, f.Equipment) {
		t.Fatal("stale selection changed gear")
	}
	f.commerce(kit)
	for i, g := range f.Equipment {
		if g.Equipped != (i%2 == 1) || (g.PackID == "alden") != (i%2 == 0) {
			t.Fatal("failed to change kit", i, g, f.Progress.Message)
		}
	}
	f.commerce("kit:alden:" + f.Equipment[0].ID + "," + f.Equipment[2].ID)
	if !slices.Equal(before, f.Equipment) {
		t.Fatal("round trip lost gear")
	}
	f.rollGear("weirguard_head", 2)
	f.commerce("pack:alden:" + f.Equipment[4].ID)
	before = slices.Clone(f.Equipment)
	f.commerce(kit + "," + f.Equipment[4].ID)
	if !slices.Equal(before, f.Equipment) {
		t.Fatal("ambiguous swap applied")
	}
}
