package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func reviewedGear(t *testing.T, f *fieldSession, id string) fieldItem {
	t.Helper()
	for _, g := range f.frame(false).Inventory {
		if g.ID == id {
			return g
		}
	}
	t.Fatalf("missing %s", id)
	return fieldItem{}
}
func TestGearDisposalReview(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Seed = 2048
	for range 5 {
		f.rollGear("stonecut", 0)
	}
	f.Equipment[1].Power = 100
	f.Equipment[1].Armor = 100
	f.Equipment[1].Mana = 100
	f.warp(f.place("market").point)
	before := f.Gold
	ids := f.surplus()
	id := ids[0]
	sale := reviewedGear(t, f, id).Lot
	if sale == nil {
		t.Fatal("no sale offer")
	}
	f.commerce("lock:" + id + ":1")
	path := filepath.Join(t.TempDir(), "locked.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f.warp(f.place("market").point)
	locked := reviewedGear(t, f, id)
	if locked.Lot != nil || !locked.Locked || locked.SalvageBlocked == "" || slices.Contains(f.surplus(), id) {
		t.Fatal("lock missing after reload")
	}
	for _, cmd := range []string{sale.Command, "sell:" + id, "surplus:" + strings.Join(ids, ","), "salvage:" + id} {
		f.commerce(cmd)
		if len(f.Equipment) != 5 || f.Gold != before {
			t.Fatal("bypassed lock", cmd)
		}
	}
	f.commerce("lock:" + id + ":0")
	f.warp(f.place("bench").point)
	f.Gold = 100
	f.give("iron", 3)
	f.give("filings", 4)
	f.commerce("upgrade:" + id + ":0")
	f.warp(f.place("market").point)
	changed := reviewedGear(t, f, id)
	if changed.Upgrade != 1 || changed.Lot == nil || changed.Lot.Command == sale.Command {
		t.Fatalf("bad quote %+v", changed)
	}
	f.commerce(sale.Command)
	f.commerce("salvage:" + id + ":0::")
	if len(f.Equipment) != 5 {
		t.Fatal("stale destruction")
	}
	before = f.Gold
	f.commerce(changed.Lot.Command)
	f.commerce(changed.Lot.Command)
	if len(f.Equipment) != 4 || f.Gold != before+changed.Value {
		t.Fatal("duplicate or missing sale")
	}
}
func TestGearRatingForecast(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Seed = 2048
	f.warp(f.place("bench").point)
	for _, base := range []string{"weirguard_head", "weirguard_ring_1", "weirguard_ring_2", "stonecut", "weirguard_feet", "weirguard_legs", "weirguard_shoulders", "weirguard_waist", "weirguard_hands"} {
		f.rollGear(base, 5)
		f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
	}
	f.Gold = 1000
	for _, a := range []string{"iron", "silver", "filings", "amber", "blossom", "crystal", "sage", "fern"} {
		f.give(a, 20)
	}
	id := f.Equipment[0].ID
	f.commerce("socket:" + id + ":forge")
	if f.Gold != 1000 {
		t.Fatal("stale station accepted")
	}
	for _, action := range []string{"upgrade", "upgrade", "upgrade", "socket", "enchant"} {
		g := reviewedGear(t, f, id)
		before := f.gearBonus(g.OwnerID)
		armor := f.frame(false).Party[0].Armor
		hint := map[string]string{"upgrade": g.UpgradeHint, "socket": g.SocketHint, "enchant": g.EnchantHint}[action]
		cmd := action + ":" + id
		if action != "upgrade" {
			cmd += ":craft"
		}
		gold := f.Gold
		f.commerce(cmd)
		if f.Gold >= gold {
			t.Fatal(f.Progress.Message)
		}
		after := f.gearBonus(g.OwnerID)
		if delta := after.Armor - before.Armor; delta > 0 && !strings.Contains(hint, protectionPreview(armor, delta)) {
			t.Fatalf("missing armor treatment forecast: %s", hint)
		}
		expected := "Net gain if worn · " + gearStats{after.Power - before.Power, after.Armor - before.Armor, after.Mana - before.Mana}.label()
		if before == after {
			expected = "No immediate gain"
		}
		t.Logf("%s · %s", action, expected)
		if !strings.Contains(hint, expected) {
			t.Fatalf("wrong forecast %q for %s", hint, expected)
		}
	}
	g := reviewedGear(t, f, id)
	for _, name := range []string{g.Affix, g.Gem, g.Enchant, "Rank 3"} {
		if name == "" || !strings.Contains(g.Modifiers, name) {
			t.Fatalf("missing %q in %q", name, g.Modifiers)
		}
	}
}

func TestGearRatingRemainder(t *testing.T) {
	for _, knee := range []int{3, 12, 15} {
		for raw := 0; raw < 300; raw++ {
			for bonus := 1; bonus < 6; bonus++ {
				n := nextRating(raw, knee, bonus)
				target := raw + bonus + n
				if gearRating(target, knee) <= gearRating(raw, knee) || (n > 0 && gearRating(target-1, knee) > gearRating(raw, knee)) {
					t.Fatalf("bad remainder raw=%d knee=%d bonus=%d need=%d", raw, knee, bonus, n)
				}
			}
		}
	}
}

func TestGearSurplusPreservesBuildChoices(t *testing.T) {
	f := fresh(t)
	f.Equipment = []fieldItem{
		{ID: "power", Power: 7, SetName: "Weirguard", Rarity: "rare"},
		{ID: "mana", Power: 4, Mana: 1, SetName: "Weirguard", Rarity: "rare"},
		{ID: "armor", Armor: 2, SetName: "Weirguard", Rarity: "rare"},
		{ID: "other", Power: 3, SetName: "Ashwing", Rarity: "rare"},
		{ID: "obsolete", Power: 3, SetName: "Weirguard", Rarity: "rare"},
		{ID: "copy", Power: 4, Mana: 1, SetName: "Weirguard", Rarity: "rare"},
	}
	if ids := f.surplus(); !slices.Equal(ids, []string{"obsolete", "copy"}) {
		t.Fatal("lost alternative", ids)
	}
}
