package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Use actual transactions with the cheapest regional sellers, premium buyers,
// project bonuses and a packed kit. Buying all ingredients must lose money
// even if the gear rolled perfectly and the company travels for free.
func TestFieldTradeAtMastery(t *testing.T) {
	f := fresh(t)
	f.Seed = 55
	f.Foes = nil
	f.Gold = 20000
	f.Marks = map[string]int{}
	f.Progress.XP = f.rules.Levels[9]
	x := f.economy.Exchange
	for name, p := range f.economy.Projects {
		f.Trades[name] = 40
		f.Marks["path:"+name] = 1
		f.Marks["craft:"+p.Recipe.ID] = 1
	}
	for name := range f.school.Secondary {
		f.Trades[name] = 60
	}
	for _, y := range x.Works.Yards {
		f.Marks[y.key()+":process"] = x.Works.MasterPairs
		f.Marks[y.key()+":export"] = x.Works.MasterPairs
	}
	for _, item := range f.economy.Materials {
		f.setCount(item.ID, 0)
	}
	bestBuyer := func(id string) string {
		var best string
		offer := 0
		for key := range x.Markets {
			if n := f.localBid(f.material(id), key); n > offer {
				offer = n
				best = key
			}
		}
		return best
	}
	sellers := map[string]string{}
	for id := range f.economy.Vendor {
		minCost := 100000
		for key, m := range x.Markets {
			if p, ok := f.ask(m, id); ok && p < minCost {
				sellers[id] = key
				minCost = p
			}
		}
	}
	stations := map[string]string{"craft": "bench", "forge": "smith", "cook": "hearth", "alchemy": "distillery"}
	for _, r := range f.economy.Recipes {
		if r.teacher != nil && f.recipeCost(r) > 0 && f.knowsPattern(r) {
			t.Fatalf("learned %s before %s", r.ID, r.teacher.forHero(f.Lineup[f.Leader]).ID)
		}
	}
	tried := 0
	for _, r := range f.economy.Recipes {
		if f.recipeCost(r) == 0 {
			continue
		}
		if len(r.benchLessons) > 0 && !f.knowsPattern(r) {
			f.questItem("done:"+r.benchLessons[0], 1)
			if !f.knowsPattern(r) {
				t.Fatalf("missing %s after %s", r.ID, r.benchLessons[0])
			}
		}
		if r.teacher != nil {
			lesson := r.teacher.forHero(f.Lineup[f.Leader])
			if !f.done(lesson.ID) {
				f.questItem("done:"+lesson.ID, 1)
			}
			if !f.knowsPattern(r) {
				t.Fatalf("missing %s after %s", r.ID, lesson.ID)
			}
		}
		before := f.Gold
		for id, n := range r.Needs {
			if sellers[id] == "" {
				t.Fatalf("extend trading journey with intermediate %s for %s", id, r.ID)
			}
			f.warp(f.place(sellers[id]).point)
			for range n {
				f.commerce("buy:" + id)
			}
		}
		f.warp(f.place(stations[r.Station]).point)
		f.Portable.Active = "strops"
		xp := f.Trades[r.Profession]
		f.commerce("make:" + r.ID)
		if f.Trades[r.Profession] <= xp {
			t.Fatalf("did not craft %s: %s", r.ID, f.Progress.Message)
		}
		if len(f.Equipment) > 0 {
			g := f.Equipment[0]
			f.warp(f.place("market").point)
			f.Portable.Active = "catcher"
			filings, _ := f.salvage(g, false)
			mat := f.economy.Artifice.Salvage
			if filings*f.localBid(f.material(mat), bestBuyer(mat)) > g.Value {
				f.commerce("salvage:" + g.ID)
			} else {
				f.commerce(f.gearOffer(g, "market").Command)
			}
			if len(f.Equipment) != 0 {
				t.Fatal("gear not liquidated", g.ID)
			}
		}
		for _, item := range f.economy.Materials {
			n := f.count(item.ID)
			if n == 0 {
				continue
			}
			buyer := bestBuyer(item.ID)
			if buyer == "" {
				if item.Value != 0 || item.Use == "" {
					t.Fatal("missing buyer", item.ID)
				}
				f.setCount(item.ID, 0)
				continue
			}
			f.warp(f.place(buyer).point)
			for range n {
				f.commerce("sell:" + item.ID)
			}
			if f.count(item.ID) > 0 {
				t.Fatal("unsold", item.ID)
			}
		}
		if f.Gold >= before {
			t.Fatalf("repeatable profit %s: %d to %d", r.ID, before, f.Gold)
		}
		tried++
		t.Logf("%s: %dg net cost", r.ID, before-f.Gold)
	}
	if tried < 23 {
		t.Fatalf("only exercised %d vendor recipes", tried)
	}
}

func TestFieldSurplusLockWhileReviewing(t *testing.T) {
	f := fresh(t)
	f.Seed = 55
	f.warp(f.place("market").point)
	for range 30 {
		f.rollGear("stonecut", 1)
	}
	pending := f.frame(false).Surplus
	if len(pending) < 3 {
		t.Fatal("not enough surplus")
	}
	id := pending[1]
	f.commerce("lock:" + id + ":1")
	gold := f.Gold
	f.commerce("surplus:" + strings.Join(pending, ","))
	if len(f.Equipment) != 30 || f.Gold != gold {
		t.Fatal("changed lock failed to cancel sale")
	}
	for round := 0; round < 30; round++ {
		ids := f.frame(false).Surplus
		if len(ids) == 0 {
			break
		}
		if slices.Contains(ids, id) {
			t.Fatal("offered locked item")
		}
		for _, g := range f.Equipment {
			if slices.Contains(ids, g.ID) {
				gold += g.Value
			}
		}
		cmd := "surplus:" + strings.Join(ids, ",")
		f.commerce(cmd)
		f.commerce(cmd)
		if f.Gold != gold {
			t.Fatal("wrong amount or repeated payout")
		}
	}
	if len(f.surplus()) != 0 || len(f.Equipment) >= 30 {
		t.Fatal("sales not complete")
	}
	path := filepath.Join(t.TempDir(), "traded.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Gold != gold || !slices.ContainsFunc(restored.Equipment, func(g fieldItem) bool { return g.ID == id && g.Locked }) {
		t.Fatal("lost locked piece or gold on reload")
	}
}
