package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestKnockReturn(t *testing.T) {
	for route := range 3 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "causeway.json")
			var c *campaign
			if route == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:brin:ward:Dara")
				pilotPlumbRoute(c, true)
				if c.v.Visiting == "brin" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("brin") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("brin")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: route}
				c.visit("camp")
				p.recruit("brin")
				if len(c.f.appendKnock(nil)) != 0 {
					c.fail("premature signal")
				}
				c.visit("camp")
				c.turn("story:visit:brin")
				pilotPlumb(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			if c.f.knockMemory() != route {
				c.fail("wrong pledge")
			}
			p.checkpoint("Petition on the table")
			pilotKnock(p, route, route%2)
		})
	}
}

func pilotKnock(p *pilgrimage, route, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.knock
	q := d.Quest
	start, kills := c.f.Elapsed, c.kills
	c.acceptQuest(q.ID)
	choose := func(key string) {
		n := c.f.progress(q)
		site := c.f.knockStep(n).Site
		mintGuide(p, q.ID, site, false)
		pierChoice(c, site, ":"+c.f.knockVerb(n, key))
	}
	for i, s := range d.Calls {
		stale := "reply:toll:" + s.Site + ":" + c.f.knockVerb(i, "1")
		choose("1")
		c.turn(stale)
		if c.f.Marks[knockCall] != 2 {
			c.fail("repeated strike")
		}
		choose("clear")
		code := c.f.knockCode(i)
		for range code {
			choose("0")
		}
		choose("listen")
		if c.v.Council == nil || c.v.Council.Question != d.Silence || c.f.progress(q) != i {
			c.fail("wrong rhythm")
		}
		for j, k := range code {
			choose(strconv.Itoa(k))
			if i == 1 && j == 0 {
				p.checkpoint("First answered note")
			}
		}
		choose("listen")
		if c.f.progress(q) != i+1 {
			c.fail("lost call")
		}
	}
	choose("0")
	if c.v.Council == nil || c.v.Council.Question != d.Roll.Retry {
		c.fail("missing headcount clue")
	}
	choose("1")
	choose(strconv.Itoa(1 - plan))
	choose("1")
	choose(strconv.Itoa(plan))
	choose("0")
	if c.v.KnockRoute != "" {
		c.fail("premature exit")
	}
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("bad receipt")
	}
	p.checkpoint("Four lamps")
	if c.v.KnockRoute != []string{"heath", "ruin"}[plan] {
		c.fail("wrong public road")
	}
	pierChoice(c, d.Calls[plan].Site, ":back")
	if c.f.anchor() != d.Road {
		c.fail("missed the causeway")
	}
	pierChoice(c, d.Roll.Site, ":out")
	if c.f.anchor() != d.Plans[plan].Landing {
		c.fail("wrong exit")
	}
	c.visit("camp")
	c.turn("story:visit:brin")
	c.visit(c.f.plumb.Host)
	if c.v.Council == nil || c.v.Council.Question != d.Plans[plan].News || !c.v.Plumb.Petition {
		c.fail("lost the roll or petition")
	}
	c.turn("story:leave")
	c.t.Logf("Causeway pledge %d exit %d in %.1fs · %d encounters won, %d downs %d wipes", route, plan, c.f.Elapsed-start, c.kills-kills, c.downs, c.wipes)
}

func TestKnockPassage(t *testing.T) {
	f := marchingTrio(t)
	d := &f.secondToll.pier.knock
	f.openSchool()
	f.questItem("done:"+d.Quest.ID, 1)
	f.Foes = nil
	for i, p := range d.Plans {
		f.Marks[knockPlanKey] = i + 1
		f.Progress.XP = 0
		from := d.Calls[i].Site
		f.warp(f.place(from).point)
		use(t, f, from)
		if c := f.tollCard(); c == nil || c.Question != d.LevelGate {
			t.Fatal("low level access")
		}
		f.Progress.XP = f.rules.Levels[4]
		sealed := d.Calls[1-i].Site
		f.warp(f.place(sealed).point)
		use(t, f, sealed)
		if c := f.tollCard(); c == nil || c.Question != d.Sealed {
			t.Fatal("unselected exit opened")
		}
		for site, at := range map[string]point{from: d.Road, d.Roll.Site: p.Landing} {
			for _, patrol := range f.world.Patrols {
				gap := guideClearance(patrol.point, point{patrol.ToX, patrol.ToZ}, at)
				if gap <= f.rules.Foes[patrol.Kind].Aggro+1.5 {
					t.Fatalf("unsafe %v by %s at %.1f", at, patrol.ID, gap)
				}
			}
			for _, shape := range []string{"wedge", "spread", "column"} {
				f.Formation = shape
				for turn := range 8 {
					f.Leader = turn % 3
					angle := float64(turn) * math.Pi / 4
					f.Facing = point{math.Cos(angle), math.Sin(angle)}
					f.warp(f.place(site).point)
					f.visitToll(f.place(site))
					card := f.tollCard()
					if card == nil {
						t.Fatal("missing landing")
					}
					f.pierReply("reply:" + card.Replies[0].ID)
					checkLanding(t, f, at)
				}
			}
		}
	}
}
