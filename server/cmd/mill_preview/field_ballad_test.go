package main

import (
	"strings"
	"testing"
)

func TestBalladBuilds(t *testing.T) {
	for i, home := range []string{"brin", "fenn", "oren", "vara"} {
		t.Run(home, func(t *testing.T) { pilotBallad(utilityPilot(t, home, "song", i-1), i%2) })
	}
}

func balladPitch(text string) int {
	for i, note := range []string{"low", "middle", "high"} {
		if strings.Contains(text, note) {
			return i
		}
	}
	return -1
}

func pilotBallad(c *campaign, east int) {
	c.t.Helper()
	start, kills := c.f.Elapsed, c.kills
	id := "stolen_refrain_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	c.utilityUse("utility_ballad_dock", east)
	pair := [2]int{}
	for _, i := range []int{east, 1 - east} {
		c.utilityUse("utility_ballad_"+[]string{"cove", "buoy"}[i], 0)
		pair[i] = balladPitch(c.v.Message)
		if pair[i] < 0 {
			c.fail("missing note")
		}
	}
	c.visit("utility_ballad_reed")
	for _, pitch := range []int{pair[0], pair[1], pair[1], pair[0]} {
		if card := c.v.Council; card == nil || len(card.Replies) != 3 {
			c.fail("song missing")
		} else {
			c.tick("reply:" + card.Replies[pitch].ID)
		}
	}
	if !c.utilityRow(id).Ready {
		c.fail("boat never arrived")
	}
	c.visit("warden")
	c.claim(id)
	ports := []string{"pier", "cove", "arbour"}
	for i, dest := range []int{1, 2, 0} {
		c.utilityUse("utility_ballad_"+ports[i], dest)
		card := c.v.Council
		if card == nil || len(card.Replies) != 3 || balladPitch(card.Question) < 0 {
			c.fail("no ferryman")
		}
		c.tick("reply:" + card.Replies[balladPitch(card.Question)].ID)
		if !c.f.near(c.f.place("utility_ballad_" + ports[dest])) {
			c.fail("wrong ferry destination")
		}
	}
	c.t.Logf("CL08.2 %s %.1fs minHP=%d%% kills=%d east=%d", id, c.f.Elapsed-start, c.low, c.kills-kills, east)
}

func TestBalladEcho(t *testing.T) {
	f := utilityPilot(t, "fenn", "song", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_ballad_")
	choose("dock", 1)
	choose("buoy", 0)
	second := balladPitch(f.Progress.Message)
	choose("cove", 0)
	first := balladPitch(f.Progress.Message)
	if first < 0 || second < 0 || first == second || len(f.events) == 0 || f.events[len(f.events)-1].Kind != "conch_note" {
		t.Fatal("silent pipe")
	}
	choose("reed", second)
	if f.progress(q) != 3 || f.Marks[q.Event+":played"] != 0 {
		t.Fatal("wrong note accepted")
	}
	choose("reed", first)
	stale := choose("reed", second)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.Marks[q.Event+":played"] != 2 {
		t.Fatal("replayed input")
	}
	choose("reed", second)
	choose("reed", first)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	choose("cove", 1)
	choose("cove", 0)
	_, _, s, _ := f.utilityAt(f.place("utility_ballad_cove"))
	choose("cove", (s.Value-10)%3)
	if !f.near(f.place("utility_ballad_cove")) {
		t.Fatal("wrong reply sailed")
	}
	choose("cove", 2)
	f = reloadOrders(t, f)
	_, _, s, _ = f.utilityAt(f.place("utility_ballad_cove"))
	choose("cove", s.Value-11)
	if !f.near(f.place("utility_ballad_arbour")) {
		t.Fatal("lost ferry offer")
	}
}
