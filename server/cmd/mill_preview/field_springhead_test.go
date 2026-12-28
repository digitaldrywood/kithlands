package main

import (
	"strings"
	"testing"
)

func TestSpringheadBuilds(t *testing.T) {
	for i, home := range []string{"mira", "alden", "fenn", "mira"} {
		t.Run(home, func(t *testing.T) { pilotSpringhead(utilityPilot(t, home, "spring", i-1)) })
	}
}

func pilotSpringhead(c *campaign) {
	c.t.Helper()
	id := "dyers_daughter_" + c.f.Lineup[c.f.Leader]
	start, kills := c.f.Elapsed, c.kills
	c.acceptQuest(id)
	c.utilityUse("utility_springhead_laundry", 0)
	c.utilityUse("utility_springhead_drain", 1)
	c.utilityUse("utility_springhead_pine", 0)
	c.visit("utility_springhead_fork")
	v := c.v.Council
	if v == nil || len(v.Replies) != 2 {
		c.fail("missing water samples")
	}
	choice := 0
	if strings.Contains(v.Question, "right cloth turns blue") {
		choice = 1
	}
	c.tick("reply:" + v.Replies[choice].ID)
	c.utilityUse("utility_springhead_vat", 1)
	if !c.utilityRow(id).Ready {
		c.fail("dye not stopped")
	}
	c.visit("warden")
	c.claim(id)
	for _, site := range []string{"utility_springhead_sun", "utility_springhead_copper", "utility_springhead_sedge"} {
		if c.v.Utility[site] != 11 {
			continue
		}
		before := c.f.count("water")
		c.utilityUse(site, 0)
		if c.v.Utility[site] != 10 || c.v.Council == nil || len(c.v.Council.Replies) != 1 {
			c.fail("well still tainted")
		}
		c.tick("reply:" + c.v.Council.Replies[0].ID)
		if c.f.count("water") != before+1 || len(c.v.LootReceipt) == 0 || c.v.Utility[site] != 12 {
			c.fail("missing flask")
		}
		c.t.Logf("CL09.2 %s %.1fs minHP=%d%% kills=%d well=%s", id, c.f.Elapsed-start, c.low, c.kills-kills, site)
		return
	}
	c.fail("missing tainted well")
}

func TestSpringheadDrain(t *testing.T) {
	f := utilityPilot(t, "alden", "spring", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_springhead_")
	choose("laundry", 0)
	choose("drain", 0)
	choose("drain", 1)
	choose("pine", 1)
	choose("pine", 0)
	branch := int(uint64(f.Seed) % 2)
	stale := choose("fork", 1-branch)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.progress(q) != 3 {
		t.Fatal("wrong cloth")
	}
	choose("fork", branch)
	choose("vat", 0)
	choose("vat", 1)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	start := f.count("water")
	for _, well := range []string{"sun", "copper", "sedge"} {
		_, _, s, _ := f.utilityAt(f.place("utility_springhead_" + well))
		if s.Value == 11 {
			choose(well, 0)
			f = reloadOrders(t, f)
		}
		stale = choose(well, 0)
		f = reloadOrders(t, f)
		f.reply(stale)
		choose(well, 0)
	}
	if f.count("water") != start+3 {
		t.Fatal("wrong supply", start, f.count("water"))
	}
}
