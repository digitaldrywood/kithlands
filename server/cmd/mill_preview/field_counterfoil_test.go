package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestCounterfoilReturn(t *testing.T) {
	for route := range 3 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cliff.json")
			var c *campaign
			if route == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f.Seed = 2048
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:kest:chain:Dara")
				pilotRoostRoute(c, true)
				if c.v.Visiting == "kest" {
					c.turn("story:leave")
				}
				if !f.completedOrigin("kest") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("kest")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: route}
				c.visit("camp")
				p.recruit("kest")
				if route == 2 {
					c.visit("camp")
					p.recruit("mira")
				}
				if len(c.f.appendCounterfoil(nil)) != 0 {
					c.fail("premature freight")
				}
				c.visit("camp")
				c.turn("story:visit:kest")
				pilotRoost(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			if c.f.Progress.Size != route+1 {
				c.fail("wrong freight party")
			}
			p.checkpoint("Sen’s evidence")
			pilotCounterfoil(p, route%2)
		})
	}
}

func pilotCounterfoil(p *pilgrimage, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.counterfoil
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	c.turn("tracking:off")
	choose := func(i int) {
		n := c.f.progress(q)
		s := c.f.slipStep(n)
		mintGuide(p, q.ID, s.Site, false)
		pierChoice(c, s.Site, ":"+c.f.slipVerb(n, i))
		if !c.v.HideObjective {
			c.fail("restored objective")
		}
	}
	for i := range 2 {
		s := c.f.slipStep(i)
		choose((s.Correct + 1) % len(s.Choices))
		if c.f.progress(q) != i || c.v.Council == nil || c.v.Council.Question != s.Retry {
			c.fail("wrong evidence")
		}
		choose(s.Correct)
	}
	choose(1 - plan)
	old := c.f.slipVerb(3, 0)
	choose(1)
	choose(plan)
	c.turn("reply:toll:" + d.Sign.Site + ":" + old)
	if c.f.progress(q) != 3 || c.f.slipPlan() != plan {
		c.fail("stale signature")
	}
	p.checkpoint("Unsigned standing order")
	choose(0)
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp || !c.v.HideObjective {
		c.fail("incorrect waybill payout")
	}
	p.checkpoint("Delivered waybill")
	id := d.Plans[plan].Item
	n := c.f.count(id)
	verb := c.f.slipBuy()
	pierChoice(c, d.Choose.Site, ":"+verb)
	c.turn("reply:toll:" + d.Choose.Site + ":" + verb)
	if c.f.count(id) != n+d.Quantity || c.f.Gold != gold-d.Price || !c.v.HideObjective {
		c.fail("duplicate or missing delivery")
	}
	empty := copyCareer(c.t, c.f)
	empty.Gold = d.Price - 1
	empty.detourHost = d.Choose.Site
	empty.slipReply(empty.slipBuy())
	if empty.count(id) != c.f.count(id) || empty.Gold != d.Price-1 {
		c.fail("unpaid supplies")
	}
	c.t.Logf("Waybill %s in %.1fs, party %d, gold %d → %d, item %d → %d", id, c.f.Elapsed-start, c.f.Progress.Size, gold, c.f.Gold, n, c.f.count(id))
}
