package main

import (
	"math"
	"path/filepath"
	"slices"
	"testing"
)

func TestPatrolCookingCuts(t *testing.T) {
	dir := trialBandDir(t)
	for _, tc := range []struct{ id, item, meal, other string }{
		{"yard_jaw", "wolf_haunch", "briar_roast", "shoal_rat"},
		{"shoal_darter", "brook", "brook_skewer", "shoal_bloom"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.Seed = 713
			e := f.foe(tc.id)
			other := f.foe(tc.other)
			if e == nil || other == nil || other.Kind != e.Kind {
				t.Fatal("invalid camps")
			}
			spot := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == tc.id })
			if spot < 0 || f.world.Patrols[spot].Cut == nil {
				t.Fatal("missing cut")
			}
			site := &f.world.Patrols[spot]
			valid := site.Cut
			for _, bad := range []cookingCut{{Item: "iron", Percent: 35}, {Item: tc.item, Percent: 100}} {
				site.Cut = &bad
				if f.checkQuestRewards() == nil {
					t.Fatal("accepted invalid cut", bad)
				}
			}
			site.Cut = valid
			if err := f.checkQuestRewards(); err != nil {
				t.Fatal(err)
			}
			spec := f.rules.Foes[e.Kind]
			first, eligible, found, serialStart := 0, 0, 0, f.Serial
			for n := 1; n <= 10000; n++ {
				f.Progress.Wins = n
				gold := f.corpseGold(e, spec)
				if gold > 0 {
					eligible++
				}
				p := lootPile{Gold: gold}
				f.rollCorpse(e, &p)
				before, serial := slices.Clone(p.Items), f.Serial
				f.rollCookingCut(e, &p)
				if p.Gold != gold || f.Serial != serial || len(p.Items) < len(before) || !slices.Equal(before, p.Items[:len(before)]) {
					t.Fatal("changed ordinary payout", n)
				}
				probe := lootPile{Gold: gold}
				f.rollCookingCut(other, &probe)
				if len(probe.Items) != 0 {
					t.Fatal("cut leaked to another patrol", tc.other)
				}
				if len(p.Items) == len(before) {
					continue
				}
				item := p.Items[len(before)]
				if gold <= 0 || len(p.Items) != len(before)+1 || item.ID != tc.item || item.Quantity != 1 {
					t.Fatal("unexpected cut", p)
				}
				if first == 0 {
					first = n
				}
				found++
			}
			gear := f.Serial - serialStart
			t.Logf("10,000 kills, %d gold piles, %d cuts, %d gear rolls", eligible, found, gear)
			if gear == 0 || first == 0 || math.Abs(float64(found)/float64(eligible)-.35) > .04 {
				t.Fatal("wrong supply yield")
			}
			f.Progress.Wins = first - 1
			f.Progress.Battles = first - 1
			f.warp(e.point)
			f.AutoLoot = true
			before := f.count(tc.item)
			f.hit(e, tank, e.HP, "link")
			id := e.LootID
			if id == "" || f.count(tc.item) != before {
				t.Fatal("expected manual corpse interaction")
			}
			path := filepath.Join(t.TempDir(), "progress.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if len(f.takeLoot(id+":all")) == 0 || f.count(tc.item) != before+1 || len(f.takeLoot(id+":all")) != 0 {
				t.Fatal("lost or duplicated ingredient on reload")
			}
			f.warp(f.place("hearth").point)
			f.Trades["Cooking"] = 50
			if tc.meal == "briar_roast" {
				f.give("redcap", 1)
			}
			meals := f.count(tc.meal)
			f.commerce("make:" + tc.meal)
			if f.count(tc.meal) != meals+1 || f.count(tc.item) != before {
				t.Fatal("cannot cook recovered cut", f.Progress.Message)
			}
		})
	}
}
