package main

func pilotSmith(c *campaign) {
	c.t.Helper()
	f := c.f
	start, gold := f.Elapsed, f.Gold
	h := f.hero(f.Lineup[f.Leader])
	if !f.hasProfession("Blacksmithing") {
		c.turn("trade:learn:Blacksmithing")
	}
	if !f.hasProfession("Mining") || f.tradeLevel("Blacksmithing") < 1 {
		c.fail("smith training did not open Mining")
	}
	q := f.smithLesson.forHero(h.ID)
	c.acceptQuest(q.ID)
	ore, practice := f.count("iron"), f.tradeXP("Blacksmithing")
	for _, id := range []string{"ridge_iron", "mill_iron"} {
		if f.Refill[id] > f.Elapsed {
			continue
		}
		c.visit(id)
		for range 60 {
			if f.gathering == "" {
				break
			}
			c.tick("")
		}
	}
	mined := f.count("iron") - ore
	if f.count("iron") < 2 {
		c.visit("market")
		for range 2 - f.count("iron") {
			c.turn("buy:iron")
		}
	}
	c.visit(q.To)
	before := len(f.Equipment)
	command := ""
	for _, r := range c.v.Recipes {
		if r.ID != "oreblade" || !r.CanMake {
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
		c.fail("no personal smith recipe at Emberforge")
	}
	held := f.count("iron")
	c.turn(command)
	if f.count("iron") != held-2 || len(f.Equipment) != before+1 || f.progress(q) != 1 || f.tradeXP("Blacksmithing") <= practice {
		c.fail("missing personal fitted craft")
	}
	item := f.Equipment[before]
	if f.proficiency(h, item) != "" || item.Slot != "main_hand" {
		c.fail("unusable forged tool")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Smith %s · %.1fs, ore mined %d, spent 2, %s, practice %d → %d, earned %d XP and %d gold, net %d gold", h.ClassID, f.Elapsed-start, mined, f.fitted(item).Name, practice, f.tradeXP("Blacksmithing"), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}
