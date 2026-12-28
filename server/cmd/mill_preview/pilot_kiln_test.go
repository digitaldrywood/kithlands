package main

import "strings"

func pilotKiln(c *campaign) {
	c.t.Helper()
	f := c.f
	l := &f.kiln
	q, ok := f.kilnQuest()
	if !ok {
		c.fail("need level 12 smith with a fitted tool and Blacksmithing 2")
	}
	start, gold, ore, slate := f.Elapsed, f.Gold, f.count(l.Iron), f.count(f.economy.Specialties[l.Mining].Rare)
	c.acceptQuest(q.ID)
	for range 12 {
		var row journalEntry
		for _, r := range c.v.Quests {
			if r.ID == q.ID {
				row = r
				break
			}
		}
		if row.Recipe == l.Recipe {
			break
		}
		id, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || id == "" {
			c.fail("no ore route " + row.Objective)
		}
		c.visit(id)
		if row.Supply != "" {
			c.turn("buy:" + row.Supply)
		}
	}
	c.visit(q.To)
	before := f.count(l.pattern.Output)
	for _, r := range c.v.Recipes {
		if r.ID != l.Recipe || !r.CanMake {
			continue
		}
		command, review := "make:"+r.ID, r.BatchReview
		if r.Reserved {
			command, review = "make:keep:"+r.ID, r.KeepReview
		}
		if review != nil {
			command = review.Command
		}
		c.turn(command)
		break
	}
	if f.progress(q) != 1 || f.count(l.pattern.Output) != before+1 {
		c.fail("no fresh nightsteel")
	}
	c.visit(l.Post)
	card := c.v.Council
	if card == nil || len(card.Replies) != 2 {
		c.fail("missing kiln scrap test")
	}
	c.turn("reply:" + card.Replies[1].ID)
	card = c.v.Council
	if card == nil || len(card.Replies) != 1 || f.progress(q) != 2 {
		c.fail("no kiln repair review")
	}
	c.turn("reply:" + card.Replies[0].ID)
	if f.progress(q) != q.Goal || f.count(l.pattern.Output) != before {
		c.fail("wrong kiln repair cost")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	if !strings.Contains(paid.Loot, q.Benefit) {
		c.fail("missing tongs")
	}
	c.visit("camp")
	c.t.Logf("Kiln %s · %.1fs, iron %d → %d, Star slate %d → %d, %d XP, net %d gold", f.Lineup[f.Leader], f.Elapsed-start, ore, f.count(l.Iron), slate, f.count(f.economy.Specialties[l.Mining].Rare), paid.XP, f.Gold-gold)
}
