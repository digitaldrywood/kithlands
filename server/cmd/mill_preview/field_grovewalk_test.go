package main

import "testing"

func TestGrovewalkPaths(t *testing.T) {
	f := fresh(t)
	f.grovewalkJobs().checkLocalPaths(t)
	if f.pendingGrovewalk("oren") != nil {
		t.Fatal("offer before sapling escape")
	}
}
func TestGrovewalkSignals(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "oren"))
	f.questItem("done:reedway_pool", 1)
	row := f.pendingWatch("oren")
	if row == nil || row.ID != "grovewalk_roofs" || !row.Offer {
		t.Fatal("missing invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "grovewalk_")
	answer("board", 0)
	answer("rule", 0)
	if f.Marks["grovewalk_limit"] != 0 {
		t.Fatal("no clearance for buds")
	}
	answer("rule", 1)
	answer("sedge", 0)
	if f.grovewalkState().Measured != 0 {
		t.Fatal("flagged a safe house")
	}
	for i, s := range []string{"fern", "sedge", "sail", "bell", "nest"} {
		answer(s, i%2)
	}
	answer("board", 0)
	answer("board", 0)
	answer("elm", 1)
	if f.grovewalkState().Elders != 0 {
		t.Fatal("elder stood on clay")
	}
	answer("elm", 0)
	answer("iris", 1)
	answer("west", 0)
	if _, ok := f.grovewalkOption(f.place("grovewalk_pin")); ok {
		t.Fatal("pin offered with only one rope")
	}
	pulse(f, fieldCommand{})
	before := f.grovewalkState()
	f = reloadOrders(t, f)
	if before != f.grovewalkState() || before.Ropes != 1 || before.Hold <= 0 {
		t.Fatal("lost lift on reload", before)
	}
	f.Elapsed += f.grovewalk.Hold
	if f.grovewalkState().Ropes != 0 {
		t.Fatal("late signal counted")
	}
	answer("east", 0)
	if f.grovewalkState().Ropes != 2 {
		t.Fatal("expired rope counted")
	}
	answer("west", 0)
	answer("pin", 0)
	if f.grovewalkState().Locked {
		t.Fatal("load released early")
	}
	answer("pin", 1)
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["grovewalk_shoulders"].GearID != f.Equipment[n].ID {
		t.Fatal("lost or repeated cuffs")
	}
}
func TestGrovewalkReturn(t *testing.T) {
	for i, name := range []string{"porches", "roofs"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "oren"))
			for _, id := range []string{"reedway_pool", "grovewalk_roofs", "grovewalk_shoulders"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:oren"})
			answer := localResponder(t, &f, "grovewalk_")
			answer("board", 0)
			answer("board", 1-i)
			answer("board", 1)
			if f.grovewalkState().Design != 0 {
				t.Fatal("reconsideration spent timber")
			}
			answer("board", i)
			answer("board", 0)
			if _, ok := f.grovewalkOption(f.place("grovewalk_fern")); ok {
				t.Fatal("last roof available before first")
			}
			answer("nest", 1-i)
			if f.grovewalkState().Guided != 0 {
				t.Fatal("unsafe passage accepted")
			}
			answer("nest", i)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("oren")
			if row == nil || row.Progress != "1 / 3 houses" {
				t.Fatal("missing return reminder", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			f.journalAction("tracking:off")
			if f.grovewalkState().Design != i+1 {
				t.Fatal("hinges changed on return")
			}
			answer("sail", 1-i)
			answer("fern", i)
			if _, ok := f.grovewalkOption(f.place("grovewalk_near")); ok {
				t.Fatal("early footpath")
			}
			answer("far", 0)
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.HideObjective || !f.grovewalkState().Open {
				t.Fatal("lost path or tracking")
			}
			old := answer("near", 0)
			f.reply(old)
			if !f.near(f.place("grovewalk_far")) {
				t.Fatal("duplicate passage")
			}
			answer("far", 0)
			if !f.near(f.place("grovewalk_near")) {
				t.Fatal("return failed")
			}
		})
	}
}
