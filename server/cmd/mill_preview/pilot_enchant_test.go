package main

import (
	"slices"
	"strings"
)

func pilotEnchant(c *campaign, choice int) {
	c.t.Helper()
	f := c.f
	l := &f.inkLesson
	if choice < 1 || choice > len(l.Choices) {
		c.fail("unknown ferry rune")
	}
	start, gold := f.Elapsed, f.Gold
	if !f.hasProfession("Enchanting") {
		c.turn("trade:learn:Enchanting")
	}
	q, ok := f.inkQuest()
	if !ok || !f.hasProfession("Mining") {
		c.fail("missing level 7 enchanter")
	}
	skill := f.tradeXP("Enchanting")
	c.acceptQuest(q.ID)
	for range 2 {
		var row journalEntry
		for _, entry := range c.v.Quests {
			if entry.ID == q.ID {
				row = entry
				break
			}
		}
		if row.Recipe != "" {
			break
		}
		site, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || site == "" {
			c.fail("no ink ingredient directions")
		}
		c.visit(site)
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
	for _, r := range c.v.Recipes {
		if r.ID != l.Recipe || !r.CanMake {
			continue
		}
		cmd, review := "make:"+r.ID, r.BatchReview
		if r.Reserved {
			cmd, review = "make:keep:"+r.ID, r.KeepReview
		}
		if review != nil {
			cmd = review.Command
		}
		c.turn(cmd)
		break
	}
	ink := f.count(l.ink.Output)
	if f.progress(q) != 1 || ink == 0 {
		c.fail("ink not made")
	}
	reply := func(site, verb string) {
		c.approachQuest("use:" + site)
		c.turn("use:" + site)
		card := c.v.Council
		if card == nil {
			c.fail("missing mooring " + site)
		}
		i := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.Contains(a.ID, ":"+verb) })
		if i < 0 {
			c.fail("missing mooring action " + verb)
		}
		c.turn("reply:" + card.Replies[i].ID)
	}
	reply(l.Start, "restore")
	if f.count(l.ink.Output) != ink-1 || f.progress(q) != 2 {
		c.fail("missing restoration")
	}
	reply(l.Start, "sail")
	if !f.near(f.place(l.End)) {
		c.fail("ferry did not cross")
	}
	power, _, mana := f.bonus(f.Leader)
	effect := l.Choices[choice-1].Effect
	reply(l.End, effect)
	after, _, regen := f.bonus(f.Leader)
	if f.progress(q) != 3 || f.Buffs[effect] <= f.Elapsed || f.Marks["ward:"+q.ID] != choice {
		c.fail("missing ward effect")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	reply(l.End, "sail")
	if !f.near(f.place(l.Start)) {
		c.fail("lost ferry ride after handoff")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Ink %s · %.1fs, Enchanting %d → %d, %s +%d power +%d mana, earned %d XP and %d gold, net %d gold, free round-trip %.1fm", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Enchanting"), effect, after-power, regen-mana, paid.XP, paid.Gold, f.Gold-gold, 2*f.place(l.Start).dist(f.place(l.End).point))
	c.visit("camp")
}
