package main

import (
	"slices"
	"strings"
	"testing"
)

func TestHybridLoadouts(t *testing.T) {
	for _, tc := range []struct{ path, role, material, prop string }{
		{"oath", "Healer", "Plate", "Stonecut"},
		{"song", "DPS", "Mail", "Longbow"},
		{"anchor", "Tank", "Plate", "Craghammer"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			f := fresh(t)
			i := slices.IndexFunc(f.heroes, func(h fieldHero) bool { return slices.Contains(h.Paths, tc.path) })
			if i < 0 {
				t.Fatal("career unavailable")
			}
			id := f.heroes[i].ID
			f.changeClass(id + ":" + tc.path)
			h := f.hero(id)
			if h.Role != tc.role || h.StarterArmor != tc.material || h.StarterProp != tc.prop || !f.beginSolo(id) {
				t.Fatalf("wrong starting kit for %s", tc.path)
			}
			names := f.economy.Regalia["class:"+tc.path]
			if names.Main == "" || names.Off == "" || f.frame(false).Party[0].StarterWeapon != names.Main {
				t.Fatal("missing career-specific starter name")
			}
			for slot, name := range map[string]string{"main_hand": names.Main, "off_hand": names.Off} {
				g := f.fitted(f.classPiece(h, slot))
				if g.Form != tc.prop || g.Regalia != tc.path || g.Name != name {
					t.Fatalf("wrong %s appearance: %+v", slot, g)
				}
			}
			for quest, slot := range f.economy.Drops.QuestSlots {
				row := journalEntry{ID: quest, Level: 1}
				f.previewQuestGear(&row, 1)
				art := f.questPiece(quest, "").rewardArt()
				want := ""
				if slot == "main_hand" || slot == "off_hand" {
					want = tc.path
				}
				if row.Prize == nil || row.Prize.Regalia != want || art.Regalia != want {
					t.Fatalf("wrong %s icon for %s: %+v %+v", slot, tc.path, row.Prize, art)
				}
			}
			for _, slot := range f.economy.GearSlots {
				if !slot.Armor || slot.ID == "wrists" { // Crafted cuffs are shared within each role.
					continue
				}
				g := f.classPiece(h, slot.ID)
				if g.ArmorType != tc.material || f.proficiency(h, g) != "" {
					t.Fatalf("wrong %s material: %+v", slot.ID, g)
				}
				if tc.path == "oath" {
					if g.SetName != "Dawnsteel" || !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
						return r.Output == g.ID && r.Profession == "Blacksmithing"
					}) {
						t.Fatalf("missing craftable healer plate: %+v", g)
					}
				}
			}
		})
	}
}

func TestOathkeeperPlate(t *testing.T) {
	f := fresh(t)
	f.changeClass("alden:oath")
	f.rollGear("dawnsteel_body", 1)
	f.commerce("equip:" + f.Equipment[0].ID)
	if !f.Equipment[0].Equipped {
		t.Fatal(f.Progress.Message)
	}
	f.changeClass("alden:spring")
	if f.Equipment[0].Equipped || f.Equipment[0].OwnerID != "" {
		t.Fatal("cloth healer retained plate")
	}
	f.economy.Equipment = slices.DeleteFunc(f.economy.Equipment, func(g fieldItem) bool { return g.ID == "dawnsteel_body" })
	if err := f.checkArmor(); err == nil || !strings.Contains(err.Error(), "Oathkeeper") {
		t.Fatalf("missing healer plate should prevent loading: %v", err)
	}
}
