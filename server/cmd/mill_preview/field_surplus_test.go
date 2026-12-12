package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFieldSurplus(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[9]
	f.Seed = 55
	f.Gold = 200
	for range 60 {
		f.rollGear("stonecut", 1)
	}
	f.Equipment[0].Equipped = true
	f.Equipment[1].Power = 200
	f.Equipment[2].Rarity = "artifact"
	if len(f.frame(false).Surplus) != 0 {
		t.Fatal("remote sale preview")
	}
	path := filepath.Join(t.TempDir(), "late.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.warp(g.place("market").point)
	ids := g.frame(false).Surplus
	if len(ids) != 10 {
		t.Fatal("expected one batch", ids)
	}
	for _, m := range g.Equipment[:3] {
		if slices.Contains(ids, m.ID) {
			t.Fatal("protected gear", m.ID)
		}
	}
	g.commerce("surplus:" + strings.Join(ids[:5], ","))
	if g.Gold != 200 || len(g.Equipment) != 60 {
		t.Fatal("partial approval")
	}
	total := 0
	for _, m := range g.Equipment {
		if slices.Contains(ids, m.ID) {
			total += m.Value
		}
	}
	g.commerce("surplus:" + strings.Join(ids, ","))
	g.commerce("surplus:" + strings.Join(ids, ","))
	if g.Gold != 200+total || len(g.Equipment) != 50 {
		t.Fatal("incorrect payment or stale replay")
	}
	g.warp(g.rules.Spawn)
	g.commerce("surplus:" + strings.Join(g.surplus(), ","))
	if len(g.Equipment) != 50 {
		t.Fatal("remote bulk sale")
	}
}

func TestFieldTradeLoop(t *testing.T) {
	for _, id := range []string{"oreblade", "brew"} {
		f := fresh(t)
		f.Progress.XP = f.rules.Levels[9]
		f.Gold = 100
		f.Progress.Potions = 0
		f.warp(f.place("market").point)
		for _, r := range f.economy.Recipes {
			if r.ID != id {
				continue
			}
			for m, n := range r.Needs {
				for range n {
					f.commerce("buy:" + m)
				}
			}
			for _, s := range f.world.Sites {
				if s.Kind == r.Station {
					f.warp(s.point)
					break
				}
			}
			f.commerce("make:" + id)
			if f.Trades[r.Profession] == 0 {
				t.Fatal("recipe blocked", id)
			}
			f.warp(f.place("market").point)
			for range f.Progress.Potions {
				f.commerce("sell:potion")
			}
			if len(f.Equipment) > 0 {
				f.commerce("sell:" + f.Equipment[0].ID)
			}
			if f.Gold >= 100 {
				t.Fatal("infinite buy/craft/sell loop", id, f.Gold)
			}
		}
	}
}

func TestFieldSurplusSalvage(t *testing.T) {
	f := fresh(t)
	f.Seed = 55
	for range 130 {
		f.rollGear("stonecut", 1)
	}
	f.warp(f.place("market").point)
	saved := f.Equipment[:9]
	saved[0].OwnerID = "rook"
	saved[1].PackID = "rook"
	saved[2].Locked = true
	saved[3].Upgrade = 2
	saved[4].Gem = "ember"
	saved[5].Enchant = "sap"
	saved[6].Equipped = true
	saved[7].Rarity = "legendary"
	saved[8].Rarity = "artifact"
	first := f.frame(false)
	if first.Reclaim == "" || len(first.Surplus) != 10 {
		t.Fatal("missing review", first.Surplus)
	}
	for _, g := range saved {
		if slices.Contains(first.Surplus, g.ID) {
			t.Fatal("protected gear in list", g.ID)
		}
	}
	cmd := "reclaim:" + strings.Join(first.Surplus, ",")
	gold := f.Gold
	mat := f.economy.Artifice.Salvage
	start := f.count(mat)
	f.warp(f.rules.Spawn)
	f.commerce(cmd)
	f.warp(f.place("market").point)
	f.Foes[0].Chasing = true
	f.commerce(cmd)
	f.Foes = nil
	f.commerce("reclaim:" + strings.Join(first.Surplus[:5], ","))
	for i := range f.Equipment {
		if f.Equipment[i].ID == first.Surplus[1] {
			f.Equipment[i].Locked = true
		}
	}
	f.commerce(cmd)
	if len(f.Equipment) != 130 || f.Gold != gold || f.count(mat) != start {
		t.Fatal("invalid or stale reclaim")
	}
	v := f.frame(false)
	total := 0
	for _, g := range f.Equipment {
		if slices.Contains(v.Surplus, g.ID) {
			if g.Locked {
				t.Fatal("lock bypassed")
			}
			n, _ := f.salvage(g, false)
			total += n
		}
	}
	f.events = nil
	cmd = "reclaim:" + strings.Join(v.Surplus, ",")
	f.commerce(cmd)
	f.commerce(cmd)
	if len(f.Equipment) != 130-len(v.Surplus) || f.Gold != gold || f.count(mat) != start+total || len(f.events) != 1 || f.events[0].Kind != "craft" {
		t.Fatal("reclaim not exact", f.count(mat), v.Reclaim, len(f.Equipment))
	}
}
