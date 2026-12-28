package main

import "strings"

func pilotWorkshop(c *campaign, l *workshopLesson) questDef {
	c.t.Helper()
	f := c.f
	r := l.pattern
	if !f.hasProfession(r.Profession) {
		c.turn("trade:learn:" + r.Profession)
	}
	q, ok := f.workshopQuest(l)
	if !ok {
		c.fail("no workshop assignment for " + r.Profession)
	}
	c.acceptQuest(q.ID)
	for range 3 {
		var row journalEntry
		for _, candidate := range c.v.Quests {
			if candidate.ID == q.ID {
				row = candidate
				break
			}
		}
		if row.Recipe == r.ID {
			break
		}
		id, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || id == "" {
			c.fail("missing workshop supplies " + row.Objective)
		}
		c.visit(id)
		if row.Supply != "" {
			c.turn("buy:" + row.Supply)
		}
		for range 60 {
			if f.gathering == "" {
				break
			}
			c.tick("")
		}
	}
	c.visit(q.To)
	for _, candidate := range c.v.Recipes {
		if candidate.ID != r.ID || !candidate.CanMake {
			continue
		}
		command, review := "make:"+r.ID, candidate.BatchReview
		if candidate.Reserved {
			command, review = "make:keep:"+r.ID, candidate.KeepReview
		}
		if review != nil {
			command = review.Command
		}
		before, loot := f.count("potion"), c.potionsTaken
		c.turn(command)
		if r.Output == "potion" && f.count("potion")-before != potionsPerBatch+c.potionsTaken-loot {
			c.fail("unexpected potion batch yield")
		}
		break
	}
	if f.progress(q) != 1 {
		c.fail("missing workshop craft " + r.ID)
	}
	c.approachQuest("use:" + l.Post)
	c.turn("use:" + l.Post)
	card := c.v.Council
	if card == nil || len(card.Replies) != 1 {
		c.fail("no confirmation at " + l.Post)
	}
	held := f.count(r.Output)
	c.turn("reply:" + card.Replies[0].ID)
	if f.progress(q) != 2 || f.count(r.Output) != held-1 {
		c.fail("failed handoff at " + l.Post)
	}
	return q
}

func pilotLogging(c *campaign) {
	c.t.Helper()
	f := c.f
	start, skill, strip := f.Elapsed, f.tradeXP("Logging"), f.count("sawstrip")
	l := workshopAssignment(c.t, f, "split_plank")
	q := pilotWorkshop(c, l)
	if f.count("sawstrip") != strip+1 {
		c.fail("missing saw strip")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	if !f.Prepared["Logging"] {
		c.turn("prepare:Logging:pack")
	}
	pitch := f.count("pitch")
	for _, id := range []string{"apple", "redcap", "moss"} {
		if f.Refill[id] <= f.Elapsed {
			c.visit(id)
			break
		}
	}
	if f.count("pitch") <= pitch || f.Prepared["Logging"] {
		c.fail("saw strip failed to release pitch")
	}
	c.visit("camp")
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Ramp %s · %.1fs, Logging %d → %d, +%d pitch, earned %d XP and %d gold", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Logging"), f.count("pitch")-pitch, paid.XP, paid.Gold)
}

func pilotAlchemy(c *campaign) {
	c.t.Helper()
	f := c.f
	start, skill, potions, looted := f.Elapsed, f.tradeXP("Alchemy"), f.count("potion"), c.potionsTaken
	l := workshopAssignment(c.t, f, "brew")
	q := pilotWorkshop(c, l)
	if f.count("potion") < potionsPerBatch-1 {
		c.fail("missing retained doses")
	}
	caps := f.count("redcap")
	c.approachQuest("use:" + l.Source)
	for range 200 {
		if f.Refill[l.Source] <= f.Elapsed {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.turn("")
		}
	}
	c.visit(l.Source)
	if f.progress(q) != q.Goal || f.count("redcap") <= caps {
		c.fail("failed coppercap lead")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	c.visit("camp")
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Miller %s · %.1fs, Alchemy %d → %d, potions %d → %d (%d looted), +%d coppercap, earned %d XP and %d gold", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Alchemy"), potions, f.count("potion"), c.potionsTaken-looted, f.count("redcap")-caps, paid.XP, paid.Gold)
}
