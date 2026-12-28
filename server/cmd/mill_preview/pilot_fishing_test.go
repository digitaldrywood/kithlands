package main

import (
	"slices"
	"strings"
)

func troutPull(v fieldFrame, site string) string {
	for _, card := range v.Angling {
		if card.ID != site || card.Command == "" {
			continue
		}
		if strings.HasPrefix(card.First, "Land") || card.Tension+card.Pull < 4 {
			return card.Command + "a"
		}
		return card.Command + "b"
	}
	return ""
}

func pilotFishing(c *campaign) {
	c.t.Helper()
	f := c.f
	q, ok := f.fishingQuest()
	if !ok {
		c.fail("no level 3 fishing lesson")
	}
	hero := f.Lineup[f.Leader]
	slots := f.primaries(hero)
	start, gold, skill := f.Elapsed, f.Gold, f.tradeXP("Fishing")
	c.acceptQuest(q.ID)
	shop := func(item string) {
		if f.count(item) > 0 {
			return
		}
		if !f.near(f.place("market")) {
			c.visit("market")
		}
		c.turn("buy:" + item)
		if f.count(item) == 0 {
			c.fail("no " + item + " for fly or supper")
		}
	}
	batch := func(id string) {
		for _, r := range c.v.Recipes {
			if r.ID != id || !r.CanMake {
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
			return
		}
		c.fail("missing recipe " + id)
	}
	shop("flax")
	shop("sage")
	c.visit("bench")
	batch("field_fly")
	if !f.Prepared["Fishing"] {
		c.turn("prepare:Fishing:pack")
	}
	if f.progress(q) != 1 || !f.Prepared["Fishing"] {
		c.fail("fly not ready")
	}
	site := "millrace"
	if f.Refill[site] > f.Elapsed && f.Refill["crossing"] <= f.Elapsed {
		site = "crossing"
	}
	item := f.economy.Nodes[site].Item
	scale, fish := f.count("opalscale"), f.count(item)
	c.visit(site)
	for range 60 {
		if f.gathering == "" {
			break
		}
		c.tick("")
	}
	if f.count("opalscale") <= scale || f.count(item) <= fish || f.progress(q) != 2 {
		c.fail("no first cast")
	}
	first := f.count(item)
	for range 8 {
		if f.progress(q) == q.Goal {
			break
		}
		cmd := troutPull(c.v, site)
		if cmd == "" {
			c.fail("no second bite beside " + site)
		}
		c.turn(cmd)
	}
	if f.progress(q) != q.Goal || f.count(item) <= first {
		c.fail("failed to land second bite")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	recipe, herb := "broth", "mint"
	if item == "trout" {
		recipe, herb = "fish", "sage"
	}
	shop(herb)
	c.visit("hearth")
	(&pilgrimage{campaign: c}).learnSecondary("Cooking")
	kept := f.count(item)
	batch(recipe)
	if f.count(item) != kept-1 || f.count(item) <= fish || !slices.Equal(slots, f.primaries(hero)) {
		c.fail("catch not kept and cooked or primary slots changed")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Fishing %s · %.1fs, %d → %d practice, kept %d %s after cooking %s, %d primary slots, earned %d XP and %d gold, net %d gold", hero, f.Elapsed-start, skill, f.tradeXP("Fishing"), f.count(item)-fish, item, recipe, len(slots), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}
