package main

import (
	"slices"
	"strings"
)

func pilotFitting(c *campaign) {
	c.t.Helper()
	q := c.f.campLead.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	c.visit(q.To)
	var upgrades []string
	for {
		i := slices.IndexFunc(c.v.Quests, func(row journalEntry) bool { return row.ID == q.ID })
		if i < 0 {
			c.fail("missing fitting in journal")
		}
		row := c.v.Quests[i]
		if row.Ready {
			break
		}
		j := slices.IndexFunc(c.v.Inventory, func(g fieldItem) bool {
			if g.GearDetails == nil || g.Change == nil || !strings.Contains(row.Objective, g.Name) {
				return false
			}
			d := g.Change
			return d.Loss == "" && min(d.Power, d.Armor, d.Haste, d.Mana, d.Ward) >= 0 && max(d.Power, d.Armor, d.Haste, d.Mana, d.Ward) > 0 && strings.Contains(row.Objective, rewardComparison(d))
		})
		if j < 0 || len(upgrades) >= len(c.v.Inventory) {
			c.fail("no matching upgrade for " + row.Objective)
		}
		item := c.v.Inventory[j]
		c.turn("equip:" + item.ID)
		if !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool { return g.ID == item.ID && g.Equipped }) {
			c.fail("failed to equip " + item.Name)
		}
		upgrades = append(upgrades, item.Name+" ("+rewardComparison(item.Change)+")")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	c.t.Logf("Fitting at %.1fs, duration %.1fs, %d upgrades: %s", c.f.Elapsed, c.f.Elapsed-start, len(upgrades), strings.Join(upgrades, ", "))
}
