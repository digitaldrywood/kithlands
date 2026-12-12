package main

import (
	"path/filepath"
	"testing"
)

func TestArmorProficiency(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	for _, id := range []string{"bracken", "cragplate", "pinecoat", "frostcoat", "reedcoat", "lantern"} {
		f.rollGear(id, 1)
	}
	equip := func(i int, want bool) {
		t.Helper()
		f.commerce("equip:" + f.Equipment[i].ID)
		if f.Equipment[i].Equipped != want {
			t.Fatalf("%s: %s", f.Equipment[i].Name, f.Progress.Message)
		}
	}
	equip(0, true)
	equip(1, false)
	if !f.Equipment[0].Equipped {
		t.Fatal("invalid equip displaced mail")
	}
	f.unlock("brin")
	f.swap("brin")
	equip(1, true)
	f.swap("alden")
	if f.Equipment[1].Equipped {
		t.Fatal("retained plate after losing proficiency")
	}
	equip(2, false)
	equip(3, false)
	f.unlock("kest")
	f.swap("kest")
	equip(2, true)
	equip(3, true)
	f.changeClass("kest:frost")
	if !f.Equipment[3].Equipped {
		t.Fatal("lost leather")
	}
	equip(2, false)
	f.changeClass("kest:chain")
	equip(2, true)
	f.changeClass("kest:frost")
	if f.Equipment[2].Equipped {
		t.Fatal("kept mail after switching to frostblade")
	}
	equip(4, false)
	equip(5, true)
	f.changeClass("mira:bloom")
	equip(4, true)
	f.changeClass("mira:spring")
	if f.Equipment[4].Equipped || len(f.Equipment) != 6 {
		t.Fatal("armor not returned")
	}
}
func TestLegacyArmor(t *testing.T) {
	f := fresh(t)
	f.rollGear("bracken", 2)
	f.commerce("equip:" + f.Equipment[0].ID)
	original := f.Equipment[0]
	f.Equipment[0].ArmorType = ""
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Equipment[0] != original {
		t.Fatalf("migration: %+v", restored.Equipment)
	}
}

func TestCraftWristSlot(t *testing.T) {
	f := fresh(t)
	f.rollGear("bracken", 1)
	f.commerce("equip:" + f.Equipment[0].ID)
	for _, r := range f.economy.Recipes {
		if r.Output != "weircuff" {
			continue
		}
		for material, n := range r.Needs {
			f.give(material, n)
		}
		if !f.canMake(r, r.Station) {
			t.Fatal("wrist recipe unavailable")
		}
		f.makeRecipe(r)
	}
	if len(f.Equipment) != 2 || f.Equipment[1].Slot != "wrists" {
		t.Fatal(f.Equipment)
	}
	f.commerce("equip:" + f.Equipment[1].ID)
	if !f.Equipment[0].Equipped || !f.Equipment[1].Equipped {
		t.Fatal("wrist displaced chest")
	}
	path := filepath.Join(t.TempDir(), "outfit.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	load, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !load.Equipment[1].Equipped || load.Equipment[1].ArmorType != "Mail" {
		t.Fatal("lost wrist gear")
	}
	load.changeClass("alden:spring")
	if load.Equipment[0].Equipped || load.Equipment[1].Equipped {
		t.Fatal("retained incompatible armor")
	}
}
