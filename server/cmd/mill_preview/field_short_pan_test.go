package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestShortPanReturn(t *testing.T) {
	for plan, founder := range []string{"sol", "brin"} {
		t.Run(founder, func(t *testing.T) {
			f, path := pilgrimWorld(t, 101, founder)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			p := &pilgrimage{campaign: c, path: path}
			if founder != "sol" {
				p.recruit(founder)
				c.visit("camp")
				c.turn("story:sol")
			}
			d := c.f.story("sol")
			for i := 0; i < sentinel; i++ {
				playChapter(t, c.f, d, i)
			}
			pulse(c.f, fieldCommand{Action: "reply:approach:sol:" + []string{"aid", "watch"}[plan]})
			for i := sentinel; i <= homecoming; i++ {
				playChapter(t, c.f, d, i)
			}
			c.tick("")
			if len(c.f.appendPan(nil)) != 0 || c.f.tavPlan() != plan+1 {
				c.fail("wrong start before assay")
			}
			c.visit("camp")
			c.turn("story:visit:sol")
			pilotAssay(c)
			c.turn("story:leave")
			p.checkpoint("Tav exonerated")
			pilotShortPan(p, plan)
		})
	}
}

func pilotShortPan(p *pilgrimage, plan int) {
	c := p.campaign
	d := &c.f.secondToll.pier.pan
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	choose := func(i int) {
		n := c.f.progress(q)
		site := c.f.panStep(n).Site
		mintGuide(p, q.ID, site, false)
		c.approachQuest("use:" + site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != site {
			c.fail(fmt.Sprintf("wrong prompt for %s %v", site, c.v.Nearby))
		}
		pierChoice(c, site, ":"+c.f.panVerb(n, i))
	}
	choose(0)
	choose(plan)
	choose(2)
	if c.v.Council == nil || c.v.Council.Clue != d.Compare.Retry {
		c.fail("single weighing accepted")
	}
	choose(1 - plan)
	choose(2)
	choose(2)
	if c.v.Council == nil || c.v.Council.Clue != d.Finding.Retry {
		c.fail("false accusation accepted")
	}
	choose(1)
	choose(1 - plan)
	choose(2)
	if c.v.Council == nil || c.v.Council.Clue != d.Repair.Retry {
		c.fail("bad repair passed")
	}
	stale := "reply:toll:" + d.Compare.Site + ":" + c.f.panVerb(3, plan)
	choose(plan)
	c.turn(stale)
	p.checkpoint("Weight at center")
	if c.f.Marks[panWeight] != 3 {
		c.fail("repeated adjustment")
	}
	choose(plan)
	choose(plan)
	if c.v.Council == nil || c.v.Council.Question != d.Level {
		c.fail("scale did not balance")
	}
	choose(2)
	choose(1 - plan)
	choose(1)
	choose(plan)
	choose(0)
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP+c.f.questXP(q.Level, q.XP)
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("wrong weight payment")
	}
	c.t.Logf("pan route %d earned in %.1fs", plan, c.f.Elapsed-start)
	p.checkpoint("Cubb’s wages")
	pilotPanPurchase(p, plan)
	c.visit("camp")
	c.turn("story:visit:sol")
	c.visit(c.f.assay.Host)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Plans[plan].News) {
		c.fail("no word from Cubb")
	}
}

func pilotPanPurchase(p *pilgrimage, plan int) {
	p.t.Helper()
	p.route("camp", "trade:learn:Mining")
	node, site, action := "mill_iron", "smith", "upgrade"
	if plan == 1 {
		p.turn("trade:learn:Enchanting")
		node, site, action = "barrow", "bench", "socket"
	}
	p.visit(node)
	for range 24 {
		if p.f.gathering == "" {
			break
		}
		p.turn("")
	}
	p.visit(site)
	gear := p.f.Equipment[0]
	bill, blocked := p.f.quote(gear, action, p.v.Station, false)
	cost := []int{4, 6}[plan]
	if blocked != "" || !strings.Contains(bill, fmt.Sprintf("%dg", cost)) {
		p.t.Fatalf("wrong price after reload %s %s", bill, blocked)
	}
	gold := p.f.Gold
	p.turn(action + ":" + gear.ID)
	if gold-p.f.Gold != cost {
		p.t.Fatalf("charged %d for %s: %s", gold-p.f.Gold, bill, p.f.Progress.Message)
	}
	p.t.Logf("paid %d for %s using earned materials at %.1fs", cost, bill, p.f.Elapsed)
}

func TestShortPanPrice(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	d := &f.secondToll.pier.pan
	f.rollGear("stonecut", 1)
	gear := f.Equipment[0]
	for plan, p := range d.Plans {
		f.questItem(panPlan, 1)
		key := "done:" + d.Quest.ID
		for _, id := range []string{"smith", "bench"} {
			f.Equipment[0] = gear
			f.Gold = 100
			site := f.place(id)
			f.warp(site.point)
			delete(f.Marks, key)
			regular, _ := f.gearPlan(gear, p.Action, site.Kind)
			f.Marks[key] = 1
			for mat, n := range regular.Needs {
				f.setCount(mat, n)
			}
			bill, _ := f.gearPlan(gear, p.Action, site.Kind)
			if bill.Gold != regular.Gold-p.Discount {
				t.Fatal("wrong discount", bill)
			}
			if plan == 1 {
				f.Portable.Active = "retort"
				kit, _ := f.gearPlan(gear, p.Action, site.Kind)
				if kit.Gold != regular.Gold-3 {
					t.Fatal("stacked retort", kit)
				}
				f.Portable.Active = ""
				name := f.economy.Artificer
				xp := f.Trades[name]
				f.Trades[name] = 10
				skilled, _ := f.gearPlan(gear, p.Action, site.Kind)
				if skilled.Gold != regular.Gold-4 {
					t.Fatal("stacked profession discount", skilled)
				}
				f.Trades[name] = xp
			}
			if offer, block := f.quote(gear, p.Action, site.Kind, false); block != "" || !strings.Contains(offer, fmt.Sprintf("%dg", bill.Gold)) {
				t.Fatal("incorrect quote", offer, block)
			}
			f.commerce(p.Action + ":" + gear.ID)
			if f.Gold != 100-bill.Gold {
				t.Fatal("incorrect payment", f.Progress.Message)
			}
			if next, _ := f.gearPlan(f.Equipment[0], "upgrade", site.Kind); next.Gold != f.economy.Artifice.Upgrades[f.Equipment[0].Upgrade].Gold {
				t.Fatal("unearned upgrade discount")
			}
			f.warp(f.place("camp").point.add(point{0, 6}))
			if other, _ := f.gearPlan(gear, p.Action, site.Kind); other.Gold != regular.Gold {
				t.Fatal("remote discount")
			}
		}
	}
}
