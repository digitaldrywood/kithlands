package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestFryReturn(t *testing.T) {
	for route := range 3 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "brood.json")
			var c *campaign
			if route == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:fenn:barrier:Dara")
				pilotConchRoute(c, true)
				if c.v.Visiting == "fenn" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("fenn") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("fenn")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: route}
				c.visit("camp")
				p.recruit("fenn")
				if len(c.f.appendFry(nil)) != 0 {
					c.fail("premature window")
				}
				c.visit("camp")
				c.turn("story:visit:fenn")
				pilotConch(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			if c.f.fryMemory() != route {
				c.fail("wrong pledge")
			}
			p.checkpoint("Concert shell")
			pilotFry(p, route, route%2)
		})
	}
}

func pilotFry(p *pilgrimage, route, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.fry
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	cast := func(id string) {
		c.visit(id)
		for range 60 {
			if c.f.gathering == "" {
				break
			}
			c.tick("")
		}
		if c.f.Lines[id].Turn == 0 {
			c.fail("missing line " + id)
		}
	}
	for i, b := range d.Banks {
		mintGuide(p, q.ID, b.Site, false)
		cast(b.Site)
		if !c.f.Lines[b.Site].Survey {
			c.fail("missing survey")
		}
		for j := range 8 {
			cmd := troutPull(c.v, b.Site)
			if cmd == "" {
				c.fail("no second bite")
			}
			if c.f.Lines[b.Site].Step == len(c.f.economy.Husbandry.Waters[b.Site].Pulls) {
				if i == plan {
					cmd = strings.TrimSuffix(cmd, "a") + "b"
				}
				c.turn(cmd)
				c.turn(cmd)
				break
			}
			c.turn(cmd)
			if i == 1 && j == 0 {
				p.checkpoint("Under the bridge")
			}
		}
		if c.f.progress(q) != i+1 || c.f.Marks["fry:"+b.Site] != map[bool]int{true: 2, false: 1}[i == plan] {
			c.fail("lost observation")
		}
	}
	choose := func(k int) {
		n := c.f.progress(q)
		site := d.Choice.Site
		mintGuide(p, q.ID, site, false)
		pierChoice(c, site, ":"+c.f.fryVerb(n, k))
	}
	choose(1)
	if c.v.Council == nil || c.v.Council.Question != d.Compare.Retry {
		c.fail("no census hint")
	}
	choose(0)
	s := d.Tests[route]
	choose(1 - s.Correct)
	if c.v.Council == nil || c.v.Council.Question != s.Retry {
		c.fail("lost bottle memory")
	}
	choose(s.Correct)
	choose(1 - plan)
	choose(1)
	choose(plan)
	choose(0)
	if c.v.FryBank != "" {
		c.fail("unearned shelter")
	}
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("bad payment")
	}
	p.checkpoint("Glass nursery")
	id := d.Banks[plan].Site
	if c.v.FryBank != id {
		c.fail("wrong bank")
	}
	if remain := c.f.Refill[id] - c.f.Elapsed; remain > 0 {
		c.t.Logf("remaining cooldown %.1fs", remain)
		for c.f.Refill[id] > c.f.Elapsed {
			c.turn("")
		}
	}
	cast(id)
	catch := c.f.count(c.f.economy.Nodes[id].Item)
	for range 5 {
		r := c.f.Lines[id]
		if r.GlassUsed {
			break
		}
		cmd := troutPull(c.v, id)
		if cmd == "" || r.Turn == 0 {
			c.fail("lost line")
		}
		c.turn(cmd[:len(cmd)-1] + "a")
	}
	if r := c.f.Lines[id]; !r.GlassUsed || r.Tension != 7 || c.f.count(c.f.economy.Nodes[id].Item) != catch {
		c.fail("no glass stop")
	}
	p.checkpoint("Tube caught the line")
	for range 7 {
		r := c.f.Lines[id]
		if r.Turn == 0 {
			break
		}
		if !r.GlassUsed {
			c.fail("lost stop")
		}
		cmd := troutPull(c.v, id)
		if cmd == "" {
			c.fail("cannot finish sheltered catch")
		}
		c.turn(cmd)
	}
	if c.f.count(c.f.economy.Nodes[id].Item) != catch+c.f.economy.Husbandry.Waters[id].Land {
		c.fail("wrong payout")
	}
	c.visit("camp")
	c.turn("story:visit:fenn")
	c.visit(c.f.conch.Host)
	if c.v.Council == nil || c.v.Council.Question != d.Banks[plan].News || !c.f.done("conch_crabs") {
		c.fail("lost Pip's news")
	}
	c.turn("story:leave")
	c.t.Logf("Fry %d %s %.1fs · %d downs %d wipes", route, id, c.f.Elapsed-start, c.downs, c.wipes)
}

func TestFryGuard(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Foes = nil
	d := &f.secondToll.pier.fry
	f.questItem("done:"+d.Quest.ID, 1)
	f.Marks[fryWindow] = 1
	for _, id := range []string{"millrace", "crossing", "jetty"} {
		f.warp(f.place(id).point)
		f.hook(id)
		r := f.Lines[id]
		r.Offset = 0
		r.Tension = 1
		f.Lines[id] = r
		cmd := "cultivate:" + id + ":" + strconv.Itoa(r.Turn) + ":b"
		f.commerce(cmd)
		f.commerce(cmd)
		r = f.Lines[id]
		if id == "millrace" {
			if !r.GlassUsed || r.Marks != 0 || r.Tension != 1 || r.Step != 1 {
				t.Fatal("incorrect cover", r)
			}
			f.commerce("cultivate:" + id + ":" + strconv.Itoa(r.Turn) + ":b")
		}
		if f.Lines[id].Turn != 0 {
			t.Fatal("unexpected second save or wrong bank", id)
		}
	}
}
