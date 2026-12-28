package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPierSupply(t *testing.T) {
	for _, chosen := range []int{0, 1, 2} {
		f := marchingTrio(t)
		f.openSchool()
		f.Foes = nil
		p := &f.secondToll.pier
		offered := func(id string) bool {
			return slices.ContainsFunc(f.openBook(), func(q questDef) bool { return q.ID == id })
		}
		if offered(p.Jobs[0].Quest.ID) {
			t.Fatal("early offer")
		}
		f.Progress.XP = f.rules.Levels[5]
		f.rest(&f.Progress)
		if offered(p.Run.ID) {
			t.Fatal("early delivery")
		}
		visit := func(id string) {
			t.Helper()
			f.warp(f.place(id).point)
			use(t, f, id)
		}
		interact := func(fragment string) string {
			t.Helper()
			c := f.conversation()
			if c != nil {
				for _, a := range c.Replies {
					if strings.Contains(a.ID, fragment) {
						return "reply:" + a.ID
					}
				}
			}
			t.Fatalf("missing %s at %q: %+v", fragment, f.detourHost, c)
			return ""
		}
		reply := func(s string) { t.Helper(); pulse(f, fieldCommand{Action: interact(s)}) }
		accept := func(q questDef) {
			t.Helper()
			visit(q.NPC)
			reply("accept:" + q.ID)
			if f.Marks["accepted:"+q.ID] != 1 {
				t.Fatal("no acceptance", q.ID)
			}
		}
		claim := func(q questDef) {
			t.Helper()
			visit(q.NPC)
			reply("complete:" + q.ID)
			if !f.done(q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("bad payout", q.ID)
			}
		}
		j := p.Jobs[chosen]
		q := j.Quest
		accept(q)
		switch chosen {
		case 0:
			f.warp(f.place("hearth").point)
			f.gainTrade("Cooking", 10)
			f.give("apple", 1)
			f.give("honey", 1)
			f.commerce("make:cider_rings")
		case 1:
			f.warp(f.place("bench").point)
			f.gainTrade("First Aid", 1)
			f.give("flax", 1)
			f.commerce("make:bandage")
		case 2:
			f.setCount(j.Item, 1)
		}
		if !f.pierReady(&j) || f.count(j.Item) != 1 {
			t.Fatal("could not prepare supplies", q.ID, f.Progress.Message)
		}
		visit(j.Post)
		old := interact(":give:")
		f.setCount(j.Item, 2)
		f.reply(old)
		if f.count(j.Item) != 2 || f.progress(q) != 0 {
			t.Fatal("stale consent accepted")
		}
		reply(":give:")
		if f.count(j.Item) != 1 || f.progress(q) != q.Goal {
			t.Fatal("handoff", q.ID)
		}
		before := f.count(j.Gift)
		claim(q)
		if j.Voucher != "" {
			if f.count(j.Gift) != before {
				t.Fatal("early redemption")
			}
			visit(j.Post)
			redeem := interact(":redeem")
			f.reply(redeem)
			f.reply(redeem)
		}
		if f.count(j.Gift) != before+j.Quantity {
			t.Fatal("missing reward")
		}
		accept(p.Run)
		visit(p.Desk)
		if len(f.conversation().Replies) != 1 {
			t.Fatal("unknown suppliers")
		}
		reply(":bill:" + q.ID)
		f = reloadOrders(t, f)
		f.Foes = nil
		p = &f.secondToll.pier
		if f.pierContract() == nil || f.pierContract().Quest.ID != q.ID {
			t.Fatal("lost bill")
		}
		visit(p.Stall)
		reply(":unload")
		if f.pierCard(f.place(p.Stall)) != nil {
			t.Fatal("stall opened before signature")
		}
		claim(p.Run)
		f = reloadOrders(t, f)
		f.Foes = nil
		p = &f.secondToll.pier
		g := j.Goods[0]
		f.Gold = g.Price
		before = f.count(g.ID)
		visit(p.Stall)
		order := interact(":buy:" + g.ID + ":")
		f.Gold--
		f.reply(order)
		if f.count(g.ID) != before || f.Gold != g.Price-1 {
			t.Fatal("overdraft")
		}
		f.Gold++
		f.reply(order)
		f.reply(order)
		if f.count(g.ID) != before+1 || f.Gold != 0 {
			t.Fatal("stall purchase", q.ID, f.Progress.Message)
		}
	}
}

func TestPierSupplyShift(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.Foes = nil
	f.Progress.XP = f.rules.Levels[5]
	f.rest(&f.Progress)
	for _, j := range f.secondToll.pier.Jobs {
		q := j.Quest
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing worker")
		}
		f.warp(f.place(j.Source).point)
		use(t, f, j.Source)
		f.reply("reply:toll:" + j.Source + ":fetch")
		f = reloadOrders(t, f)
		f.Foes = nil
		f.Leader = striker
		f.warp(f.place(j.Post).point)
		use(t, f, j.Post)
		f.reply("reply:toll:" + j.Post + ":wrong")
		if f.progress(q) != 0 || f.Marks["carry:"+q.ID] != 1 || f.Progress.Message != j.Retry {
			t.Fatal("lost cargo", q.ID, f.Progress.Message)
		}
		f.reply("reply:toll:" + j.Post + ":right")
		if f.progress(q) != q.Goal {
			t.Fatal("recovery failed", q.ID)
		}
	}
}
