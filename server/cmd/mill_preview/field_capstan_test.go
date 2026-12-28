package main

import "testing"

func TestCapstanBuilds(t *testing.T) {
	for i, home := range []string{"kest", "fenn", "kest", "fenn"} {
		t.Run(home, func(t *testing.T) { pilotCapstan(utilityPilot(t, home, "anchor", i-1)) })
	}
}

func pilotCapstan(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	id := "widow_drum_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	c.utilityUse("utility_capstan_drum", 1)
	c.utilityUse("utility_capstan_shed", 0)
	c.utilityUse("utility_capstan_skid", 1)
	c.utilityUse("utility_capstan_drum", 0)
	for _, n := range []int{1, 1, 0, 1, 0, 2} {
		if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			c.fail("lost hold of the drum")
		}
		c.tick("reply:" + c.v.Council.Replies[n].ID)
	}
	c.utilityUse("utility_capstan_saddle", 0)
	if !c.utilityRow(id).Ready {
		c.fail("load still hanging")
	}
	c.visit("shaft")
	c.claim(id)
	c.utilityUse("utility_capstan_drum", 0)
	c.utilityUse("utility_capstan_drum", 0)
	if !c.f.near(c.f.place("utility_capstan_saddle")) {
		c.fail("could not descend")
	}
	c.utilityUse("utility_capstan_saddle", 0)
	if !c.f.near(c.f.place("utility_capstan_drum")) {
		c.fail("could not ascend")
	}
	c.t.Logf("CL04.2 %s %.1fs minHP=%d%% kills=%d", id, c.f.Elapsed-start, c.low, c.kills)
}

func TestCapstanSafety(t *testing.T) {
	f := utilityPilot(t, "kest", "anchor", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_capstan_")
	choose("drum", 0)
	choose("drum", 1)
	choose("shed", 1)
	choose("shed", 0)
	choose("skid", 0)
	choose("skid", 1)
	choose("drum", 0)
	choose("drum", 0)
	if f.Marks[q.Event+":red"] != 0 || f.progress(q) != 3 {
		t.Fatal("unbalanced chain")
	}
	choose("drum", 2)
	stale := choose("drum", 1)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.Marks[q.Event+":blue"] != 1 || f.progress(q) != 3 {
		t.Fatal("early latch or repeated winding")
	}
	for _, n := range []int{0, 1, 0, 1, 0, 2} {
		choose("drum", n)
	}
	choose("saddle", 1)
	choose("saddle", 0)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	if _, ok := f.utilityOption(f.place("utility_capstan_gate")); ok {
		t.Fatal("climbed before deploying")
	}
	stale = choose("pass", 0)
	f = reloadOrders(t, f)
	f.reply(stale)
	if !f.near(f.place("utility_capstan_pass")) {
		t.Fatal("automatic climb")
	}
	choose("gate", 0)
	if !f.near(f.place("utility_capstan_pass")) {
		t.Fatal("lost shortcut")
	}
}
