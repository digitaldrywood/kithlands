package main

import (
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWearLevelAcrossKits(t *testing.T) {
	f := fresh(t)
	f.Seed = 2048
	f.unlock("brin")
	f.awardXP(5500)
	f.rollGear("weirguard_head", 2)
	helm := f.Equipment[0]
	if helm.Minimum <= 10 || f.heroLevel("brin") >= helm.Minimum || f.heroLevel("alden") < helm.Minimum {
		t.Fatal("need a veteran and a reserve", helm.Minimum, f.heroLevel("alden"), f.heroLevel("brin"))
	}
	f.commerce("equip:" + helm.ID)
	if f.Equipment[0].OwnerID != "alden" {
		t.Fatal("trained wearer blocked", f.Progress.Message)
	}
	f.commerce("equip:" + helm.ID)
	f.dressHero("brin:wear:" + helm.ID)
	if f.Equipment[0].OwnerID != "" || !strings.Contains(f.Progress.Message, "Requires level") {
		t.Fatal("reserve bypass", f.Progress.Message)
	}
	v := f.frame(false)
	f.fittingFrame(&v, "brin")
	locker := lockerFor(v, "brin")
	if locker == nil || locker.Items[0].Change != nil || !strings.Contains(locker.Items[0].Requirement, "Requires level") {
		t.Fatal("reserve preview lacked level restriction")
	}
	f.swap("brin")
	f.commerce("equip:" + helm.ID)
	if f.Equipment[0].Equipped || !strings.Contains(f.Progress.Message, "Requires level") {
		t.Fatal("active bypass", f.Progress.Message)
	}
	f.rollGear("stonecut", 1)
	// Simulate a kit saved on the bench. Check the entire set, including
	// the first eligible piece, before moving anything.
	f.Equipment[0], f.Equipment[1] = f.Equipment[1], f.Equipment[0]
	f.Equipment[0].itemAttributes = itemAttributes{}
	for i := range f.Equipment {
		f.Equipment[i].PackID = "brin"
	}
	ids := f.Equipment[0].ID + "," + f.Equipment[1].ID
	before := slices.Clone(f.Equipment)
	f.changeKit("brin:" + ids)
	if !slices.Equal(before, f.Equipment) || !strings.Contains(f.Progress.Message, "Requires level") {
		t.Fatal("partial kit switch")
	}
	m := f.Masteries["brin"]
	m.Trained = true
	m.Training = f.rules.Levels[helm.Minimum-1]
	f.Masteries["brin"] = m
	f.changeKit("brin:" + ids)
	for _, g := range f.Equipment {
		if g.OwnerID != "brin" || !g.Equipped {
			t.Fatal("exact threshold failed", f.Progress.Message)
		}
	}
	path := filepath.Join(t.TempDir(), "kit.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.Equipment, g.Equipment) {
		t.Fatal("legacy or modern kit changed on reload")
	}
}

func TestAttributeRolls(t *testing.T) {
	f := fresh(t)
	f.Seed = 2048
	seen := map[string]bool{}
	for n, xp := range f.rules.Levels {
		f.Progress.XP = xp
		for _, base := range []string{"stonecut", "weirguard_head"} {
			f.rollGear(base, 3)
			g := f.Equipment[len(f.Equipment)-1]
			template, _ := f.equipmentTemplate(g)
			if g.Minimum < 1 || g.Minimum > g.Level || g.Level != n+1 || !f.validAttributes(g, template) {
				t.Fatal("bad roll", g)
			}
			if g.Haste > 0 {
				seen["haste"] = true
			}
			if g.Ward > 0 {
				seen["ward"] = true
			}
			if g.Might > 0 {
				seen["might"] = true
			}
			if g.Fortitude > 0 {
				seen["fortitude"] = true
			}
			bad := g
			bad.Ward = 5
			if f.validAttributes(bad, template) {
				t.Fatal("accepted corrupt secondary")
			}
		}
	}
	if len(seen) != 4 {
		t.Fatal("attribute missing", seen)
	}
	f.economy.WearTiers[1].Minimum = 100
	if f.checkWearTiers() == nil {
		t.Fatal("accepted unreachable tier")
	}
}

func TestAttributeEffects(t *testing.T) {
	f := fresh(t)
	f.awardXP(5500)
	f.rollGear("stonecut", 1)
	f.rollGear("weirguard_head", 1)
	for i := range f.Equipment {
		g := &f.Equipment[i]
		f.assignAttributes(g, i == 0, i == 0)
		before := f.gearBonus("alden")
		v := f.frame(false)
		var item fieldItem
		for _, candidate := range v.Inventory {
			if candidate.ID == g.ID {
				item = candidate
			}
		}
		if item.Power != g.powerRating() || item.Armor != g.armorRating() || item.Attributes == "" || item.AttributeHint == "" {
			t.Fatal("wrong ratings in inspection", item)
		}
		if item.Change == nil || item.Change.Haste != g.Haste || item.Change.Ward != g.Ward {
			t.Fatal("missing secondary delta", item.Change)
		}
		f.commerce("equip:" + g.ID)
		after := f.gearBonus("alden")
		if after.Power-before.Power != item.Change.Power || after.Armor-before.Armor != item.Change.Armor {
			t.Fatal("bad primary comparison")
		}
	}
	a, b := f.Equipment[0], f.Equipment[1]
	if a.Might == 0 || b.Fortitude == 0 || a.Haste != 1 || b.Ward != 1 {
		t.Fatal("fixture", a, b)
	}
	bonus := f.gearBonus("alden")
	if bonus.Power != gearRating(a.powerRating()+b.powerRating(), f.economy.Artifice.PowerKnee) || bonus.Armor != gearRating(a.armorRating()+b.armorRating(), f.economy.Artifice.ArmorKnee)+1 {
		t.Fatal("primaries did not change loadout", bonus)
	}
	f.Attack[0] = 2
	f.fight(.1)
	if math.Abs(f.Attack[0]-1.899) > 1e-6 {
		t.Fatal("haste missing", f.Attack)
	}
	e := &f.Foes[0]
	damage := func(heavy bool, ward int) int {
		f.Equipment[1].Ward = ward
		f.Progress.HP[0] = 1000
		f.hurt(e, 0, 55, heavy)
		return 1000 - f.Progress.HP[0]
	}
	if damage(true, 0)-damage(true, 1) != 1 || damage(false, 0) != damage(false, 1) {
		t.Fatal("ward should only reduce blast damage")
	}
	spare := a
	spare.Haste, spare.Ward = 0, 1
	if a.covers(spare) || spare.covers(a) {
		t.Fatal("bulk sale ignored secondary choice")
	}
	spare = a
	spare.Minimum = 1
	if a.covers(spare) {
		t.Fatal("bulk sale removed an accessible piece")
	}
}

func TestWearLevelDuringOrigin(t *testing.T) {
	f := fresh(t)
	f.awardXP(5500)
	f.unlock("brin")
	f.Initiate = "brin"
	f.Masteries["brin"] = masteryTrack{}
	f.rollGear("weirguard_head", 1)
	g := f.Equipment[0]
	if g.Level != 1 || g.Minimum != 1 || g.Might+g.Fortitude+g.Haste+g.Ward != 0 || f.wearLevel(f.hero("brin"), g) != "" {
		t.Fatal("origin gear inherited veteran level", g)
	}
}
