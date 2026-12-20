package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEveryCareerCanFillEverySlot(t *testing.T) {
	f := fresh(t)
	if len(f.economy.GearSlots) != 15 {
		t.Fatal("missing slots")
	}
	for _, h := range f.heroes {
		for _, slot := range f.economy.GearSlots {
			if !slices.ContainsFunc(f.economy.Equipment, func(item fieldItem) bool {
				return item.Slot == slot.ID && f.proficiency(h, item) == "" && slices.ContainsFunc(f.economy.Recipes, func(recipe fieldRecipe) bool { return recipe.Output == item.ID })
			}) {
				t.Errorf("%s lacks a craftable %s", h.Title, slot.Name)
			}
		}
	}
}

func TestEquipmentOwnership(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.rollGear("weirguard_head", 1)
	first := f.Equipment[0].ID
	f.commerce("equip:" + first)
	if f.Equipment[0].OwnerID != "alden" {
		t.Fatal("missing owner")
	}
	f.swap("brin")
	if f.Equipment[0].Equipped || f.gearBonus("brin") != (gearStats{}) {
		t.Fatal("reserve stats leaked")
	}
	f.rollGear("crag_head", 1)
	f.commerce("equip:" + f.Equipment[1].ID)
	path := filepath.Join(t.TempDir(), "reserve.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.warp(g.place("market").point)
	g.commerce("sell:" + first)
	g.commerce("salvage:" + first)
	if len(g.Equipment) != 2 || g.Equipment[0].OwnerID != "alden" {
		t.Fatal("lost reserve equipment")
	}
	g.warp(g.rules.Spawn)
	g.swap("alden")
	if !g.Equipment[0].Equipped || g.Equipment[1].Equipped || g.Equipment[1].OwnerID != "brin" {
		t.Fatal("no loadout on return", g.Equipment)
	}
	g.commerce("equip:" + g.Equipment[1].ID)
	if g.Equipment[1].OwnerID != "" || !g.Equipment[0].Equipped {
		t.Fatal("reserve release affected active gear")
	}
}

func TestLegacyGearOwnership(t *testing.T) {
	f := fresh(t)
	f.rollGear("stonecut", 1)
	old := f.Equipment[0]
	old.OwnerID = ""
	old.SetName = ""
	old.TemplateID = ""
	old.Equipped = true
	f.Equipment[0] = old
	if err := f.restoreArmor(); err != nil {
		t.Fatal(err)
	}
	now := f.Equipment[0]
	if now.TemplateID != "stonecut" || now.OwnerID != "alden" || now.SetName != "Weirguard" || now.Power != old.Power || !now.Equipped {
		t.Fatal("bad migration", now)
	}
}

func TestSetThresholdsAndRings(t *testing.T) {
	f := fresh(t)
	for _, id := range []string{"weirguard_ring_1", "weirguard_ring_2"} {
		f.rollGear(id, 1)
		f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
	}
	g := f.gearBonus("alden")
	if g.Armor != f.Equipment[0].Armor+f.Equipment[1].Armor+1 {
		t.Fatal("two piece bonus", g)
	}
	v := f.frame(false)
	payload, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var decoded fieldFrame
	if err = json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.GearSlots) != 15 || !strings.Contains(decoded.Inventory[len(decoded.Inventory)-1].SetSummary, "2 worn") {
		t.Fatal("missing loadout information")
	}
	f.commerce("equip:" + f.Equipment[0].ID)
	if f.gearBonus("alden").Armor != f.Equipment[1].Armor {
		t.Fatal("stale ring bonus")
	}
}

func TestUpgradeQuestSupplies(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("smith").point)
	f.rollGear("stonecut", 1)
	gear := f.Equipment[0]
	f.Gold = 20
	f.setCount("iron", 4)
	f.setCount("filings", 2)
	f.questItem("accepted:bond_rook_1", 1)
	offer := func() *GearDetails {
		v := fieldFrame{}
		v.Station = "forge"
		return f.describeGear(gear, &v, nil, gearBills{})
	}
	command := "upgrade:" + gear.ID + ":0"
	before := offer()
	if before.UpgradeReview == "" || !strings.Contains(before.UpgradeHint, "The kiln wakes") {
		t.Fatal("missing delivery warning", before)
	}
	for _, action := range []string{"upgrade:" + gear.ID, command, command + before.UpgradeReview + ":old"} {
		f.commerce(action)
		if f.Gold != 20 || f.count("iron") != 4 || f.count("filings") != 2 || gear != f.Equipment[0] {
			t.Fatal("spent reserved ore", action)
		}
	}
	f.give("iron", 1)
	if offer().UpgradeReview != "" {
		t.Fatal("surplus should be usable")
	}
	f.commerce(command + before.UpgradeReview)
	if f.count("iron") != 5 {
		t.Fatal("accepted outdated review")
	}
	f.commerce(command)
	if f.count("iron") != 4 || f.Gold != 15 || f.Equipment[0].Upgrade != 1 {
		t.Fatal("could not spend surplus", f.Progress.Message)
	}
	f.rollGear("stonecut", 1)
	command = "upgrade:" + f.Equipment[1].ID + ":0"
	f.commerce(command + offer().UpgradeReview)
	if f.count("iron") != 3 || f.count("filings") != 0 || f.Gold != 10 || f.Equipment[1].Upgrade != 1 {
		t.Fatal("reviewed upgrade failed", f.Progress.Message)
	}
}

func TestPermanentTreatmentQuestSupplies(t *testing.T) {
	for action, supply := range map[string]string{"socket": "crystal", "enchant": "silver"} {
		t.Run(action, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			f.warp(f.place("smith").point)
			f.rollGear("stonecut", 1)
			g := f.Equipment[0]
			f.Gold = 100
			plan, _ := f.gearPlan(g, action, "forge")
			for id, amount := range plan.Needs {
				f.setCount(id, amount)
			}
			for _, q := range f.memories {
				if q.Item == supply {
					f.questItem("accepted:"+q.ID, 1)
					break
				}
			}
			v := fieldFrame{}
			v.Station = "forge"
			info := f.describeGear(g, &v, nil, gearBills{})
			review := info.SocketReview
			if action == "enchant" {
				review = info.EnchantReview
			}
			command := action + ":" + g.ID + ":forge"
			f.commerce(command)
			if review == "" || f.Equipment[0] != g || f.Gold != 100 || f.count(supply) == 0 {
				t.Fatal("failed to reserve", supply, info)
			}
			f.commerce(command + review)
			if f.Equipment[0] == g || f.Gold != 100-plan.Gold || f.count(supply) != 0 {
				t.Fatal("failed to confirm", supply, f.Progress.Message)
			}
		})
	}
}

func TestArtificeLifecycle(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.rollGear("stonecut", 1)
	gear := f.Equipment[0]
	f.Gold = 200
	f.commerce("upgrade:" + gear.ID)
	if f.Gold != 200 || f.Equipment[0] != gear {
		t.Fatal("remote upgrade")
	}
	f.warp(f.place("smith").point)
	f.commerce("socket:" + gear.ID)
	if f.Gold != 200 || f.Equipment[0] != gear {
		t.Fatal("missing supplies")
	}
	f.rollGear("weirguard_head", 3)
	scrap := f.Equipment[1].ID
	f.commerce("salvage:" + scrap)
	n := f.count("filings")
	if n < 2 || len(f.Equipment) != 1 {
		t.Fatal("bad salvage")
	}
	f.commerce("salvage:" + scrap)
	if n != f.count("filings") {
		t.Fatal("duplicate salvage")
	}
	for _, id := range []string{"iron", "silver", "crystal", "blossom", "sage", "amber", "filings", "fern"} {
		f.give(id, 10)
	}
	f.commerce("equip:" + gear.ID)
	for _, cmd := range []string{"upgrade", "upgrade", "upgrade", "socket", "enchant"} {
		before := f.Gold
		pulse(f, fieldCommand{Action: cmd + ":" + gear.ID})
		if f.Gold >= before {
			t.Fatal("did not improve", cmd, f.Progress.Message)
		}
	}
	after := f.Equipment[0]
	if after.Gem == "" || after.Enchant == "" || after.Upgrade != 3 || after.Power != gear.Power+5 || after.Armor != gear.Armor+4 || after.Mana != gear.Mana || f.Gold != 145 {
		t.Fatal("bad enhancement", gear, after, f.Gold)
	}
	for _, cmd := range []string{"upgrade", "socket", "enchant", "salvage"} {
		f.commerce(cmd + ":" + gear.ID)
	}
	if len(f.Equipment) != 1 || f.Equipment[0] != after || f.Gold != 145 {
		t.Fatal("duplicate or equipped destruction")
	}
	path := filepath.Join(t.TempDir(), "artifice.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.Equipment[0] != after {
		t.Fatal("lost enhanced item on reload")
	}
}

func TestWorkbenchAlternativesAndStaleOrder(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 200
	f.rollGear("stonecut", 1)
	initial := f.Equipment[0]
	hint, reason := f.quote(initial, "socket", "", false)
	if !strings.Contains(hint, "Starfall") || !strings.Contains(hint, "Honeyglass") || reason == "" {
		t.Fatal("cannot compare stations", hint, reason)
	}
	for _, site := range f.world.Sites {
		if site.Kind == "craft" {
			f.warp(site.point)
			break
		}
	}
	for _, mat := range []string{"amber", "filings", "blossom", "sage", "iron", "silver"} {
		f.give(mat, 10)
	}
	f.commerce("socket:" + initial.ID)
	f.commerce("enchant:" + initial.ID)
	if f.Equipment[0].Gem != "Honeyglass" || f.Equipment[0].Enchant != "Dewsong" || f.Equipment[0].Armor != initial.Armor+4 || f.Equipment[0].Mana != initial.Mana+1 {
		t.Fatal("wrong workbench choices", f.Equipment[0])
	}
	f.commerce("upgrade:" + initial.ID + ":0")
	f.commerce("upgrade:" + initial.ID + ":0")
	if f.Equipment[0].Upgrade != 1 || f.Gold != 175 || f.count("silver") != 10 {
		t.Fatal("stale enhancement went through")
	}
	path := filepath.Join(t.TempDir(), "workbench.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Equipment[0] != f.Equipment[0] {
		t.Fatal("bench treatments not restored")
	}
}

func TestGearBillsMatchIndividualQuotes(t *testing.T) {
	f := fresh(t)
	for _, station := range append([]string{""}, f.economy.Artifice.Stations...) {
		for _, combat := range []bool{false, true} {
			v := fieldFrame{}
			v.Combat, v.Station = combat, station
			bills := gearBills{}
			for n, base := range f.economy.Equipment {
				g := base
				g.Upgrade = n % (len(f.economy.Artifice.Upgrades) + 1)
				if n%3 == 0 {
					g.Gem = "filled"
				}
				if n%5 == 0 {
					g.Enchant = "filled"
				}
				if n%7 == 0 {
					g.PackID = "alden"
				}
				got := f.describeGear(g, &v, nil, bills)
				if want := f.describeGear(g, &v, nil, gearBills{}); *got != *want {
					t.Fatalf("shared bill changed %s at %s", g.ID, station)
				}
			}
		}
	}
}
