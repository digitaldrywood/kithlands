package main

import (
	"slices"
	"strings"
	"testing"
)

func TestLeatherLesson(t *testing.T) {
	for _, path := range []string{"spring", "cleave"} {
		t.Run(path, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.changeClass("alden:" + path)
			f.Progress.XP = f.rules.Levels[4]
			f.rest(&f.Progress)
			q := f.leatherLesson.forHero("alden")
			offered := func() bool {
				return slices.ContainsFunc(f.openBook(), func(row questDef) bool { return row.ID == q.ID })
			}
			if offered() {
				t.Fatal("offered before training")
			}
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			do := func(action string) { pulse(f, fieldCommand{Action: action}) }
			do("trade:learn:Leatherworking")
			if offered() || !f.hasProfession("Herbalism") {
				t.Fatal("early offer or missing herbs")
			}
			f.Progress.XP = f.rules.Levels[4]
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			if !offered() || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("no boot commission", f.Progress.Message)
			}
			row := func() journalEntry {
				t.Helper()
				for _, row := range f.frame(false).Quests {
					if row.ID == q.ID {
						return row
					}
				}
				t.Fatal("missing directions")
				return journalEntry{}
			}
			for _, item := range []string{"sage", "trout"} {
				f.setCount(item, 0)
				if f.ingredientClaims().needed(item) != 1 {
					t.Fatal("lost ingredient reservation", item)
				}
			}
			if row().Action != "use:well" {
				t.Fatal("no wild sage", row().Action)
			}
			f.Refill["well"], f.Refill["crossing"] = f.Elapsed+40, f.Elapsed+40
			f.Gold = 30
			f.warp(f.place("market").point)
			for _, item := range []string{"sage", "trout"} {
				if entry := row(); entry.Action != "use:market" || entry.Supply != item {
					t.Fatal("missing merchant route", entry.Action, entry.Supply)
				}
				do("buy:" + item)
				if f.count(item) != 1 {
					t.Fatal("unable to buy", item, f.Progress.Message)
				}
			}
			f.warp(f.place("bench").point)
			patch := "quest_" + q.ID
			f.setCount("riverhide", 1)
			do("make:" + patch)
			if f.count("riverhide") != 1 || f.progress(q) != 0 || row().Recipe != "guild_riverhide" {
				t.Fatal("preexisting hide bypassed curing")
			}
			f.setCount("riverhide", 0)
			do("make:guild_riverhide")
			if f.progress(q) != 1 || f.count("riverhide") != 1 || f.count("trout") != 0 || f.count("sage") != 0 || f.ingredientClaims().needed("riverhide") != 1 {
				t.Fatal("invalid cure", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if path == "spring" {
				f.setCount("riverhide", 0)
				if !strings.Contains(row().Description, f.leatherLesson.Replace) || f.ingredientClaims().needed("trout") != 1 {
					t.Fatal("no guidance after losing hide", row().Description)
				}
				do("make:" + patch)
				f.setCount("sage", 1)
				f.setCount("trout", 1)
				do("make:guild_riverhide")
				if f.progress(q) != 1 || f.count("riverhide") != 1 {
					t.Fatal("repeat cure credited patch")
				}
			}
			f.warp(f.place("market").point)
			do("make:" + patch)
			if f.count("riverhide") != 1 || f.progress(q) != 1 {
				t.Fatal("remote patch")
			}
			f.warp(f.place("camp").point)
			do("trade:forget:Leatherworking")
			if f.hasProfession("Leatherworking") || row().Recipe != "" {
				t.Fatal("offered patch after release", f.Progress.Message)
			}
			do("trade:learn:Leatherworking")
			f.warp(f.place("bench").point)
			if row().Recipe != patch || !slices.ContainsFunc(f.frame(false).Recipes, func(r fieldRecipe) bool { return r.ID == patch && r.CanMake && r.BatchReview == nil }) {
				t.Fatal("missing patch after retraining")
			}
			skill := f.tradeXP("Leatherworking")
			do("make:" + patch)
			if f.progress(q) != 2 || f.tradeXP("Leatherworking") <= skill || f.count("riverhide") != 0 || !row().Ready {
				t.Fatal("missing boot repair", f.Progress.Message)
			}
			skill = f.tradeXP("Leatherworking")
			do("make:" + patch)
			if f.tradeXP("Leatherworking") != skill || f.ingredientClaims().needed("riverhide") != 0 {
				t.Fatal("repeated repair")
			}
			f = reloadOrders(t, f)
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			f.questAction("quest:" + q.ID)
			f.questAction("quest:" + q.ID)
			if !f.done(q.ID) || f.Gold != gold+q.Gold {
				t.Fatal("incorrect repair payout", f.Progress.Message)
			}
		})
	}
}
