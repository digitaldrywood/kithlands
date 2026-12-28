package main

import (
	"slices"
	"testing"
)

func orderTrial(t *testing.T, f *fieldSession, key string, dst any, l *tradeOrder) questDef {
	t.Helper()
	if l.Quest.Level > len(f.rules.Levels) {
		if f.place(l.Post).ID != "" || slices.ContainsFunc(f.appendKilnOrder(nil), func(q questDef) bool { return q.ID == l.forHero(f.Lineup[f.Leader]).ID }) {
			t.Fatal("unreachable assignment visible below cap")
		}
		f.rules.Levels = slices.Clone(f.rules.Levels)
		for len(f.rules.Levels) < l.Quest.Level {
			f.rules.Levels = append(f.rules.Levels, f.rules.Levels[len(f.rules.Levels)-1]+10000)
		}
		if err := f.loadTradeOrder(fieldShared, key, dst, l); err != nil {
			t.Fatal(err)
		}
	}
	f.Foes = nil
	f.openSchool()
	hero := f.Lineup[f.Leader]
	f.Progress.XP = f.rules.Levels[l.Quest.Level-1]
	track := f.Masteries[hero]
	track.Training = f.Progress.XP
	f.Masteries[hero] = track
	f.rest(&f.Progress)
	f.warp(f.place("camp").point)
	f.commerce("trade:learn:" + l.pattern.Profession)
	f.questItem("done:"+l.Prior+"_"+hero, 1)
	for rank := 1; rank < max(l.Rank, l.pattern.Level); rank++ {
		if _, ok := f.tradeOrderQuest(l); ok {
			t.Fatal("early trade offer", rank)
		}
		f.gainTrade(l.pattern.Profession, 5)
	}
	q, ok := f.tradeOrderQuest(l)
	f.warp(f.place(q.NPC).point)
	if !ok || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("missing trained offer", q.ID, f.Progress.Message)
	}
	return q
}

func trialReply(t *testing.T, f *fieldSession, index int) string {
	t.Helper()
	c := f.workshopCard()
	if c == nil || index >= len(c.Replies) {
		t.Fatalf("missing workshop reply %d at %s: %+v", index, f.detourHost, c)
	}
	return "reply:" + c.Replies[index].ID
}

func TestAntitoxin(t *testing.T) {
	for _, buy := range []bool{false, true} {
		t.Run(map[bool]string{false: "distill", true: "prepared"}[buy], func(t *testing.T) {
			f := fresh(t)
			l := &f.studiesB.medicine
			q := orderTrial(t, f, "antitoxin", l, &l.tradeOrder)
			r := l.pattern
			f.setCount(r.Output, 1)
			site := f.place(l.Post)
			if !buy {
				for id, n := range r.Needs {
					f.setCount(id, n)
				}
				f.warp(f.place(q.To).point)
				f.commerce("make:" + r.ID)
				if f.count(r.Output) != 2 || f.Marks[q.Event] != 1 {
					t.Fatal("fresh batch", f.Progress.Message)
				}
			}
			f.warp(site.point)
			f.visitWorkshop(site)
			if buy {
				f.Gold = l.Price
				act := trialReply(t, f, 0)
				f.Gold--
				f.kilnReply(act)
				if f.Gold != l.Price-1 || f.Marks[q.Event] != 0 {
					t.Fatal("overdrawn or old stock used")
				}
				f.Gold++
				f.kilnReply(act)
				f.kilnReply(act)
				if f.Gold != 0 || f.Marks[q.Event] != 1 || f.Marks["base:"+q.ID] != 1 {
					t.Fatal("prepared base transaction")
				}
			}
			stock := f.count(r.Output)
			f.kilnReply(trialReply(t, f, 0))
			if f.Marks[q.Event] != 1 || f.count(r.Output) != stock || f.Progress.Message != l.Retry {
				t.Fatal("spent on healthy patient")
			}
			finish := trialReply(t, f, 1)
			f.kilnReply(finish)
			f.kilnReply(finish)
			if f.Marks[q.Event] != q.Goal || f.count(r.Output) != 1 {
				t.Fatal("spent unrelated stock")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("spare dose payout", f.Progress.Message)
			}
			hero := f.Lineup[f.Leader]
			f.Cooldowns["curse:"+hero] = 6
			f.startSupply(l.Dose.ID)
			var v fieldFrame
			f.antitoxinCard(&v)
			if len(v.Inventory) != 1 || v.Inventory[0].Quantity != 1 || f.Progress.Message != l.Clean {
				t.Fatal("healthy ally lost dose")
			}
			poison := "poison:" + hero
			f.Cooldowns[poison] = 6
			f.startSupply(l.Dose.ID)
			if f.Cooldowns[poison] != 0 || f.Cooldowns["curse:"+hero] != 6 {
				t.Fatal("failed to clear only poison", f.Progress.Message)
			}
			f.Cooldowns[poison] = 6
			f.startSupply(l.Dose.ID)
			if _, n := f.antitoxinOwner(); n != 0 || f.Cooldowns[poison] != 6 {
				t.Fatal("dose replayed")
			}
		})
	}
}
