package main

import (
	"slices"
	"strings"
	"testing"
)

func TestMakerFit(t *testing.T) {
	for _, tc := range []struct {
		recipe, wearer string
		maker, level   int
	}{
		{"makeriverwrap", "mira", 1, 10},
		{"makeweircuff", "alden", 1, 15},
		{"makeriverwrap", "", 0, 15},
	} {
		t.Run(tc.recipe+"_"+tc.wearer, func(t *testing.T) {
			f := fresh(t)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.unlock("mira")
			f.openSchool()
			f.Studies[f.Lineup[tc.maker]] = heroStudy{Primaries: []string{"Weaving"}, Practice: map[string]int{}}
			f.warpInFormation(f.place("bench").point)
			f.give("flax", 2)
			f.give("iron", 1)
			v := pulse(f, fieldCommand{Leader: &tc.maker})
			if v.Level != 15 || f.heroLevel("mira") != 10 || f.Leader != tc.maker {
				t.Fatal("invalid mixed roster", v.Level, f.heroLevel("mira"), f.Leader)
			}
			i := slices.IndexFunc(v.Recipes, func(r fieldRecipe) bool { return r.ID == tc.recipe })
			if i < 0 || !v.Recipes[i].CanMake {
				t.Fatal("unavailable at bench", tc.recipe, v.Station)
			}
			r := v.Recipes[i]
			who := v.CraftWearers[r.fittedOutput.craftFitKey()]
			pulse(f, fieldCommand{Action: "make:" + tc.recipe})
			if len(f.Equipment) != 1 {
				t.Fatal(f.Progress.Message)
			}
			g := f.Equipment[0]
			t.Logf("maker %s preview %q level %d min %d fit %q", f.Lineup[tc.maker], who, g.Level, g.Minimum, f.craftFit(g))
			if g.Level != tc.level || g.Minimum != f.wearTier(tc.level).Minimum {
				t.Fatal("wrong maker level", g.Level, g.Minimum)
			}
			if tc.wearer == "" {
				if who != "" || !strings.Contains(r.Description, f.craftFit(g)) || f.craftFit(g) == "" {
					t.Fatal("missing restriction", r.Description)
				}
				return
			}
			if who != f.hero(tc.wearer).Name || f.craftFit(g) != "" {
				t.Fatal("preview and fit disagree", who, r.Description)
			}
			pulse(f, fieldCommand{Action: "equip:" + g.ID})
			if f.Equipment[0].OwnerID != tc.wearer || !f.Equipment[0].Equipped {
				t.Fatal("cannot wear", f.Progress.Message)
			}
			loaded := reloadOrders(t, f)
			if loaded.Equipment[0].OwnerID != tc.wearer || loaded.Equipment[0].Level != tc.level {
				t.Fatal("lost wearable on reload")
			}
		})
	}
}
