package main

import "testing"

func TestLiftPaths(t *testing.T) {
	f := fresh(t)
	f.liftJobs().checkLocalPaths(t, "lift_kite_1", "lift_kite_2")
	if f.pendingLift("kest") != nil {
		t.Fatal("offer before the fish stall reopens")
	}
}
func TestLiftBallast(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "kest"))
	f.questItem("done:roost_martens", 1)
	row := f.pendingWatch("kest")
	if row == nil || row.ID != "lift_fee" || !row.Offer {
		t.Fatal("missing freight invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "lift_")
	answer("board", 0)
	answer("tally", 0)
	answer("bill", 0)
	answer("latch", 2)
	if f.Marks["lift_latch_fee"] != 0 {
		t.Fatal("accepted the wrong extra fee")
	}
	answer("latch", 0)
	answer("board", 1)
	answer("board", 0)
	if !f.liftState().Quill {
		t.Fatal("missing quill")
	}
	answer("board", 0)
	answer("winch", 0)
	answer("west", 0)
	if f.liftState().Readings[1] != 0 {
		t.Fatal("unread weight revealed")
	}
	answer("east", 0)
	w := f.liftState().Readings
	heavy, light := "west", "east"
	if w[1] > w[0] {
		heavy, light = light, heavy
	}
	answer(light, 0)
	if f.liftState().Released != 0 {
		t.Fatal("brake failed")
	}
	answer(heavy, 0)
	f = reloadOrders(t, f)
	if f.liftState().Readings != w || f.liftState().Released == 0 {
		t.Fatal("lost ballast progress")
	}
	answer(light, 0)
	answer("winch", 0)
	if f.liftState().Landed || f.foe("lift_kite_1") != nil {
		t.Fatal("platform fell")
	}
	for i, id := range f.lift.Kites {
		old := answer([]string{"winch", "pack"}[i], 1-i)
		f.reply(old)
		waitFor(t, f, func() bool { return f.foe(id) != nil })
		if f.foe(f.lift.Kites[1-i]) != nil {
			t.Fatal("both kites loose")
		}
		e := f.foe(id)
		f.hit(e, f.Leader, e.MaxHP*2, "strike")
		if f.liftState().Cleared != i+1 {
			t.Fatal("missing crew defense")
		}
	}
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["lift_ballast"].GearID != f.Equipment[n].ID {
		t.Fatal("lost or repeated boots")
	}
}
func TestLiftReturn(t *testing.T) {
	for i, name := range []string{"weight", "basket"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "kest"))
			for _, id := range []string{"roost_martens", "lift_fee", "lift_ballast"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:kest"})
			answer := localResponder(t, &f, "lift_")
			answer("board", 0)
			answer("post", 1-i)
			answer("post", 1)
			if f.liftState().Tariff != 0 || f.Marks["lift_plan"] != 0 {
				t.Fatal("spent the tariff choice")
			}
			answer("post", i)
			answer("post", 0)
			answer("pack", 2-i)
			if f.liftState().Carrying {
				t.Fatal("accepted alternative tariff")
			}
			answer("pack", 1+i)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("kest")
			if row == nil || row.Progress != "Two baskets" {
				t.Fatal("missing cargo reminder", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			f.journalAction("tracking:off")
			if !f.liftState().Carrying || f.liftState().Tariff != 1+i {
				t.Fatal("lost cargo or tariff on return")
			}
			answer("lower", 1)
			if f.liftState().Sent {
				t.Fatal("overloaded hook")
			}
			answer("lower", 0)
			if _, ok := f.liftOption(f.place("lift_lower")); ok {
				t.Fatal("passenger service open before inspection")
			}
			answer("upper", 1)
			answer("post", 1)
			if f.Marks["lift_published"] != 0 {
				t.Fatal("charged passengers")
			}
			answer("post", 0)
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.HideObjective || !f.liftState().Open {
				t.Fatal("lost passenger service")
			}
			old := answer("upper", 0)
			f.reply(old)
			if !f.near(f.place("lift_lower")) {
				t.Fatal("stale ride replay")
			}
			answer("lower", 0)
			if !f.near(f.place("lift_upper")) {
				t.Fatal("return trip failed")
			}
		})
	}
}
