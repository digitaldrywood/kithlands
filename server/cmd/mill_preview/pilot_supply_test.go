package main

import (
	"os"
	"path/filepath"
	"testing"
)

func pilotSupply(c *campaign) { pilotSupplyRoute(c, false) }
func pilotSupplyRoute(c *campaign, serve bool) {
	c.t.Helper()
	f := c.f
	hero := f.Lineup[f.Leader]
	class := f.hero(hero).ClassID
	start := f.Gold
	buy := func(id string) {
		c.t.Helper()
		gold, count := f.Gold, f.count(id)
		c.turn("buy:" + id)
		if f.Gold >= gold || f.count(id) != count+1 {
			c.fail("failed to buy " + id)
		}
		c.t.Logf("Purchased %s at %.1fs gold %d → %d count %d → %d", id, f.Elapsed, gold, f.Gold, count, f.count(id))
	}
	if !serve && (class == "oath" || class == "leech") {
		c.visit("market")
		buy("water")
		buy("ration")
		if f.secondarySkill("Cooking") != 0 || f.secondarySkill("First Aid") != 0 {
			c.fail("vendor route required training")
		}
	} else {
		for _, lesson := range f.supplyLessons {
			if lesson.Prior != "" {
				continue
			}
			q := lesson.forHero(hero)
			c.acceptQuest(q.ID)
			c.visit(lesson.Vendor)
			r := lesson.recipe
			for _, trade := range c.v.Professions {
				if trade.Name == r.Profession && trade.Train != "" {
					c.turn(trade.Train)
					break
				}
			}
			skill := f.secondarySkill(r.Profession)
			if skill != 1 {
				c.fail("could not train " + r.Profession)
			}
			for id, n := range r.Needs {
				for range n - f.count(id) {
					buy(id)
				}
			}
			c.visit(q.To)
			before := f.count(r.Output)
			c.turn("make:" + r.ID)
			if f.progress(q) != 1 || f.count(r.Output) <= before || f.secondarySkill(r.Profession) <= skill {
				c.fail("no craft credit for " + r.ID)
			}
			c.t.Logf("Crafted %s at %.1fs count %d → %d, %s skill %d → %d", r.Output, f.Elapsed, before, f.count(r.Output), r.Profession, skill, f.secondarySkill(r.Profession))
			if serve {
				c.visit(q.NPC)
				for range 120 {
					if m := c.v.Party[f.Leader]; m.HP == m.MaxHP {
						break
					}
					c.tick("")
				}
				if m := c.v.Party[f.Leader]; m.HP != m.MaxHP {
					c.fail("not at full health")
				}
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					name := filepath.Join(dir, q.ID+".json")
					if _, err := os.Lstat(name); !os.IsNotExist(err) {
						c.t.Fatal(name)
					}
					if err := f.save(name); err != nil {
						c.t.Fatal(err)
					}
				}
				c.tick("talk:" + q.ID)
				card := c.v.Council
				if card == nil || card.Selected != q.ID || len(card.Replies) != 2 {
					c.fail("missing service for " + q.ID)
				}
				c.tick("reply:" + card.Replies[lesson.Service.Correct].ID)
				if c.v.Council == nil || len(c.v.Council.Replies) != 1 || c.v.Council.Replies[0].Label != lesson.Service.Action {
					c.fail("missing quantity confirmation")
				}
				stock := f.count(r.Output)
				c.tick("reply:" + c.v.Council.Replies[0].ID)
				if f.count(r.Output) != stock-1 || f.hostStatus(q) != "ready" {
					c.fail("missing shared meal or wrap")
				}
				c.claim(q.ID)
				continue
			}
			if r.Output == "ration" {
				pilotSkirmish(c, "hedge")
			} else {
				pilotSkirmish(c, "bank")
			}
			pilotConsume(c, r.Output)
			if f.hostStatus(q) != "ready" {
				c.fail("no use credit for " + q.ID)
			}
			c.visit(q.NPC)
			c.claim(q.ID)
		}
	}
	if len(f.Studies[hero].Primaries) != 0 {
		c.fail("resupply consumed a primary slot")
	}
	c.t.Logf("Resupplied %s at %.1fs gold %d → %d rations=%d water=%d bandages=%d", class, f.Elapsed, start, f.Gold, f.count("ration"), f.count("water"), f.count("bandage"))
}

func pilotSkirmish(c *campaign, id string) {
	c.t.Helper()
	f := c.f
	for range 90 {
		switch {
		case c.v.Combat:
			if m := c.v.Party[f.Leader]; m.HP == m.MaxHP {
				c.turn("")
			} else {
				c.fight()
			}
		case len(f.path) > 0 || f.channeling(f.Leader):
			c.turn("")
		case c.v.Party[f.Leader].HP < c.v.Party[f.Leader].MaxHP:
			return
		case f.foe(id) == nil:
			c.fail("missing patrol for resupply practice " + id)
		case f.foe(id).dist(f.anchor()) <= engageRange:
			c.turn("engage:" + id)
		default:
			c.input(fieldCommand{Go: true, point: f.foe(id).point})
		}
	}
	c.fail("skirmish stalled at " + id)
}

func pilotConsume(c *campaign, item string) {
	c.t.Helper()
	f := c.f
	i := f.Leader
	count, hp, mana := f.count(item), f.Progress.HP[i], f.Mana[i]
	c.tick("consume:" + item)
	if f.supply.id != item {
		c.fail("could not start " + item)
	}
	for range 120 {
		if f.supply.id == "" {
			break
		}
		c.tick("")
	}
	c.t.Logf("Consumed %s at %.1fs count %d → %d HP %d → %d mana %.1f → %.1f", item, f.Elapsed, count, f.count(item), hp, f.Progress.HP[i], mana, f.Mana[i])
	if f.supply.id != "" || f.count(item) != count-1 || f.Progress.HP[i] <= hp {
		c.fail("ineffective recovery from " + item)
	}
}

func TestFreshSupplyService(t *testing.T) {
	if os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 to exercise fresh service lessons")
	}
	for _, h := range fresh(t).heroes {
		t.Run(h.ID, func(t *testing.T) {
			p := sideFounder(t, h.ID, h.Paths[0], func(*campaign, bool) {})
			pilotSupplyRoute(p.campaign, true)
			p.checkpoint("Watch and loom")
			if p.downs != 0 {
				p.fail("unexpected defeat")
			}
		})
	}
}
