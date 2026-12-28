package main

import "strings"

func pilotHerbs(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	if !c.f.hasProfession("Herbalism") {
		c.turn("trade:learn:Herbalism")
	}
	q, ok := c.f.herbQuest()
	if !ok {
		c.fail("no level 3 herbalist")
	}
	skill := c.f.tradeXP("Herbalism")
	c.acceptQuest(q.ID)
	for step := 0; step < q.Goal; step++ {
		var row journalEntry
		for _, entry := range c.v.Quests {
			if entry.ID == q.ID {
				row = entry
				break
			}
		}
		site, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || site == "" {
			c.fail("missing herb directions " + row.Objective)
		}
		c.visit(site)
		if site == q.To {
			if row.Recipe == "" {
				c.fail("missing blotter recipe")
			}
			c.turn("make:" + row.Recipe)
		}
		if c.f.progress(q) != step+1 {
			c.fail("no clipping, press or marker credit at " + site)
		}
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := c.f.PaidQuests[q.ID]
	c.t.Logf("Blotter %s · %.1fs, Herbalism %d → %d, earned %d XP and %d gold", c.f.Lineup[c.f.Leader], c.f.Elapsed-start, skill, c.f.tradeXP("Herbalism"), paid.XP, paid.Gold)
	c.visit("camp")
}
