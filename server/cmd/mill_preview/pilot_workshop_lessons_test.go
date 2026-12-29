package main

import (
	"slices"
	"strconv"
	"strings"
)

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
	if recovery := l.Recovery; recovery != nil {
		c.approachQuest("use:" + recovery.Site)
		c.turn("use:" + recovery.Site)
		if c.v.Combat {
			c.visit(recovery.Site)
		}
		card := c.v.Council
		if card == nil || len(card.Replies) != 1 {
			c.fail("missing pattern chest")
		}
		c.turn("reply:" + card.Replies[0].ID)
		if !hollowRecipe(c.t, f, l.Recipe).Learned || f.progress(q) != 1 {
			c.fail("missing recovered pattern")
		}
	}
	pilotWorkshopBatch(c, l, q)
	if l.Spare != "" && !f.workshopReady(l) {
		pilotWorkshopBatch(c, l, q)
	}
	if l.Farm != nil {
		pilotWorkshopHarvest(c, l, q)
		c.visit(q.To)
		(&pilgrimage{campaign: c}).learnSecondary(l.Farm.dressing.Profession)
		dressing := *l
		dressing.pattern = l.Farm.dressing
		pilotWorkshopBatch(c, &dressing, q)
	}
	if f.progress(q) != l.handoffStage() {
		c.fail("missing workshop craft " + r.ID)
	}
	c.approachQuest("use:" + l.Post)
	c.turn("use:" + l.Post)
	card := c.v.Council
	if card == nil || len(card.Replies) == 0 {
		c.fail("no confirmation at " + l.Post)
	}
	held := f.count(l.delivery())
	if l.Recovery != nil {
		for _, a := range card.Replies {
			if strings.Contains(a.Label, "red thread") {
				c.turn("reply:" + a.ID)
				break
			}
		}
		if f.progress(q) != q.Goal {
			c.fail("line was not rigged")
		}
		return q
	}
	c.turn("reply:" + card.Replies[0].ID)
	if f.progress(q) != l.handoffStage()+1 || f.count(l.delivery()) != held-1 {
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

func pilotWeaving(c *campaign) {
	c.t.Helper()
	f := c.f
	start, skill, gold := f.Elapsed, f.tradeXP("Weaving"), f.Gold
	knots := func() int {
		count := 0
		for _, g := range f.Equipment {
			if strings.HasPrefix(g.Name, "Towrope knot") {
				count++
			}
		}
		return count
	}
	before := knots()
	q := pilotWorkshop(c, workshopAssignment(c.t, f, "pattern_towrope"))
	c.visit(q.NPC)
	c.claim(q.ID)
	if knots() != before+1 {
		c.fail("lost towrope necklace")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Lifeline %s · %.1fs, Weaving %d → %d, kept knot, earned %d XP and %d gold, net %d gold", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Weaving"), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}

func pilotWorkshopBatch(c *campaign, l *workshopLesson, q questDef) {
	c.t.Helper()
	f, r := c.f, l.pattern
	for range 5 {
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
		before, loot := c.f.count("potion"), c.potionsTaken
		c.turn(command)
		if r.Output == "potion" && c.f.count("potion")-before != potionsPerBatch+c.potionsTaken-loot {
			c.fail("unexpected potion batch yield")
		}
		break
	}
}

func pilotTailoring(c *campaign) {
	c.t.Helper()
	f := c.f
	start, skill, gold := f.Elapsed, f.tradeXP("Tailoring"), f.Gold
	q := pilotWorkshop(c, workshopAssignment(c.t, f, "guild_flaxlinen"))
	c.visit(q.NPC)
	c.claim(q.ID)
	if f.count("flaxlinen") < 1 {
		c.fail("no spare linen after fitting")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Cuffs %s · %.1fs, Tailoring %d → %d, kept %d rolls, earned %d XP and %d gold, net %d gold", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Tailoring"), f.count("flaxlinen"), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}

func pilotWorkshopHarvest(c *campaign, l *workshopLesson, q questDef) {
	c.t.Helper()
	f := c.f
	a := l.Farm
	for range 3 {
		var plot string
		for _, row := range c.v.Quests {
			if row.ID == q.ID {
				plot, _ = strings.CutPrefix(row.Action, "use:")
				break
			}
		}
		if plot == "" || f.place(plot).Kind != "plant" {
			c.fail("missing flax bed directions")
		}
		c.approachQuest("use:" + plot)
		if f.Beds[plot].ID == "" {
			c.turn("seed:" + a.Crop)
		}
		b := f.Beds[plot]
		if b.ID == a.Crop && b.Due > f.Elapsed && !b.Fed && !b.Watered {
			c.turn("compost:" + plot)
		}
		for range 10 {
			if f.Beds[plot].Due <= f.Elapsed {
				break
			}
			idx := slices.IndexFunc(c.v.Channels, func(row farmPlay) bool { return row.ID == plot })
			if idx < 0 || c.v.Channels[idx].Command == "" {
				break
			}
			card := c.v.Channels[idx]
			if card.Board {
				c.turn(card.Command + strconv.Itoa(plotChoice(card.Wet)))
			} else {
				c.turn(card.Command + "a")
			}
		}
		if f.Beds[plot].Due > f.Elapsed {
			c.fail("could not ripen order crop by irrigation")
		}
		c.visit(plot)
		if f.progress(q) == 2 {
			return
		}
	}
	c.fail("no enriched flax harvest")
}

func pilotFarming(c *campaign) {
	c.t.Helper()
	f := c.f
	hero := f.Lineup[f.Leader]
	slots := f.primaries(hero)
	start, skill, gold := f.Elapsed, f.tradeXP("Farming"), f.Gold
	flax, sap := f.count("flax"), f.count("rootgold")
	q := pilotWorkshop(c, workshopAssignment(c.t, f, "field_compost"))
	c.visit(q.NPC)
	c.claim(q.ID)
	if !slices.Equal(slots, f.primaries(hero)) || f.count("flax") <= flax || f.count("rootgold") <= sap {
		c.fail("missing farm surplus or changed primary slots")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Dressing %s · %.1fs, Farming %d → %d, First Aid %d, kept +%d flax and +%d root gold, earned %d XP and %d gold, net %d gold", hero, f.Elapsed-start, skill, f.tradeXP("Farming"), f.secondarySkill("First Aid"), f.count("flax")-flax, f.count("rootgold")-sap, paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}
