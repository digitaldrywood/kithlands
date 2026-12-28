package main

import (
	"strings"
	"testing"
)

func TestTollHearing(t *testing.T) {
	for i, name := range []string{"register", "crossing"} {
		t.Run(name, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.Foes = nil
			h := f.secondToll.hearing
			f.Progress.XP = f.rules.Levels[5]
			f.rest(&f.Progress)
			if len(f.appendHearing(nil)) != 0 {
				t.Fatal("offered before claimant")
			}
			f.questItem("done:"+h.After, 1)
			for _, j := range h.Jobs {
				q := j.Quest
				f.warp(f.place(q.NPC).point)
				if !f.questAction("quest:accept:" + q.ID) {
					t.Fatal("unavailable", q.ID)
				}
				for n, s := range j.Steps {
					if s.Site == "toll_case_oath" {
						pulse(f, fieldCommand{})
						screen := f.watchScreen()
						if screen == nil || screen.Runner == nil {
							t.Fatal("missing witness")
						}
						a := *screen.Runner
						f.warp(f.place("camp").point)
						f.walkWitness(.5)
						if f.witnessPosition() != a {
							t.Fatal("abandoned witness walked alone")
						}
						f = reloadOrders(t, f)
						f.Foes = nil
						if f.witnessPosition() != a {
							t.Fatal("lost bridge checkpoint")
						}
						f.warp(f.place(s.Site).point)
						use(t, f, s.Site)
						if len(f.tollCard().Replies) > 0 {
							t.Fatal("accepted absent witness")
						}
						f.warp(point{})
						for range 14 {
							f.walkWitness(.1)
						}
						f.warp(f.place(s.Site).point)
						for range 12 {
							f.walkWitness(.1)
						}
					}
					f.warp(f.place(s.Site).point)
					use(t, f, s.Site)
					c := f.tollCard()
					if c == nil || len(c.Replies) != len(s.Choices) {
						t.Fatalf("missing case at %q %+v", s.Site, c)
					}
					if s.Site == "toll_case_oath" && c.Clue != h.Statement[i] {
						t.Fatal("wrong witness", c.Clue)
					}
					if s.Retry != "" {
						pulse(f, fieldCommand{Action: "reply:" + c.Replies[0].ID})
						if f.progress(q) != n || f.tollCard().Question != s.Retry {
							t.Fatal("incorrect answer accepted", s.Site)
						}
					}
					choice := s.Correct
					if s.Site == "toll_case_reeds" || s.Site == "toll_case_hearing" {
						choice = i
					}
					reply := fieldCommand{Action: "reply:" + c.Replies[choice].ID}
					pulse(f, reply)
					pulse(f, reply)
					if f.progress(q) != n+1 || f.paidRuling() != 0 {
						t.Fatal("invalid advancement", s.Site)
					}
				}
				f.warp(f.place(q.NPC).point)
				before, gear := f.Gold, len(f.Equipment)
				if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
					t.Fatal("invalid hand-in", q.ID)
				}
				want := q.Gold
				if i == 0 && q.ID == "toll_purses" {
					want += h.Bonus
				}
				if f.Gold-before != want {
					t.Fatal(q.ID, f.Gold-before, want)
				}
				if q.Quality > 0 {
					if len(f.Equipment) != gear+1 {
						t.Fatal("glove count")
					}
					prize := f.Equipment[gear]
					if prize.Slot != h.Slot || f.PaidQuests[q.ID].GearID != prize.ID || f.proficiency(f.hero(f.Lineup[f.Leader]), prize) != "" {
						t.Fatal("misfitted prize", prize)
					}
				}
			}
			f = reloadOrders(t, f)
			f.Foes = nil
			if f.paidRuling() != i+1 || f.watchScreen().Ruling != i+1 {
				t.Fatal("lost ruling")
			}
			f.warp(f.place("toll_case_hearing").point)
			use(t, f, "toll_case_hearing")
			if card := f.tollCard(); card == nil || card.Clue != h.Posted[i] || len(card.Replies) != i {
				t.Fatal("service mismatch", card)
			}
			f.warp(f.place("camp").point)
			f.questItem("route:brine", 99)
			discount := (1 - i) * h.Discount
			if route := f.frame(false).Coaches[0]; route.Discount != discount {
				t.Fatal("wrong public fare", route)
			}
			f.questItem("done:levy", 1)
			f.questItem("picked:levy:evidence", 1)
			route := f.frame(false).Coaches[0]
			if route.Discount != discount+3 {
				t.Fatal("lost seal reduction", route)
			}
			ticket, cost := route.ticket(false)
			before := f.Gold
			f.boardCoach(ticket)
			if f.Gold != before-cost {
				t.Fatal("wrong ticket price")
			}
			p := &f.secondToll.pier
			q := p.Charter.Quest
			f.warp(f.place(q.NPC).point)
			if f.questAction("quest:accept:" + q.ID) {
				t.Fatal("early charter")
			}
			f.Progress.XP = f.rules.Levels[q.Level-1]
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing hearing charter")
			}
			other := p.Jobs[2].Quest.ID
			f.questItem("done:"+other, 1)
			f.questItem("bill:"+other, 1)
			f.questItem("done:"+p.Run.ID, 1)
			if f.charterSupplier() != &p.Jobs[i] || !strings.Contains(f.pierCard(f.place(p.Charter.Road)).Question, p.Jobs[i].Contract) {
				t.Fatal("manifest overwritten")
			}
		})
	}
}
