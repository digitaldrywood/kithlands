package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestBloomReturn(t *testing.T) {
	for plan := range 2 {
		t.Run(fmt.Sprint(plan), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "honeyhill.json")
			var c *campaign
			if plan == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:mira:cleave:Vela")
				pilotApiaryRoute(c, true)
				if c.v.Visiting == "mira" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("mira") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("mira")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: 2}
				c.visit("camp")
				p.recruit("mira")
				if len(c.f.appendBloom(nil)) != 0 {
					c.fail("early offer")
				}
				c.visit("camp")
				c.turn("story:visit:mira")
				pilotApiary(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path}
			if c.f.bloomThread() != 0 {
				c.fail("early Druid secret")
			}
			p.checkpoint("Mooncup")
			pilotBloom(p, plan)
		})
	}
}

func pilotBloom(p *pilgrimage, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.bloom
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	choose := func(k int) {
		n := c.f.progress(q)
		s := c.f.bloomStep(n)
		mintGuide(p, q.ID, s.Site, false)
		pierChoice(c, s.Site, ":"+c.f.bloomVerb(n, k))
	}
	choose(0)
	for i, s := range d.Strokes {
		flower := c.f.place(s.Site)
		at := func(side float64) {
			walkShore(c, []point{flower.add(point{X: side * float64(s.Side) * 1.2})})
		}
		if i == 0 {
			c.visit(s.Site)
			at(-1)
			c.visit(s.Site)
			if c.v.Council == nil || c.v.Council.Clue != d.Wrong {
				c.fail("no stance guidance")
			}
			c.turn("reply:toll:" + s.Site + ":" + c.f.bloomVerb(i+1, 0))
			if c.f.progress(q) != i+1 {
				c.fail("accepted stroke into the wind")
			}
			pierChoice(c, s.Site, ":move")
		}
		at(1)
		choose(0)
		if i == 1 {
			p.checkpoint("Pollen on the cuff")
		}
	}
	choose(1 - plan)
	if c.f.frame(false).Honeyhill != "" {
		c.fail("unconfirmed bees")
	}
	choose(1)
	choose(plan)
	choose(0)
	want := []string{"hive", "orchard"}[plan]
	if c.f.bloomDisplay() != want {
		c.fail("no flight path")
	}
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("wrong payment")
	}
	p.checkpoint("The empty sleeve")
	if c.f.frame(true).Honeyhill != want {
		c.fail("lost flight path")
	}
	keeper := d.Choose.Site
	if plan == 0 {
		honey := c.f.count("honey")
		pierChoice(c, keeper, ":comb")
		if _, ok := c.f.siteAction(c.f.place(d.Honey)); ok {
			c.fail("two combs ready")
		}
		c.visit(keeper)
		c.turn("reply:toll:" + keeper + ":comb")
		if c.f.count("honey") != honey+1 {
			c.fail("wrong honey amount")
		}
		pierChoice(c, keeper, ":leave")
	} else {
		pierChoice(c, keeper, ":row")
		c.visit(d.Orchard)
		b := c.f.Beds[d.Orchard]
		if b.ID != d.Fruit || b.Due-c.f.Elapsed > c.f.seed(d.Fruit).Duration*.85+.01 || b.Due-c.f.Elapsed < 35 {
			c.fail("wrong apple season")
		}
	}
	c.visit("camp")
	c.turn("story:visit:mira")
	c.visit(c.f.apiary.Host)
	if c.v.Council == nil || c.v.Council.Question != d.Plans[plan].News || !c.v.Apiary.Bees || !c.v.Apiary.Drink {
		c.fail("lost the apiary or Dovie’s news")
	}
	c.turn("story:leave")
	c.t.Logf("Sleeve %s in %.1fs · %d downs %d wipes", want, c.f.Elapsed-start, c.downs, c.wipes)
}

func TestBloomLateVine(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Foes = nil
	d := &f.secondToll.pier.bloom
	id := d.Choose.Site
	f.questItem("done:"+d.Quest.ID, 1)
	f.questItem(sleevePlan, 1)
	f.warp(f.place(id).point)
	use(t, f, id)
	clue := func() string {
		c := f.tollCard()
		if c == nil || len(c.Replies) != 1 || c.Replies[0].ID != "toll:"+id+":comb" {
			t.Fatal("lost the hive")
		}
		return c.Clue
	}
	if clue() != d.Plans[0].Coda {
		t.Fatal("invented a stray vine")
	}
	f.questItem(d.Tide+":shore", 4)
	if clue() != d.Threads[1].News {
		t.Fatal("lost an older trellis save")
	}
	for n := range 2 {
		f.Marks[d.Tide+":share"] = n + 1
		if clue() != d.Threads[n+2].News {
			t.Fatal("ignored the trellis share")
		}
	}
}
