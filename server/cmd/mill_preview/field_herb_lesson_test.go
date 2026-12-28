package main

import (
	"slices"
	"testing"
)

func TestHerbLesson(t *testing.T) {
	for _, trade := range []string{"Herbalism", "Alchemy"} {
		t.Run(trade, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			q, _ := f.herbQuest()
			offered := func() bool {
				return slices.ContainsFunc(f.openBook(), func(row questDef) bool { return row.ID == q.ID })
			}
			if offered() {
				t.Fatal("offer before access")
			}
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			pulse(f, fieldCommand{Action: "trade:learn:" + trade})
			if offered() || !f.hasProfession("Herbalism") {
				t.Fatal("early offer or missing associated access")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			visit := func(site string) {
				t.Helper()
				f.warp(f.place(site).point)
				use(t, f, site)
			}
			read := func() journalEntry {
				t.Helper()
				for _, row := range f.frame(false).Quests {
					if row.ID == q.ID {
						return row
					}
				}
				t.Fatal("missing herb lesson")
				return journalEntry{}
			}
			backup := trade == "Alchemy"
			if backup {
				visit("mint")
			}
			f.warp(f.place(q.NPC).point)
			if !offered() || !f.questAction("quest:accept:"+q.ID) || f.progress(q) != 0 {
				t.Fatal("no fresh offer", f.Progress.Message)
			}
			mint := "mint"
			if backup {
				mint = "herb_sample_mint"
			}
			if row := read(); row.Action != "use:"+mint {
				t.Fatal("no immediate mint source", row.Action)
			}
			visit(mint)
			if f.progress(q) != 1 || read().Action != "use:herb_sample_reed" {
				t.Fatal("missing first clipping", f.Progress.Message)
			}
			practice := f.tradeXP("Herbalism")
			visit("herb_sample_mint")
			if f.progress(q) != 1 || f.tradeXP("Herbalism") != practice {
				t.Fatal("copied clipping")
			}
			f = reloadOrders(t, f)
			f.Refill["marsh"] = f.Elapsed + 45
			visit("herb_sample_reed")
			if f.progress(q) != 2 || read().Action != "use:bench" {
				t.Fatal("missing fresh reed sample", f.Progress.Message)
			}
			press := "make:quest_" + q.ID
			pulse(f, fieldCommand{Action: press})
			if f.progress(q) != 2 {
				t.Fatal("pressed away from bench")
			}
			f.warp(f.place(q.To).point)
			v := f.frame(false)
			recipe := read().Recipe
			if !slices.ContainsFunc(v.Recipes, func(r fieldRecipe) bool { return r.ID == recipe && r.CanMake && "make:"+r.ID == press }) {
				t.Fatal("missing blotter recipe", read().Recipe)
			}
			skill := f.tradeXP("Herbalism")
			pulse(f, fieldCommand{Action: press})
			if f.progress(q) != 3 || f.tradeXP("Herbalism") <= skill {
				t.Fatal("no press credit", f.Progress.Message)
			}
			skill = f.tradeXP("Herbalism")
			pulse(f, fieldCommand{Action: press})
			if f.tradeXP("Herbalism") != skill || f.progress(q) != 3 {
				t.Fatal("duplicate press")
			}
			f = reloadOrders(t, f)
			visit("herb_sample_mint")
			if f.progress(q) != 3 || f.Progress.Message != f.herbLesson.Retry {
				t.Fatal("wrong site marked", f.Progress.Message)
			}
			visit("herb_sample_reed")
			if f.progress(q) != 4 || !read().Ready {
				t.Fatal("could not mark safe patch")
			}
			f.warp(f.place(q.NPC).point)
			gold, xp := f.Gold, f.Progress.XP
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.Gold != gold+q.Gold || f.Progress.XP <= xp {
				t.Fatal("missing herb lesson payout", f.Progress.Message)
			}
			if _, ok := f.siteAction(f.place("herb_sample_reed")); ok {
				t.Fatal("clipping left after turn-in")
			}
		})
	}
}
