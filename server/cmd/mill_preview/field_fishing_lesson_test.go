package main

import (
	"slices"
	"testing"
)

func TestFishingLesson(t *testing.T) {
	for _, bank := range []string{"millrace", "crossing"} {
		t.Run(bank, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			if _, ok := f.fishingQuest(); ok {
				t.Fatal("early fishing offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			do := func(action string) { pulse(f, fieldCommand{Action: action}) }
			if bank == "crossing" {
				do("trade:learn:Mining")
				do("trade:learn:Logging")
			}
			hero := f.Lineup[f.Leader]
			slots := f.primaries(hero)
			if bank == "crossing" && len(slots) != 2 || bank == "millrace" && len(slots) != 0 {
				t.Fatal("unexpected starting primary count", slots)
			}
			q, ok := f.fishingQuest()
			f.warp(f.place(q.NPC).point)
			if !ok || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("no fishing lesson", f.Progress.Message)
			}
			f.Gold = 40
			f.warp(f.place("market").point)
			do("buy:brook")
			for _, item := range []string{"flax", "sage"} {
				if f.ingredientClaims().needed(item) != 1 {
					t.Fatal("missing fly reservation", item)
				}
				do("buy:" + item)
			}
			if f.progress(q) != 0 {
				t.Fatal("purchase counted as fishing")
			}
			f.warp(f.place("bench").point)
			do("make:field_fly")
			if f.progress(q) != 1 || f.ingredientClaims().needed("fly") != 1 {
				t.Fatal("missing fly credit", f.Progress.Message)
			}
			do("prepare:Fishing:pack")
			if !f.Prepared["Fishing"] {
				t.Fatal("fly not packed")
			}
			other := "crossing"
			item, herb, meal := "brook", "mint", "broth"
			if bank == "crossing" {
				other = "millrace"
				item, herb, meal = "trout", "sage", "fish"
			}
			cast := func(site string) {
				t.Helper()
				f.warp(f.place(site).point)
				use(t, f, site)
				if f.Lines[site].Lesson != q.ID || f.progress(q) != 2 {
					t.Fatal("missing second bite", f.Progress.Message)
				}
			}
			cast(other)
			if f.Prepared["Fishing"] || f.count("opalscale") == 0 {
				t.Fatal("prepared first cast failed")
			}
			for range 6 {
				if f.Lines[other].Turn == 0 {
					break
				}
				for _, card := range f.frame(false).Angling {
					if card.ID == other && card.Tension != 0 {
						do(card.Command + "a")
						break
					}
				}
			}
			if f.Lines[other].Turn != 0 || f.progress(q) != 2 || f.done(q.ID) {
				t.Fatal("failed cast delivered a fish")
			}
			f = reloadOrders(t, f)
			catch := f.count(item)
			cast(bank)
			first := f.count(item)
			if first <= catch {
				t.Fatal("missing first fish")
			}
			for step := 0; step < 8 && f.progress(q) != q.Goal; step++ {
				cmd := troutPull(f.frame(false), bank)
				if cmd == "" {
					t.Fatal("unavailable line", f.Progress.Message)
				}
				if step == 1 {
					f = reloadOrders(t, f)
					f.warp(f.place("market").point)
					do(cmd)
					if f.Lines[bank].Step != step {
						t.Fatal("distant tug")
					}
					f.warp(f.place(bank).point)
				}
				do(cmd)
				after := f.Lines[bank]
				do(cmd)
				if f.Lines[bank] != after {
					t.Fatal("duplicate tug")
				}
			}
			kept := f.count(item)
			if kept <= first || f.progress(q) != q.Goal {
				t.Fatal("missing landed fish", f.Progress.Message)
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count(item) != kept {
				t.Fatal("reward consumed the catch")
			}
			f.warp(f.place("market").point)
			do("buy:" + herb)
			f.warp(f.place("hearth").point)
			do("trade:train:Cooking:75:" + hero)
			do("make:" + meal)
			if f.count(item) != kept-1 || f.secondarySkill("Cooking") <= 1 || !slices.Equal(f.primaries(hero), slots) {
				t.Fatal("could not cook catch without a primary slot", f.Progress.Message)
			}
		})
	}
}
