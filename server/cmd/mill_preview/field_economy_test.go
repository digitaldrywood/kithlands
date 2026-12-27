package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldGathering(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.questItem("done:"+detourID("oren"), 1)
	for id, n := range f.economy.Nodes {
		if id == "mint" {
			continue
		}
		// A mineral or herb may occur in more than one region.
		if strings.HasPrefix(id, "rootbed_") {
			f.Visiting = "oren"
		}
		initial := f.count(n.Item)
		f.warp(f.place(id).point)
		got := pulse(f, fieldCommand{Action: "use:" + id})
		if got.Gathering != id || got.Duration <= 0 {
			t.Fatal(id, "no gathering channel")
		}
		pulse(f, fieldCommand{DZ: 1})
		if f.count(n.Item) != initial || f.pending != "" {
			t.Fatal("movement did not cancel gathering")
		}
		use(t, f, id)
		if f.count(n.Item) <= initial || f.Refill[id] <= f.Elapsed || f.Trades[n.Profession] == 0 {
			t.Fatal("missing resources", id)
		}
		before := f.count(n.Item)
		use(t, f, id)
		if f.count(n.Item) != before {
			t.Fatal("duplicate harvest before regeneration", id)
		}
		f.Elapsed = f.Refill[id]
		use(t, f, id)
		if f.count(n.Item) == before {
			t.Fatal("missing regeneration", id)
		}
		f.Visiting = ""
	}
}
func TestFieldShopAndEquipment(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 50
	pulse(f, fieldCommand{Action: "buy:iron"})
	if f.count("iron") != 0 {
		t.Fatal("remote trade")
	}
	f.warp(f.place("market").point)
	for range 2 {
		pulse(f, fieldCommand{Action: "buy:iron"})
	}
	if f.count("iron") != 2 || f.Gold != 28 {
		t.Fatal("buy")
	}
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if f.count("iron") != 2 {
		t.Fatal("remote craft")
	}
	f.warp(f.place("smith").point)
	v := pulse(f, fieldCommand{Action: "make:oreblade"})
	if len(f.Equipment) != 1 || f.count("iron") != 0 || f.Equipment[0].Affix == "" {
		t.Fatal("bad craft", f.Progress.Message)
	}
	id := f.Equipment[0].ID
	got := pulse(f, fieldCommand{Action: "equip:" + id})
	if !f.Equipment[0].Equipped || got.Party[0].Power <= v.Party[0].Power {
		t.Fatal("gear bonuses")
	}
	f.warp(f.place("market").point)
	pulse(f, fieldCommand{Action: "sell:" + id})
	if len(f.Equipment) != 1 {
		t.Fatal("sold equipped loot")
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Equipment) != 1 || b.Equipment[0] != f.Equipment[0] || b.Trades["Blacksmithing"] != 2 || b.Gold != 28 {
		t.Fatal("lost gear or progress")
	}
	pulse(f, fieldCommand{Action: "equip:" + id})
	pulse(f, fieldCommand{Action: "sell:" + id})
	if len(f.Equipment) != 0 || f.Gold <= 28 {
		t.Fatal("sell")
	}
}
func TestFieldRecipes(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for _, r := range f.economy.Recipes {
		var station fieldSite
		for _, s := range f.world.Sites {
			if s.Kind == r.Station {
				station = s
				break
			}
		}
		if station.ID == "" {
			t.Fatal("no station", r.ID)
		}
		learnPatternForTest(f, r)
		f.warp(station.point)
		f.Trades[r.Profession] = (r.Level - 1) * 5
		for id, n := range r.Needs {
			f.give(id, n)
		}
		before := f.Trades[r.Profession]
		pulse(f, fieldCommand{Action: "make:" + r.ID})
		if f.Trades[r.Profession] <= before {
			t.Fatal("recipe failed", r.ID, f.Progress.Message)
		}
		if r.Provision {
			if f.PackedMeal != r.ID || f.Buffs[r.Output] > f.Elapsed {
				t.Fatal("meal must remain packed until served", r.ID)
			}
			pulse(f, fieldCommand{Action: "serve:" + r.ID})
		}
		if _, ok := f.economy.Effects[r.Output]; ok && f.Buffs[r.Output] <= f.Elapsed {
			t.Fatal("missing boon", r.ID)
		}
	}
}
func TestFieldTreasures(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for _, s := range f.world.Sites {
		if s.Kind != "chest" {
			continue
		}
		f.warp(s.point)
		n := len(f.Equipment)
		use(t, f, s.ID)
		use(t, f, s.ID)
		if !wantsLessonGear(f, s.ID) {
			if len(f.Equipment) != n {
				t.Fatal("unexpected lesson gear", s.ID)
			}
		} else if supply, ok := f.watchSupply(s.ID); ok {
			if len(f.Equipment) != n || f.count(supply.Item) != supply.Amount {
				t.Fatal("expected one-time supplies", s.ID)
			}
		} else if len(f.Equipment) != n+1 {
			t.Fatal("expected one-time chest", s.ID)
		}
	}
}

func TestExplorationCacheQuality(t *testing.T) {
	f := fresh(t)
	ids := []string{"abbey", "crown", "cache", "altar"}
	for _, d := range f.storyDefs {
		ids = append(ids, hollowChest(d.ID))
	}
	for _, id := range ids {
		site := f.place(id)
		if site.Kind != "chest" || site.ChestFloor != 0 {
			t.Fatal("missing exploration chest", id)
		}
		rare := 0
		for f.Seed = 1; f.Seed <= 10000; f.Seed++ {
			quality := f.cacheQuality(id)
			if quality == 2 {
				rare++
			} else if quality != 1 {
				t.Fatal("unexpected quality", id, quality)
			}
			if f.Seed <= 100 {
				at := len(f.Equipment)
				f.treasureGear(site, site.ChestFloor)
				got := f.Equipment[at]
				if got.Rarity != f.economy.Rarities[quality] || got.Level != f.economy.treasureLevels[id] || f.lootGear != got.ID {
					t.Fatal("chest rerolled quality or level", id, quality, got)
				}
			}
		}
		t.Logf("%s rare %d/10000", id, rare)
		if rare < 890 || rare > 1110 {
			t.Fatal("rare chance outside expected range", id, rare)
		}
	}
}

func TestSecretCacheQuality(t *testing.T) {
	f := fresh(t)
	for _, id := range []string{"brine_cache", "rowan_cache", "clinker_cache", "rime_cache", "sun_jar"} {
		site := f.place(id)
		secret, ok := f.wild.Secrets[id]
		if !ok || site.Kind != "secret" {
			t.Fatal("missing secret", id)
		}
		want := f.economy.Rarities[secret.Quality]
		for f.Seed = 1; f.Seed <= 10000; f.Seed++ {
			f.treasureGear(site, secret.Quality)
			item := f.Equipment[len(f.Equipment)-1]
			if item.Rarity != want || item.Level != f.economy.treasureLevels[id] {
				t.Fatalf("%s seed %d expected %s at level %d, got %s at level %d", id, f.Seed, want, f.economy.treasureLevels[id], item.Rarity, item.Level)
			}
			if id == "brine_cache" && (item.Rarity != "rare" || item.Level != 2 || item.Minimum != 1) {
				t.Fatal("unexpected Candlefen heirloom", item)
			}
			f.Equipment = f.Equipment[:0]
		}
	}
}

func TestVaultChestQuality(t *testing.T) {
	f := fresh(t)
	if f.economy.Drops.VaultEpicPercent != 5 || f.economy.Drops.VaultEpicPercent >= f.rules.Foes["boss"].ClearEpicPercent {
		t.Fatal("expected lower epic chance than the Queen")
	}
	for _, id := range []string{"strongbox", "reliquary"} {
		site := f.place(id)
		if site.ChestFloor != 2 {
			t.Fatal("lost dungeon reward", id)
		}
		epics := 0
		for f.Seed = 1; f.Seed <= 10000; f.Seed++ {
			f.Serial = 0
			f.treasureGear(site, site.ChestFloor)
			item := f.Equipment[len(f.Equipment)-1]
			if item.Rarity == "epic" {
				epics++
			} else if item.Rarity != "rare" {
				t.Fatal("unexpected vault reward", id, item.Rarity)
			}
			if item.Level != f.economy.treasureLevels[id] {
				t.Fatal("wrong vault level", id, item.Level)
			}
			f.Serial = 67
			f.treasureGear(site, site.ChestFloor)
			if f.Equipment[len(f.Equipment)-1].Rarity != item.Rarity {
				t.Fatal("opening order changed vault rarity", id, f.Seed)
			}
			f.Equipment = f.Equipment[:0]
		}
		t.Logf("%s: %d epics per 10000 chests", id, epics)
		if epics < 400 || epics > 600 {
			t.Fatal("vault chance outside expected range", id, epics)
		}
	}
}

func TestVaultChestReload(t *testing.T) {
	f := fresh(t)
	path := filepath.Join(t.TempDir(), "save.json")
	for _, id := range []string{"strongbox", "reliquary"} {
		if !f.useFacility(f.place(id), id) {
			t.Fatal("missing chest", id)
		}
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"strongbox", "reliquary"} {
		if g.useFacility(g.place(id), id) {
			t.Fatal("reopened vault chest", id)
		}
	}
	if len(g.Equipment) != 2 || g.Gold != f.Gold || g.Equipment[0] != f.Equipment[0] || g.Equipment[1] != f.Equipment[1] {
		t.Fatal("vault rewards changed after reload")
	}
}

func wantsLessonGear(f *fieldSession, id string) bool {
	for _, d := range f.storyDefs {
		if id == hollowChest(d.ID) {
			return f.lessonGear(id)
		}
	}
	return true
}

func selectEquipmentSeed(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	for f.Seed = 1; f.Seed <= 100; f.Seed++ {
		if _, supply := f.watchSupply(id); !supply && wantsLessonGear(f, id) {
			return
		}
	}
	t.Fatal("no equipment seed for", id)
}

func TestWatchSupplyDistribution(t *testing.T) {
	f := fresh(t)
	gear := map[string]int{}
	for f.Seed = 1; f.Seed <= 10000; f.Seed++ {
		count := 0
		for _, id := range []string{"abbey", "crown", "cache", "altar"} {
			if _, supply := f.watchSupply(id); !supply {
				count++
				gear[id]++
			}
		}
		if count != 1 {
			t.Fatal("expected one equipment cache", f.Seed, count)
		}
	}
	t.Log("equipment by site", gear)
	for id, count := range gear {
		if count < 2250 || count > 2750 {
			t.Fatal("uneven distribution", id, count)
		}
	}
}

func TestExplorationCacheOrder(t *testing.T) {
	f, g := fresh(t), fresh(t)
	f.Seed, g.Seed = 29, 29
	for _, id := range []string{"abbey", "crown", "cache", "altar"} {
		f.useFacility(f.place(id), id)
	}
	g.Serial = 20
	for _, id := range []string{"altar", "cache", "crown", "abbey"} {
		g.useFacility(g.place(id), id)
	}
	if len(f.Equipment) != 1 || len(g.Equipment) != 1 || g.Equipment[0].Rarity != f.Equipment[0].Rarity || g.Equipment[0].Level != f.Equipment[0].Level || f.Gold != g.Gold {
		t.Fatal("opening order changed equipment or gold")
	}
	for _, supply := range f.economy.Drops.WatchSupplies {
		if f.count(supply.Item) != g.count(supply.Item) {
			t.Fatal("opening order changed supplies", supply)
		}
	}
}

func TestFixedTreasureLevels(t *testing.T) {
	for _, company := range []int{1, 15} {
		f := fresh(t)
		f.Progress.XP = f.rules.Levels[company-1]
		f.Foes = nil
		levels := map[string]int{
			"abbey": 3, "crown": 5, "cache": 5, "altar": 6,
			"strongbox": 5, "reliquary": 6,
			"brine_cache": 2, "rowan_cache": 4, "clinker_cache": 6, "rime_cache": 8,
		}
		for _, d := range f.storyDefs {
			levels[hollowChest(d.ID)] = d.Detour.Level
		}
		for id, level := range levels {
			selectEquipmentSeed(t, f, id)
			site := f.place(id)
			f.world.Patrols = append(f.world.Patrols, patrol{point: site.point, Level: 12})
			f.warp(site.point)
			n := len(f.Equipment)
			if secret, ok := f.wild.Secrets[id]; ok {
				f.wildSite(f.place(secret.Clue))
				f.wildSite(site)
				f.wildSite(site)
			} else {
				f.useFacility(site, "")
			}
			if len(f.Equipment) != n+1 || f.Equipment[n].Level != level {
				t.Errorf("company %d chest %s want one level %d reward, got %+v", company, id, level, f.Equipment[n:])
			}
		}
	}
}

func TestRecipeReadinessTracksCraftingCommand(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("bench").point)
	check := func(combat, want bool) {
		t.Helper()
		v := fieldFrame{Combat: combat}
		f.economyFrame(&v)
		for _, r := range v.Recipes {
			if r.ID == "coat" {
				if r.CanMake != want {
					t.Fatalf("craft readiness %v, want %v at %s, combat=%v", r.CanMake, want, v.Station, combat)
				}
				return
			}
		}
		t.Fatal("missing starter recipe")
	}
	check(false, false)
	f.give("mint", 1)
	f.give("flax", 1)
	check(false, true)
	check(true, false)
	f.warp(f.place("market").point)
	check(false, false)
	f.warp(f.place("bench").point)
	pulse(f, fieldCommand{Action: "make:coat"})
	check(false, false)
	if f.Progress.Weave != 1 {
		t.Fatal("craft action did not consume supplies")
	}
}

func TestWeaveProgression(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("bench").point)
	for rank, level := range []int{1, 3, 5, 7, 9} {
		for _, current := range []int{level - 1, level} {
			if current == 0 {
				continue
			}
			f.Progress.XP = f.rules.Levels[current-1]
			f.give("mint", 1)
			f.give("flax", 1)
			potions := f.Progress.Potions
			var catalog fieldFrame
			f.economyFrame(&catalog)
			var description string
			for _, recipe := range catalog.Recipes {
				if recipe.ID == "coat" && recipe.CanMake {
					description = recipe.Description
				}
			}
			view := pulse(f, fieldCommand{Action: "make:coat"})
			want := rank + 1
			if current < level {
				want = rank
				hint := fmt.Sprintf("level %d", level)
				if !strings.Contains(description, hint) || !strings.Contains(view.Message, hint) {
					t.Fatal("missing next rank", description, view.Message)
				}
			}
			if description == "" || f.Progress.Weave != want || f.Progress.Potions != potions+1 {
				t.Fatalf("level %d, rank %d, potions %d, %s", current, f.Progress.Weave, f.Progress.Potions, view.Message)
			}
		}
	}
}

func TestWeaveRecruit(t *testing.T) {
	f := fresh(t)
	f.Progress.Weave = maxWeave
	f = reloadOrders(t, f)
	if !f.beginSolo("rook") || f.Initiate != "rook" {
		t.Fatal("failed to start recruit")
	}
	f = reloadOrders(t, f)
	view := f.frame(true)
	if view.Party[0].Reinforcement != "" || view.GearRank != f.Progress.Weapon || f.stats(f.Progress).Weave != 0 {
		t.Fatal("recruit inherited company gear")
	}
	f.endSolo()
	if f.Progress.Weave != maxWeave || f.frame(true).Party[0].Reinforcement == "" {
		t.Fatal("company lost earned reinforcement")
	}
}

func TestWeaveSheetAcrossHandoff(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = f.rules.Levels[8]
	f.warp(f.place("bench").point)
	before := f.frame(true).Party
	f.Leader = 2
	for rank := 1; rank <= maxWeave+1; rank++ {
		f.give("mint", 1)
		f.give("flax", 1)
		v := pulse(f, fieldCommand{Action: "make:coat"})
		first := v.Party[0]
		amount := min(rank, maxWeave)
		if first.Power-before[0].Power != 2*amount || first.Armor-before[0].Armor != amount || first.StarterWeapon == "" || first.StarterArmor == "" || !strings.Contains(first.Reinforcement, fmt.Sprintf("%s +%d", f.Craft, amount)) {
			t.Fatalf("rank %d sheet %s, power %d, armor %d, message %q", rank, first.Reinforcement, first.Power, first.Armor, v.Message)
		}
		if strings.Contains(v.Message, first.Name+" • "+f.Craft) != (rank <= maxWeave) {
			t.Fatalf("rank %d message %q", rank, v.Message)
		}
		for i, m := range v.Party[1:] {
			if m.Reinforcement != "" || m.Power != before[i+1].Power || m.Armor != before[i+1].Armor {
				t.Fatal("reinforcement transferred on handoff", m.Name)
			}
		}
		f.Leader = 0
	}
}
