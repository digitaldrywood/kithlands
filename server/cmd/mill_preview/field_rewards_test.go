package main

import (
	"strings"
	"testing"
)

func TestCareerRewards(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, lineage := range fresh(t).heroes {
		for _, path := range lineage.Paths {
			t.Run(lineage.ID+"/"+path, func(t *testing.T) {
				f, err := game.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				f.Seed = 2048
				pulse(f, fieldCommand{Action: "create:" + lineage.ID + ":" + path})
				h := f.hero(lineage.ID)
				for i := range 36 {
					f.rollGear("", 1)
					item := f.Equipment[i]
					if f.proficiency(h, item) != "" {
						t.Fatal("solo drop unusable", item)
					}
					if i == 0 && (item.Slot != "main_hand" || f.fitted(item).Form != h.StarterProp) {
						t.Fatal("opening weapon", item)
					}
					if i == 1 && (item.Slot != "body" || item.ArmorType != h.StarterArmor) {
						t.Fatal("opening armor", item, h)
					}
				}
				for _, id := range []string{f.story(h.ID).Council.Item, f.contract(h.ID).Relic} {
					shown := f.heroPrize(h.ID, id)
					got := f.awardHeroPrize(h.ID, id, 1)
					item := f.Equipment[len(f.Equipment)-1]
					if !strings.HasPrefix(got, shown.Name) || item.TemplateID != shown.ID || f.proficiency(h, item) != "" || item.OwnerID != "" {
						t.Fatal("class reward mismatch", id, got, item)
					}
				}
			})
		}
	}
}

func TestFieldLootDistribution(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Seed = 2048
	incompatible := 0
	for i := range 1000 {
		f.rollGear("", 0)
		if f.requirement(f.Equipment[i]) != "" {
			incompatible++
		}
	}
	if incompatible < 20 || incompatible > 150 {
		t.Fatalf("expected mostly usable gear and some trading stock, blocked %d", incompatible)
	}
	f.rollGear("cragplate", 2)
	if f.Equipment[1000].TemplateID != "cragplate" {
		t.Fatal("explicit craft redirected")
	}
	t.Logf("%d of 1000 unusable by starting party", incompatible)
}

func TestGearChangeMatchesActualStats(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.swap("brin")
	f.Seed = 12
	for _, base := range []string{"weirguard_head", "bracken", "crag_legs", "crag_head", "cragplate", "stonecut", "weirguard_feet", "weirguard_legs", "weirguard_shoulders", "weirguard_waist", "weirguard_hands"} {
		f.rollGear(base, 4)
		item := f.Equipment[len(f.Equipment)-1]
		if item.TemplateID != base {
			t.Fatal("unknown template", base)
		}
		v := f.frame(false)
		g := v.Inventory[len(v.Inventory)-1]
		if g.Change == nil {
			t.Fatal("no comparison", base, g.Requirement)
		}
		d := g.Change
		if base == "crag_head" && (d.Loss != "Weirguard 2pc" || d.Gain != "Crag 2pc") {
			t.Fatal("wrong set comparison", d)
		}
		p, a, m := f.bonus(0)
		f.commerce("equip:" + item.ID)
		x, y, z := f.bonus(0)
		if d.Power != x-p || d.Armor != y-a || d.Mana != z-m {
			t.Fatalf("%s change=%+v actual=%d/%d/%d", base, d, x-p, y-a, z-m)
		}
		if f.Equipment[len(f.Equipment)-1].GearDetails != nil {
			t.Fatal("frame comparison persisted")
		}
	}
	f.swap("alden")
	f.rollGear("cragplate", 3)
	v := f.frame(false)
	for _, g := range v.Inventory {
		if g.Slot != "" && (g.OwnerID != "" || g.Requirement != "") && g.Change != nil {
			t.Fatal("invalid comparison for unavailable gear", g.Name)
		}
	}
}

func TestDropFillsPartyGapBeforeDuplicate(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.rollGear("stonecut", 1)
	f.rollGear("bracken", 1)
	template := f.classPiece(f.hero("alden"), "main_hand")
	f.rollGear("lantern", 1)
	redirected := f.partyDrop(template, 0)
	if redirected.Slot != "main_hand" || redirected.Role != "DPS" {
		t.Fatalf("did not cover an empty slot: %s", redirected.ID)
	}
	if f.partyDrop(template, 99).ID != template.ID {
		t.Fatal("lost unfiltered trade drops")
	}
	f.rollGear("starfall", 1)
	f.rollGear("linden", 1)
	if f.partyDrop(template, 0).ID != template.ID {
		t.Fatal("fully supplied party should receive upgrades")
	}
}
