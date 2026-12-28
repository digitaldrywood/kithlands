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

func TestAlchemyLesson(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	l := workshopAssignment(t, f, "brew")
	q, eligible := f.workshopQuest(l)
	if eligible {
		t.Fatal("untrained offer")
	}
	do := func(action string) { pulse(f, fieldCommand{Action: action}) }
	do("trade:learn:Alchemy")
	f.warp(f.place(q.NPC).point)
	if !f.hasProfession("Herbalism") || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("missing herb access or offer", f.Progress.Message)
	}
	f.Gold = 75
	f.warp(f.place("market").point)
	f.setCount("mint", 0)
	f.setCount("sage", 0)
	f.Refill["mint"], f.Refill["well"] = f.Elapsed+25, f.Elapsed+26
	for _, id := range []string{"mint", "sage"} {
		if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool { return row.ID == q.ID && row.Action == "use:market" && row.Supply == id }) {
			t.Fatal("no fallback for", id)
		}
		do("buy:" + id)
	}
	do("buy:potion")
	if _, ok := f.siteAction(f.place(l.Post)); ok || f.progress(q) != 0 {
		t.Fatal("purchased potion skipped batch")
	}
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:brew") {
		t.Fatal("missing blue bottle order", f.Progress.Message)
	}
	f.warp(f.place(q.To).point)
	f.give("mint", 1)
	f.give("sage", 1)
	before := f.count("potion")
	do("make:brew")
	if f.Marks["order:brew"] != 1 || f.progress(q) != 0 || f.count("potion") != before {
		t.Fatal("commission confused with personal batch", f.Progress.Message)
	}
	do("make:brew")
	if f.count("potion") != before+potionsPerBatch || f.progress(q) != 1 || f.ingredientClaims().needed("potion") != 1 {
		t.Fatal("missing personal dose", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(l.Post).point)
	use(t, f, l.Post)
	c := f.conversation()
	if c == nil || len(c.Replies) != 1 {
		t.Fatal("missing miller", f.Progress.Message)
	}
	reply := "reply:" + c.Replies[0].ID
	f.reply(reply)
	f.reply(reply)
	if f.count("potion") != before+2 || f.progress(q) != 2 || f.ingredientClaims().needed("potion") != 0 {
		t.Fatal("wrong dose count", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place("market").point)
	do("buy:redcap")
	if f.progress(q) != 2 || !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool { return row.ID == q.ID && row.Action == "use:redcap" }) {
		t.Fatal("purchased cap bypassed the field lead")
	}
	f.Foes = nil
	held := f.count("redcap")
	f.warp(f.place(l.Source).point)
	use(t, f, l.Source)
	if f.progress(q) != 3 || f.count("redcap") <= held {
		t.Fatal("no fresh coppercap", f.Progress.Message)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count("redcap") <= held || f.count("potion") != before+2 {
		t.Fatal("bad alchemy payout", f.Progress.Message)
	}
}
