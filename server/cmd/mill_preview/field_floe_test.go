package main

import (
	"strings"
	"testing"
)

func TestFloeBuilds(t *testing.T) {
	for i, home := range []string{"kest", "fenn", "vara", "fenn"} {
		t.Run(home, func(t *testing.T) { pilotFloe(utilityPilot(t, home, "frost", i-1)) })
	}
}

func pilotFloe(c *campaign) {
	c.t.Helper()
	start, kills := c.f.Elapsed, c.kills
	id := "winter_hives_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	c.utilityUse("utility_floe_sled", 0)
	stones := 2
	for _, site := range []string{"reeds", "willow", "arch", "rock"} {
		c.visit("utility_floe_" + site)
		card := c.v.Council
		if card == nil || len(card.Replies) != 2 || !strings.HasPrefix(card.Clue, []string{"0", "1", "2"}[stones]) {
			c.fail("missing ice clue " + site)
		}
		choice := 0
		if strings.Contains(card.Question, "hollow knock") {
			choice = 1
			stones--
		}
		c.tick("reply:" + card.Replies[choice].ID)
	}
	c.utilityUse("utility_floe_shed", 1)
	if !c.utilityRow(id).Ready || stones != 0 {
		c.fail("not across")
	}
	c.visit("hermit")
	c.claim(id)
	for _, side := range []string{"west", "east"} {
		c.utilityUse("utility_floe_"+side, 0)
		card := c.v.Council
		if card == nil || len(card.Replies) != 3 {
			c.fail("no patches")
		}
		for i, patch := range []string{"upstream", "middle", "downstream"} {
			if strings.Contains(card.Question, patch) {
				c.tick("reply:" + card.Replies[i].ID)
				break
			}
		}
		if c.f.near(c.f.place("utility_floe_" + side)) {
			c.fail("could not cross")
		}
	}
	c.t.Logf("CL07.2 %s %.1fs minHP=%d%% kills=%d", id, c.f.Elapsed-start, c.low, c.kills-kills)
}

func TestFloeSlip(t *testing.T) {
	f := utilityPilot(t, "vara", "frost", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_floe_")
	choose("sled", 0)
	slipped := false
	for i, site := range []string{"reeds", "willow", "arch", "rock"} {
		_, _, s, ok := f.utilityAt(f.place("utility_floe_" + site))
		if !ok {
			t.Fatal("missing patch", site)
		}
		if s.Value == 2 {
			choose(site, 1)
			if f.progress(q) != i+1 {
				t.Fatal("wasted stone")
			}
		}
		if !slipped && i > 0 && s.Value == 3 {
			stale := choose(site, 0)
			f = reloadOrders(t, f)
			f.reply(stale)
			if f.progress(q) != i {
				t.Fatal("wrong rollback")
			}
			prior := []string{"reeds", "willow", "arch"}[i-1]
			_, _, old, _ := f.utilityAt(f.place("utility_floe_" + prior))
			choose(prior, old.Value-2)
			slipped = true
		}
		choose(site, s.Value-2)
	}
	choose("shed", 0)
	choose("shed", 1)
	f.warp(f.place(q.NPC).point)
	if !slipped || !f.questAction("quest:"+q.ID) {
		t.Fatal("not claimed")
	}
	choose("east", 0)
	_, _, s, _ := f.utilityAt(f.place("utility_floe_east"))
	choose("east", (s.Value-10)%3)
	if !f.near(f.place("utility_floe_east")) {
		t.Fatal("crossed split ice")
	}
	choose("east", 0)
	f = reloadOrders(t, f)
	_, _, s, _ = f.utilityAt(f.place("utility_floe_east"))
	choose("east", s.Value-11)
	if !f.near(f.place("utility_floe_west")) {
		t.Fatal("lost blue line")
	}
}
