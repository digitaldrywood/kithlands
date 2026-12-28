package main

import "testing"

func TestQuorumPaths(t *testing.T) {
	f := fresh(t)
	f.quorumJobs().checkLocalPaths(t)
	if f.pendingQuorum("brin") != nil {
		t.Fatal("vote without a petition")
	}
}
func TestQuorumSightAndScale(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "brin"))
	f.questItem("done:plumb_brace", 1)
	row := f.pendingWatch("brin")
	if row == nil || row.ID != "quorum_sight" || !row.Offer {
		t.Fatal("missing invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "quorum_")
	answer("board", 0)
	answer("apprentice", 0)
	answer("stool", 0)
	for range 3 {
		answer("dais", 0)
	}
	answer("dais", 2)
	if !f.quorumState().Carrying || f.quorumState().Height != 3 {
		t.Fatal("blocked the back row")
	}
	answer("dais", 1)
	answer("dais", 2)
	answer("board", 0)
	if !f.quorumState().Stool {
		t.Fatal("no carved stool")
	}
	answer("board", 0)
	answer("die", 0)
	if f.quorumState().Cast {
		t.Fatal("cast a shallow ballot")
	}
	answer("die", 1)
	answer("scale", 2)
	if f.quorumState().Weighed || f.quorumState().Tilt != 1 {
		t.Fatal("recorded empty pan")
	}
	for range f.quorumWeight() + 1 {
		answer("scale", 0)
	}
	if f.quorumState().Tilt != -1 {
		t.Fatal("right pan did not drop")
	}
	answer("scale", 1)
	if f.quorumState().Tilt != 0 {
		t.Fatal("balance failed to level")
	}
	answer("scale", 2)
	answer("clerk", 0)
	k := int(uint64(f.Seed) / 3 % 3)
	answer("scale", (k+1)%3)
	if f.quorumState().Swap {
		t.Fatal("full token blamed")
	}
	answer("scale", k)
	answer("clerk", 0)
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["quorum_copper"].GearID != f.Equipment[n].ID {
		t.Fatal("lost or repeated wristguards")
	}
}
func TestQuorumReturn(t *testing.T) {
	for i, name := range []string{"open", "screened"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "brin"))
			for _, id := range []string{"plumb_brace", "quorum_sight", "quorum_copper"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:brin"})
			answer := localResponder(t, &f, "quorum_")
			answer("board", 0)
			answer("dais", 0)
			answer("dais", 1-i)
			answer("dais", 1)
			if f.quorumState().Rule != 0 {
				t.Fatal("reconsideration spent the vote")
			}
			answer("dais", i)
			answer("dais", 0)
			answer("lamp", i)
			if f.quorumState().Counted != 0 {
				t.Fatal("ineligible voter included")
			}
			old := answer("lamp", 1-i)
			f.reply(old)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("brin")
			if row == nil || row.Progress != "1 / 3 benches" {
				t.Fatal("lost count", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			if f.quorumState().Rule != i+1 {
				t.Fatal("changed vote after reload")
			}
			f.journalAction("tracking:off")
			answer("pick", 1-i)
			answer("rope", i)
			answer("dais", i)
			if f.Marks["quorum_result"] != 0 {
				t.Fatal("wrong result accepted")
			}
			answer("dais", 1-i)
			if _, ok := f.quorumOption(f.place("quorum_near")); ok {
				t.Fatal("bridge available early")
			}
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.HideObjective || !f.quorumState().Bridge {
				t.Fatal("bridge or tracking lost")
			}
			old = answer("near", 0)
			f.reply(old)
			if !f.near(f.place("quorum_far")) {
				t.Fatal("stale crossing replay")
			}
			answer("far", 0)
			if !f.near(f.place("quorum_near")) {
				t.Fatal("return crossing failed")
			}
		})
	}
}
