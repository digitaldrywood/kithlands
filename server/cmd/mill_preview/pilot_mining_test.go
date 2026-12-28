package main

import "strings"

func pilotMining(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	if !c.f.hasProfession("Mining") {
		c.turn("trade:learn:Mining")
	}
	q, ok := c.f.miningQuest()
	if !ok {
		c.fail("no level 3 miner")
	}
	skill := c.f.tradeXP("Mining")
	c.acceptQuest(q.ID)
	for step := 0; step < 2; step++ {
		var site string
		for _, row := range c.v.Quests {
			if row.ID == q.ID {
				site, _ = strings.CutPrefix(row.Action, "use:")
				break
			}
		}
		if site == "" {
			c.fail("no mining directions")
		}
		c.visit(site)
		if c.f.progress(q) != step+1 {
			c.fail("no reading at " + site)
		}
	}
	card := c.v.Council
	if card == nil || !strings.Contains(card.Clue, "Long threads") {
		c.fail("no hinge clue")
	}
	for _, reply := range card.Replies {
		if strings.Contains(reply.Label, "quarry") {
			c.turn("reply:" + reply.ID)
			break
		}
	}
	if c.f.progress(q) != q.Goal {
		c.fail("no survey credit")
	}
	c.visit(q.NPC)
	ore, wedge := c.f.count("iron"), c.f.count("wedge")
	c.claim(q.ID)
	if c.f.count("iron") != ore+2 || c.f.count("wedge") != wedge+1 {
		c.fail("missing cart shipment")
	}
	glass := c.f.count("riftglass")
	if !c.f.Prepared["Mining"] {
		c.turn("prepare:Mining:pack")
	}
	for _, id := range []string{"mill_iron", "ridge_iron", "iron"} {
		if c.f.Refill[id] <= c.f.Elapsed {
			c.visit(id)
			break
		}
	}
	if c.f.count("riftglass") <= glass || c.f.Prepared["Mining"] || c.f.count("iron") <= ore+2 {
		c.fail("wedge failed to recover glass")
	}
	paid := c.f.PaidQuests[q.ID]
	c.t.Logf("Hinge %s · %.1fs, Mining %d → %d, earned %d XP and %d gold, +%d ore and +%d rift glass", c.f.Lineup[c.f.Leader], c.f.Elapsed-start, skill, c.f.tradeXP("Mining"), paid.XP, paid.Gold, c.f.count("iron")-ore, c.f.count("riftglass")-glass)
	c.visit("camp")
}
