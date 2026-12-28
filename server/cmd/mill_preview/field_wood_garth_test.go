package main

import (
	"fmt"
	"testing"
)

func TestOrchardGarth(t *testing.T) { woodBranchRuns(t, "batch", pilotGarth) }

func pilotGarth(p *pilgrimage, dir string, homes, batch int) {
	c := p.campaign
	start, xp, travel := c.f.Elapsed, c.f.Progress.XP, c.travel
	id := fmt.Sprintf("%d%d", homes, batch)
	g := c.f.secondToll.wood.Garth
	recipe := g.recipes[batch]
	previous := map[string]int{}
	for key := range g.Stores {
		previous[key] = c.f.count(key)
	}
	before := c.f.count(recipe.Output)
	skill := c.f.tradeLevel(recipe.Profession)
	for i := 13; i < 17; i++ {
		q := c.f.secondToll.wood.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			pick := 0
			switch {
			case i == 13 && n == 0:
				pick = 1
			case i == 14 && n == 1:
				pick = 1
			case i == 15 && n == 0:
				pick = batch
			case i == 15 && n == 2 || i == 16 && n == 1:
				pick = 1 - batch
			}
			if len(s.Choices) == 2 && !(i == 15 && n == 0) {
				pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, 1-pick))
				if c.f.progress(q) != n || c.v.Council == nil {
					c.fail("bad choice credited")
				}
			}
			reply := c.f.woodToken(i, n, pick)
			pierChoice(c, s.Site, ":"+reply)
			if c.f.progress(q) != n+1 {
				c.fail("lost step " + s.Site)
			}
			if i == 13 && n == 1 {
				trialCheckpoint(p, dir)
				if c.v.Wood.Smoke == 0 {
					c.fail("lost smoke")
				}
				if homes == 0 && batch == 0 {
					yardFixture(c, "smoke", point{64, 1742})
					for z := 0; z < 220 && c.v.Wood.Smoke > 0; z++ {
						c.tick("")
					}
					retry := c.f.woodStep(i, n+1)
					if c.v.Wood.Smoke != 0 || retry.Site != s.Site {
						c.fail("smoke stuck")
					}
					mintGuide(p, q.ID, retry.Site, true)
					pierChoice(c, retry.Site, ":"+c.f.woodToken(i, n+1, 0))
					if c.v.Wood.Smoke == 0 || c.f.progress(q) != 2 {
						c.fail("smoke skipped harvest")
					}
				}
			}
			if i == 15 && n == 0 {
				c.turn("reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 1-pick))
				trialCheckpoint(p, dir)
				if c.v.Wood.Batch != batch+1 {
					c.fail("changed order")
				}
			}
			if n == q.Goal-1 {
				c.turn("reply:toll:" + s.Site + ":" + reply)
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	trialCheckpoint(p, dir)
	if !c.v.Wood.Stall || c.v.Wood.Smoke > 0 || c.f.count(recipe.Output) != before+1 || c.f.tradeLevel(recipe.Profession) != skill {
		c.fail("incorrect orchard payment")
	}
	for key, n := range previous {
		if c.f.count(key) != n+recipe.Needs[key] {
			c.fail("incorrect kit " + key)
		}
	}
	yardFixture(c, "stall"+id, point{58, 1755})
	c.t.Logf("Garth homes=%d batch=%s elapsed=%.1f travel=%.1f xp=%d", homes, recipe.Output, c.f.Elapsed-start, float64(c.travel-travel)/10, c.f.Progress.XP-xp)
}
