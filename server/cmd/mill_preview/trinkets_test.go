package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTrinketComparison(t *testing.T) {
	f := fresh(t)
	old := fieldItem{Slot: "charm", Gem: "Honeyglass", Enchant: "Dewsong", SetName: "Weirguard"}
	kit := gearLoadout{worn: map[string]fieldItem{"charm": old}}
	kit.add(old)
	const heal = "Ally heal up to 6 HP on dodge"
	plain := fieldItem{Slot: "charm", Power: 5}
	if d := f.comparison(plain, &kit); d.Power <= 0 || d.Loss != heal || d.Gain != "" {
		t.Fatalf("plain replacement hid healing loss: %+v", d)
	}
	if d := f.comparison(old, &kit); d.Gain != "" || d.Loss != "" {
		t.Fatalf("unchanged effect: %+v", d)
	}
	partial := old
	partial.Enchant = ""
	if d := f.comparison(partial, nil); d.Gain != "" || d.Loss != "" {
		t.Fatalf("inactive gem: %+v", d)
	}
	if d := f.comparison(old, nil); d.Gain != heal || d.Loss != "" {
		t.Fatalf("first active charm: %+v", d)
	}
	kit.add(fieldItem{SetName: old.SetName})
	kit.add(fieldItem{SetName: "Crag"})
	other := fieldItem{Slot: "charm", Gem: "Starfall", Enchant: "Briarsteel", SetName: "Crag"}
	d := f.comparison(other, &kit)
	if d.Loss != "Weirguard 2pc · "+heal || d.Gain != "Crag 2pc · 1.5s primary cooldown reduction on guarded hit" {
		t.Fatalf("set and charm swap: %+v", d)
	}
}

func TestTrinketFerryWarnings(t *testing.T) {
	for _, tc := range []struct {
		name      string
		hp, heals int
	}{
		{"block", 20, 1},
		{"recharge only", 20, 0},
		{"lethal block", 1, 0},
		{"both blocked", 30, 2},
		{"dodge for wounded ally", 39, 1},
		{"dodge with Ripple", 36, 1},
		{"all clear", 23, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			trainToVeteranLevel(f, 6)
			ferry, bat := f.liveFoe("ferry")
			ravens, wolf := f.liveFoe("ravens")
			f.warp(bat.point)
			f.Members[healer] = bat.point.add(point{Z: 5})
			bat.Chasing, wolf.Chasing = true, true
			echo, rush := f.currentPatrol(ferry).FollowUp, f.currentPatrol(ravens).Opener
			f.markCast(bat, echo.Name, combatStep, echo.Radius, f.anchor())
			f.Members[striker] = bat.point.add(point{Z: 4})
			charm := fieldItem{Slot: "charm", OwnerID: f.Lineup[tank], Equipped: true, Enchant: "Briarsteel", Gem: "Honeyglass"}
			f.Shield = 2 * combatStep
			switch tc.name {
			case "recharge only":
				charm.Gem = "Starfall"
			case "both blocked":
				f.Shield = 1
			case "dodge for wounded ally", "dodge with Ripple", "all clear":
				f.Shield = 0
				charm.OwnerID, charm.Enchant = f.Lineup[striker], "Dewsong"
				if tc.name == "dodge with Ripple" {
					f.Cooldowns[f.rhythmKey(healer)] = f.rules.Rhythms.Window
				}
				if tc.name == "all clear" {
					f.Members[tank] = bat.point.add(point{Z: -4})
					f.Cooldowns[f.rhythmKey(healer)] = f.rules.Rhythms.Window
				}
			}
			f.markCast(wolf, rush.Name, 2*combatStep, rush.Radius, f.anchor())
			f.Equipment = []fieldItem{charm}
			f.Attack = [3]float64{10, 10, 10}
			f.Mana = [3]float64{}
			f.Progress.HP[tank] = tc.hp
			before := f.Progress.HP
			m := f.frame(false).Party[tank]
			survives := f.survivesWarnings(tank, nil)
			if f.Progress.HP != before {
				t.Fatal("preview mutated health")
			}
			f.fight(combatStep)
			afterEcho := f.Progress.HP[tank]
			f.fight(combatStep)
			left := f.Progress.HP[tank]
			heals := 0
			for _, event := range f.events {
				if event.Kind == "technique" && event.Label == "Honeyglass" {
					heals++
				}
			}
			loss := min(tc.hp, max(m.ImpactDamage, m.ImpactTotal))
			t.Logf("HP %d -> %d -> %d, forecast loss %d, survives %t, heals %d", tc.hp, afterEcho, left, loss, survives, heals)
			if heals != tc.heals || loss != max(0, tc.hp-left) || survives != (left > 0) || (m.ImpactLethal || m.ChainLethal) != (left == 0) {
				t.Fatal("charm forecast differs from combat")
			}
		})
	}
}

func TestTrinketCraftAndResume(t *testing.T) {
	const healHint = "Heal the ally in sight missing the most HP (up to 6)"
	for _, socket := range []string{"craft", "forge"} {
		for _, enchant := range []string{"craft", "forge"} {
			t.Run(socket+"/"+enchant, func(t *testing.T) {
				f := fresh(t)
				f.rollGear("sunrise", 1)
				f.Gold = 60
				for _, mat := range []string{"silver", "fern", "blossom", "sage", "filings", "crystal", "amber"} {
					f.give(mat, 2)
				}
				g := f.Equipment[0]
				f.commerce("equip:" + g.ID)
				bill := f.describeGear(g, &fieldFrame{}, nil, gearBills{})
				if !strings.Contains(bill.SocketHint, "cooldown") || !strings.Contains(bill.SocketHint, healHint) || !strings.Contains(bill.EnchantHint, "Leave") || !strings.Contains(bill.EnchantHint, "guarded") {
					t.Fatal("missing preview", bill)
				}
				order := func(action, station string) {
					for _, s := range f.world.Sites {
						if s.Kind == station {
							f.warp(s.point)
							f.commerce(action + ":" + g.ID + ":" + station)
							return
						}
					}
					t.Fatal("station missing", station)
				}
				order("socket", socket)
				order("enchant", enchant)
				g = f.Equipment[0]
				bill = f.describeGear(g, &fieldFrame{}, nil, gearBills{})
				if !g.Equipped || g.Gem == "" || g.Enchant == "" || bill.CombatEffect != f.economy.Artifice.Enchant[enchant].trinketText()+"\n"+f.economy.Artifice.Socket[socket].trinketText() || strings.Contains(bill.Modifiers, "ring") {
					t.Fatal("missing combination", g, f.Progress.Message)
				}
				if socket == "craft" && !strings.Contains(bill.CombatEffect, healHint) {
					t.Fatal("missing healing conditions", bill.CombatEffect)
				}
				e := &f.Foes[0]
				f.warp(e.point)
				e.Chasing = true
				f.Progress.HP[0] -= 10
				f.Cooldowns["slash"] = 3
				f.markCast(e, "Test ring", 1, 1.6, f.anchor())
				file := filepath.Join(t.TempDir(), "trinket.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				r, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if r.Foes[0].Marked != 1 || r.Equipment[0] != g {
					t.Fatal("lost trinket or pending mark")
				}
				if enchant == "forge" {
					r.Shield = 3
				} else {
					r.Members[0] = r.anchor().add(point{2.5, 0})
				}
				hp := r.Progress.HP[0]
				r.advanceFoe(0, 1)
				hits, heal, events := 0, 0, 0
				for _, event := range r.events {
					switch event.Kind {
					case "hit":
						hits += event.Amount
					case "mend":
						heal -= event.Amount
					case "technique":
						if event.Label == g.Gem {
							events++
						}
					}
				}
				if events != 1 || r.Foes[0].Marked != 0 || r.Progress.HP[0] != hp-hits+heal || (hits > 0) != (enchant == "forge") {
					t.Fatal("incorrect impact", r.events, r.Foes[0])
				}
				if socket == "craft" && (heal != 6 || r.Cooldowns["slash"] != 3) || socket == "forge" && (heal != 0 || r.Cooldowns["slash"] != 1.5) {
					t.Fatal("wrong reward", heal, r.Cooldowns)
				}
			})
		}
	}
}

func TestTrinketParty(t *testing.T) {
	f, e := profileParty(t)
	f.Equipment = []fieldItem{{Slot: "charm", OwnerID: f.Lineup[1], Equipped: true, Enchant: "Dewsong", Gem: "Starfall"}}
	f.Cooldowns["slash"], f.Cooldowns["spark"] = 3, 1
	f.markCast(e, "Ring", 1, 1.6, f.Members[1])
	f.Leader = 2
	f.Members[1] = f.Members[1].add(point{3, 0})
	f.advanceFoe(0, 1)
	if f.Cooldowns["spark"] != 0 || f.Cooldowns["slash"] != 3 {
		t.Fatal("wrong actor", f.Cooldowns)
	}
	f.Equipment[0].Gem = "Honeyglass"
	f.Progress.HP[2] -= 15
	hp := f.Progress.HP[2]
	f.triggerTrinkets(2, 0)
	if f.Progress.HP[2] != hp+6 {
		t.Fatal("did not help wounded ally")
	}
	f.triggerTrinkets(1, 2)
	f.Equipment[0].Equipped = false
	f.triggerTrinkets(2, 0)
	f.Equipment[0].Equipped = true
	f.Equipment[0].Enchant = ""
	f.triggerTrinkets(2, 0)
	if f.Progress.HP[2] != hp+6 {
		t.Fatal("ineligible trinket")
	}
	f.markCast(e, "Ring", 1, 1.6, f.Members[1])
	e.endWindup()
	if e.Marked != 0 {
		t.Fatal("stale mark after interrupt")
	}
}

func TestTrinketHealingRequiresSight(t *testing.T) {
	f := aidBehindWall(t)
	f.Equipment = []fieldItem{{Slot: "charm", OwnerID: f.Lineup[healer], Equipped: true, Enchant: "Dewsong", Gem: "Honeyglass"}}
	f.Progress.HP[striker] -= 10
	f.Progress.HP[healer] -= 3
	f.Cooldowns["wound:"+f.Lineup[striker]] = 3
	before := f.Progress.HP
	f.triggerTrinkets(1<<healer, 0)
	gain := f.Progress.HP[striker] - before[striker]
	if gain <= 0 || gain >= 6 || f.Progress.HP[tank] != before[tank] || f.Progress.HP[healer] != before[healer] {
		t.Fatal("expected reduced healing on the visible striker", before, f.Progress.HP)
	}
}

func TestTrinketRestrictions(t *testing.T) {
	f, e := profileParty(t)
	f.Equipment = []fieldItem{{Slot: "charm", OwnerID: f.Lineup[1], Equipped: true, Enchant: "Dewsong", Gem: "Starfall"}}
	f.Cooldowns["spark"] = 3
	f.Members[1] = e.point.add(point{3, 0})
	f.markCast(e, "Ring", 1, 1.6, e.point)
	f.advanceFoe(0, 1)
	if f.Cooldowns["spark"] != 3 {
		t.Fatal("paid for starting outside the ring")
	}
	f.Equipment[0].Slot = "neck"
	f.triggerTrinkets(2, 0)
	f.Equipment[0].Slot = "charm"
	f.Equipment[0].Enchant = "Briarsteel"
	f.Progress.HP[1] = 0
	f.triggerTrinkets(0, 2)
	if f.Cooldowns["spark"] != 3 {
		t.Fatal("wrong slot or downed wearer activated")
	}
	f.Equipment[0].OwnerID = f.Lineup[0]
	f.Equipment[0].Gem = "Honeyglass"
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP - 1
	f.Progress.HP[2] = f.member(f.Progress, 2).MaxHP
	f.triggerTrinkets(0, 1)
	if f.Progress.HP[1] != 0 || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP {
		t.Fatal("overheal or resurrection")
	}
	count := len(f.events)
	f.triggerTrinkets(0, 1)
	if len(f.events) != count {
		t.Fatal("reported effect without healing")
	}
}
