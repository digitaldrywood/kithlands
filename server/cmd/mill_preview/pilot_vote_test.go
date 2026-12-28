package main

func pilotVote(c *campaign, crew int) {
	c.t.Helper()
	if crew < 1 || crew > 2 || c.v.Visiting != "alden" || c.v.Level < 6 || !c.f.done("shift_signal") || c.f.done("shift_signs") || c.f.Marks["shift_crew"] != 0 {
		c.fail("expected a level six return to the Weir before choosing the crew")
	}
	hidden, team := c.v.HideObjective, c.f.Lineup
	start, walked, xp, gold, downs := c.f.Elapsed, c.walked, c.f.Progress.XP, c.f.Gold, c.downs
	say := func(site string, answer int) {
		c.t.Helper()
		watchReturnReply(c, "shift_"+site, answer)
		if c.v.HideObjective != hidden {
			c.fail("watch return changed tracking at " + site)
		}
	}
	accept := func(id string) {
		c.t.Helper()
		if c.v.QuestHosts["shift_ivo"] != "offer" {
			c.fail("missing watch offer for " + id)
		}
		say("ivo", 0)
		if c.f.Marks["accepted:"+id] != 1 {
			c.fail("watch offer not accepted for " + id)
		}
		if !hidden {
			c.turn("pin:" + id)
			if c.v.Guidance != id {
				c.fail("missing guidance for " + id)
			}
		}
	}
	finish := func(id string, answer int) {
		c.t.Helper()
		if c.v.QuestHosts["shift_ivo"] != "ready" {
			c.fail("no turn-in for " + id)
		}
		say("ivo", answer)
		receipt := c.f.PaidQuests[id]
		if c.f.Marks["done:"+id] != 1 || receipt.Name == "" || receipt.Loot == "" {
			c.fail("missing completion or reward for " + id)
		}
		c.t.Logf("P08 %s at %.1fs, %.1fs elapsed, walked %.1fm, tracking=%t, party=%d, XP %d→%d, gold %d→%d, downs=%d, reward=%s", id, c.f.Elapsed, c.f.Elapsed-start, c.walked-walked, !hidden, len(c.v.Party), xp, c.f.Progress.XP, gold, c.f.Gold, c.downs-downs, receipt.Loot)
		start, walked, xp, gold, downs = c.f.Elapsed, c.walked, c.f.Progress.XP, c.f.Gold, c.downs
	}
	accept("shift_signs")
	say("lantern", 0)
	say("neta", 0)
	say("netb", 1)
	say("netb", 0)
	say("signpost", 1)
	finish("shift_signs", 0)
	if c.v.WatchScreen == nil || !c.v.WatchScreen.Shuttered {
		c.fail("new shutters missing from Ferry Staithe")
	}
	accept("shift_key")
	say("apprentice", 0)
	say("locker", 0)
	say("locker", 1)
	say("chalk", 0)
	say("trail", 1)
	say("buyer", 0)
	reward := crew - 1
	if c.f.bagFull(companyBag) {
		reward = 1
	}
	iron := c.f.count("iron")
	finish("shift_key", reward)
	if reward == 0 && c.f.PaidQuests["shift_key"].GearID == "" || reward == 1 && c.f.count("iron") != iron+3 {
		c.fail("wrong reward for recovering the key")
	}
	accept("shift_vote")
	say("ropewalk", 2)
	say("neta", 0)
	say("netb", 0)
	finish("shift_vote", crew-1)
	if c.f.Marks["shift_crew"] != crew || c.v.WatchScreen == nil || c.v.WatchScreen.Crew != []string{"families", "ferrymen"}[crew-1] {
		c.fail("the chosen crew did not take the watch")
	}
	say("pier", 0)
	if !c.f.near(c.f.place("shift_gull")) {
		c.fail("missed Gull oven")
	}
	say("gull", 0)
	if !c.f.near(c.f.place("shift_pier")) || c.v.Visiting != "alden" || c.f.Lineup != team || c.f.Gold != gold || c.downs != downs {
		c.fail("unsafe return crossing or unexpected toll")
	}
	c.t.Logf("P08 %s ferry round trip %.1fs including %.1fm on foot, party=%d, gold=%d", c.v.WatchScreen.Crew, c.f.Elapsed-start, c.walked-walked, len(c.v.Party), c.f.Gold)
}
