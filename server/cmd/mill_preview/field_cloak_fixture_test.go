package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCloakFixture supplies a single unlocked adventurer for an unobstructed
// rear camera. Only the item roll is seeded, not the generated world.
func TestCloakFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_CLOAK_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_CLOAK_FIXTURE to a fresh save path")
	}
	hero := os.Getenv("KITHLANDS_CLOAK_HERO")
	if hero == "" {
		hero = "alden"
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, founderCamp(t, g, hero))
	if err != nil {
		t.Fatal(err)
	}
	f.awardXP(f.rules.Levels[5])
	f.warp(f.rules.Spawn)
	item := f.classPiece(f.hero(hero), "cloak")
	if item.ID == "" {
		t.Fatal("No matching cloak", hero)
	}
	seed := f.Seed
	f.Seed = 2048
	f.rollGear(item.ID, 3)
	f.Seed = seed
	piece := &f.Equipment[len(f.Equipment)-1]
	if os.Getenv("KITHLANDS_CLOAK_STOCK") != "1" {
		f.commerce("equip:" + piece.ID)
		if !piece.Equipped || piece.OwnerID != hero {
			t.Fatal(piece.Name, f.Progress.Message)
		}
	}
	f.rest(&f.Progress)
	f.warp(point{X: -21})
	work, err := os.MkdirTemp(filepath.Dir(path), ".cloak-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(work); err != nil {
			t.Error(err)
		}
	})
	tmp := filepath.Join(work, "test.json")
	if err = f.save(tmp); err != nil {
		t.Fatal(err)
	}
	if err = os.Link(tmp, path); err != nil {
		t.Fatal(err)
	}
	t.Log(hero, piece.Name, piece.Equipped)
}
