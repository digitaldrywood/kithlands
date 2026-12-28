package main

import (
	"slices"
	"testing"
)

func TestInkLesson(t *testing.T) {
	for i, name := range []string{"Ember", "Moonlight"} {
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[6]
			f.rest(&f.Progress)
			if _, ok := f.inkQuest(); ok {
				t.Fatal("untrained offer")
			}
			f.Progress.XP = f.rules.Levels[5]
			f.rest(&f.Progress)
			pulse(f, fieldCommand{Action: "trade:learn:Enchanting"})
			if _, ok := f.inkQuest(); ok || !f.hasProfession("Mining") {
				t.Fatal("early offer or missing mining")
			}
			f.Progress.XP = f.rules.Levels[6]
			f.rest(&f.Progress)
			q, ok := f.inkQuest()
			f.warp(f.place(q.NPC).point)
			if !ok || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("no ink lesson", f.Progress.Message)
			}
			start, end := f.inkLesson.Start, f.inkLesson.End
			f.setCount("ironink", 1)
			if _, ok := f.siteAction(f.place(start)); ok {
				t.Fatal("existing ink bypassed the lesson")
			}
			f.setCount("ironink", 0)
			f.setCount("iron", 1)
			f.setCount("sage", 1)
			f.warp(f.place(q.To).point)
			pulse(f, fieldCommand{Action: "make:guild_ironink"})
			if f.progress(q) != 1 || f.count("ironink") != 1 || f.ingredientClaims().needed("ironink") != 1 {
				t.Fatal("failed ink batch", f.Progress.Message)
			}
			card := func(id string) *councilCard {
				t.Helper()
				f.warp(f.place(id).point)
				use(t, f, id)
				c := f.conversation()
				if c == nil || len(c.Replies) == 0 {
					t.Fatal("missing marker", id, f.Progress.Message)
				}
				return c
			}
			trace := "reply:" + card(start).Replies[0].ID
			f.warp(f.place(end).point)
			f.reply(trace)
			if _, open := f.siteAction(f.place(end)); open || f.count("ironink") != 1 || f.progress(q) != 1 {
				t.Fatal("cancel spent ink or opened passage")
			}
			card(start)
			f.setCount("ironink", 0)
			f.reply(trace)
			if f.progress(q) != 1 || f.ingredientClaims().needed("iron") != 1 {
				t.Fatal("lost ink bypassed replacement")
			}
			f.setCount("ironink", 1)
			f.rollGear("stonecut", 1)
			protected := &f.Equipment[len(f.Equipment)-1]
			protected.Locked = true
			id := protected.ID
			card(start)
			f.reply(trace)
			f.reply(trace)
			if f.count("ironink") != 0 || f.progress(q) != 2 || f.ingredientClaims().needed("ironink") != 0 {
				t.Fatal("bad restoration charge")
			}
			f = reloadOrders(t, f)
			c := card(start)
			f.reply("reply:" + c.Replies[0].ID)
			if !f.near(f.place(end)) {
				t.Fatal("skiff failed after reload")
			}
			c = card(end)
			if len(c.Replies) != 3 || c.Clue != f.inkLesson.Crack {
				t.Fatal("missing ward decision")
			}
			before, _, regen := f.bonus(f.Leader)
			f.reply("reply:" + c.Replies[i].ID)
			f.reply("reply:" + c.Replies[1-i].ID)
			power, _, mana := f.bonus(f.Leader)
			e := f.economy.Effects[name]
			if power-before != e.Power || mana-regen != e.Mana || f.Buffs[name] != f.Elapsed+e.Duration || f.progress(q) != 3 || f.Marks["ward:"+q.ID] != i+1 {
				t.Fatal("missing or duplicate party blessing", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == id && g.Locked }) || f.Marks["ward:"+q.ID] != i+1 {
				t.Fatal("lost locked equipment or choice")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) {
				t.Fatal("missing fare", f.Progress.Message)
			}
			c = card(end)
			if len(c.Replies) != 1 {
				t.Fatal("choice repeated after delivery")
			}
			f.reply("reply:" + c.Replies[0].ID)
			if !f.near(f.place(start)) {
				t.Fatal("lost return crossing")
			}
		})
	}
}
