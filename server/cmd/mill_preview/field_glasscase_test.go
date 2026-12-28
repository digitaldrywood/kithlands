package main

import (
	"strings"
	"testing"
)

func TestGlasscaseBuilds(t *testing.T) {
	for i, home := range []string{"fenn", "vara", "fenn", "vara"} {
		t.Run(home, func(t *testing.T) { pilotGlasscase(utilityPilot(t, home, "barrier", i-1)) })
	}
}

func glassAnswer(c *campaign) int {
	c.t.Helper()
	if v := c.v.Council; v != nil && len(v.Replies) == 3 {
		for i, key := range []string{"sings", "rattles", "silent"} {
			if strings.Contains(v.Question, key) {
				return i
			}
		}
	}
	c.fail("no test result")
	return -1
}

func pilotGlasscase(c *campaign) {
	c.t.Helper()
	id := "singing_glass_" + c.f.Lineup[c.f.Leader]
	start, kills := c.f.Elapsed, c.kills
	c.acceptQuest(id)
	c.utilityUse("utility_glasscase_cart", 0)
	suspect := -1
	for i, load := range []string{"bale", "chest", "box"} {
		c.utilityUse("utility_glasscase_"+load, 0)
		answer := glassAnswer(c)
		if answer == 0 {
			suspect = i
		}
		c.tick("reply:" + c.v.Council.Replies[answer].ID)
	}
	if suspect < 0 || !strings.Contains(c.utilityRow(id).Description, "singing") {
		c.fail("missing suspect seal")
	}
	c.utilityUse("utility_glasscase_cart", suspect)
	if !c.utilityRow(id).Ready {
		c.fail("not flagged")
	}
	c.visit("warden")
	c.claim(id)
	before := c.f.count("potion")
	c.visit("utility_glasscase_cove")
	answer := glassAnswer(c)
	c.tick("reply:" + c.v.Council.Replies[answer].ID)
	if c.f.count("potion") != before+1 || len(c.v.LootReceipt) == 0 {
		c.fail("lost glasscase")
	}
	c.t.Logf("CL10.2 %s %.1fs minHP=%d%% kills=%d suspect=%d", id, c.f.Elapsed-start, c.low, c.kills-kills, suspect)
}

func TestGlasscaseSpill(t *testing.T) {
	f := utilityPilot(t, "vara", "barrier", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_glasscase_")
	choose("cart", 0)
	suspect := -1
	for i, site := range []string{"bale", "chest", "box"} {
		choose(site, 0)
		_, _, s, _ := f.utilityAt(f.place("utility_glasscase_" + site))
		choice := s.Value - 6
		if choice == 0 {
			suspect = i
		}
		choose(site, (choice+1)%3)
		if f.progress(q) != i+1 {
			t.Fatal("bad test passed")
		}
		choose(site, 0)
		f = reloadOrders(t, f)
		choose(site, choice)
	}
	choose("cart", (suspect+1)%3)
	if f.progress(q) != 4 {
		t.Fatal("wrong seal")
	}
	choose("cart", suspect)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	before := f.count("sage")
	_, _, s, _ := f.utilityAt(f.place("utility_glasscase_briar"))
	choose("briar", (s.Value-9)%3)
	if f.count("sage") != before {
		t.Fatal("unsafe salvage")
	}
	stale := choose("briar", s.Value-10)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.count("sage") != before+3 {
		t.Fatal("incorrect salvage")
	}
}
