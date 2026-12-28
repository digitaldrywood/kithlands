package main

import (
	"slices"
	"strings"
)

func pilotWatch(c *campaign) {
	c.t.Helper()
	pilotWatchRoute(c, nil)
}

func pilotWatchRoute(c *campaign, onRescue func()) {
	c.t.Helper()
	if c.f.errandID() != "alden" {
		c.fail("watch requires Kingfisher Weir")
	}
	off := c.f.hero("alden").ClassID == "oath"
	if off && !c.v.HideObjective {
		c.turn("tracking:off")
		defer c.turn("tracking:on")
	}
	for _, id := range []string{"shift_knots", "shift_green", "shift_signal"} {
		if c.f.done(id) {
			continue
		}
		start, wins, xp := c.f.Elapsed, c.kills, c.f.Progress.XP
		for attempt := 0; !c.f.done(id); attempt++ {
			if attempt >= 90 {
				c.fail("stalled at " + id)
			}
			if c.v.Combat {
				if onRescue != nil && c.f.watchBatActive("shift_bat_1") {
					onRescue()
					onRescue = nil
					continue
				}
				c.fight()
				continue
			}
			i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == id })
			if i < 0 {
				c.fail("missing journal entry " + id)
			}
			q := c.v.Quests[i]
			if q.Offer && c.f.activeLevel() < q.Level {
				c.t.Logf("Watch %s requires level %d at %.1fs, XP %d", id, q.Level, c.f.Elapsed, c.f.Progress.XP)
				return
			}
			if !off && !q.Offer && c.v.Pinned != id {
				c.turn("pin:" + id)
				if c.v.Guidance != id {
					c.fail("watch guidance lost for " + id)
				}
			}
			if off && !c.v.HideObjective {
				c.fail("watch enabled tracking without permission")
			}
			if strings.HasPrefix(q.Label, "Drive off") {
				for _, enemy := range c.v.Enemies {
					if enemy.HP > 0 && strings.HasPrefix(enemy.ID, "shift_bat_") {
						c.turn("engage:" + enemy.ID)
						break
					}
				}
				continue
			}
			if c.v.Council == nil {
				c.approachQuest(q.Action)
				c.turn(q.Action)
			}
			card := c.v.Council
			if card == nil || card.Quest != q.Name || len(card.Replies) == 0 {
				c.fail("missing watch dialogue " + q.Action + " " + q.Label)
			}
			choice := 0
			if len(card.Replies) > 1 {
				choice = slices.IndexFunc(card.Replies, func(a answer) bool {
					switch card.Question {
					case "Read the first cord at the Ropewalk":
						return a.Label == "Reed"
					case "Match the second cord":
						return a.Label == "Bell"
					case "Find the repeated knot":
						return a.Label == "Two Reed loops"
					case "Cover Fen at the dry pier":
						return a.Label == "Brace the upstream rail"
					case "Move the screen to cover Fen again":
						return a.Label == "Shield the downstream steps"
					}
					return false
				})
				if choice < 0 {
					c.fail("unexpected watch choices at " + card.Question)
				}
			}
			c.turn("reply:" + card.Replies[choice].ID)
		}
		if c.f.Marks["done:"+id] != 1 || id == "shift_signal" && c.kills-wins < 2 {
			c.fail("incomplete watch assignment " + id)
		}
		c.t.Logf("Watch %s at %.1fs, duration %.1fs, tracking=%t, kills=%d, XP %d→%d, HP %d, mana %.1f, rations %d, flax %d, gold %d", id, c.f.Elapsed, c.f.Elapsed-start, !c.v.HideObjective, c.kills-wins, xp, c.f.Progress.XP, c.f.Progress.HP[c.f.Leader], c.f.Mana[c.f.Leader], c.f.count("ration"), c.f.count("flax"), c.f.Gold)
	}
}
