package main

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"
)

func TestCartSeatReturn(t *testing.T) {
	for plan := range 2 {
		t.Run(fmt.Sprint(plan), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "seat.json")
			var c *campaign
			if plan == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:vara:frost:Dara")
				pilotTestimonyRoute(c, true)
				if c.v.Visiting == "vara" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("vara") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("vara")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: plan}
				c.visit("camp")
				p.recruit("vara")
				if len(c.f.appendSeat(nil)) != 0 {
					c.fail("cart offered before Tor spoke")
				}
				c.visit("camp")
				c.turn("story:visit:vara")
				pilotTestimony(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Tor speaks")
			pilotCartSeat(p, plan)
		})
	}
}

func pilotCartSeat(p *pilgrimage, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.seat
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	choose := func(i int) {
		n := c.f.progress(q)
		site := c.f.seatStep(n).Site
		mintGuide(p, q.ID, site, false)
		c.approachQuest("use:" + site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != site {
			c.fail(fmt.Sprintf("wrong nearby for %s %v", site, c.v.Nearby))
		}
		pierChoice(c, site, ":"+c.f.seatVerb(n, i))
	}
	choose(0)
	choose(0)
	choose(2)
	if c.v.Council == nil || c.v.Council.Clue != d.Retry || c.f.progress(q) != 2 {
		c.fail("read a cut order")
	}
	stale := "reply:toll:" + d.Yard + ":" + c.f.seatVerb(2, 0)
	choose(0)
	c.turn(stale)
	p.checkpoint("Bell end")
	if c.f.Marks[seatFirst] != 1 {
		c.fail("lost or repeated the first turn")
	}
	choose(1)
	choose(1)
	choose(2)
	if c.v.Council == nil || c.v.Council.Clue != d.Choice.Line {
		c.fail("missing cart decision")
	}
	choose(1 - plan)
	choose(1)
	choose(plan)
	choose(0)
	c.visit(d.Yard)
	if c.v.Council == nil || c.v.Council.Clue != q.ReturnNote || len(c.v.Council.Replies) != 1 {
		c.fail("unearned ride")
	}
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("bad cart receipt")
	}
	c.t.Logf("cart route %d earned in %.1fs", plan, c.f.Elapsed-start)
	p.checkpoint("Workers’ route")
	s := d.Stops[plan]
	pierChoice(c, d.Yard, ":out")
	if c.f.anchor() != s.Landing {
		c.fail("wrong stop")
	}
	p.checkpoint("Outbound")
	ride := c.f.Elapsed
	pierChoice(c, s.Sign.Site, ":back")
	if c.f.anchor() != d.Landing || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("wrong or paid return")
	}
	ride = c.f.Elapsed - ride
	walk := c.f.Elapsed
	c.visit(s.Sign.Site)
	if c.f.Elapsed-walk <= ride {
		c.fail("walk faster than cart")
	}
	c.t.Logf("walk %.1fs, ride %.1fs", c.f.Elapsed-walk, ride)
	c.visit(d.Stops[1-plan].Sign.Site)
	if c.v.Council == nil || c.v.Council.Clue != s.Other || len(c.v.Council.Replies) != 1 {
		c.fail("wrong crew heard the news")
	}
	c.visit("camp")
	c.turn("story:visit:vara")
	c.visit(c.f.testimony.Host)
	if c.v.Council == nil || c.v.Council.Question != s.News {
		c.fail("no word at the archive")
	}
}

func TestCartSeatTravel(t *testing.T) {
	f := marchingTrio(t)
	d := &f.secondToll.pier.seat
	f.openSchool()
	f.questItem("done:"+d.Quest.ID, 1)
	f.Foes = nil
	for i, s := range d.Stops {
		f.Marks[seatPlan] = i + 1
		f.Progress.XP = 0
		f.warp(f.place(d.Yard).point)
		use(t, f, d.Yard)
		if c := f.tollCard(); c == nil || c.Question != d.LevelGate {
			t.Fatal("low level cart")
		}
		f.Progress.XP = f.rules.Levels[4]
		f.Marks[cargoDefense] = 1
		if c := f.tollCard(); c == nil || c.Question != d.Blocked || len(c.Replies) != 1 {
			t.Fatal("unguarded load")
		}
		delete(f.Marks, cargoDefense)
		action := "reply:toll:" + d.Yard + ":out"
		f.Foes = []foeState{{Chasing: true}}
		start := f.anchor()
		f.pierReply(action)
		if f.anchor() != start {
			t.Fatal("escaped while pursued")
		}
		f.Foes = nil
		for site, at := range map[string]point{s.Sign.Site: d.Landing, d.Yard: s.Landing} {
			for _, patrol := range f.world.Patrols {
				gap := guideClearance(patrol.point, point{patrol.ToX, patrol.ToZ}, at)
				if gap <= f.rules.Foes[patrol.Kind].Aggro+1.5 {
					t.Fatalf("unsafe cart %v by %s at %.1f", at, patrol.ID, gap)
				}
			}
			for _, form := range []string{"wedge", "column", "spread"} {
				f.Formation = form
				for turn := range 8 {
					f.Leader = turn % 3
					angle := float64(turn) * math.Pi / 4
					f.Facing = point{math.Cos(angle), math.Sin(angle)}
					f.warp(f.place(site).point)
					f.visitToll(f.place(site))
					card := f.tollCard()
					if card == nil || len(card.Replies) != 2 {
						t.Fatal("no ride")
					}
					f.pierReply("reply:" + card.Replies[0].ID)
					checkLanding(t, f, at)
				}
			}
		}
	}
}
