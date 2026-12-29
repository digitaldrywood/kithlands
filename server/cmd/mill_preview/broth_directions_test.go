package main

import (
	"slices"
	"strings"
	"testing"
)

func TestBrothDirections(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	f.Foes = nil
	f.Gold = 30
	f.setCount("mint", 0)
	f.setCount("brook", 0)
	f.warp(f.place("hearth").point)
	if f.hasProfession("Herbalism") || !f.hasProfession("Fishing") || f.hasProfession("Cooking") {
		t.Fatal("expected a new apprentice with common fishing access")
	}
	step := func(action string) fieldFrame {
		return pulse(f, fieldCommand{Action: action})
	}
	require := func(message string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if !strings.Contains(message, part) {
				t.Fatalf("missing %q in %q", part, message)
			}
		}
	}
	shop := f.place("market").Name
	v := step("recipe-pin:broth")
	if v.RecipePlan == nil || !slices.Contains(v.RecipePlan.Lines, shop+" · 13g") {
		t.Fatal("no pinned price for the two ingredients", v.RecipePlan)
	}
	require(step("make:broth").Message, "Learn Cooking here", "Crafting", "Brook trout ×1", "River mint ×1", shop, "13g")
	step("trade:train:Cooking:75:" + f.Lineup[f.Leader])
	if !f.hasProfession("Cooking") {
		t.Fatal("unable to train at the kitchen")
	}
	require(step("make:brook_skewer").Message, "Cooking skill 1/25")
	require(step("make:broth").Message, "Brook trout ×1", "River mint ×1", shop, "13g")
	f.warp(f.place("market").point)
	step("buy:mint")
	f.warp(f.place("hearth").point)
	msg := step("make:broth").Message
	require(msg, "Brook trout ×1", shop, "8g")
	if strings.Contains(msg, "River mint") || f.count("mint") != 1 || f.secondarySkill("Cooking") != 1 {
		t.Fatal("failed recipe consumed supplies or counted as practice", msg)
	}
	f.warp(f.place("market").point)
	step("buy:brook")
	v = step("recipe-pin:brook_skewer")
	if v.RecipePlan == nil || !slices.Contains(v.RecipePlan.Lines, "Cooking skill 1/25") {
		t.Fatal("missing skill progress for stocked skewer", v.RecipePlan)
	}
	step("recipe-pin:broth")
	require(step("make:broth").Message, f.place("hearth").Name)
	f.warp(f.place("hearth").point)
	step("make:broth")
	if f.count("mint") != 0 || f.count("brook") != 0 || f.Gold != 17 || f.secondarySkill("Cooking") <= 1 || f.RecipePin != "" {
		t.Fatal("could not buy and cook the quoted ingredients", f.Progress.Message)
	}
}
