package main

import (
	"slices"
	"strings"
	"testing"
)

func workshopAssignment(t *testing.T, f *fieldSession, recipe string) *workshopLesson {
	t.Helper()
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Recipe == recipe || recipe != "" && l.unlock.ID == recipe {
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

func TestWeavingLesson(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	l := workshopAssignment(t, f, "pattern_towrope")
	pulse(f, fieldCommand{Action: "trade:learn:Weaving"})
	q, eligible := f.workshopQuest(l)
	f.warp(f.place(q.NPC).point)
	if !eligible || !f.questAction("quest:accept:"+q.ID) || hollowRecipe(t, f, l.Recipe).Learned {
		t.Fatal("unexpected pattern state")
	}
	card := func(id string) *councilCard {
		t.Helper()
		f.warp(f.place(id).point)
		use(t, f, id)
		c := f.conversation()
		if c == nil || len(c.Replies) == 0 {
			t.Fatal("missing workshop review", id, f.Progress.Message)
		}
		return c
	}
	f.setCount("flax", 2)
	f.setCount("trout", 1)
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	if !f.bagFull(companyBag) {
		t.Fatal("company bag not full")
	}
	before := len(f.Equipment)
	reed := f.count("reed")
	copyAction := "reply:" + card(l.Recovery.Site).Replies[0].ID
	f.reply(copyAction)
	f.reply(copyAction)
	f = reloadOrders(t, f)
	if !hollowRecipe(t, f, l.Recipe).Learned || f.progress(q) != 1 || f.count("reed") != reed+1 || f.ingredientClaims().needed("flax") != 2 {
		t.Fatal("lost pattern or duplicated supply")
	}
	f.warp(f.place(q.To).point)
	pulse(f, fieldCommand{Action: "make:" + l.Recipe})
	if f.progress(q) != 2 || len(f.Equipment) != before+1 || !strings.HasPrefix(f.Equipment[before].Name, "Towrope knot") {
		t.Fatal("lost knot with full bag", f.Progress.Message)
	}
	id := f.Equipment[before].ID
	c := card(l.Post)
	if len(c.Replies) != 2 {
		t.Fatal("missing rescue choice")
	}
	f.reply("reply:" + c.Replies[0].ID)
	if f.progress(q) != 2 || f.conversation() == nil || f.conversation().Question != l.Recovery.Retry {
		t.Fatal("no retry for loose line")
	}
	f = reloadOrders(t, f)
	c = card(l.Post)
	f.reply("reply:" + c.Replies[1].ID)
	if f.progress(q) != 3 {
		t.Fatal("failed to rig rescue line")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.done(q.ID) {
		t.Fatal("missing handoff", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	if len(f.Equipment) < before+1 || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == id }) || !hollowRecipe(t, f, l.Recipe).Learned {
		t.Fatal("lost necklace or pattern on reload")
	}
}

func TestTailoringLesson(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.changeClass("alden:cleave")
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	l := workshopAssignment(t, f, "guild_flaxlinen")
	pulse(f, fieldCommand{Action: "trade:learn:Tailoring"})
	q, ok := f.workshopQuest(l)
	f.warp(f.place(q.NPC).point)
	if !ok || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("missing watch order", f.Progress.Message)
	}
	f.setCount("flax", 2)
	f.setCount("mint", 2)
	f.setCount("flaxlinen", 0)
	f.warp(f.place(q.To).point)
	spin := func() { pulse(f, fieldCommand{Action: "make:" + l.Recipe}) }
	spin()
	if _, ok := f.siteAction(f.place(l.Post)); ok || f.count("flaxlinen") != 1 || f.ingredientClaims().needed("flax") != 1 || f.ingredientClaims().needed("flaxlinen") != 1 {
		t.Fatal("first roll not reserved", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == q.ID && row.Recipe == l.Recipe && row.Objective == l.Spare
	}) {
		t.Fatal("missing second roll directions")
	}
	spin()
	if f.count("flaxlinen") != 2 || f.ingredientClaims().needed("flax") != 0 || f.progress(q) != 1 {
		t.Fatal("second roll confused with fitting", f.Progress.Message)
	}
	f.warp(f.place(l.Post).point)
	use(t, f, l.Post)
	card := f.conversation()
	if card == nil || len(card.Replies) != 1 {
		t.Fatal("missing Jory", f.Progress.Message)
	}
	reply := "reply:" + card.Replies[0].ID
	f.take("flaxlinen", 1)
	f.reply(reply)
	if f.progress(q) != 1 || f.count("flaxlinen") != 1 {
		t.Fatal("spent last roll on stale fitting")
	}
	f.give("flaxlinen", 1)
	use(t, f, l.Post)
	gear := slices.Clone(f.Equipment)
	f.reply(reply)
	f.reply(reply)
	if f.progress(q) != 2 || f.count("flaxlinen") != 1 || !slices.Equal(gear, f.Equipment) {
		t.Fatal("incorrect cuff fitting")
	}
	f = reloadOrders(t, f)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count("flaxlinen") != 1 || f.ingredientClaims().needed("flaxlinen") != 0 {
		t.Fatal("lost spare linen", f.Progress.Message)
	}
}
