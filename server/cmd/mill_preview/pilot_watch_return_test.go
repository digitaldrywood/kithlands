package main

import (
	"slices"
	"testing"
)

func TestWatchShiftReturn(t *testing.T) {
	const home, id, host = "alden", "shift_knots", "shift_ivo"
	for _, mode := range []string{"solo", "party"} {
		t.Run(mode, func(t *testing.T) {
			var f *fieldSession
			open, resume := "story:alden", "story:errand:alden:"+id
			if mode == "party" {
				f = contractParty(t, home)
				open, resume = "story:visit:alden", "story:visit:alden:"+id
			} else {
				f = fresh(t)
			}
			hero := func(v fieldFrame) fieldHero {
				t.Helper()
				i := slices.IndexFunc(v.Roster, func(h fieldHero) bool { return h.ID == home })
				if i < 0 {
					t.Fatal("missing Alden")
				}
				return v.Roster[i]
			}
			if f.storyAction(resume) || hero(f.frame(false)).PendingWatch != nil {
				t.Fatal("unaccepted watch was resumable")
			}
			if v := pulse(f, fieldCommand{Action: open}); v.QuestHosts[host] != "offer" {
				t.Fatal("missing watch offer", v.Message, v.QuestHosts)
			}
			c := campaign{t: t, f: f, v: f.frame(false), walkQuests: true, low: 100}
			reply := func(site string, index int) {
				t.Helper()
				if c.v.Council == nil {
					c.approachQuest("use:" + site)
					c.turn("use:" + site)
				}
				if c.v.Council == nil || index >= len(c.v.Council.Replies) {
					c.fail("missing watch reply at " + site)
				}
				c.turn("reply:" + c.v.Council.Replies[index].ID)
			}
			reply(host, 0)
			if c.v.QuestHosts[host] != "active" {
				c.fail("missing in-progress watch marker")
			}
			resumeWatch := func(ready bool) {
				t.Helper()
				c.turn("story:leave")
				c.f = reloadOrders(t, c.f)
				c.tick("")
				row := hero(c.v).PendingWatch
				if row == nil || row.ID != id || row.Local || row.Action != resume || row.Ready != ready || row.Objective == "" || c.v.QuestHosts[host] != "" {
					t.Fatalf("incorrect camp reminder after reload: %+v", row)
				}
				if c.f.storyAction("story:visit:alden:shift_signal") || c.f.storyAction("story:errand:alden:shift_signal") {
					t.Fatal("resumed the wrong watch job")
				}
				c.turn(row.Action)
				if c.v.Guidance != id || c.v.Pinned != id || hero(c.v).PendingWatch != nil || len(c.f.path) > 0 || c.f.errandID() != home {
					c.fail("incorrect return from camp")
				}
				if ready && (row.TurnIn != "Ferryman Ivo" || c.v.QuestHosts[host] != "ready") {
					c.fail("turn-in marker missing")
				}
			}
			resumeWatch(false)
			for _, i := range []int{1, 0, 2} {
				reply("shift_ropewalk", i)
			}
			resumeWatch(true)
			reply(host, 0)
			if !c.f.done(id) || c.v.QuestHosts[host] == "ready" || (c.v.Level == 1 && c.v.QuestHosts[host] != "") {
				c.fail("stale turn-in or premature follow-up")
			}
			c.turn("story:leave")
			if hero(c.v).PendingWatch != nil || c.f.storyAction(resume) {
				c.fail("completed watch still resumable")
			}
		})
	}
}
