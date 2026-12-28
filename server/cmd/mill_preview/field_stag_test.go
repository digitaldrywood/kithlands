package main

import (
	"strings"
	"testing"
)

func TestStagBuilds(t *testing.T) {
	for i, home := range []string{"alden", "mira", "kest", "alden"} {
		t.Run(home, func(t *testing.T) { pilotStag(utilityPilot(t, home, "chain", i-1)) })
	}
}

func pilotStag(c *campaign) {
	c.t.Helper()
	start, kills := c.f.Elapsed, c.kills
	id := "wool_hart_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	c.utilityUse("utility_stag_salt", 1)
	c.utilityUse("utility_stag_burrs", 0)
	blind := ""
	for _, side := range []string{"west", "east"} {
		if strings.Contains(c.utilityRow(id).Description, "drifts "+side) {
			blind = side
		}
	}
	if blind == "" {
		c.fail("no wind clue")
	}
	c.utilityUse("utility_stag_"+blind, 0)
	c.utilityUse("utility_stag_gate", 1)
	c.utilityUse("utility_stag_hart", 0)
	if !c.utilityRow(id).Ready {
		c.fail("hart not freed")
	}
	c.visit("farmer")
	c.claim(id)
	c.visit("utility_stag_glen")
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, "Lv ") {
		c.fail("missing animal trail")
	}
	c.tick("reply:" + c.v.Council.Replies[0].ID)
	c.t.Logf("CL06.2 %s %.1fs minHP=%d%% kills=%d blind=%s", id, c.f.Elapsed-start, c.low, c.kills-kills, blind)
}

func TestStagSpooked(t *testing.T) {
	f := utilityPilot(t, "mira", "chain", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_stag_")
	choose("salt", 0)
	choose("salt", 1)
	choose("burrs", 0)
	wrong := []string{"east", "west"}[uint64(f.Seed)%2]
	stale := choose(wrong, 0)
	f = reloadOrders(t, f)
	if f.progress(q) != 1 {
		t.Fatal("missed flight")
	}
	choose("burrs", 0)
	f.reply(stale)
	if f.progress(q) != 2 {
		t.Fatal("stale clue")
	}
	choose(wrong, 0)
	choose("gate", 0)
	choose("gate", 1)
	choose("hart", 1)
	choose("hart", 0)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	f = reloadOrders(t, f)
	_, _, s, _ := f.utilityAt(f.place("utility_stag_reed"))
	if s.Value != 12 {
		t.Fatal("missing pair", s)
	}
	f.foe("ferry").HP = 0
	_, _, s, _ = f.utilityAt(f.place("utility_stag_reed"))
	if s.Value != 11 || strings.Contains(s.Clue, "Lv 4") {
		t.Fatal("stale animal", s)
	}
	f.foe("ravens").HP = 0
	_, _, s, _ = f.utilityAt(f.place("utility_stag_reed"))
	if s.Value != 10 || s.Clue != "" {
		t.Fatal("tracks still fresh", s)
	}
}
