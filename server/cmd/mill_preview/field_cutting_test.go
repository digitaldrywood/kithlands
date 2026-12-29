package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestCuttingReturn(t *testing.T) {
	for plan := range 2 {
		t.Run(fmt.Sprint(plan), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cutting.json")
			var c *campaign
			if plan == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:oren:cleave:Vela")
				pilotReedwayRoute(c, true)
				if c.v.Visiting == "oren" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("oren") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("oren")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: 2}
				c.visit("camp")
				p.recruit("oren")
				if len(c.f.appendCutting(nil)) != 0 {
					c.fail("early offer")
				}
				c.visit("camp")
				c.turn("story:visit:oren")
				pilotReedway(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Nel’s cutting")
			pilotCutting(p, plan)
		})
	}
}

func pilotCutting(p *pilgrimage, plan int) {
	c := p.campaign
	q := c.f.secondToll.pier.cutting.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	if plan == 1 {
		c.turn("tracking:off")
	}
	choose := func(i int) {
		n := c.f.progress(q)
		s := c.f.cuttingStep(n)
		mintGuide(p, q.ID, s.Site, false)
		pierChoice(c, s.Site, fmt.Sprintf(":willow:%d:%d:%d", n, c.f.Marks[cuttingMark], i))
	}
	choose(0)
	if c.v.Council == nil || c.f.progress(q) != 0 {
		c.fail("dry root led the way")
	}
	choose(1)
	choose(0)
	p.checkpoint("Two taps")
	choose(2)
	if c.v.Council == nil || c.f.progress(q) != 2 {
		c.fail("accepted a wrong knock")
	}
	choose(1)
	choose(1 - plan)
	choose(1)
	if c.f.Marks[cuttingMark] != 0 || c.v.WillowBed != "" {
		c.fail("planted before confirmation")
	}
	choose(plan)
	p.checkpoint("The watering ditch")
	choose(0)
	d := &c.f.secondToll.pier.cutting
	site := d.Beds[plan].Sign.Site
	if c.v.WillowBed != site || c.f.cuttingDelay(d.Beds[plan].Node, 100) != 100 {
		c.fail("wrong bed or early discount")
	}
	c.visit(q.NPC)
	xp := c.f.Progress.XP + c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Progress.XP != xp {
		c.fail("missing or repeated reward")
	}
	p.checkpoint("A tree at the window")
	if c.f.frame(true).WillowBed != site || c.f.cuttingDelay(d.Beds[plan].Node, 100) != 75 || c.f.cuttingDelay(d.Beds[1-plan].Node, 100) != 100 || c.v.HideObjective != (plan == 1) {
		c.fail("lost settlement, tracking or harvest delay")
	}
	c.t.Logf("Cutting plan %d in %.1f simulated seconds", plan, c.f.Elapsed-start)
}
