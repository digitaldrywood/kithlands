package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestCulvertReturn(t *testing.T) {
	for route := range 3 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "blackpine.json")
			var c *campaign
			if route == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:rook:ward:Nera")
			} else {
				c = pilotFounder(t, "cleave")
			}
			p := &pilgrimage{campaign: c, path: path, prepared: true, bonds: route}
			if route == 0 {
				pilotNurseryRoute(c, true)
				if c.v.Visiting == "rook" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("rook") {
					p.recruit("rook")
				}
			} else {
				c.visit("camp")
				p.recruit("rook")
				if len(c.f.appendCulvert(nil)) != 0 {
					c.fail("early offer")
				}
				c.visit("camp")
				c.turn("story:visit:rook")
				pilotNursery(c)
				c.turn("story:leave")
			}
			if c.f.emberSource() != route {
				c.fail("wrong pledge")
			}
			p.checkpoint("Nursery knock")
			pilotCulvert(p, route, route%2)
		})
	}
}

func pilotCulvert(p *pilgrimage, route, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.culvert
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	choose := func(k int) {
		n := c.f.progress(q)
		s := c.f.emberStep(n)
		mintGuide(p, q.ID, s.Site, false)
		pierChoice(c, s.Site, ":"+c.f.emberVerb(n, k))
	}
	a := d.Source[route]
	choose(1 - a.Start.Correct)
	if c.v.Council == nil || c.v.Council.Question != a.Start.Retry {
		c.fail("missing clue")
	}
	choose(a.Start.Correct)
	stale := "reply:toll:" + d.Draught.Site + ":" + c.f.emberVerb(1, 0)
	choose(0)
	c.turn(stale)
	if c.f.Marks[emberVents] != 3 {
		c.fail("stale lever")
	}
	p.checkpoint("Draught")
	choose(0)
	for _, k := range [][]int{{1, 2}, {0, 1}, {0, 2}}[route] {
		choose(k)
	}
	if c.f.progress(q) != 2 || c.f.Marks[emberVents] != a.Target {
		c.fail("smoke still trapped")
	}
	choose(1 - plan)
	choose(1)
	choose(plan)
	choose(0)
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold+q.Gold || c.f.Progress.XP != xp || c.f.emberPlan() != plan {
		c.fail("wrong payment or plan")
	}
	p.checkpoint("Hedd's stove")
	view := c.f.frame(false)
	if view.Culvert != []string{"grate", "seeds"}[plan] || view.VentMask != a.Target {
		c.fail("missing stove or vent position")
	}
	hut := d.Decision.Site
	if plan == 0 {
		c.visit("market")
		c.turn("trade:train:Cooking:75:" + c.f.Lineup[c.f.Leader])
		c.turn("buy:apple")
		apples, food := c.f.count("apple"), c.f.count("ration")
		pierChoice(c, hut, ":cook:ration")
		c.turn("reply:toll:" + hut + ":cook:ration")
		if c.f.count("apple") != apples-1 || c.f.count("ration") != food+1 {
			c.fail("cookery costs")
		}
	} else {
		c.visit("plot")
		b := c.f.Beds["plot"]
		if b.ID == "" || b.Watered {
			c.fail("no fresh crop")
		}
		pierChoice(c, hut, ":water")
		watered := c.f.Beds["plot"]
		if !watered.Watered || watered.Due != b.Due-c.f.seed(b.ID).wateringTimeSaved() {
			c.fail("wrong crop care")
		}
		pierChoice(c, hut, ":water")
		if c.f.Beds["plot"].Due != watered.Due || c.v.Message != d.Dry {
			c.fail("water applied twice")
		}
	}
	c.visit("camp")
	c.turn("story:visit:rook")
	c.visit(c.f.nursery.Host)
	news := d.Plans[plan].News + " " + c.f.nursery.Brother.Lead
	if c.v.Council == nil || c.v.Council.Question != news || c.v.Council.Clue != d.Plans[plan].Coda || !c.v.Nursery.Quiet || !c.v.Nursery.Knocks {
		c.fail("nursery lost news or hatchling")
	}
	c.turn("story:leave")
	c.t.Logf("Source %d plan %d in %.1fs · %d downs %d wipes", route, plan, c.f.Elapsed-start, c.downs, c.wipes)
}

func TestCulvertHut(t *testing.T) {
	f := fresh(t)
	site := f.place(f.secondToll.pier.culvert.Decision.Site)
	for _, p := range f.world.Patrols {
		gap := guideClearance(p.point, point{p.ToX, p.ToZ}, site.point) - interactionReach
		if gap <= f.rules.Foes[p.Kind].Aggro {
			t.Fatalf("hut inside %s patrol at %.1fm", p.ID, gap)
		}
	}
}

func TestCulvertServices(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Foes = nil
	d := &f.secondToll.pier.culvert
	id := d.Decision.Site
	f.warp(f.place(id).point)
	f.questItem("done:"+d.Quest.ID, 1)
	send := func(action string) { t.Helper(); pulse(f, fieldCommand{Action: "reply:toll:" + id + ":" + action}) }
	f.give("apple", 1)
	apples, food := f.count("apple"), f.count("ration")
	f.Marks[emberPlanKey] = 1
	use(t, f, id)
	send("cook:ration")
	if f.Progress.Message != d.Missing || f.count("apple") != apples || f.count("ration") != food {
		t.Fatal("untrained cook bypassed the kitchen", f.Progress.Message)
	}
	f.Marks[emberPlanKey] = 2
	due := f.Elapsed + 30
	f.Beds = map[string]farmBed{
		"plot":    {ID: "flax", Due: due, Fed: true},
		"orchard": {ID: "apple", Due: f.Elapsed},
		"farm":    {ID: "flax", Due: due, Watered: true},
		"herbbed": {ID: "sage", Due: due},
	}
	use(t, f, id)
	send("cook:ration")
	send("water")
	if f.Beds["plot"].Due != due || f.Beds["plot"].Watered || f.Beds["farm"].Due != due || f.Beds["orchard"].ID == "" || f.count("apple") != apples || !f.Beds["herbbed"].Watered {
		t.Fatal("mixed bed watering disturbed a finished or tended bed", f.Beds)
	}
}
