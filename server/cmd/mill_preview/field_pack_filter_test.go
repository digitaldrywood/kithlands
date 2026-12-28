package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestStoragePackFilterSlots(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for _, rule := range []string{"manual", "armor", "hands", "jewelry", "any"} {
		f.commerce("bag:filter:alden:" + rule)
		if got := f.frame(false).Storage.Packs["alden"].Filter; got != rule {
			t.Fatalf("filter = %q, want %q", got, rule)
		}
		for _, slot := range f.economy.GearSlots {
			g := f.classPiece(f.hero("alden"), slot.ID)
			g.Minimum = 1 // Isolate category from wear level.
			category := "jewelry"
			switch {
			case slot.Armor:
				category = "armor" // Gloves are armor, not hand-held items.
			case slot.ID == "main_hand" || slot.ID == "off_hand":
				category = "hands"
			}
			want := ""
			if rule == "any" || rule == category {
				want = "alden"
			}
			if got := f.sparePack(g); got != want {
				t.Errorf("%s filter, %s slot: recipient %q, want %q", rule, slot.ID, got, want)
			}
		}
	}
}

func TestStoragePackFilterSave(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("camp").point)
	if got := f.frame(false).Storage.Packs["alden"].Filter; got != "any" {
		t.Fatal("missing default for unconfigured pack", got)
	}
	f.commerce("bag:filter:brin:manual") // Not recruited yet.
	f.unlock("brin")
	if got := f.frame(false).Storage.Packs["brin"].Filter; got != "any" {
		t.Fatal("accepted rule for locked hero", got)
	}
	f.commerce("bag:filter:brin:manual")
	f.commerce("bag:filter:alden:armor")
	f.commerce("bag:filter:alden:armor")
	for _, invalid := range []string{"alden", "alden:", "alden:other", "alden:any:extra", "company:armor", ":armor", "unknown:armor"} {
		f.commerce("bag:filter:" + invalid)
		if len(f.PackFilters) != 2 || f.PackFilters["alden"] != "armor" || f.PackFilters["brin"] != "manual" {
			t.Fatalf("malformed filter %q changed rules: %v", invalid, f.PackFilters)
		}
	}
	path := filepath.Join(t.TempDir(), "filters.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.frame(false).Storage.Filters) != 0 {
		t.Fatal("streaming filter menu outside fitting panel")
	}
	fitting := pulse(loaded, fieldCommand{Fitting: "brin"}).Storage
	if len(fitting.Filters) != len(loaded.economy.Storage.Filters) {
		t.Fatal("incomplete filter menu", fitting.Filters)
	}
	for i, rule := range loaded.economy.Storage.Filters {
		if fitting.Filters[i] != rule.packFilterChoice {
			t.Fatalf("wrong filter choice at %d: %v", i, fitting.Filters[i])
		}
	}
	packs := fitting.Packs
	if packs["alden"].Filter != "armor" || packs["brin"].Filter != "manual" || packs[companyBag].Filter != "" || loaded.RouteLoot {
		t.Fatal("personal preferences changed across save", packs)
	}
	loaded.commerce("bag:filter:alden:any")
	packs = loaded.frame(false).Storage.Packs
	if packs["alden"].Filter != "any" || packs["brin"].Filter != "manual" {
		t.Fatal("reset changed the reserve pack", packs)
	}
}

func TestStoragePackFilterAutomation(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.commerce("bag:route:on")
	f.commerce("bag:filter:alden:hands")
	f.rollGear("weirguard_head", 1)
	f.rollGear("stonecut", 1)
	if f.Equipment[0].PackID != "" || f.Equipment[1].PackID != "alden" {
		t.Fatal("new loot ignored hand slot filter")
	}
	f.commerce("bag:sort")
	if f.Equipment[0].PackID != "" || f.Progress.Message != f.hero("alden").Name+"’s pack filter kept gear in the company bag." {
		t.Fatal("auto-pack ignored hand slot filter or missing explanation", f.Progress.Message)
	}
	f.commerce("bag:filter:alden:armor")
	f.commerce("bag:sort")
	if f.Equipment[0].PackID != "alden" || f.Equipment[1].PackID != "alden" {
		t.Fatal("expected helmet to join existing gear without displacing it")
	}
	f.commerce("bag:filter:alden:manual")
	f.deliverCommission("alden", f.heroPrize("alden", "weirguard_feet"))
	if g := f.Equipment[2]; g.PackID != "" || !g.Locked {
		t.Fatal("manual pack should leave the commission locked in the company bag")
	}
}

func TestStoragePackFilterOverflowAndManualMoves(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("camp").point)
	f.commerce("bag:filter:alden:manual")
	for range f.economy.Storage.Company + 1 {
		f.rollGear("weirguard_head", 1)
	}
	f.commerce("bag:sort")
	packs := f.frame(false).Storage.Packs
	if packs["alden"].Used != 0 || packs[companyBag].Used != packs[companyBag].Capacity+1 {
		t.Fatal("manual pack took overflow or loot was lost", packs)
	}
	id := f.Equipment[0].ID
	f.commerce("pack:alden:" + id)
	if f.Equipment[0].PackID != "alden" {
		t.Fatal("filter blocked manual packing", f.Progress.Message)
	}
	f.warp(f.place("inn").point)
	f.commerce("vault:deposit:" + id + ":alden")
	f.commerce("vault:withdraw:" + id + ":alden")
	if g := f.Equipment[len(f.Equipment)-1]; g.ID != id || g.PackID != "alden" || len(f.Vault) != 0 {
		t.Fatal("filter blocked explicit withdrawal", f.Progress.Message)
	}
}

func TestStorageCampSpecialist(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.unlock("brin") // Another tank stays in reserve.
	f.warp(f.place("camp").point)
	f.commerce("bag:filter:brin:armor")
	for i := range 3 {
		f.rollGear("weirguard_head", 1)
		f.Equipment[i].Value = 3 - i
	}
	f.commerce("bag:sort")
	for i, want := range []string{"brin", "alden", ""} {
		if got := f.Equipment[i].PackID; got != want {
			t.Fatalf("helmet %d went to %q, want %q", i, got, want)
		}
	}
	f.commerce("bag:filter:alden:armor")
	f.rollGear("weirguard_feet", 1)
	f.commerce("bag:sort")
	if f.Equipment[3].PackID != "alden" {
		t.Fatal("active specialist should win ties")
	}
}

func TestStorageReservePrivacy(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.unlock("brin")
	f.commerce("bag:filter:alden:manual")
	f.commerce("bag:route:on")
	f.warp(f.place("camp").point)
	f.rollGear("weirguard_feet", 1)
	for _, filter := range []string{"any", "manual", "jewelry"} {
		f.commerce("bag:filter:brin:" + filter)
		f.commerce("bag:sort")
		if f.Equipment[0].PackID != "" {
			t.Fatal("used reserve pack with filter", filter)
		}
	}
	f.commerce("bag:filter:brin:armor")
	f.rollGear("weirguard_head", 1)
	f.warp(f.place("farm").point)
	f.commerce("bag:sort")
	if f.Equipment[0].PackID != "" || f.Equipment[1].PackID != "" {
		t.Fatal("automatic pickup or remote sort reached the reserve")
	}
	f.warp(f.place("camp").point)
	f.commerce("bag:sort")
	if f.Equipment[0].PackID != "brin" || f.Equipment[1].PackID != "brin" {
		t.Fatal("camp sort missed reserved armor slots")
	}
}

func TestStorageAutoPackLeavesRoomForRestrictedSpares(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.unlock("brin")
	f.warp(f.place("camp").point)
	f.commerce("bag:filter:brin:armor")
	for _, slot := range []string{"hands", "body", "waist", "feet", "head", "feet"} {
		g := f.classPiece(f.hero("alden"), slot)
		g.Minimum, g.Level = 1, 1
		f.Equipment = append(f.Equipment, g)
	}
	// Brin has one space left. Alden already carries spare boots.
	for i, id := range []string{"brin", "brin", "brin", "alden"} {
		f.Equipment[i].PackID = id
	}
	f.Equipment[4].Value, f.Equipment[5].Value = 20, 10
	for range 2 {
		f.commerce("bag:sort")
		for i, want := range []string{"brin", "brin", "brin", "alden", "alden", "brin"} {
			if got := f.Equipment[i].PackID; got != want {
				t.Fatalf("piece %d (%s) went to %q, want %q", i, f.Equipment[i].Slot, got, want)
			}
		}
	}
}

func TestStorageCommissionAboveWearLevel(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[11]
	piece := f.heroPrize("alden", "weirguard_feet")
	pack, _ := f.commissionDestination("alden", piece)
	f.deliverCommission("alden", piece)
	g := f.Equipment[len(f.Equipment)-1]
	if g.Minimum <= f.heroLevel("alden") {
		t.Fatal("fixture needs higher tier boots", g.Minimum)
	}
	if pack != "" || g.PackID != "" || !g.Locked {
		t.Fatalf("tier %d boots for level %d hero: preview %q, pack %q, locked %t", g.Minimum, f.heroLevel("alden"), pack, g.PackID, g.Locked)
	}
}

func TestStoragePackMatchingCycle(t *testing.T) {
	gear := []fieldItem{{Slot: "hands"}, {Slot: "feet"}, {Slot: "head"}, {Slot: "head"}}
	fits := map[int][]string{0: {"a", "b"}, 1: {"a", "c"}, 2: {"a", "b"}, 3: {"a"}}
	// A starts with gloves and boots, B with a helmet. Moving gloves
	// to B would send B's helmet back to A alongside the last helmet.
	// Moving boots directly to C leaves A room for exactly one helmet.
	plan := matchSpares(gear, []int{0, 1, 2, 3}, fits, map[string]int{"a": 2, "b": 1, "c": 1})
	if len(plan) != 4 || plan[1] != "c" || plan[2] != "b" || plan[3] != "a" || plan[0] != "a" {
		t.Fatal("expected one helmet per pack", plan)
	}
}

// Compare the planner with every legal assignment for four loose pieces,
// three packs, and all 2^12 combinations of eligibility. The first two
// pieces compete for one slot. Earlier pieces win ties at equal volume.
func TestStoragePackMatchingExhaustive(t *testing.T) {
	gear := []fieldItem{{Slot: "head"}, {Slot: "head"}, {Slot: "hands"}, {Slot: "feet"}}
	order := []int{0, 1, 2, 3}
	packs := []string{"a", "b", "c"}
	space := map[string]int{"a": 2, "b": 1, "c": 1}
	for mask := 0; mask < 1<<12; mask++ {
		fits := map[int][]string{}
		for i := range gear {
			for j, id := range packs {
				if mask&(1<<(3*i+j)) != 0 {
					fits[i] = append(fits[i], id)
				}
			}
		}
		plan := matchSpares(gear, order, fits, space)
		used := map[string]int{}
		var best, actual int
		var enumerate func(int, int)
		enumerate = func(i, score int) {
			if i == len(gear) {
				best = max(best, score)
				return
			}
			enumerate(i+1, score)
			for _, id := range fits[i] {
				if used[id] >= space[id] {
					continue
				}
				used[id]++
				// A repeated head slot is illegal even in a two-space pack.
				if i != 1 || used[id] == 1 {
					enumerate(i+1, score+16+(8>>i))
				}
				used[id]--
			}
		}
		enumerate(0, 0)
		for i, id := range plan {
			used[id]++
			if !slices.Contains(fits[i], id) || used[id] > space[id] || (i == 1 && plan[0] == id) {
				t.Fatalf("illegal assignment %v for %v", plan, fits)
			}
			actual += 16 + (8 >> i)
		}
		if actual != best {
			t.Fatalf("score %d, want %d for %v with %v", actual, best, plan, fits)
		}
	}
}
