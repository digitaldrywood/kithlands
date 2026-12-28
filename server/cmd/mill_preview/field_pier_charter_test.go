package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPierCharter(t *testing.T) {
	for _, supplier := range []int{0, 1, 2} {
		f := fresh(t)
		f.openSchool()
		f.Foes = nil
		p := f.secondToll.pier
		j, h := p.Jobs[supplier], p.Charter
		q := h.Quest
		offered := func() bool { return slices.ContainsFunc(f.openBook(), func(r questDef) bool { return r.ID == q.ID }) }
		for _, id := range []string{h.Road, h.Receiver} {
			if c := f.pierCard(f.place(id)); c == nil || c.Clue == "" || len(c.Replies) != 0 {
				t.Fatal("missing directions or early access", id)
			}
		}
		if _, ok := f.wildOption(f.place(h.Ferry)); !ok {
			t.Fatal("blocked free ferry")
		}
		f.questItem("done:"+j.Quest.ID, 1)
		f.questItem("bill:"+j.Quest.ID, 1)
		f.questItem("done:"+p.Run.ID, 1)
		f.Progress.XP = f.rules.Levels[q.Level-2]
		if offered() {
			t.Fatal("early offer")
		}
		f.Progress.XP = f.rules.Levels[q.Level-1]
		f.rest(&f.Progress)
		f.warp(f.place(q.NPC).point)
		if !offered() || !f.questAction("quest:accept:"+q.ID) {
			t.Fatal("missing charter")
		}
		expect := func(id string) {
			t.Helper()
			for _, row := range f.frame(false).Quests {
				if row.ID == q.ID {
					if row.Action != "use:"+id {
						t.Fatalf("expected route to %s, got %s", id, row.Action)
					}
					return
				}
			}
			t.Fatal("missing charter journal")
		}
		visit := func(id string) { t.Helper(); f.warp(f.place(id).point); use(t, f, id) }
		reply := func(id, suffix string) { t.Helper(); pulse(f, fieldCommand{Action: "reply:toll:" + id + ":" + suffix}) }
		expect(h.Ferry)
		pulse(f, fieldCommand{Action: "tracking:off"})
		visit(h.Road)
		if !strings.Contains(f.conversation().Question, j.Contract) {
			t.Fatal("missing freight manifest")
		}
		gold := f.Gold
		reply(h.Road, "ride")
		if f.Gold != gold || !f.inHuntDistrict(f.charterRegion(), f.anchor()) || !f.frame(false).HideObjective {
			t.Fatal("wagon destination, cost or tracking changed")
		}
		expect(h.Receiver)
		visit(h.Receiver)
		reply(h.Receiver, "declare:"+p.Jobs[(supplier+1)%3].Quest.ID)
		if f.progress(q) != 0 || !strings.Contains(f.conversation().Question, j.Contract) {
			t.Fatal("wrong bill signed")
		}
		reply(h.Receiver, "declare:"+j.Quest.ID)
		reply(h.Receiver, "declare:"+j.Quest.ID)
		if f.progress(q) != 1 || f.done(q.ID) {
			t.Fatal("signature replay or early payment")
		}
		f = reloadOrders(t, f)
		f.Foes = nil
		expect(h.Receiver)
		visit(h.Receiver)
		reply(h.Receiver, "back")
		if !f.near(f.place(h.Road)) {
			t.Fatal("no returning wagon")
		}
		expect(q.NPC)
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("charter turn in")
		}
		visit(h.Road)
		reply(h.Road, "ride")
		visit(h.Receiver)
		if len(f.conversation().Replies) != 1 {
			t.Fatal("offered early payment")
		}
		r := f.charterRegion()
		f.questItem("done:"+r.Hunt.Host, 1)
		if len(f.conversation().Replies) != 2 {
			t.Fatal("hunt depended on skiff")
		}
		f.questItem("route:"+r.ID, len(r.Steps))
		for i, lead := range f.freightLeads() {
			id := j.Goods[i].ID
			n := f.count(id)
			reply(h.Receiver, "parcel:"+lead.id)
			f = reloadOrders(t, f)
			f.Foes = nil
			visit(h.Receiver)
			reply(h.Receiver, "parcel:"+lead.id)
			if f.count(id) != n+h.Amount {
				t.Fatal("parcel replay", id)
			}
		}
	}
}
