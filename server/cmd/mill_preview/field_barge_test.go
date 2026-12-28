package main

import "testing"

func TestBargeRepair(t *testing.T) {
	for i, name := range []string{"passenger", "logger"} {
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			f.openSchool()
			if i == 1 {
				pulse(f, fieldCommand{Action: "trade:learn:Logging"})
			}
			d := f.secondToll.pier.barge
			if f.hasProfession(d.Trade) != (i == 1) {
				t.Fatal("trade unavailable")
			}
			f.Progress.XP = f.rules.Levels[3]
			if len(f.appendBarge(nil)) != 0 {
				t.Fatal("missing first pier gate")
			}
			f.questItem("done:"+d.After, 1)
			if len(f.appendBarge(nil)) != 1 {
				t.Fatal("rubbing offer")
			}
			visit := func(id string) {
				t.Helper()
				f.warp(f.place(id).point)
				use(t, f, id)
				if f.tollCard() == nil {
					t.Fatalf("missing dialogue %s", id)
				}
			}
			reply := func(idx int) fieldCommand {
				t.Helper()
				card := f.tollCard()
				if card == nil || len(card.Replies) <= idx {
					t.Fatal("missing answer", card)
				}
				cmd := fieldCommand{Action: "reply:" + card.Replies[idx].ID}
				pulse(f, cmd)
				return cmd
			}
			for index, j := range d.Jobs {
				q := j.Quest
				f.warp(f.place(q.NPC).point)
				f.Progress.XP = f.rules.Levels[q.Level-2]
				if f.questAction("quest:accept:" + q.ID) {
					t.Fatal("early offer", q.ID)
				}
				f.Progress.XP = f.rules.Levels[q.Level-1]
				f.rest(&f.Progress)
				if !f.questAction("quest:accept:" + q.ID) {
					t.Fatal("no offer", q.ID)
				}
				for n, s := range j.Steps {
					if n == 0 || j.Steps[n-1].Site != s.Site {
						visit(s.Site)
					}
					if q.ID == "hull_load" && n == 0 {
						pulse(f, fieldCommand{Action: "reply:toll:" + s.Site + ":grain"})
						if i == 1 {
							if f.progress(q) != q.Goal-1 || f.tollCard().Clue != d.Look {
								t.Fatal("no grain insight")
							}
							reply(0)
							break
						}
						if f.progress(q) != 0 {
							t.Fatal("untrained logger skipped load")
						}
					}
					if q.ID == "hull_lines" && n == 1 {
						f = reloadOrders(t, f)
						f.Foes = nil
						visit(s.Site)
						if f.tollCard().Clue != s.Line {
							t.Fatal("lost tow line state")
						}
					}
					if s.Retry != "" {
						reply((s.Correct + 1) % len(s.Choices))
						if f.progress(q) != n || f.tollCard().Question != s.Retry {
							t.Fatal("incorrect choice", q.ID)
						}
					}
					cmd := reply(s.Correct)
					pulse(f, cmd)
					if f.progress(q) != n+1 {
						t.Fatal("replayed answer", q.ID)
					}
				}
				if index < 4 && f.bargeStage() != 0 {
					t.Fatal("opened passage before delivery")
				}
				f.warp(f.place(q.NPC).point)
				cache := f.count(d.Cache.ID)
				if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
					t.Fatal("turn-in", q.ID)
				}
				if q.ID == "hull_load" && f.count(d.Cache.ID) != cache+d.Cache.Quantity {
					t.Fatal("missing dry wood")
				}
				if index >= 3 {
					if f.watchScreen().Barge != index-2 {
						t.Fatal("barge stage", q.ID)
					}
					visit(hullRaft)
					reply(0)
					if !f.near(f.place(hullDeck)) {
						t.Fatal("wrong bank")
					}
					use(t, f, hullDeck)
					if index < 5 && len(f.tollCard().Replies) != 1 {
						t.Fatal("premature supplies")
					}
				}
			}
			f = reloadOrders(t, f)
			f.Foes = nil
			visit(hullDeck)
			g := d.Goods[0]
			f.Gold = 0
			before := f.count(g.ID)
			reply(0)
			if f.count(g.ID) != before || f.Gold != 0 {
				t.Fatal("free barge supply")
			}
			f.Gold = 7
			cmd := reply(0)
			if f.tollCard() == nil {
				t.Fatal("shop closed during purchase")
			}
			pulse(f, cmd)
			if f.count(g.ID) != before+1 || f.Gold != 7-g.Price {
				t.Fatal("repeated purchase")
			}
			reply(len(d.Goods))
			if !f.near(f.place(hullRaft)) {
				t.Fatal("return unavailable")
			}
		})
	}
}
