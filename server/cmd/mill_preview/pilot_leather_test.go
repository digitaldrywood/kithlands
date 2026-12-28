package main

import "strings"

func pilotLeather(c *campaign) {
	c.t.Helper()
	f := c.f
	start, gold := f.Elapsed, f.Gold
	if !f.hasProfession("Leatherworking") {
		c.turn("trade:learn:Leatherworking")
	}
	q, ok := f.leatherQuest()
	if !ok {
		c.fail("no level 5 leatherworker")
	}
	c.acceptQuest(q.ID)
	skill := f.tradeXP("Leatherworking")
	row := func() journalEntry {
		for _, entry := range c.v.Quests {
			if entry.ID == q.ID {
				return entry
			}
		}
		c.fail("missing boot directions")
		return journalEntry{}
	}
	bought, gathered := 0, 0
	for range 2 {
		entry := row()
		if entry.Recipe != "" {
			break
		}
		site, ok := strings.CutPrefix(entry.Action, "use:")
		if !ok || site == "" {
			c.fail("missing leather supplies lead")
		}
		before := f.count("trout") + f.count("sage")
		c.visit(site)
		if entry.Supply != "" {
			c.turn("buy:" + entry.Supply)
			bought++
		} else {
			for range 60 {
				if f.gathering == "" {
					break
				}
				c.tick("")
			}
			gathered++
		}
		if f.count("trout")+f.count("sage") <= before {
			c.fail("missing hide ingredient at " + site)
		}
	}
	c.visit(q.To)
	hide := f.count("riverhide")
	for step := 1; step <= 2; step++ {
		id := row().Recipe
		command := ""
		for _, r := range c.v.Recipes {
			if r.ID != id || !r.CanMake {
				continue
			}
			command = "make:" + r.ID
			review := r.BatchReview
			if r.Reserved {
				command = "make:keep:" + r.ID
				review = r.KeepReview
			}
			if review != nil {
				command = review.Command
			}
			break
		}
		if command == "" {
			c.fail("no boot recipe " + id)
		}
		c.turn(command)
		if f.progress(q) != step || (step == 1 && f.count("riverhide") <= hide) || (step == 2 && f.count("riverhide") != hide-1) {
			c.fail("failed boot step " + id)
		}
		hide = f.count("riverhide")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Boots %s · %.1fs, gathered %d, bought %d, Leatherworking %d → %d, earned %d XP and %d gold, net %d gold", f.Lineup[f.Leader], f.Elapsed-start, gathered, bought, skill, f.tradeXP("Leatherworking"), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}
