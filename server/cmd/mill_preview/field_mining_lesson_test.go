package main

import (
	"strings"
	"testing"
)

func TestMiningLesson(t *testing.T) {
	for _, trade := range []string{"Mining", "Blacksmithing"} {
		t.Run(trade, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			q, ok := f.miningQuest()
			if ok {
				t.Fatal("untrained offer")
			}
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			pulse(f, fieldCommand{Action: "trade:learn:" + trade})
			if _, ok := f.miningQuest(); ok || !f.hasProfession("Mining") {
				t.Fatal("early offer or missing mining access")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			visit := func(id string) {
				t.Helper()
				f.warp(f.place(id).point)
				use(t, f, id)
			}
			directions := func() string {
				t.Helper()
				for _, row := range f.frame(false).Quests {
					if row.ID == q.ID {
						return row.Action
					}
				}
				t.Fatal("missing survey")
				return ""
			}
			if trade == "Mining" {
				visit("mill_iron")
				f.Refill["iron"] = f.Elapsed + 30
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.progress(q) != 0 || directions() != "use:sample_cut_mill" {
				t.Fatal("missing fresh survey", f.Progress.Message)
			}
			ore := f.count("iron")
			if trade == "Mining" {
				visit("sample_cut_mill")
				if f.count("iron") != ore || f.Refill["mill_iron"] <= f.Elapsed {
					t.Fatal("survey mined a depleted seam")
				}
			} else {
				visit("mill_iron")
				if f.count("iron") <= ore || f.Refill["mill_iron"] <= f.Elapsed {
					t.Fatal("harvest lost ore or cooldown")
				}
			}
			if f.progress(q) != 1 || directions() != "use:sample_cut_quarry" {
				t.Fatal("missing mill clue", f.Progress.Message)
			}
			skill := f.tradeXP("Mining")
			visit("sample_cut_mill")
			if f.progress(q) != 1 || f.tradeXP("Mining") != skill {
				t.Fatal("duplicate clue")
			}
			f = reloadOrders(t, f)
			visit("sample_cut_quarry")
			card := f.conversation()
			if f.progress(q) != 2 || card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, "Mill road") || !strings.Contains(card.Clue, "Starfall") {
				t.Fatal("missing comparison", f.Progress.Message)
			}
			f.reply("reply:" + card.Replies[0].ID)
			if f.progress(q) != 2 || f.conversation() == nil || f.conversation().Question != f.miningLesson.Retry {
				t.Fatal("no second chance")
			}
			f = reloadOrders(t, f)
			reply := "reply:" + card.Replies[1].ID
			f.reply(reply)
			if f.progress(q) != 2 {
				t.Fatal("stale reply marked a seam")
			}
			visit("sample_cut_quarry")
			f.reply(reply)
			f.reply(reply)
			if f.progress(q) != 3 {
				t.Fatal("wrong survey count", f.Progress.Message)
			}
			f.warp(f.place(q.NPC).point)
			ore, wedge := f.count("iron"), f.count("wedge")
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) {
				t.Fatal("missing handoff", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			f.questAction("quest:" + q.ID)
			if f.count("iron") != ore+2 || f.count("wedge") != wedge+1 || f.Marks["shipment:"+q.ID] != 1 {
				t.Fatal("incorrect shipment")
			}
			glass := f.count("riftglass")
			pulse(f, fieldCommand{Action: "prepare:Mining:pack"})
			visit("ridge_iron")
			if f.count("wedge") != wedge || f.Prepared["Mining"] || f.count("riftglass") <= glass || f.count("iron") <= ore+2 {
				t.Fatal("wedge failed to recover glass", f.Progress.Message)
			}
		})
	}
}
