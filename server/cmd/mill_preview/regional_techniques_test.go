package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func localCard(t *testing.T, v fieldFrame) fieldRecipe {
	t.Helper()
	for _, r := range v.Recipes {
		if r.Technique != nil {
			return r
		}
	}
	t.Fatal("missing regional lesson")
	return fieldRecipe{}
}

func TestRegionalTechniqueQuestSupplies(t *testing.T) {
	f := contractParty(t, "alden")
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing cloth order")
	}
	d := f.story("alden")
	f.warp(f.rules.Spawn)
	if !f.travelHome(d.ID) {
		t.Fatal(f.Progress.Message)
	}
	f.warp(f.place("bench_" + d.ID).point)
	f.questItem(d.heritageID(3), 1)
	for id := range d.localBill() {
		f.setCount(id, 2)
	}
	card := func() fieldRecipe { return localCard(t, f.frame(false)) }
	r := card()
	if !r.CanMake || r.BatchReview == nil || !strings.Contains(r.BatchReview.Detail, "Cloth for the ferryman") {
		t.Fatal("missing quest warning", r.BatchReview, f.Progress.Message)
	}
	before := f.count(r.Output)
	check := func(flax, made int) {
		t.Helper()
		if f.count("flax") != flax || f.count(r.Output) != before+made {
			t.Fatal("unexpected craft", f.count("flax"), f.count(r.Output), f.Progress.Message)
		}
	}
	f.commerce("make:" + r.ID)
	check(2, 0)
	f.give("flax", 1)
	f.commerce(r.BatchReview.Command)
	check(3, 0)
	if card().BatchReview != nil {
		t.Fatal("spare flax should be available")
	}
	f.commerce("make:" + r.ID)
	check(2, 1)
	f.commerce(r.BatchReview.Command)
	check(2, 1)
	next := card().BatchReview
	if next == nil {
		t.Fatal("missing warning after using spare flax")
	}
	f.commerce(next.Command)
	check(1, 2)
	f.commerce(next.Command)
	check(1, 2)
}

func TestRegionalTechniques(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			id := "local_" + d.ID
			makeOne := func() { pulse(f, fieldCommand{Action: "make:" + id}) }
			technique := d.Technique
			before, extra := f.count(technique.Output), f.count(technique.Bonus)
			use(t, f, "bench_"+d.ID)
			for key := range d.localBill() {
				f.give(key, 2)
			}
			r := localCard(t, f.frame(false))
			call := f.rareCall(d)
			if call.Needs[r.Output] != 1 || call.Station != r.Station || call.StationName != r.StationName {
				t.Fatal("hunt missing local technique", call, r)
			}
			var pile lootPile
			f.huntLoot(&foeState{}, true, &pile)
			if !strings.Contains(f.Progress.Message, r.StationName) || len(pile.Items) != 1 {
				t.Fatal("missing local hunt directions", f.Progress.Message, pile)
			}
			if !r.Stocked || r.Technique.Learned || r.CanMake || !strings.Contains(r.Technique.Source, d.Detour.Name) {
				t.Fatal("bad lesson", r)
			}
			makeOne()
			if f.count(r.Output) != before || !strings.Contains(f.Progress.Message, d.Heritage.Name) {
				t.Fatal("locked", f.Progress.Message)
			}
			f.questItem(d.heritageID(3), 1)
			// A small shop can have a counter within reach of the bench.
			// Return to the town entrance to test a truly remote command.
			f.warp(d.Start)
			if here, _ := f.facilities(); here.ID != "" {
				t.Fatal("test started at a station", here.ID)
			}
			makeOne()
			if f.count(r.Output) != before || localCard(t, f.frame(false)).CanMake {
				t.Fatal("accepted away from bench")
			}
			use(t, f, "bench_"+d.ID)
			ready := localCard(t, f.frame(false))
			if !ready.CanMake || !ready.Technique.Learned || !strings.Contains(ready.Technique.Benefit, d.Project.Title) {
				t.Fatal("no learned recipe", ready, f.Progress.Message)
			}
			pulse(f, fieldCommand{Action: "make:local_other"})
			if f.count(r.Output) != before {
				t.Fatal("wrong hometown")
			}
			inputs := map[string]int{}
			for key := range d.localBill() {
				inputs[key] = f.count(key)
			}
			xp := f.Trades[r.Profession]
			makeOne()
			if f.count(r.Output) != before+1 || f.Trades[r.Profession] <= xp || f.count(technique.Bonus) != extra {
				t.Fatal("first batch", f.Progress.Message)
			}
			f.questItem("done:town:"+d.ID+":bench", 1)
			path := filepath.Join(t.TempDir(), "workshop.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f = g
			upgraded := localCard(t, pulse(f, fieldCommand{Init: true}))
			if !upgraded.CanMake || !strings.Contains(upgraded.Technique.Benefit, f.material(technique.Bonus).Name) || strings.Contains(upgraded.Technique.Benefit, d.Project.Title) {
				t.Fatal("lost town recipe", upgraded)
			}
			makeOne()
			if f.count(r.Output) != before+2 || f.count(technique.Bonus) != extra+1 || f.Marks["craft:"+id] != 2 {
				t.Fatal("project bonus", f.Progress.Message)
			}
			for key, n := range inputs {
				if f.count(key) != n-2 {
					t.Fatalf("%s did not pay 2 %s", id, key)
				}
			}
			f.take(d.Heritage.Reward, f.count(d.Heritage.Reward))
			makeOne()
			if f.Marks["craft:"+id] != 2 || localCard(t, f.frame(false)).CanMake {
				t.Fatal("accepted without payment")
			}
			v := pulse(f, fieldCommand{Action: "story:leave"})
			if v.Workshop != nil {
				t.Fatal("visit did not end")
			}
			for _, r := range v.Recipes {
				if r.Technique != nil {
					t.Fatal("technique outside homeland")
				}
			}
			t.Logf("%s · %s · %s", r.Name, r.Ingredients, upgraded.Technique.Benefit)
		})
	}
}

func TestRegionalRecipeValidation(t *testing.T) {
	f := fresh(t)
	d := &f.storyDefs[0]
	d.Technique.Output = d.Heritage.Reward
	if f.checkTechniques() == nil {
		t.Fatal("circular recipe accepted")
	}
}

func TestRegionalTechniqueSupplies(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for i, path := range d.Fellow.Paths {
			f.Fellows = map[string]*fellowshipRun{d.ID: {Path: i, Stage: len(path.Stops)}}
			r := f.localRecipe(d)
			if strings.Contains(r.Technique.Source, "contract") != (r.Needs[path.Gift] > 0) {
				t.Fatalf("wrong contract hint for %s %s: %s", d.ID, path.Gift, r.Technique.Source)
			}
		}
	}
}

func TestRegionalTechniqueMarket(t *testing.T) {
	f := fresh(t)
	for i, d := range f.storyDefs {
		r := f.localRecipe(d)
		if f.recipeCost(r) == 0 {
			continue
		}
		// Both ingredients are sold for gold. A byproduct worth more than the
		// whole bill would make vendor visits an unlimited gold source.
		f.storyDefs[i].Technique.Bonus = "mooncord"
		if err := f.checkExchange(); err == nil || !strings.Contains(err.Error(), "arbitrage") {
			t.Fatal("unchecked workshop rebate", err)
		}
		return
	}
	t.Fatal("need at least one retail bill for the rebate test")
}
