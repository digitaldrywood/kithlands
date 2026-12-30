package main

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestNettlePatrolEndpoint(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	jelly := f.foe("ruin")
	jelly.HP, jelly.Respawn = 0, f.rules.Foes[jelly.Kind].Respawn
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:accept:nettle") {
		t.Fatal("missing nettle quest")
	}
	f.warp(point{-40, 39})
	check := func() {
		t.Helper()
		_, delay := f.patrolDelay("ruin")
		if delay != f.rules.PatrolRelief {
			t.Errorf("quest did not shorten the return, got %v", delay)
		}
		for _, row := range f.frame(false).Quests {
			if row.ID == "nettle" && strings.Contains(row.Objective, "returns in 9s") && strings.Contains(row.Objective, "Lantern Ruins") {
				return
			}
		}
		t.Error("no return time at the patrol endpoint")
	}
	check()
	jelly.Respawn = 32
	f = reloadOrders(t, f)
	check()
	f.warp(f.place("hermit").point)
	for _, row := range f.frame(false).Quests {
		if row.ID == "nettle" && strings.Contains(row.Objective, "returns in") {
			t.Fatal("distant patrol countdown", row.Objective)
		}
	}
}

func TestNettleAvailableSources(t *testing.T) {
	for _, source := range []string{"herb", "loot", "collected"} {
		t.Run(source, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.AutoLoot = false
			if source == "herb" {
				f.schoolAction("learn:Herbalism")
			}
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:accept:nettle") {
				t.Fatal("missing nettle quest")
			}
			jelly := f.foe("ruin")
			f.warp(jelly.point)
			if source == "herb" {
				jelly.HP, jelly.Respawn = 0, f.rules.Foes[jelly.Kind].Respawn
			} else {
				f.hit(jelly, 0, jelly.HP+100, "attack")
				if source == "collected" {
					f.takeLoot(jelly.LootID + ":moss")
				}
			}
			delay := jelly.Respawn
			f = reloadOrders(t, f)
			if _, got := f.patrolDelay("ruin"); got != delay || delay <= f.rules.PatrolRelief {
				t.Fatalf("unexpected wait change from %v to %v", delay, got)
			}
			want := map[string]string{"herb": "Gather", "loot": "Loot", "collected": "Long Road"}[source]
			for _, row := range f.frame(false).Quests {
				if row.ID == "nettle" && strings.Contains(row.Objective, want) {
					return
				}
			}
			t.Fatal("missing objective", want)
		})
	}
}

func TestNettleReturnDirections(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:accept:nettle") {
		t.Fatal("missing nettle quest")
	}
	f.harvestSource("moss")
	f.warp(f.place("moss_east").point)
	wolf := f.foe("shadeleaf")
	wolf.HP, wolf.Respawn = 0, 14.4
	f.Refill["moss_east"] = f.Elapsed + 4.1
	check := func(want string) {
		t.Helper()
		for _, row := range f.frame(false).Quests {
			if row.ID == "nettle" {
				if !strings.Contains(row.Objective, want) || !strings.Contains(row.Objective, "Long Road") {
					t.Fatalf("wanted %q on Long Road, got %q", want, row.Objective)
				}
				return
			}
		}
		t.Fatal("missing journal entry")
	}
	check("returns in 15s")
	f.schoolAction("learn:Herbalism")
	check("in 5s")
	f.Refill["moss_east"] = f.Elapsed + 20
	check("returns in 15s")
	f.Refill["moss_east"] = f.Elapsed
	check("Gather")
	wolf.HP, wolf.Respawn = wolf.MaxHP, 0
	f.Refill["moss_east"] = f.Elapsed + 5
	check("Hunt")
}

func TestLegacyNettlePatrolReturn(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.questItem("accepted:nettle", 1)
	f.warp(f.place("abbey").point)
	for _, q := range f.openBook() {
		if q.ID != "nettle" {
			continue
		}
		for i, id := range q.Salvage {
			e := f.foe(id)
			e.HP, e.Respawn = 0, 19.5-float64(i)
		}
		if got := f.questDirections(q); got.To != q.SearchArea || !strings.Contains(got.Objective, "returns in 18s") {
			t.Fatal("expected earliest nearby patrol", got.Objective)
		}
		f.warp(f.place("hermit").point)
		if got := f.questDirections(q); got.Objective != q.SearchTask {
			t.Fatal("distant patrol countdown", got.Objective)
		}
		return
	}
	t.Fatal("missing legacy quest")
}

func TestSupplyHuntReturns(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	id := memoryID("alden", 0)
	index := slices.IndexFunc(f.Foes[:], func(e foeState) bool { return e.ID == "barley" })
	if index < 0 {
		t.Fatal("missing barley patrol")
	}
	e := &f.Foes[index]
	normal := f.rules.Foes[e.Kind].Respawn
	f.hit(e, 0, e.HP+100, "attack")
	f.warp(f.place("farmer").point)
	if e.Respawn != normal || !f.questAction("quest:accept:"+id) || e.Respawn != f.rules.PatrolRelief {
		t.Fatalf("pre-cleared patrol after acceptance: %v", e.Respawn)
	}
	book := f.openBook()
	q := book[len(book)-1]
	f.AutoLoot = false
	for i := 1; i <= q.Goal; i++ {
		f.advanceFoe(index, f.rules.PatrolRelief)
		f.advanceFoe(index, 0.1)
		f.warp(e.point)
		if f.foe(e.ID) == nil {
			t.Fatal("supply patrol did not return")
		}
		f.hit(e, 0, e.HP+100, "attack")
		pile := e.LootID
		f.takeLoot(pile + ":gold")
		if e.Respawn != normal || f.progress(q) != i-1 || f.questDirections(q).pickup == nil {
			t.Fatal("gold alone advanced the hunt")
		}
		receipt := f.takeLoot(pile + ":" + q.Item)
		if !strings.Contains(strings.Join(receipt, " "), fmt.Sprintf("Quest %d/%d", i, q.Goal)) {
			t.Fatal("missing supply count on pickup", receipt)
		}
		if f.progress(q) != i || f.count(q.Item) != 0 {
			t.Fatal("pickup did not advance the reserved delivery")
		}
		if i < q.Goal && e.Respawn != f.rules.PatrolRelief {
			t.Fatalf("waiting %v after pickup %d", e.Respawn, i)
		}
	}
	if e.Respawn != normal || !f.needsInvestigation(q) {
		t.Fatal("last pickup failed to restore the normal patrol and lead to the well")
	}
	investigateMemory(t, f, q)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+id) || !f.done(id) {
		t.Fatal("could not turn in recovered sage")
	}
}

func TestSupplyInspectionClue(t *testing.T) {
	f := fresh(t)
	f.Lineup[0] = "brin"
	f.Chapters = map[string]int{"brin": len(f.story("brin").Steps)}
	for _, q := range f.memories {
		if q.ID != memoryID("brin", 0) {
			continue
		}
		f.questItem("accepted:"+q.ID, 1)
		f.questItem("investigate:"+q.ID, 1)
		f.questItem("delivery:"+q.ID, 1)
		f.setCount(q.Item, 2)
		lead := f.questDirections(q)
		if lead.To != q.To || !strings.Contains(lead.Description, "east of Silver Saddle") || !strings.Contains(lead.Description, "1 set aside · 2 from bags") {
			t.Fatal("lost landmark or ore split", lead.Description)
		}
		canInspect := func() bool {
			return slices.ContainsFunc(f.frame(false).Nearby, func(opt fieldOption) bool {
				return opt.ID == q.To && opt.Inspection == q.ID
			})
		}
		if canInspect() {
			t.Fatal("offered remote inspection")
		}
		f.warp(f.place(q.To).point)
		if !canInspect() {
			t.Fatal("no local inspection prompt")
		}
		investigateMemory(t, f, q)
		if canInspect() {
			t.Fatal("inspection still offered after discovery")
		}
		if after := f.questDirections(q); after.Description != q.Finding {
			t.Fatal("stale clue after inspection", after.Description)
		}
		return
	}
	t.Fatal("missing Brin opening")
}

func TestSupplyHuntRejoin(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.unlock("brin")
	f.Chapters = map[string]int{"brin": len(f.story("brin").Steps)}
	id := memoryID("brin", 0)
	f.questItem("accepted:"+id, 1)
	f.give("silver", 2)
	f.warp(f.rules.Spawn)
	e := f.foe("saddle")
	e.HP, e.Respawn = 0, 40
	f.resumeBond(id + ":alden")
	if f.Pinned != id || f.Lineup[0] != "brin" || f.count("silver") != 2 {
		t.Fatal("could not resume the unfinished silver hunt", f.Pinned, f.Lineup)
	}
	if e.Respawn != f.rules.PatrolRelief {
		t.Fatal("rejoined hunt left the only silver patrol on its full timer", e.Respawn)
	}
	f.swap("alden")
	f.give("silver", 1)
	e.Respawn = 40
	f.swap("brin")
	if f.Lineup[0] != "brin" || e.Respawn != 40 {
		t.Fatal("returning with enough ore should leave the patrol alone")
	}
}

func TestSupplyHuntAlternatives(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Lineup[0] = "mira"
	f.Chapters = map[string]int{"mira": len(f.story("mira").Steps)}
	id := memoryID("mira", 1)
	f.questItem("pledge:mira:1", 1)
	f.questItem("accepted:"+id, 1)
	book := f.openBook()
	q := book[len(book)-1]
	if q.ID != id || len(q.Salvage) != 2 {
		t.Fatal("missing fern hunt")
	}
	a, b := f.foe(q.Salvage[0]), f.foe(q.Salvage[1])
	a.HP, a.Respawn = 0, 40
	f.resumeSupplyHunt(q)
	if a.Respawn != 40 {
		t.Fatal("shortened timer despite living alternative")
	}
	b.HP, b.Respawn = 0, 35
	f.resumeSupplyHunt(q)
	if a.Respawn != 40 || b.Respawn != f.rules.PatrolRelief {
		t.Fatal("expected only the earliest patrol to return")
	}
	b.Respawn = 1
	f.resumeSupplyHunt(q)
	if b.Respawn != 1 {
		t.Fatal("postponed an imminent return")
	}
	f.Studies["mira"] = heroStudy{Primaries: []string{f.economy.Nodes[q.To].Profession}}
	b.Respawn = 35
	f.resumeSupplyHunt(q)
	if b.Respawn != 35 {
		t.Fatal("shortened timer with a trained gathering route")
	}
}

func TestRetireReservedSage(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("pledge:alden:0", 1)
	q := f.memories[0]
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing sage order")
	}
	jelly := f.foe("barley")
	reserved := f.salvageFor(q, jelly)
	if reserved.Delivery != q.ID || reserved.Source != "" {
		t.Fatal("missing reserved sage")
	}
	ordinary := f.lootMaterial("sage", 1)
	pile := lootPile{point: jelly.point, Name: jelly.Name, Gold: 2, Items: []fieldItem{reserved, ordinary}}
	jelly.LootID = f.drop(pile)
	f.setCount(q.Item, q.Goal)
	investigateMemory(t, f, q)
	f.warp(f.place(q.NPC).point)

	claimMemory(t, f, q, 0)
	if !f.done(q.ID) || f.count(q.Item) != 0 {
		t.Fatal("missing hand-in")
	}
	check := func(g *fieldSession) {
		t.Helper()
		if len(g.Drops) != 1 || g.Drops[0].Gold != 2 || len(g.Drops[0].Items) != 1 || g.Drops[0].Items[0].ID != ordinary.ID || g.Drops[0].Items[0].Delivery != "" {
			t.Fatal("expected only regular sage and gold")
		}
	}
	check(f)
	f.Drops[0].Items = append(f.Drops[0].Items, reserved)
	jelly.LootID = f.drop(lootPile{point: jelly.point, Name: jelly.Name, Items: []fieldItem{reserved}})
	restored := reloadOrders(t, f)
	check(restored)
	if restored.foe("barley").LootID != "" {
		t.Fatal("empty corpse still linked")
	}
}

func TestGathererRecovery(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{"mira": len(f.story("mira").Steps)}
	f.Lineup[0] = "mira"
	f.warp(f.place("farmer").point)
	id := memoryID("mira", 0)
	if !f.questAction("quest:accept:" + id) {
		t.Fatal("missing honey quest")
	}
	book := f.openBook()
	q := book[len(book)-1]
	f.warp(f.place(q.To).point)
	e := f.foe("bee")
	if e == nil || q.ID != id || f.salvageFor(q, e).ID != "" || f.questDirections(q).To != q.To {
		t.Fatal("ready hive should take priority")
	}
	if !f.useFacility(f.place(q.To), q.To) {
		t.Fatal("could not harvest")
	}
	if got := f.questDirections(q); got.To != q.SearchArea || got.Objective != q.SearchTask || f.focusCredit(e) == nil {
		t.Fatal("no local hunt after harvest", got.Objective)
	}
	e.HP, e.Respawn = 0, 11.3
	if got := f.questDirections(q); got.To != q.SearchArea || !strings.Contains(got.Objective, "12s") {
		t.Fatal("expected bat countdown", got.Objective)
	}
	f.Refill[q.To] = f.Elapsed + 6.3
	if got := f.questDirections(q); got.To != q.To || !strings.Contains(got.Objective, "7s") {
		t.Fatal("expected hive countdown", got.Objective)
	}
	e.HP, e.Respawn = e.MaxHP, 0
	p := lootPile{point: f.anchor(), Name: e.Name}
	f.salvageQuest(e, &p)
	if len(p.Items) != 1 || p.Items[0].Delivery != id || p.Items[0].Value != 0 {
		t.Fatal("expected reserved honey", p.Items)
	}
	f.AutoLoot = false
	pile := f.drop(p)
	if f.salvageFor(q, e).ID != "" {
		t.Fatal("duplicate reserved honey")
	}
	f.Elapsed = f.Refill[q.To]
	if got := f.questDirections(q); got.pickup == nil || got.pickup.ID != pile {
		t.Fatal("refill lost the unclaimed drop")
	}
	before, stock := f.progress(q), f.count(q.Item)
	f.takeLoot(pile + ":" + q.Item)
	if f.progress(q) != before+1 || f.count(q.Item) != stock || f.salvageFor(q, e).ID != "" {
		t.Fatal("quest credit or refill boundary changed")
	}
}

func TestPinnedSupply(t *testing.T) {
	f := fresh(t)
	f.Progress.Size = 2
	f.Lineup[0], f.Lineup[1] = "vara", "oren"
	a, b := memoryID("vara", 1), memoryID("oren", 0)
	for _, hero := range f.Lineup[:2] {
		f.questItem("completed_origin:"+hero, 1)
	}
	f.questItem("pledge:vara:1", 1)
	f.questItem("accepted:"+a, 1)
	f.questItem("accepted:"+b, 1)
	f.Refill["marsh"] = f.Elapsed + 30
	e := f.foe("bog")
	f.Pinned = b
	q, item := f.salvageReward(e)
	if q.ID != b || item.Delivery != b {
		t.Fatal("wrong recipient for pinned quest", q.ID)
	}
	f.questItem("delivery:"+b, q.Goal)
	if q, item = f.salvageReward(e); q.ID != a || item.Delivery != a {
		t.Fatal("did not fall back to other active quest", q.ID)
	}
}

func TestCompanionSupplyDirections(t *testing.T) {
	f := fresh(t)
	leader := f.Lineup[f.Leader]
	for _, q := range f.memories {
		if q.Item == "" {
			continue
		}
		f.Studies = map[string]heroStudy{}
		f.setCount(q.Item, 0)
		node, gather := f.economy.Nodes[q.To]
		if !gather || len(q.Salvage) > 0 || f.hasProfession(node.Profession) {
			if got := f.supplyDirections(q); got.To != q.To || got.Objective != q.Objective {
				t.Fatalf("%s replaced an available route with %s", q.ID, got.To)
			}
			continue
		}
		f.Studies[leader] = heroStudy{Primaries: []string{node.Profession}}
		if got := f.supplyDirections(q); got.To != q.To || got.Objective != q.Objective {
			t.Fatalf("%s lost its trained route", q.ID)
		}
		delete(f.Studies, leader)
		f.give(q.Item, q.Goal-1)
		got := f.supplyDirections(q)
		f.warp(f.place(got.To).point)
		f.Gold = 100
		f.commerce("buy:" + q.Item)
		if f.count(q.Item) != q.Goal || !strings.Contains(got.Objective, fmt.Sprintf("×1 at %s for %d gold", f.place(got.To).Name, 100-f.Gold)) {
			t.Fatalf("%s incorrect shop guidance %q, bought %d", q.ID, got.Objective, f.count(q.Item))
		}
		if prepared := f.supplyDirections(q); prepared.To != q.To || prepared.Objective != q.Objective {
			t.Fatalf("%s still needs supplies", q.ID)
		}
	}
}

func TestFlaxRouteTiming(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing offer")
	}
	f.warp(f.place("farm").point)
	check := func(site, verb string) {
		t.Helper()
		start := f.anchor()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == "cloth" {
				if f.Beds[site].ID == "flax" && !strings.Contains(row.Description, f.economy.PlotGuides[site].Hint) {
					t.Errorf("missing planted bed directions for %s in %s", site, row.Description)
				}
				if row.Action != "use:"+site || !strings.HasPrefix(row.Objective, verb) || f.anchor() != start {
					t.Errorf("want %s at %s, got %s at %s", verb, site, row.Objective, row.Action)
				}
				return
			}
		}
		t.Fatal("missing cloth")
	}
	f.Beds["farm"] = farmBed{ID: "flax", Due: f.Elapsed + 17, Watered: true}
	f.Beds["orchard"] = farmBed{ID: "flax", Due: f.Elapsed + 1, Watered: true}
	check("orchard", "Flax • 1s")
	f.Elapsed += .8
	check("orchard", "Flax • 1s")
	f.Elapsed += .3
	check("orchard", "Harvest Flax")
	delete(f.Beds, "orchard")
	f.warp(f.place("plot").point)
	check("plot", "Plant Flax")
	f.give("flax", 1)
	check("farm", "Flax • 16s")
	f.setCount("flax", 0)
	f.Beds["farm"] = farmBed{ID: "flax", Due: f.Elapsed + 15, Fed: true}
	check("farm", "Flax • 15s")
	f.Beds["plot"] = farmBed{ID: "flax", Due: f.Elapsed + 3}
	check("plot", "Water Flax")
	f.Beds["plot"] = farmBed{ID: "flax", Due: f.Elapsed + 4, Watered: true}
	f.Beds["farm"] = farmBed{ID: "flax", Due: f.Elapsed + 1, Watered: true}
	check("plot", "Flax • 4s")
}

func TestCropDirectionsOccupiedPlots(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing offer")
	}
	f.Beds["farm"] = farmBed{ID: "pumpkin", Due: f.Elapsed + 12}
	f.Beds["plot"] = farmBed{ID: "apple", Due: f.Elapsed + 10}
	f.Gold = 0
	f.give("flax", 1)
	check := func(site, action string) {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == "cloth" {
				if row.Action != "use:"+site || !strings.Contains(row.Objective, action) || (site == "market") != (row.Supply == "flax") {
					t.Fatal("incorrect crop directions", row)
				}
				return
			}
		}
		t.Fatal("missing cloth")
	}
	check("farm", "after harvesting Golden squash")
	f.Gold = 100
	check("market", "Buy Flax ×1")
	f.Beds["herbbed"] = farmBed{ID: "flax", Due: f.Elapsed + 5}
	check("herbbed", "Water Flax")
	f.Beds["plot"] = farmBed{ID: "flax", Due: f.Elapsed}
	check("plot", "Harvest Flax")
	if f.count("flax") != 1 || f.Gold != 100 {
		t.Fatal("directions changed inventory")
	}
}

func TestCompanionSharedField(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{}
	f.Progress.Size = 2
	f.Lineup[0], f.Lineup[1] = "kest", "vara"
	f.Beds["plot"] = farmBed{ID: "flax", Due: f.Elapsed}
	for _, hero := range f.Lineup[:2] {
		f.Chapters[hero] = len(f.story(hero).Steps)
		id := memoryID(hero, 0)
		f.questItem("accepted:"+id, 1)
		f.questItem("investigate:"+id, 1)
		f.Pinned = id
	}
	for _, hero := range f.Lineup[:2] {
		if !slices.ContainsFunc(f.openBook(), func(q questDef) bool {
			return q.ID == memoryID(hero, 0) && q.To == "farm" && f.questDirections(q).To == "plot"
		}) {
			t.Fatal("missing camp harvest", hero)
		}
	}
	f.setCount("flax", 5)
	if f.investigationAt("plot") != nil {
		t.Fatal("harvest bed replaced the inspection site")
	}
	f.warp(f.place("farm").point)
	q := f.investigationAt("farm")
	if q == nil || q.ID != f.Pinned {
		t.Fatal("did not prioritize the pinned investigation")
	}
	f.useSite("farm")
	f.interact()
	next := f.investigationAt("farm")
	if next == nil || next.Companion != "kest" || f.hostStatus(*q) != "ready" || f.hostStatus(*next) != "active" {
		t.Fatal("one interaction should only complete one inspection")
	}
	f.setCount("flax", 0)
	if f.investigationAt("farm") != nil || f.hostStatus(*q) != "active" {
		t.Fatal("spent supplies still available for investigation or turn-in")
	}
}

func TestCompanionMarketAlternatives(t *testing.T) {
	f := fresh(t)
	f.Studies = map[string]heroStudy{}
	f.warp(f.place("market").point)
	for _, q := range f.memories {
		if len(q.Salvage) == 0 || f.hasProfession(f.economy.Nodes[q.To].Profession) {
			continue
		}
		price, stocked := f.ask(f.economy.Exchange.Markets["market"], q.Item)
		f.questItem("accepted:"+q.ID, 1)
		f.setCount(q.Item, 0)
		for remaining := q.Goal; remaining > 0; remaining-- {
			f.Marks["delivery:"+q.ID] = q.Goal - remaining
			f.Gold = max(0, remaining*price-1)
			if got := f.questDirections(q); got.To != q.SearchArea || got.Objective != q.SearchTask {
				t.Fatalf("%s needs %d at %d gold, missing hunt: %s", q.ID, remaining, f.Gold, got.Objective)
			}
			if stocked {
				f.Gold++
				if got := f.questDirections(q); got.To != "market" {
					t.Fatalf("%s needs %d at %d gold, missing shop: %s", q.ID, remaining, f.Gold, got.Objective)
				}
			}
		}
	}
}

func TestReserveQuestSales(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.openSchool()
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("pledge:alden:1", 1)
	f.setCount("mint", 1)
	f.setCount("sage", 1)
	f.setCount("trout", 2)
	f.setCount("brook", 0)
	f.setCount("pike", 0)
	f.Gold = 0
	r, ok := f.questRecipe(questDef{Event: "craft:brew"})
	if !ok {
		t.Fatal("missing brew recipe")
	}
	quote := func() fieldItem {
		t.Helper()
		f.warp(f.place("market").point)
		var frame fieldFrame
		f.economyFrame(&frame)
		for _, item := range frame.Inventory {
			if item.ID == "trout" {
				return item
			}
		}
		t.Fatal("missing fish")
		return fieldItem{}
	}
	stale := quote().Lot
	if stale == nil {
		t.Fatal("missing original sale")
	}
	f.warp(f.place("farmer").point)
	q := f.memories[1]
	if !f.questAction("quest:accept:"+q.ID) || !f.questAction("quest:accept:brew") {
		t.Fatal("missing orders")
	}
	paused := func() journalEntry {
		t.Helper()
		var frame fieldFrame
		f.awayBonds(&frame)
		for _, row := range frame.AwayBonds {
			if row.ID == q.ID && !row.Ready && row.Action == "" {
				return row
			}
		}
		t.Fatal("missing paused quest")
		return journalEntry{}
	}
	f.warp(f.rules.Spawn)
	f.swap("brin")
	if row := paused(); row.Progress != "0 / 1" || !strings.Contains(row.Objective, q.Investigate) || !strings.Contains(row.Description, "east of Tess") || !strings.Contains(row.Description, "2 from bags") {
		t.Fatal("lost inspection step", row)
	}
	f.swap("alden")
	investigateMemory(t, f, q)
	f.warp(f.rules.Spawn)
	f.swap("brin")
	f = reloadOrders(t, f)
	if row := paused(); row.Objective != "Return to "+f.place(q.NPC).Name || !strings.Contains(row.Description, "2 from bags") || !strings.Contains(row.Description, q.Finding) {
		t.Fatal("lost handoff", row)
	}
	if f.Lineup[0] != "brin" || f.questIngredients()["trout"] != 2 {
		t.Error("lost paused delivery", f.Lineup, f.questIngredients())
	}
	if b := f.craftBudget(r, 2); b.sale != "" || !strings.Contains(b.text, "Catch Brook trout") {
		t.Error("recommended selling inspected fish", b)
	}
	if item := quote(); item.Lot != nil || !strings.Contains(item.PriceTip, "Keep 2") {
		t.Error("missing merchant warning", item.Lot, item.PriceTip)
	}
	review := quote().QuestSale
	if review == nil || !strings.Contains(review.Detail, q.Name) {
		t.Fatal("missing quest sale review", review)
	}
	pulse(f, fieldCommand{Action: "sell:trout"})
	if f.count("trout") != 2 || f.Gold != 0 {
		t.Fatal("single sale bypassed review")
	}
	f.give("trout", 1)
	pulse(f, fieldCommand{Action: review.Command})
	if f.count("trout") != 3 || quote().QuestSale != nil {
		t.Fatal("stale quote or unnecessary review")
	}
	pulse(f, fieldCommand{Action: "sell:trout"})
	if f.count("trout") != 2 || f.Gold <= 0 {
		t.Fatal("could not sell spare")
	}
	review = quote().QuestSale
	pulse(f, fieldCommand{Action: review.Command})
	pulse(f, fieldCommand{Action: review.Command})
	if f.count("trout") != 1 || f.Gold != 2*quote().Value {
		t.Fatal("review should sell exactly one")
	}
	f.give("trout", 1)
	f.Gold = 0
	pulse(f, fieldCommand{Action: stale.Command})
	if f.Gold != 0 || f.count("trout") != 2 {
		t.Fatal("old sale consumed quest goods")
	}
	f.give("trout", 2)
	extra := quote().Lot
	if extra == nil || extra.quantity != 2 || f.craftBudget(r, 2).sale != "trout" {
		t.Fatal("missing surplus sale", extra)
	}
	pulse(f, fieldCommand{Action: extra.Command})
	f.warp(f.rules.Spawn)
	f.swap("alden")
	f.warp(f.place(q.NPC).point)
	if f.count("trout") != 2 || f.questIngredients()["trout"] != 2 || !f.questAction("quest:"+q.ID) {
		t.Fatal("could not deliver inspected fish")
	}
	f.questItem("done:bond_alden_2", 1)
	if !f.questAction("quest:accept:bond_alden_3") {
		t.Fatal("missing supper order")
	}
	f.questItem("craft:broth", 1)
	f.warp(f.rules.Spawn)
	f.swap("brin")
	if n := f.questIngredients()["brook"]; n != 1 {
		t.Fatal("expected one remaining pot of broth", n)
	}
}

func TestCompanionSupplyHandoff(t *testing.T) {
	for reserved := 0; reserved <= 3; reserved++ {
		t.Run(fmt.Sprint(reserved), func(t *testing.T) {
			f := fresh(t)
			f.Studies = map[string]heroStudy{}
			f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
			f.warp(f.place("farmer").point)
			id := memoryID("alden", 0)
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("missing sage offer")
			}
			q := f.memories[0]
			f.setCount("sage", 4)
			f.Marks["delivery:"+id] = reserved
			investigateMemory(t, f, q)
			f.warp(f.place(q.NPC).point)
			f.meeting = questMeeting{host: q.NPC, selected: id}
			card := f.hostCard()
			var frame fieldFrame
			f.questRows(&frame)
			i := slices.IndexFunc(frame.Quests, func(row journalEntry) bool { return row.ID == id })
			if card == nil || i < 0 || !frame.Quests[i].Ready {
				t.Fatal("missing handoff")
			}
			row := frame.Quests[i]
			bags := q.Goal - reserved
			for _, text := range []string{card.Question, row.Description} {
				if reserved > 0 && !strings.Contains(text, fmt.Sprintf("%d set aside", reserved)) || bags > 0 && !strings.Contains(text, fmt.Sprintf("%d from bags", bags)) || bags == 0 && strings.Contains(text, "from bags") {
					t.Errorf("wrong handoff details %q", text)
				}
			}
			if bags == 0 && !strings.HasPrefix(row.Objective, "Return to ") || bags > 0 && !strings.Contains(row.Objective, fmt.Sprintf("×%d", bags)) {
				t.Errorf("wrong objective %q", row.Objective)
			}
			if !f.questAction("quest:"+id) || f.count("sage") != 4-bags {
				t.Fatal("unexpected deduction", f.count("sage"))
			}
		})
	}
}

func TestCompanionSupplyJournal(t *testing.T) {
	f := fresh(t)
	f.Studies = map[string]heroStudy{}
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.setCount("sage", 1)
	f.warp(f.place("farmer").point)
	id := memoryID("alden", 0)
	if !f.questAction("quest:accept:" + id) {
		t.Fatal("missing sage offer")
	}
	check := func(action string, ready bool) {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == id {
				if row.Action != action || row.Ready != ready || !ready && (row.Supply != "sage" || !strings.Contains(row.Objective, "×2")) || ready && row.Supply != "" {
					t.Fatalf("unexpected sage objective %+v", row)
				}
				return
			}
		}
		t.Fatal("missing sage quest")
	}
	var away fieldFrame
	f.questRows(&away)
	if !slices.ContainsFunc(away.Quests, func(row journalEntry) bool {
		return row.ID == id && row.Action == "use:barley_ford" && strings.Contains(row.Description, f.place("market").Name) && row.Supply == ""
	}) {
		t.Fatal("missing free sage route or shop alternative")
	}
	f.warp(f.place("market").point)
	price, stocked := f.ask(f.economy.Exchange.Markets["market"], "sage")
	if !stocked || price < 1 {
		t.Fatal("missing sage price")
	}
	for _, gold := range []int{0, 2*price - 1} {
		f.Gold = gold
		var poor fieldFrame
		f.questRows(&poor)
		if !slices.ContainsFunc(poor.Quests, func(row journalEntry) bool {
			return row.ID == id && row.Action == "use:barley_ford" && strings.Contains(row.Objective, "Moss Jellies") && row.Supply == "" && strings.Contains(row.Description, f.place("market").Name)
		}) {
			t.Fatalf("lost free sage route at market with %d gold", gold)
		}
	}
	f.Gold = 2 * price
	check("use:market", false)
	book := f.openBook()
	q := book[len(book)-1]
	f.commerce("buy:sage")
	if f.Gold != price || f.questDirections(q).To != "market" {
		t.Fatal("lost the last affordable sage purchase")
	}
	f.commerce("buy:sage")
	var frame fieldFrame
	f.questRows(&frame)
	found := false
	for _, row := range frame.Quests {
		if row.ID == id {
			found = row.Action == "use:well" && row.Progress == "0 / 1" && !row.Ready && row.Supply == "" && strings.Contains(row.Objective, q.Investigate)
		}
	}
	if !found {
		t.Fatal("missing well inspection")
	}
	reload := func() {
		t.Helper()
		path := filepath.Join(t.TempDir(), "investigation.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
	}
	reload()
	investigateMemory(t, f, q)
	reload()
	if f.questDirections(q).Description != q.Finding || f.investigationAt(q.To) != nil {
		t.Fatal("lost the finding on reload")
	}
	check("use:farmer", true)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:"+id) || f.count("sage") != 0 {
		t.Fatal("could not deliver sage")
	}
}

func TestRouteSupplyHandoff(t *testing.T) {
	book := fresh(t)
	pairs := 0
	for _, region := range book.wild.Regions {
		for i, step := range region.Steps {
			if step.Item == "" {
				continue
			}
			for _, q := range book.memories {
				if q.Item != step.Item {
					continue
				}
				pairs++
				t.Run(region.ID+"/"+q.ID, func(t *testing.T) {
					f := fresh(t)
					f.questItem("accepted:"+q.ID, 1)
					f.routeReply(region, "accept")
					f.Marks["route:"+region.ID] = i
					f.Marks["guardian:"+step.Guardian] = 1
					f.setCount(q.Item, q.Goal)
					f.recordRouteSupply(q.Item, step.Source)
					site := f.place(step.Site)
					f.warp(site.point)
					f.wildSite(site)
					card := f.conversation()
					if card == nil || !strings.Contains(card.Question, q.Name) || len(card.Replies) != 2 || f.count(q.Item) != q.Goal || f.wildStep(region) != i {
						t.Fatal("route did not protect quest supplies", card, f.count(q.Item), f.wildStep(region))
					}
					f.reply("reply:" + card.Dismiss)
					if f.conversation() != nil || f.count(q.Item) != q.Goal || f.wildStep(region) != i {
						t.Fatal("declining changed the route")
					}
					f.wildSite(site)
					confirm := "reply:" + card.Replies[1].ID
					f.setCount(q.Item, q.Goal+1)
					f.reply(confirm)
					if f.wildStep(region) != i || f.count(q.Item) != q.Goal+1 {
						t.Fatal("stale review consumed supplies")
					}
					f.setCount(q.Item, q.Goal)
					f.wildSite(site)
					f.reply(confirm)
					f.reply(confirm)
					if f.wildStep(region) != i+1 || f.count(q.Item) != q.Goal-1 {
						t.Fatal("confirmed handoff failed")
					}
					f.Marks["route:"+region.ID] = i
					f.setCount(q.Item, q.Goal+1)
					f.recordRouteSupply(q.Item, step.Source)
					f.wildSite(site)
					if f.wildStep(region) != i+1 || f.count(q.Item) != q.Goal || f.conversation() != nil {
						t.Fatal("spare supply blocked")
					}
				})
			}
		}
	}
	if pairs != 8 {
		t.Fatal("unexpected route conflicts", pairs)
	}
}

func TestCompanionRouteHandoff(t *testing.T) {
	book := fresh(t)
	pairs := 0
	for _, region := range book.wild.Regions {
		for _, step := range region.Steps {
			if step.Item == "" {
				continue
			}
			for _, q := range book.memories {
				if q.Item != step.Item {
					continue
				}
				pairs++
				t.Run(region.ID+"/"+q.ID, func(t *testing.T) {
					f := fresh(t)
					f.unlock(q.Companion)
					f.swap(q.Companion)
					f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
					if q.ID == memoryID(q.Companion, 1) {
						f.questItem("pledge:"+q.Companion+":1", 1)
					}
					if q.After != "" {
						f.questItem("done:"+memoryID(q.Companion, 0), 1)
						if q.After != "opening" {
							f.questItem("done:"+q.After, 1)
						}
					}
					f.warp(f.place(q.NPC).point)
					if !f.questAction("quest:accept:"+q.ID) || !f.routeReply(region, "accept") {
						t.Fatal("missing quest offer")
					}
					f.setCount(q.Item, q.Goal)
					f.recordRouteSupply(q.Item, step.Source)
					if q.Investigate != "" {
						investigateMemory(t, f, q)
						f.warp(f.place(q.NPC).point)
					}
					if !f.openQuestTopic(q.ID) {
						t.Fatal("missing handoff")
					}
					card := f.hostCard()
					raw := "complete:" + q.ID
					expected := []string{raw}
					if q.Keepsake != nil {
						expected = nil
						for _, choice := range card.Errand.Choices {
							expected = append(expected, raw+":"+choice.ID)
						}
					}
					if len(expected) == 0 || len(card.Replies) != len(expected) || !strings.Contains(card.Question, region.Title) {
						t.Fatal("missing route warning", card.Question, card.Replies)
					}
					for i, reply := range card.Replies {
						if !strings.HasPrefix(reply.ID, expected[i]+":review:") {
							t.Fatal("unprotected reply", reply.ID)
						}
					}
					confirm := "reply:" + card.Replies[0].ID
					gold := f.Gold
					f.reply("reply:" + expected[0])
					if f.questAction("quest:"+q.ID) || f.done(q.ID) || f.Gold != gold || f.count(q.Item) != q.Goal || !f.hasRouteSupply(step) {
						t.Fatal("unreviewed handoff")
					}
					f.setCount(q.Item, q.Goal+1)
					if spare := f.hostCard(); len(spare.Replies) != len(expected) || spare.Replies[0].ID != expected[0] || strings.Contains(spare.Question, region.Title) {
						t.Fatal("spare supply still blocked", spare.Question)
					}
					f.hostReply(card, confirm)
					if f.done(q.ID) || f.Gold != gold || f.count(q.Item) != q.Goal+1 {
						t.Fatal("stale handoff accepted")
					}
					f.setCount(q.Item, q.Goal)
					f.reply(confirm)
					if !f.done(q.ID) || f.Gold != gold+q.Gold || f.count(q.Item) != 0 || f.Marks[step.supplyKey()] != supplyRequested || !f.hostCard().Solved {
						t.Fatal("confirmed handoff failed", f.Progress.Message)
					}
					if strings.Contains(f.hostCard().Question, region.Title) {
						t.Fatal("completed handoff still warns about spending supplies")
					}
					f.reply(confirm)
					if f.Gold != gold+q.Gold {
						t.Fatal("duplicate payout")
					}
				})
			}
		}
	}
	if pairs != 8 {
		t.Fatal("unexpected number of competing delivery quests", pairs)
	}
}

func bagSupplyFixture(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing patch order")
	}
	f.warp(f.place("bench").point)
	tier := f.economy.Storage.Tiers[0]
	f.Studies = map[string]heroStudy{f.Lineup[f.Leader]: {Primaries: []string{tier.Profession}}}
	for id, n := range tier.Needs {
		f.setCount(id, n)
	}
	return f
}

func TestBagSupplyReview(t *testing.T) {
	for _, dest := range []string{companyBag, "alden"} {
		t.Run(dest, func(t *testing.T) {
			f := bagSupplyFixture(t)
			quote := func() *bagOffer {
				t.Helper()
				offer := pulse(f, fieldCommand{Fitting: "alden"}).Storage.Packs[dest].Next
				if offer == nil || !offer.CanMake {
					t.Fatal("missing upgrade", offer)
				}
				return offer
			}
			offer := quote()
			if offer.Review == "" || !strings.Contains(offer.Warning, "Cloth for the ferryman") {
				t.Fatal("missing quest warning", offer)
			}
			cmd := "bag:craft:" + dest + ":" + offer.ID
			f.commerce(cmd)
			if f.count("flax") != 3 || f.BagTiers[dest] != 0 || f.Progress.Message != offer.Warning {
				t.Fatal("spent without review", f.Progress.Message)
			}
			f.setCount("flax", 4)
			f.commerce(cmd + offer.Review)
			if f.count("flax") != 4 || f.BagTiers[dest] != 0 {
				t.Fatal("stale review spent supplies")
			}
			current := quote()
			f.setCount("flax", 5)
			if safe := quote(); safe.Review != "" || safe.Warning != "" {
				t.Fatal("warned with enough supplies", safe)
			}
			f.commerce(cmd + current.Review)
			if f.count("flax") != 5 || f.BagTiers[dest] != 0 {
				t.Fatal("expired review spent supplies")
			}
			if dest == companyBag {
				f.commerce(cmd)
				if f.count("flax") != 2 || f.BagTiers[dest] != 1 {
					t.Fatal("safe upgrade failed")
				}
			} else {
				f.setCount("flax", 4)
				f.commerce(cmd + quote().Review)
				if f.count("flax") != 1 || f.BagTiers[dest] != 1 {
					t.Fatal("reviewed upgrade failed")
				}
			}
		})
	}
}

func TestPatchSupplyReview(t *testing.T) {
	for _, companion := range []string{"kest", "vara"} {
		t.Run(companion, func(t *testing.T) {
			f := fresh(t)
			f.warp(f.place("farmer").point)
			if !f.questAction("quest:accept:cloth") {
				t.Fatal("missing patch order")
			}
			q := f.memories[slices.IndexFunc(f.memories, func(q questDef) bool { return q.Companion == companion && q.Item == "flax" })]
			f.setCount("flax", q.Goal)
			f.warp(f.place("bench").point)
			quote := func() *guildLot {
				t.Helper()
				var v fieldFrame
				f.economyFrame(&v)
				if len(v.Recipes) == 0 || v.Recipes[0].ID != "quest_cloth" || !v.Recipes[0].CanMake {
					t.Fatal("missing patch")
				}
				return v.Recipes[0].BatchReview
			}
			if quote() != nil {
				t.Fatal("patch counted its own materials")
			}
			f.questItem("accepted:"+q.ID, 1)
			offer := quote()
			if offer == nil || !strings.Contains(offer.Detail, q.Name) {
				t.Fatal("missing warning", offer)
			}
			f.commerce("make:quest_cloth")
			if f.count("flax") != q.Goal || f.Marks["delivery:cloth"] != 0 {
				t.Fatal("spent flax without review")
			}
			f.setCount("flax", q.Goal+2)
			f.commerce(offer.Command)
			if f.count("flax") != q.Goal+2 || quote() != nil {
				t.Fatal("stale patch offer")
			}
			f.setCount("flax", q.Goal)
			f.commerce(offer.Command)
			f.commerce(offer.Command)
			if f.count("flax") != q.Goal-2 || f.Marks["delivery:cloth"] != 2 {
				t.Fatal("expected one patch", f.Progress.Message)
			}
		})
	}
}

func TestSiteScanIngredients(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:brew") {
		t.Fatal("missing active order")
	}
	expected := f.ingredientClaims()
	if len(expected) == 0 {
		t.Fatal("order reserves nothing")
	}
	regional := f.regionalBook()
	f.siteScan = f.beginSiteScan(regional)
	for range 2 {
		if got := f.ingredientClaims(); !reflect.DeepEqual(got, expected) {
			t.Fatal("site scan lost reservation", got, expected)
		}
	}
	probe := *f
	probe.Marks = map[string]int{}
	if got := probe.ingredientClaims(); reflect.DeepEqual(got, expected) {
		t.Fatal("preview reused the party's reservations")
	}
	f.siteScan = nil
	f.frame(false)
	f.questItem("done:brew", 1)
	if got := f.ingredientClaims(); reflect.DeepEqual(got, expected) {
		t.Fatal("kept reservations after the frame")
	}
}
