package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLootFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_LOOT_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_LOOT_FIXTURE")
	}
	f := marchingTrio(t)
	if os.Getenv("KITHLANDS_LOOT_BATTLE") == "1" {
		f.warp(f.foe("mill_bat").point.add(point{-1.5, 0}))
	} else {
		f.warp(f.rules.Spawn)
		f.drop(lootPile{point: f.anchor().add(point{1, 0}), Name: "Moss wolf", Gold: 11, Items: []fieldItem{f.rollItem("", 2)}})
		f.drop(lootPile{point: f.anchor().add(point{-2, 0}), Name: "Cave bat", Gold: 7})
		if v := f.frame(true); len(v.Loot) != 2 || !v.Loot[0].Near || !v.Loot[1].Near {
			t.Fatal(v.Loot)
		}
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".loot-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "fixture.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(file, path); err != nil {
		t.Fatal(err)
	}
}

func TestLootLifecycle(t *testing.T) {
	f := fresh(t)
	bat := f.foe("mill_bat")
	start, xp, n := f.Gold, f.Progress.XP, len(f.Equipment)
	bat.point = f.anchor().add(point{8, 0})
	f.hit(bat, 0, bat.HP, "link")
	if f.AutoLoot || f.Gold != start || f.Progress.XP <= xp || len(f.Equipment) != n || len(f.Drops) != 1 {
		t.Fatal("kill should give XP only")
	}
	p := f.Drops[0]
	if p.Gold <= 0 || len(p.Items) != 1 {
		t.Fatal(p)
	}
	item := p.Items[0]
	act := func(choice string) { f.step(fieldCommand{Action: "loot:" + p.ID + ":" + choice}, f.last) }
	act("all")
	if f.Gold != start || len(f.Drops) != 1 {
		t.Fatal("remote pickup")
	}
	f.Drops[0].point = f.anchor()
	act("unknown")
	act("gold")
	act("gold")
	if f.Gold != start+p.Gold || len(f.Equipment) != n || len(f.Drops) != 1 {
		t.Fatal("duplicate payout")
	}
	path := filepath.Join(t.TempDir(), "loot.json")
	reload := func() {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
	}
	reload()
	if len(f.Drops) != 1 || f.Drops[0].Gold != 0 || f.Drops[0].Items[0].ID != item.ID {
		t.Fatal("lost partial pile")
	}
	act(item.ID)
	act("all")
	if f.Gold != start+p.Gold || len(f.Equipment) != n+1 || f.Equipment[n].ID != item.ID || len(f.Drops) != 0 {
		t.Fatal("lost or duplicated gear")
	}
	f.drop(lootPile{point: f.anchor(), Gold: 4})
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	reload()
	if !f.AutoLoot || len(f.Drops) != 0 || f.Gold != start+p.Gold+4 {
		t.Fatal("auto preference or sweep")
	}
	f.drop(lootPile{point: bat.point, Gold: 9})
	if f.Gold != start+p.Gold+13 || len(f.Drops) != 0 {
		t.Fatal("ranged auto")
	}
	f.step(fieldCommand{Action: "loot-auto:off"}, f.last)
	reload()
	f.drop(lootPile{point: f.anchor(), Gold: 4})
	act("all")
	if len(f.Drops) != 1 || f.AutoLoot {
		t.Fatal("stale request took new pile")
	}
}
func TestLootOverflow(t *testing.T) {
	f := fresh(t)
	for i := 0; i < 100 && !f.bagFull(companyBag); i++ {
		f.rollGear("", 1)
	}
	if !f.bagFull(companyBag) {
		t.Fatal("fixture bag not full")
	}
	n, potions := len(f.Equipment), f.count("potion")
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{f.lootMaterial("potion", 2), f.rollItem("", 1)}})
	f.takeLoot(f.Drops[0].ID + ":all")
	if len(f.Drops) != 0 || len(f.Equipment) != n+1 || f.count("potion") != potions+2 {
		t.Fatal("lost overflow or stack")
	}
}

func TestLootClassPreview(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, lineage := range fresh(t).heroes {
		for _, career := range lineage.Paths {
			f, err := game.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{Action: "create:" + lineage.ID + ":" + career})
			item := f.rollItem("", 1)
			f.drop(lootPile{point: f.anchor(), Items: []fieldItem{item}})
			shown := f.nearbyLoot()[0].Items[0]
			if shown.Form != f.hero(lineage.ID).StarterProp || f.Drops[0].Items[0] != item {
				t.Fatal("wrong preview or mutated template", career, shown)
			}
			f.takeLoot(f.Drops[0].ID + ":all")
			found := false
			for _, got := range f.frame(false).Inventory {
				if got.ID == shown.ID {
					found = true
					if got.Name != shown.Name || got.Form != shown.Form || got.Power != shown.Power || got.Armor != shown.Armor {
						t.Fatal(career, shown, got)
					}
				}
			}
			if !found {
				t.Fatal("missing pickup", career)
			}
		}
	}
}

func TestLootWaitsForPickupToRoute(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	p := lootPile{point: f.anchor(), Items: []fieldItem{f.rollItem("weirguard_head", 1)}}
	f.drop(p)
	if len(f.Equipment) != 0 {
		t.Fatal("unclaimed gear took a slot")
	}
	f.commerce("bag:route:on")
	f.takeLoot(f.Drops[0].ID + ":all")
	if len(f.Equipment) != 1 || f.Equipment[0].PackID != "alden" {
		t.Fatal("pickup ignored the new destination")
	}
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{f.rollItem("weirguard_head", 1)}})
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	if len(f.Equipment) != 2 || f.Equipment[1].PackID != "" {
		t.Fatal("duplicate took a dedicated slot")
	}
}

func TestLootDoesNotFollowRespawn(t *testing.T) {
	f := fresh(t)
	bat := f.foe("mill_bat")
	bat.point = f.anchor()
	f.hit(bat, 0, bat.HP, "link")
	first := f.Drops[0]
	bat.point = bat.point.add(point{50, 0})
	bat.HP = bat.MaxHP
	f.hit(bat, 0, bat.HP, "link")
	if len(f.Drops) != 2 || f.Drops[1].ID == first.ID || len(f.nearbyLoot()) != 1 {
		t.Fatal("piles moved, merged or leaked from another area")
	}
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	if len(f.Drops) != 1 || f.Drops[0].ID == first.ID || f.Gold != first.Gold {
		t.Fatal("remote pile collected on toggle")
	}
	f.warp(bat.point)
	f.step(fieldCommand{}, f.last)
	if len(f.Drops) != 0 {
		t.Fatal("returning did not sweep the remaining gold")
	}
}
