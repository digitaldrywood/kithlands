package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestWatchChestRoutes(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hermit").point)
	const track = "chest:track:crown"
	f.journalAction(track)
	if f.Marks["chest-route:crown"] != 0 || !f.questAction("quest:accept:cache") {
		t.Fatal("invalid offer tracking")
	}
	check := func(action string, count int) []fieldOption {
		t.Helper()
		for _, row := range f.frame(false).Quests {
			if row.ID == "cache" {
				if row.Action != "use:"+action || len(row.RouteChoices) != count || count > 0 && !strings.HasPrefix(row.Objective, "Check "+f.place(action).Name) {
					t.Fatal(row.Action, row.RouteChoices)
				}
				for _, id := range []string{"abbey", "cache", "altar", "crown", "strongbox", "reliquary"} {
					if slices.Contains(row.ManualSites, id) != (count > 0 && f.Refill[id] == 0) {
						t.Fatal("wrong manual approach for", id, row.ManualSites)
					}
				}
				return row.RouteChoices
			}
		}
		t.Fatal("missing watch quest")
		return nil
	}
	choices := check("abbey", 4)
	if choices[0].ID != "" || !strings.Contains(choices[0].Label, "Lv 3 Moss Jelly") || choices[2].ID != track || !strings.Contains(choices[2].Label, "Lv 5 Gate Guard") || !strings.Contains(choices[3].Label, "Lv 6") {
		t.Fatal(choices)
	}
	at := f.anchor()
	v := pulse(f, fieldCommand{Action: track})
	if f.anchor() != at || len(v.Path) != 0 || f.pending != "" || f.Pinned != "cache" || f.Refill["crown"] != 0 {
		t.Fatal("tracking moved the party or opened the chest", v.Message)
	}
	f = reloadOrders(t, f)
	f.journalAction("chest:track:strongbox")
	if check("crown", 4)[2].ID != "" {
		t.Fatal("wrong route after reload")
	}
	for i, id := range []string{"crown", "abbey", "cache"} {
		site := f.place(id)
		f.warp(site.point)
		if !f.useFacility(site, "") {
			t.Fatal(id)
		}
		f.journalAction(track)
		check([]string{"abbey", "cache", "hermit"}[i], []int{3, 2, 0}[i])
	}
	if f.Marks["chest-route:crown"] != 0 {
		t.Fatal("stale tracking after finding all three seals")
	}
}

func TestWatchPayout(t *testing.T) {
	for _, gearSite := range []string{"abbey", "crown", "cache", "altar"} {
		t.Run(gearSite, func(t *testing.T) {
			f := fresh(t)
			selectEquipmentSeed(t, f, gearSite)
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:accept:cache") {
				t.Fatal("missing watch offer")
			}
			gold, serial, opening := f.Gold, f.Serial, f.OpeningRolls
			for _, id := range []string{"crown", "abbey", "cache"} {
				site := f.place(id)
				f.warp(site.point)
				for i := range f.Foes {
					f.Foes[i].HP, f.Foes[i].Respawn = 0, 600
				}
				v := pulse(f, fieldCommand{Action: "use:" + id})
				checkChestEvent(t, v, site, "0")
				if id != gearSite {
					item := map[string]string{"crown": "Iron ore", "abbey": "Wild sage", "cache": "Coppercap"}[id]
					if !slices.Equal(v.LootReceipt, []string{"+6 gold", item + " ×2"}) || v.LastLootGear != "" {
						t.Fatal("unexpected supplies", id, v.LootReceipt, v.LastLootGear)
					}
				} else if v.LastLootGear == "" || len(v.LootReceipt) != 2 || v.LootReceipt[0] != "+18 gold" {
					t.Fatal("missing equipment receipt", id, v.LootReceipt)
				}
				f = reloadOrders(t, f)
				if f.useFacility(site, "") || !slices.Equal(f.LastLoot, v.LootReceipt) || f.LastLootGear != v.LastLootGear {
					t.Fatal("changed receipt or repeated reward on reload", id)
				}
			}
			pieces, coins := 1, 63
			if gearSite != "altar" {
				pieces, coins = 2, 75
				opening++
			}
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:cache") || f.questAction("quest:cache") || f.Gold != gold+coins || f.Serial != serial+pieces || f.OpeningRolls != opening || len(f.Equipment) != pieces {
				t.Fatalf("wrong total for seed %d: %d gold, %d items, %d opening rolls", f.Seed, f.Gold-gold, len(f.Equipment), f.OpeningRolls)
			}
			helm := f.Equipment[pieces-1]
			if helm.Slot != "head" || helm.Rarity != "rare" || f.PaidQuests["cache"].GearID != helm.ID {
				t.Fatal("wrong reward", helm)
			}
			t.Logf("seed %d, %d pieces, %d gold", f.Seed, pieces, coins)
		})
	}
}

func TestWatchSealLeads(t *testing.T) {
	for _, id := range []string{"abbey", "cache", "altar", "crown", "strongbox", "reliquary"} {
		t.Run(id, func(t *testing.T) {
			f := marchingTrio(t)
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:accept:cache") {
				t.Fatal("missing watch offer")
			}
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == "cache" {
					q = entry
				}
			}
			if _, _, clue := f.chestChoices(q); clue != nil {
				t.Fatal("unearned lead")
			}
			site := f.place(id)
			f.warp(site.point)
			if !f.useFacility(site, "") {
				t.Fatal("missing seal")
			}
			f = reloadOrders(t, f)
			seal := q.Seals[id]
			target, _, clue := f.chestChoices(q)
			if target.ID != seal.Next || clue == nil || clue.Finding != seal.Hint || !strings.Contains(clue.Source, target.Name) {
				t.Fatal(target.ID, clue)
			}
			if id == "cache" {
				pos := f.anchor()
				v := pulse(f, fieldCommand{Action: "chest:track:crown"})
				f = reloadOrders(t, f)
				override, _, note := f.chestChoices(q)
				if override.ID != "crown" || note == nil || *note != *clue || len(v.Path) != 0 || f.anchor() != pos || f.progress(q) != 1 {
					t.Fatal("manual route lost the clue, moved or earned progress")
				}
			}
			f.warp(target.point)
			if !f.useFacility(target, "") {
				t.Fatal("missing next seal")
			}
			next, _, second := f.chestChoices(q)
			if id == "abbey" && (next.ID != "altar" || second == nil || second.Finding != q.Seals["cache"].Hint) {
				t.Fatal("missing second lead", next.ID, second)
			}
			if next.ID == id || next.ID == target.ID {
				t.Fatal("sent back to inspected chest")
			}
		})
	}
}

func TestWatchChestOfferMigration(t *testing.T) {
	for _, tc := range []struct {
		name         string
		count, known int
	}{
		{"counter only", 3, 0},
		{"partial locations", 3, 1},
		{"complete locations", 3, 3},
		{"unfinished with locations", 2, 2},
		{"unfinished mixed", 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == "cache" {
					q = entry
					break
				}
			}
			if len(q.Chests) < 4 || q.Goal != 3 {
				t.Fatal("missing watch quest")
			}
			f.ExplicitOffers = false
			f.questItem(q.Event, tc.count)
			for _, id := range q.Chests[:tc.known] {
				f.Refill[id] = 1
			}
			f = reloadOrders(t, f)
			later := q.Chests[tc.known]
			if !f.useFacility(f.place(later), later) {
				t.Fatal("could not open a new chest before accepting")
			}
			f = reloadOrders(t, f)
			f.warp(f.place(q.NPC).point)
			if f.hostStatus(q) != "offer" || f.questAction("quest:"+q.ID) || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("old credit must still require accepting Tor’s offer")
			}
			f = reloadOrders(t, f)
			if got := f.progress(q); got != tc.count {
				t.Fatalf("kept %d of %d previous openings", got, tc.count)
			}
			for _, id := range q.Chests[:tc.known] {
				if _, ok := f.siteAction(f.place(id)); ok {
					t.Fatal("already credited location offered again", id)
				}
			}
			if _, available := f.siteAction(f.place(later)); available != (tc.count < q.Goal) {
				t.Fatal("unexpected inspection after accepting the watch quest", later)
			}
			if tc.count < q.Goal {
				site := f.place(later)
				f.warp(site.point)
				gold, serial := f.Gold, f.Serial
				pulse(f, fieldCommand{Action: "use:" + later})
				if f.Gold != gold || f.Serial != serial || f.progress(q) != q.Goal {
					t.Fatal("inspecting a more recent opening should award credit without new loot")
				}
			}
			f = reloadOrders(t, f)
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			if f.hostStatus(q) != "ready" || !f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold {
				t.Fatal("missing watch reward")
			}
			f = reloadOrders(t, f)
			if !f.done(q.ID) || f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold {
				t.Fatal("watch reward changed on reload")
			}
		})
	}
}

func TestWatchChestInspections(t *testing.T) {
	for _, tc := range []struct {
		name           string
		offset, opened int
		legacy         bool
	}{
		{"mixed", 1, 1, false},
		{"three opened", 0, 3, false},
		{"all opened", 0, 6, false},
		{"previously accepted", 0, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == "cache" {
					q = entry
					break
				}
			}
			if len(q.Chests) != 6 || q.Goal != 3 {
				t.Fatal("expected six watch chests and three required sites")
			}
			openedSites := q.Chests[tc.offset : tc.offset+tc.opened]
			for _, id := range openedSites {
				if !f.useFacility(f.place(id), id) || f.Refill[id] != 1 {
					t.Fatal("missing initial chest loot", id)
				}
			}
			f.warp(f.place(q.NPC).point)
			start := 0
			if tc.legacy {
				f.questItem("accepted:"+q.ID, 1)
				start = tc.opened
			} else if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing quest offer")
			}
			check := func(want int) {
				t.Helper()
				if got := f.progress(q); got != want || f.done(q.ID) || (f.hostStatus(q) == "ready") != (want == q.Goal) {
					t.Fatalf("expected %d distinct sites, got %d (%s)", want, got, f.hostStatus(q))
				}
			}
			check(start)
			f = reloadOrders(t, f)
			check(start)
			if !tc.legacy {
				at := f.anchor()
				v := pulse(f, fieldCommand{Action: "use:" + openedSites[0]})
				if f.anchor() != at || len(v.Path) != 0 || f.pending != "" {
					t.Fatal("remote inspection started travel")
				}
				check(0)
			}
			for i := start; i < q.Goal; i++ {
				id := q.Chests[i]
				if i == 2 && !tc.legacy {
					f.journalAction("chest:track:" + id)
				}
				site := f.place(id)
				var frame fieldFrame
				f.questFrame(&frame)
				next := ""
				for _, row := range frame.Quests {
					if row.ID == q.ID {
						next = row.Action
					}
				}
				if next != "use:"+id {
					t.Fatalf("journal pointed to %q instead of %s", next, id)
				}
				approach := site.point.add(point{Z: 1.1})
				f.warp(approach)
				if !f.near(site) {
					t.Fatal("bad approach", id)
				}
				for j := range f.Foes {
					enemy := &f.Foes[j]
					if enemy.point.dist(site.point) < 12 {
						enemy.HP, enemy.Respawn = 0, 600
					}
				}
				verb := "Open"
				loot := 1
				if i >= tc.offset && i < tc.offset+tc.opened {
					verb, loot = "Inspect", 0
				}
				if opt, ok := f.siteAction(site); !ok || !strings.HasPrefix(opt.Label, verb) {
					t.Fatalf("expected %s for %s, got %+v", verb, id, opt)
				}
				before := pulse(f, fieldCommand{})
				if slices.Contains(before.OpenChests, id) != (verb == "Inspect") || !slices.Contains(before.Available, id) {
					t.Fatal("wrong lid before interaction", id, before.OpenChests)
				}
				gold, serial, gear, opened := f.Gold, f.Serial, len(f.Equipment), f.Marks["chest"]
				goods := maps.Clone(f.Goods)
				coins, pieces := 18*loot, loot
				if supply, ok := f.watchSupply(id); ok && loot != 0 {
					coins, pieces = supply.Gold, 0
					if goods == nil {
						goods = map[string]int{}
					}
					goods[supply.Item] += supply.Amount
				}
				for attempt := range 2 {
					v := pulse(f, fieldCommand{Action: "use:" + id})
					check(i + 1)
					if slices.Contains(v.OpenChests, id) || slices.Contains(v.Available, id) {
						t.Fatal("credited chest still active", id)
					}
					if f.anchor() != approach || len(v.Path) != 0 {
						t.Fatal("moved to check chest", id)
					}
					if f.Refill[id] != 1 || f.Gold != gold+coins || f.Serial != serial+pieces || len(f.Equipment) != gear+pieces || f.Marks["chest"] != opened+loot || !maps.Equal(f.Goods, goods) {
						t.Fatalf("%s attempt %d changed chest loot incorrectly: %s", id, attempt, v.Message)
					}
					if _, ok := f.siteAction(site); ok {
						t.Fatal("credited chest can still be inspected", id)
					}
					if attempt == 0 {
						f = reloadOrders(t, f)
						check(i + 1)
					}
				}
			}
			for _, id := range openedSites {
				if _, ok := f.siteAction(f.place(id)); ok {
					t.Fatal("unneeded inspection", id)
				}
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("expected exactly one watch quest reward")
			}
			for _, id := range openedSites {
				if _, ok := f.siteAction(f.place(id)); ok {
					t.Fatal("inspection remained available after turn-in", id)
				}
			}
		})
	}
}
