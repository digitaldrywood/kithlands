package main

import (
	"maps"
	"slices"
	"testing"
)

func TestFerryWeave(t *testing.T) {
	for _, choice := range []string{"cord", "lining", "already reinforced"} {
		t.Run(choice, func(t *testing.T) {
			f := marchingTrio(t)
			l := &f.studiesB.weave
			q := orderTrial(t, f, "ferry_weave", l, &l.tradeOrder)
			owner := f.Lineup[f.Leader]
			other := f.Lineup[striker]
			if other == "" || owner == other {
				t.Fatal("missing second weaver")
			}
			if choice == "already reinforced" {
				previous := l.forHero(other)
				f.questItem("cord:"+previous.ID, 1)
				f.questItem("done:"+previous.ID, 1)
			}
			for _, id := range []string{owner, companyBag} {
				for range f.freeSpaces(id) {
					g := f.rewardItem("", 1, 1)
					if id != companyBag {
						g.PackID = id
					}
					f.Equipment = append(f.Equipment, g)
				}
				if !f.bagFull(id) {
					t.Fatal("expected full bag", id)
				}
			}
			before := slices.Clone(f.Equipment)
			f.setCount(l.Linen, 0)
			f.setCount(l.pattern.Output, 0)
			fibre := f.economy.Specialties[l.Farming].Rare
			pearl := f.economy.Specialties[l.Fishing].Rare
			f.setCount(fibre, 0)
			f.setCount(pearl, 0)
			f.Samples = map[string][]string{l.Farming: {"apple", "honey"}}
			if got := f.appendFerryWeave(nil)[0]; got.To != l.Bed {
				t.Fatal("farm directions", got.Objective)
			}
			f.setCount(fibre, 1)
			if got := f.appendFerryWeave(nil)[0]; f.economy.Nodes[got.To].Profession != l.Fishing {
				t.Fatal("fishing directions", got.Objective)
			}
			f.setCount(pearl, 1)
			post := f.place(l.Post)
			if choice == "cord" {
				f.Gold = l.Price
				f.warp(post.point)
				f.visitWorkshop(post)
				buy := trialReply(t, f, 0)
				f.kilnReply(buy)
				f.kilnReply(buy)
				if f.Gold != 0 || f.count(l.Linen) != 1 || f.Marks[q.Event] != 0 {
					t.Fatal("linen purchase or false progress")
				}
			} else {
				f.setCount(l.Linen, 1)
			}
			f.warp(f.place(q.To).point)
			f.commerce("make:" + l.Recipe)
			if f.count(l.pattern.Output) != 1 || f.Marks[q.Event] != 1 {
				t.Fatal("moon cord", f.Progress.Message)
			}
			f.warp(post.point)
			f.visitWorkshop(post)
			index := 0
			if choice == "lining" {
				index = 1
			}
			action := trialReply(t, f, index)
			if choice == "already reinforced" && len(f.workshopCard().Replies) != 1 {
				t.Fatal("duplicate company upgrade offered")
			}
			f.setCount(l.pattern.Output, 2)
			f.kilnReply(action)
			if f.count(l.pattern.Output) != 2 || f.Marks[q.Event] != 1 {
				t.Fatal("stale consent accepted")
			}
			f.setCount(l.pattern.Output, 1)
			f.kilnReply(action)
			f.kilnReply(action)
			if f.count(l.pattern.Output) != 0 || f.Marks[q.Event] != q.Goal || !f.bagFull(owner) || !f.bagFull(companyBag) {
				t.Fatal("early or repeated payout")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("turn in", f.Progress.Message)
			}
			upgraded, unchanged := owner, companyBag
			if choice == "cord" {
				upgraded, unchanged = companyBag, owner
			}
			if f.freeSpaces(upgraded) != 1 || f.freeSpaces(unchanged) != 0 || !slices.Equal(before, f.Equipment) {
				t.Fatal("wrong bag or changed contents", choice)
			}
			f.warp(post.point)
			f.setCount(l.pattern.Output, 1)
			f.Gold = l.Price - 1
			f.visitWorkshop(post)
			if c := f.workshopCard(); c == nil || c.Clue != l.Restock || len(c.Replies) != 0 {
				t.Fatal("finished weaver should see a linen quote, never a second fitting")
			}
			f.Gold = l.Price
			restock := trialReply(t, f, 0)
			f.kilnReply(restock)
			if f.Gold != 0 || f.count(l.Linen) != 1 || f.count(l.pattern.Output) != 1 || f.Progress.Message != l.Woven {
				t.Fatal("wrong restock charge or damaged moon cord")
			}
			if _, ok := f.ferryWeaveOption(post); ok {
				t.Fatal("restock available with cloth in hand")
			}
			f.setCount(l.Linen, 0)
			f.Gold = l.Price
			f.visitWorkshop(post)
			f.kilnReply(restock)
			if f.Gold != l.Price || f.count(l.Linen) != 0 || f.weaverSpace(upgraded) != 1 {
				t.Fatal("stale linen quote or repeated upgrade")
			}
			f.Leader = striker
			if f.freeSpaces(upgraded) != 1 || f.weaverSpace(other) != 0 || !slices.Equal(before, f.Equipment) {
				t.Fatal("leadership transfer changed bags")
			}
			saved := marchingTrio(t)
			saved.Marks = maps.Clone(f.Marks)
			saved.Equipment = before
			saved.Serial = f.Serial
			loaded := reloadOrders(t, saved)
			if loaded.freeSpaces(upgraded) != 1 || loaded.freeSpaces(unchanged) != 0 || len(loaded.Equipment) != len(before) {
				t.Fatal("bag size lost after reload")
			}
		})
	}
}
