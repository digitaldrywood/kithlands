package main

import (
	"slices"
	"testing"
)

func workshopAssignment(t *testing.T, f *fieldSession, recipe string) *workshopLesson {
	t.Helper()
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Recipe == recipe {
			return l
		}
	}
	t.Fatalf("missing workshop assignment %q", recipe)
	return nil
}

func TestLoggingLesson(t *testing.T) {
	for _, trade := range []string{"Logging", "Leatherworking"} {
		t.Run(trade, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			l := workshopAssignment(t, f, "split_plank")
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			q, eligible := f.workshopQuest(l)
			if eligible {
				t.Fatal("untrained logging offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			pulse(f, fieldCommand{Action: "trade:learn:" + trade})
			if _, ok := f.workshopQuest(l); ok || !f.hasProfession("Logging") {
				t.Fatal("early offer or missing trade access")
			}
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.ingredientClaims().needed("deadfall") != 2 {
				t.Fatal("missing logging order", f.Progress.Message)
			}
			f.setCount("plank", 1)
			if _, ok := f.siteAction(f.place(l.Post)); ok {
				t.Fatal("old plank bypassed assignment")
			}
			f.setCount("plank", 0)
			visit := func(id string) { t.Helper(); f.warp(f.place(id).point); use(t, f, id) }
			f.Foes = nil
			for _, id := range []string{"apple", "redcap"} {
				if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool { return row.ID == q.ID && row.Action == "use:"+id }) {
					t.Fatal("missing timber directions", id)
				}
				visit(id)
			}
			if f.count("deadfall") != 2 || (f.count("redcap") > 0) != (trade == "Leatherworking") {
				t.Fatal("incorrect harvest", f.Progress.Message)
			}
			f.warp(f.place(q.To).point)
			pulse(f, fieldCommand{Action: "make:split_plank"})
			if f.progress(q) != 1 || f.count("deadfall") != 0 || f.ingredientClaims().needed("plank") != 1 {
				t.Fatal("wrong cutting cost", f.Progress.Message)
			}
			visit(l.Post)
			c := f.conversation()
			if c == nil || len(c.Replies) != 1 {
				t.Fatal("missing repair review", f.Progress.Message)
			}
			msg := "reply:" + c.Replies[0].ID
			f = reloadOrders(t, f)
			f.reply(msg)
			if f.progress(q) != 1 || f.count("plank") != 1 {
				t.Fatal("old reply spent a plank")
			}
			visit(l.Post)
			f.reply(msg)
			f.reply(msg)
			if f.progress(q) != 2 || f.count("plank") != 0 || f.count("sawstrip") != 1 || f.ingredientClaims().needed("plank") != 0 {
				t.Fatal("incorrect repair or tool payout", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			f.setCount("plank", 1)
			f.reply(msg)
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count("plank") != 1 || f.count("sawstrip") != 1 {
				t.Fatal("repeat repair after reload", f.Progress.Message)
			}
			pulse(f, fieldCommand{Action: "prepare:Logging:pack"})
			f.Foes = nil
			visit("moss")
			if f.Prepared["Logging"] || f.count("pitch") == 0 || f.count("heartwood") == 0 {
				t.Fatal("tool failed on a fresh cut", f.Progress.Message)
			}
		})
	}
}
