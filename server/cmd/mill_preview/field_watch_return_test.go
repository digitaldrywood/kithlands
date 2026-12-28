package main

import (
	"strings"
	"testing"
)

func watchReturnParty(t *testing.T) *campaign {
	t.Helper()
	f := contractParty(t, "alden")
	for _, id := range []string{"shift_knots", "shift_green", "shift_signal"} {
		f.questItem("done:"+id, 1)
	}
	c := &campaign{t: t, f: reloadOrders(t, f), walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:alden")
	if c.v.Visiting != "alden" || c.v.QuestHosts["shift_ivo"] != "offer" || c.f.watchScreen() == nil || c.f.watchScreen().Stage != "returned" {
		c.fail("watch not offered after reloading the first arc")
	}
	return c
}

func watchReturnReply(c *campaign, site string, index int) string {
	c.t.Helper()
	for retries := 0; retries < 3 && c.v.Council == nil; retries++ {
		c.approachQuest("use:" + site)
		c.turn("use:" + site)
		if !c.v.Combat {
			break
		}
	}
	if c.f.detourHost != site || c.v.Council == nil || len(c.v.Council.Replies) <= index {
		c.fail("expected watch conversation at " + site)
	}
	action := "reply:" + c.v.Council.Replies[index].ID
	c.turn(action)
	return action
}

func TestWatchReturnInvitations(t *testing.T) {
	f := contractParty(t, "alden")
	for _, id := range []string{"shift_knots", "shift_green", "shift_signal"} {
		f.questItem("done:"+id, 1)
	}
	for i, id := range []string{"shift_signs", "shift_key", "shift_vote"} {
		f.Progress.XP = f.rules.Levels[i+2]
		f.rest(&f.Progress)
		if f.pendingWatch("alden") != nil || f.storyAction("story:visit:alden:"+id) {
			t.Fatal("early invitation", id)
		}
		f.Progress.XP = f.rules.Levels[i+3]
		f.journalAction("tracking:off")
		f = reloadOrders(t, f)
		frame := f.frame(false)
		var row *journalEntry
		for _, hero := range frame.Roster {
			if hero.ID == "alden" {
				row = hero.PendingWatch
			}
		}
		if row == nil || !row.Offer || row.Ready || row.ID != id || row.Action != "story:visit:alden:"+id || !strings.Contains(row.Description, "Ivo") || !frame.HideObjective {
			t.Fatalf("missing invitation for %s: %+v", id, row)
		}
		v := pulse(f, fieldCommand{Action: row.Action})
		if v.Visiting != "alden" || v.Guidance != id || v.Pinned != id || v.QuestHosts["shift_ivo"] != "offer" || v.HideObjective || f.Marks["accepted:"+id] != 0 || len(f.path) != 0 {
			t.Fatal("invitation should only travel and track", id, v.Visiting, v.Guidance, v.Pinned, v.Message)
		}
		pulse(f, fieldCommand{Action: "story:leave"})
		f.questItem("done:"+id, 1)
	}
}

func TestWatchReturnCrews(t *testing.T) {
	for choice, name := range []string{"families", "ferrymen"} {
		t.Run(name, func(t *testing.T) {
			c := watchReturnParty(t)
			if choice == 1 {
				c.turn("tracking:off")
			}
			start := c.f.Elapsed
			if _, ok := c.f.siteAction(c.f.place("shift_pier")); ok {
				c.fail("crossing unlocked before signing")
			}
			say := func(site string, index int) string {
				t.Helper()
				return watchReturnReply(c, "shift_"+site, index)
			}
			say("ivo", 0)
			say("lantern", 0)
			say("neta", 1)
			if c.f.watchScreen().Signal != "open" || c.f.Marks["work:shift_signs"] != 1 {
				c.fail("incorrect sign advanced the warning")
			}
			say("neta", 0)
			say("netb", 1)
			say("netb", 0)
			if c.f.watchScreen().Signal != "pair" {
				c.fail("lost the double shutter cue")
			}
			say("signpost", 1)
			say("ivo", 0)
			if !c.f.watchScreen().Shuttered || !c.f.done("shift_signs") {
				c.fail("missing shuttered lantern")
			}
			say("ivo", 0)
			say("apprentice", 0)
			say("locker", 0)
			if c.f.watchScreen().Runner == nil {
				c.fail("runner missing after baiting locker")
			}
			runner := *c.f.watchScreen().Runner
			say("locker", 1)
			c.f = reloadOrders(t, c.f)
			c.tick("")
			if choice == 1 && !c.v.HideObjective {
				c.fail("tracking resumed after loading the watch trail")
			}
			if view := c.f.watchScreen(); view.Runner == nil || *view.Runner == runner || !view.Shuttered {
				c.fail("runner or lantern lost on reload")
			}
			say("chalk", 0)
			say("trail", 1)
			say("buyer", 0)
			iron, gear := c.f.count("iron"), len(c.f.Equipment)
			reward := say("ivo", choice)
			c.turn(reward)
			paid := c.f.PaidQuests["shift_key"]
			if !c.f.done("shift_key") || c.f.watchScreen().Runner != nil || c.f.count("iron") != iron+3*choice || len(c.f.Equipment) != gear+1-choice {
				c.fail("missing or repeated reward")
			}
			if choice == 0 {
				belt := c.f.Equipment[gear]
				if paid.GearID != belt.ID || belt.Slot != "waist" || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), belt) != "" {
					t.Fatalf("unwearable watch belt: %+v", belt)
				}
			}
			say("ivo", 0)
			say("ropewalk", 2)
			say("neta", 0)
			say("netb", 0)
			if c.f.watchCrew() != nil {
				c.fail("crew chosen before signing")
			}
			vote := say("ivo", choice)
			c.turn(vote[:len(vote)-1] + []string{"1", "0"}[choice])
			if c.f.Marks["shift_crew"] != choice+1 || c.f.watchScreen().Crew != name || !c.f.done("shift_vote") {
				c.fail("incorrect watch vote")
			}
			t.Logf("watch %s complete %.1fs walked %.1fm xp %d, key %s", name, c.f.Elapsed-start, c.walked, c.f.Progress.XP, paid.Loot)
			c.turn("story:leave")
			c.f = reloadOrders(t, c.f)
			c.tick("")
			if c.f.watchScreen() != nil || c.f.Marks["shift_crew"] != choice+1 || c.f.PaidQuests["shift_key"] != paid {
				c.fail("watch choice lost on departure")
			}
			c.turn("story:visit:alden")
			if c.f.watchScreen().Crew != name || c.v.QuestHosts["shift_ivo"] != "" {
				c.fail("wrong crew or stale quest on return")
			}
			directions := c.f.watchShift.Crossing.Directions
			if !strings.Contains(c.v.Message, directions) || choice == 1 && !c.v.HideObjective {
				c.fail("missing ferry directions or tracking changed on return")
			}
			found := false
			for _, row := range c.v.Quests {
				if row.ID == "shift_vote" && row.Done && strings.Contains(row.Description, directions) {
					found = true
				}
			}
			if !found {
				c.fail("completed watch journal lost ferry directions")
			}
			out := say("pier", 0)
			c.turn(out)
			if !c.f.near(c.f.place("shift_gull")) || c.f.Visiting != "alden" || len(c.v.Party) != 3 {
				c.fail("outbound ferry missed Gull oven")
			}
			say("gull", 0)
			if !c.f.near(c.f.place("shift_pier")) || c.wipes != 0 {
				c.fail("ferry did not bring party back")
			}
		})
	}
}

func TestWatchReturnFullBag(t *testing.T) {
	c := watchReturnParty(t)
	f := c.f
	f.questItem("done:shift_signs", 1)
	f.questItem("accepted:shift_key", 1)
	q, _ := f.watchCurrent()
	f.questItem("work:"+q.ID, len(q.Steps))
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	serial, iron, xp := f.Serial, f.count("iron"), f.Progress.XP
	watchReturnReply(c, "shift_ivo", 0)
	if f.done(q.ID) || f.Progress.XP != xp || f.Serial != serial || c.v.QuestHosts["shift_ivo"] != "ready" {
		c.fail("fitted belt overflow consumed the reward")
	}
	watchReturnReply(c, "shift_ivo", 1)
	if !f.done(q.ID) || f.count("iron") != iron+3 || f.Serial != serial {
		c.fail("iron unavailable after declining a full bag")
	}
}
