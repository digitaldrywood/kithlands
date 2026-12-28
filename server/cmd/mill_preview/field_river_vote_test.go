package main

import "testing"

func TestRiverPetitions(t *testing.T) {
	for i := range 2 {
		f := fresh(t)
		f.Foes = nil
		f.openSchool()
		h := f.secondToll.hearing
		f.questItem("done:"+h.After, 1)
		for _, j := range h.Jobs {
			f.questItem("done:"+j.Quest.ID, 1)
		}
		f.questItem("toll:ruling", i+1)
		j := h.Petitions[i]
		q := j.Quest
		f.warp(f.place(q.NPC).point)
		f.Progress.XP = f.rules.Levels[q.Level-2]
		if f.questAction("quest:accept:" + q.ID) {
			t.Fatal("early petition")
		}
		f.Progress.XP = f.rules.Levels[q.Level-1]
		f.rest(&f.Progress)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("no petition")
		}
		var old fieldCommand
		for n, s := range j.Steps {
			if n == 1 && f.tollHearingCard(f.place(h.Petitions[1-i].Steps[1].Site)) != nil {
				t.Fatal("wrong hardship")
			}
			f.warp(f.place(s.Site).point)
			use(t, f, s.Site)
			card := f.tollCard()
			if card == nil || card.Clue != s.Line {
				t.Fatal("wrong petition", n, card)
			}
			if n == 2 {
				pulse(f, old)
				if f.progress(q) != n {
					t.Fatal("stale reply")
				}
			}
			if s.Retry != "" {
				pulse(f, fieldCommand{Action: "reply:" + card.Replies[1-s.Correct].ID})
				if f.progress(q) != n || f.tollCard().Question != s.Retry {
					t.Fatal("bad evidence accepted")
				}
			}
			cmd := fieldCommand{Action: "reply:" + card.Replies[s.Correct].ID}
			if n == 0 {
				old = cmd
			}
			pulse(f, cmd)
			if f.progress(q) != n+1 || !f.near(f.place(s.Site)) {
				t.Fatal("unexpected passage", n)
			}
			if n == 1 {
				f = reloadOrders(t, f)
				f.Foes = nil
			}
		}
		f.warp(f.place(q.NPC).point)
		gold := f.Gold
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold {
			t.Fatal("invalid vote")
		}
		f = reloadOrders(t, f)
		f.Foes = nil
		site := f.place(j.Steps[0].Site)
		f.warp(site.point)
		use(t, f, site.ID)
		if c := f.tollCard(); c == nil || len(c.Replies) > 0 || c.Clue != h.Residents[i] || c.Question != q.Coda || f.paidRuling() != i+1 {
			t.Fatal("lost vote", c)
		}
	}
}
