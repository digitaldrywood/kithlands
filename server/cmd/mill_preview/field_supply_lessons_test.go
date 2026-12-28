package main

import (
	"slices"
	"testing"
)

func TestSupplyLessons(t *testing.T) {
	for _, tc := range []struct{ lesson, npc, skill, ingredient, station, item string }{
		{"apple_watch", "warden", "Cooking", "apple", "hearth", "ration"},
		{"weavers_wrap", "farmer", "First Aid", "flax", "bench", "bandage"},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			hero := f.Lineup[f.Leader]
			id := tc.lesson + "_" + hero
			findLesson := func() questDef {
				for _, q := range f.openBook() {
					if q.ID == id {
						return q
					}
				}
				return questDef{}
			}
			if findLesson().ID != "" {
				t.Fatal("offered before level two")
			}
			f.Progress.XP = f.rules.Levels[1]
			f.Gold = 100
			f.rest(&f.Progress)
			q := findLesson()
			if q.ID == "" || q.Campaign || f.hostStatus(q) != "offer" || slices.ContainsFunc(f.regionalBook(), func(r questDef) bool { return r.ID == q.ID }) {
				t.Fatal("expected optional manual offer", id)
			}
			f.warp(f.place(tc.npc).point)
			if !f.openQuestTopic(id) {
				t.Fatal("missing lesson at quest giver", tc.npc)
			}
			f.reply("reply:accept:" + id)
			if f.hostStatus(q) != "active" || findLesson().To != "market" {
				t.Fatal("missing training route", f.Progress.Message)
			}
			f.warp(f.place("market").point)
			train := "trade:train:" + tc.skill + ":75:" + hero
			f.commerce(train)
			gold := f.Gold
			f.commerce(train)
			if f.secondarySkill(tc.skill) != 1 || f.Gold != gold || len(f.Studies[hero].Primaries) != 0 {
				t.Fatal("training changed twice or used a primary slot", f.Progress.Message)
			}
			f.commerce("buy:" + tc.ingredient)
			if findLesson().To != tc.station {
				t.Fatal("missing station after purchase", f.Progress.Message)
			}
			f.give(tc.item, 1)
			f.Progress.HP[f.Leader] = 1
			f.startSupply(tc.item)
			f.advanceSupply(20)
			if f.progress(q) != 0 || f.Progress.HP[f.Leader] <= 1 {
				t.Fatal("using an existing supply skipped the craft", f.Progress.Message)
			}
			f.warp(f.place(tc.station).point)
			before := f.count(tc.ingredient)
			f.commerce("make:" + tc.item)
			if f.count(tc.ingredient) != before-1 || f.progress(q) != 1 || findLesson().To != "" || f.secondarySkill(tc.skill) <= 1 {
				t.Fatal("missing craft credit", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if f.progress(findLesson()) != 1 {
				t.Fatal("lost progress on reload")
			}
			f.Leader = striker
			f.supplyLessonUse(tc.item)
			if findLesson().ID != "" || f.progress(q) != 1 {
				t.Fatal("shared progress with another leader")
			}
			f.Leader = tank
			f.Cooldowns["bandage:"+hero] = 0
			f.Progress.HP[f.Leader] = 1
			f.startSupply(tc.item)
			f.advanceSupply(1)
			f.stopSupply()
			if f.progress(q) != 1 {
				t.Fatal("interrupted use counted")
			}
			f.give(tc.item, 1)
			f.Cooldowns["bandage:"+hero] = 0
			f.startSupply(tc.item)
			f.advanceSupply(1.25)
			beforeUse := f.supply
			remaining := f.count(tc.item)
			hp := f.Progress.HP[f.Leader]
			f = reloadOrders(t, f)
			if beforeUse.id != tc.item || f.supply != beforeUse || f.count(tc.item) != remaining || f.progress(q) != 1 {
				t.Fatal("lost recovery on reload", beforeUse, f.supply)
			}
			f.advanceSupply(.5)
			if f.Progress.HP[f.Leader] != hp {
				t.Fatal("repeated a completed recovery tick")
			}
			f.advanceSupply(20)
			if f.count(tc.item) != remaining || f.progress(q) != q.Goal {
				t.Fatal("repeated payment or credit after reload")
			}
			if f.hostStatus(q) != "ready" || f.questAction("quest:"+id) {
				t.Fatal("expected local hand-in", f.Progress.Message)
			}
			f.warp(f.place(tc.npc).point)
			gold = f.Gold
			if !f.openQuestTopic(id) {
				t.Fatal("missing turn-in at quest giver", tc.npc)
			}
			f.reply("reply:complete:" + id)
			if f.questAction("quest:"+id) || f.Gold != gold+q.Gold || !f.done(id) {
				t.Fatal("expected one reward", f.Progress.Message)
			}
		})
	}
}
