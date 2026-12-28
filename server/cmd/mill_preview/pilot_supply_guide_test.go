package main

import (
	"strings"
	"testing"
)

func TestPilotSupplyGuide(t *testing.T) {
	for _, tc := range []struct{ id, npc, skill, ingredient, station, recipe string }{
		{"apple_watch", "warden", "Cooking", "apple", "hearth", "ration"},
		{"weavers_wrap", "farmer", "First Aid", "flax", "bench", "bandage"},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			f.Gold = 100
			f.setCount(tc.ingredient, 0)
			f.setCount(tc.recipe, 0)
			hero := f.Lineup[f.Leader]
			id := tc.id + "_" + hero
			guide := func(supply, recipe string) journalEntry {
				t.Helper()
				for _, row := range f.frame(false).Quests {
					if row.ID == id {
						if row.Supply != supply || row.Recipe != recipe {
							t.Fatalf("%s: supply %q recipe %q, want %q %q", row.Objective, row.Supply, row.Recipe, supply, recipe)
						}
						return row
					}
				}
				t.Fatal("missing lesson", id)
				return journalEntry{}
			}
			claims := func(need, ready int) {
				t.Helper()
				keep := f.questIngredients()
				if keep[tc.ingredient] != need || keep[tc.recipe] != ready {
					t.Fatalf("expected %d %s and %d %s protected, got %v", need, tc.ingredient, ready, tc.recipe, keep)
				}
			}
			f.warp(f.place(tc.npc).point)
			guide("", "")
			claims(0, 0)
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("could not accept", id, f.Progress.Message)
			}
			guide(tc.ingredient, "")
			f.warp(f.place("market").point)
			f.commerce("trade:train:" + tc.skill + ":75:" + hero)
			guide(tc.ingredient, "")
			f.commerce("buy:" + tc.ingredient)
			guide("", tc.recipe)
			claims(1, 0)
			if sale := f.questSale(f.material(tc.ingredient), "market", f.ingredientClaims()); sale == nil || !strings.Contains(sale.Detail, guide("", tc.recipe).Name) {
				t.Fatal("missing warning on the last quest ingredient")
			}
			f.Leader = striker
			claims(1, 0)
			f.Leader = tank
			f.warp(f.place(tc.station).point)
			f.commerce("make:" + tc.recipe)
			guide("", "")
			claims(0, 1)
			f.Progress.HP[tank] = 1
			f.startSupply(tc.recipe)
			f.advanceSupply(1)
			claims(0, 0)
			f = reloadOrders(t, f)
			if f.supply.id != tc.recipe {
				t.Fatal("reloading should resume the unfinished supply")
			}
			guide("", "")
			f.stopSupply()
			if row := guide(tc.ingredient, ""); row.Progress != "1 / 2" || !strings.Contains(row.Objective, "Make another") {
				t.Fatal("no replacement directions", row.Objective, row.Progress)
			}
			claims(1, 0)
			f.warp(f.place("market").point)
			f.commerce("buy:" + tc.ingredient)
			guide("", tc.recipe)
			f.warp(f.place(tc.station).point)
			f.commerce("make:" + tc.recipe)
			f.Cooldowns["bandage:"+hero] = 0
			f.startSupply(tc.recipe)
			f.advanceSupply(20)
			if row := guide("", ""); !row.Ready {
				t.Fatal("missing return directions", row.Objective, f.Progress.Message)
			}
			claims(0, 0)
		})
	}
}
