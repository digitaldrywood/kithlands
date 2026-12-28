package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSmithLesson(t *testing.T) {
	for _, tc := range []struct{ path, output string }{
		{"cleave", "stonecut"}, {"chain", "starfall"}, {"spring", "linden"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.changeClass("alden:" + tc.path)
			f.Progress.XP = f.rules.Levels[4]
			f.rest(&f.Progress)
			q := f.smithLesson.forHero("alden")
			offered := func() bool {
				return slices.ContainsFunc(f.openBook(), func(row questDef) bool { return row.ID == q.ID })
			}
			if offered() {
				t.Fatal("untrained hero offered a smith lesson")
			}
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
			if offered() || !f.hasProfession("Mining") {
				t.Fatal("early offer or no Mining")
			}
			f.Progress.XP = f.rules.Levels[4]
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			if !offered() || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("no level 5 smith lesson", f.Progress.Message)
			}
			f.setCount("iron", 0)
			if f.ingredientClaims().needed("iron") != 2 {
				t.Fatal("missing ore reservation")
			}
			for _, site := range f.economy.valeSources["iron"] {
				f.Refill[site.ID] = f.Elapsed + 75
			}
			if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
				return row.ID == q.ID && row.Supply == "iron" && row.Action == "use:market"
			}) {
				t.Fatal("missing fallback supplier")
			}
			f.setCount("iron", 2)
			f = reloadOrders(t, f)
			f.warp(f.place(q.To).point)
			v := f.frame(false)
			h := f.hero("alden")
			if !slices.ContainsFunc(v.Recipes, func(r fieldRecipe) bool {
				return r.ID == "oreblade" && r.Output == tc.output && r.CanMake && r.BatchReview == nil
			}) || !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
				return row.ID == q.ID && row.Recipe == "oreblade" && row.Action == "use:smith"
			}) {
				t.Fatal("wrong recipe directions or preview", h.ClassID)
			}
			before, xp := len(f.Equipment), f.tradeXP("Blacksmithing")
			pulse(f, fieldCommand{Action: "make:oreblade"})
			if len(f.Equipment) != before+1 || f.progress(q) != 1 || f.count("iron") != 0 || f.tradeXP("Blacksmithing") <= xp {
				t.Fatal("craft failed", f.Progress.Message)
			}
			piece := f.Equipment[before]
			if piece.TemplateID != tc.output || f.proficiency(h, piece) != "" || f.fitted(piece).Form != h.StarterProp {
				t.Fatal("unusable tool", piece)
			}
			f = reloadOrders(t, f)
			f.warp(f.place(q.NPC).point)
			gold, xp := f.Gold, f.Progress.XP
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.Gold != gold+q.Gold || f.Progress.XP <= xp {
				t.Fatal("missing payment", f.Progress.Message)
			}
			gold, xp = f.Gold, f.Progress.XP
			f.questAction("quest:" + q.ID)
			if f.Gold != gold || f.Progress.XP != xp {
				t.Fatal("double payment")
			}
			f.warp(f.place(q.To).point)
			f.setCount("iron", 2)
			pulse(f, fieldCommand{Action: "make:oreblade"})
			if len(f.Equipment) != before+2 || f.Equipment[before+1].TemplateID != "stonecut" || f.progress(q) != 1 {
				t.Fatal("lesson permanently changed ordinary recipe")
			}
		})
	}
}

func TestSmithLessonOrder(t *testing.T) {
	for _, personal := range []bool{false, true} {
		f := fresh(t)
		f.openSchool()
		f.Progress.XP = f.rules.Levels[4]
		f.rest(&f.Progress)
		pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
		q := f.smithLesson.forHero("alden")
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:smith") || !f.questAction("quest:accept:"+q.ID) {
			t.Fatal("could not accept both orders")
		}
		f.warp(f.place(q.To).point)
		f.setCount("iron", 2)
		before := len(f.Equipment)
		r := f.smithLesson.pattern
		claims := f.ingredientClaims()
		order, keep := f.batchReview(r, q.To, claims, false), f.batchReview(r, q.To, claims, true)
		if claims.needed("iron") != 4 || order == nil || keep == nil || !strings.Contains(order.Detail, q.Name) || strings.Contains(keep.Detail, q.Name) || !strings.Contains(keep.Detail, "A sharper edge") {
			t.Fatal("competing ore reservations", claims, order, keep)
		}
		pulse(f, fieldCommand{Action: "make:oreblade"})
		if f.count("iron") != 2 || f.progress(q) != 0 || f.Marks["order:smith"] != 0 {
			t.Fatal("bypassed ore review")
		}
		if personal {
			pulse(f, fieldCommand{Action: keep.Command})
			if f.progress(q) != 1 || f.Marks["order:smith"] != 0 || len(f.Equipment) != before+1 {
				t.Fatal("personal craft filled Linn's order", f.Progress.Message)
			}
		} else {
			pulse(f, fieldCommand{Action: order.Command})
			if f.progress(q) != 0 || f.Marks["order:smith"] != 1 || len(f.Equipment) != before {
				t.Fatal("order credited personal lesson", f.Progress.Message)
			}
		}
	}
}
