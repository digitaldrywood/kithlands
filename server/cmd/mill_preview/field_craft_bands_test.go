package main

import (
	"slices"
	"testing"
)

func TestCraftBandProgression(t *testing.T) {
	f := fresh(t)
	f.Seed = 100
	r := f.economy.Projects["Herbalism"].Recipe
	if !r.rareInput {
		t.Fatal("Mothwing lost its rare ingredient")
	}
	for _, tc := range []struct {
		level, rank int
		joint       bool
		lo, hi      int
	}{
		{1, 2, false, 1, 2}, {5, 3, false, 2, 2}, {5, 2, true, 2, 2},
		{6, 3, false, 2, 3}, {14, 10, false, 2, 3}, {6, 3, true, 3, 3},
		{15, 3, true, 3, 3}, {29, 10, false, 3, 3}, {30, 10, false, 3, 4}, {60, 10, true, 3, 4},
	} {
		f.Trades[r.Profession] = (tc.rank - 1) * 5
		sample := r
		if tc.joint {
			sample.Quality++
		}
		lo, hi := f.craftRangeAt(sample, tc.level)
		if lo != tc.lo || hi != tc.hi {
			t.Fatal(tc, lo, hi)
		}
	}
	for _, name := range []string{"Herbalism", "Mining", "Leatherworking"} {
		r := f.economy.Projects[name].Recipe
		f.Trades[name] = 10
		lo, hi := f.craftRangeAt(r, 4)
		if lo != 2 || hi != 2 || f.projectQuality(r) != "rare" {
			t.Fatal(name, lo, hi)
		}
		old := min(f.craftQuality(r), 5)
		var before, after int
		counts := map[string]int{}
		for n := 1; n <= 1000; n++ {
			a := f.gearAtSerial(r.Output, old, min(old+1, 5), 4, n)
			b := f.gearAtSerial(r.Output, lo, hi, 4, n)
			counts[a.Rarity]++
			if b.Rarity != "rare" || b.TemplateID != r.Output {
				t.Fatal(name, n, b)
			}
			before += a.armorRating() + a.powerRating()
			after += b.armorRating() + b.powerRating()
		}
		if after <= 0 || after >= before {
			t.Fatal(name, before, after)
		}
		t.Logf("%s L4 R3, old %v, now rare ×1000, mean armor + power %.2f → %.2f", name, counts, float64(before)/1000, float64(after)/1000)
	}
}

func TestCraftBandCeilings(t *testing.T) {
	f := fresh(t)
	f.Seed = 100
	var shops, ordinary, relics int
	for _, r := range f.economy.Recipes {
		if r.fittedOutput == nil {
			continue
		}
		f.Trades[r.Profession] = 45
		cost := f.recipeCost(r)
		for _, level := range []int{1, 5, 6, 14, 15, 29, 30, 59, 60} {
			lo, hi := f.craftRangeAt(r, level)
			if hi < lo || lo < 1 || hi-lo > 1 || level < 6 && hi > 2 || level < 30 && hi > 3 || level < 60 && hi > 4 {
				t.Fatal(r.ID, level, lo, hi)
			}
			if hi == 5 {
				trophies := 0
				for _, target := range f.economy.Hunts.Targets {
					if r.Needs[target.Trophy.ID] > 0 {
						trophies++
					}
				}
				if trophies < 2 || lo != 4 || f.economy.Hunts.byRecipe[r.ID] == nil {
					t.Fatal("artifact without paired trophies", r.ID)
				}
				relics++
			} else if lo > 3 || hi > 3 && !r.rareInput {
				t.Fatal("ordinary recipe producing high rarity", r.ID, lo, hi)
			}
			if cost > 0 {
				g := f.gearAtSerial(r.Output, hi, hi, level, 1)
				f.craftPrice(r, &g)
				if hi > 1 || g.Value >= cost {
					t.Fatal("profitable shop loop", r.ID, level, g.Value, cost)
				}
				shops++
			} else if !r.rareInput {
				ordinary++
			}
			if level == 60 && hi > 3 {
				top := 0
				for serial := 1; serial <= 1000; serial++ {
					g := f.gearAtSerial(r.Output, lo, hi, level, serial)
					if g.Rarity == f.economy.Rarities[hi] {
						top++
					}
				}
				if top < 270 || top > 400 {
					t.Fatal("exceptional craft odds", r.ID, top)
				}
			}
		}
	}
	if shops == 0 || ordinary == 0 || relics != 3 {
		t.Fatal(shops, ordinary, relics)
	}
	t.Logf("retail %d, ordinary %d, paired relics %d", shops, ordinary, relics)
}

func TestCraftBandLegacy(t *testing.T) {
	f := fresh(t)
	g := f.rollLimitedItem("pinewatch_head", 5, 5, 4)
	f.storeGear(g)
	loaded := reloadOrders(t, f)
	i := slices.IndexFunc(loaded.Equipment, func(item fieldItem) bool { return item.ID == g.ID })
	if i < 0 {
		t.Fatal("lost legacy artifact")
	}
	got := loaded.Equipment[i]
	if got.Rarity != "artifact" || got.Level != 4 || got.Value != g.Value || got.powerRating() != g.powerRating() || got.armorRating() != g.armorRating() {
		t.Fatal(g, got)
	}
}

func TestCraftBandMaker(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[14]
	id := f.Lineup[f.Leader]
	r := f.economy.Projects["Herbalism"].Recipe
	f.Trades[r.Profession] = 10
	if f.activeLevel() != 15 || f.heroLevel(id) != 10 || f.projectQuality(r) != "rare or epic" {
		t.Fatal(id, f.activeLevel(), f.heroLevel(id), f.projectQuality(r))
	}
	track := f.Masteries[id]
	track.Training = f.Progress.XP
	f.Masteries[id] = track
	if f.projectQuality(r) != "epic" {
		t.Fatal("personal training did not unlock new craft tier")
	}
}
