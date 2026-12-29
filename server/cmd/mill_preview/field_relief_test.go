package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReliefJourney(t *testing.T) {
	if os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh Saffron work shifts")
	}
	for i, name := range []string{"founder", "recruit"} {
		t.Run(name, func(t *testing.T) {
			var p *pilgrimage
			if i == 0 {
				p = sideFounder(t, "sol", "oath", pilotAssayRoute)
				pilotSalt(p.campaign)
				returnFromVale(p, "alden", "rook", "sol:wage_hours")
			} else {
				c := pilotFounder(t, "chain")
				c.collectNearby = true
				p = &pilgrimage{campaign: c, prepared: true, path: filepath.Join(t.TempDir(), "relief.json")}
				p.visit("camp")
				p.recruit("sol")
				p.visit("camp")
				p.turn("story:visit:sol")
				pilotAssay(c)
				p.turn("story:leave")
				pilotSalt(c)
				p.turn("story:leave")
				p.visit("camp")
				p.recruit("mira")
				p.orders()
				p.visit("camp")
				p.route("market", "buy:mint", "buy:flax", "millrace")
				p.vale()
				p.visit("camp")
				pilotToll(c, tollCrew)
				p.turn("story:visit:sol:wage_hours")
			}
			pilotWage(p.campaign, i+1)
			pilotLadle(p.campaign)
			returnFromCourt(p, "The public table")
			paydayTrip(p.campaign, i+1, 1+i*2, false)
			p.turn("story:leave")
			p.checkpoint("Tav’s wage posted")
			if p.v.Level < 9 {
				p.patrolQuests("")
				p.visit("camp")
			}
			if p.v.Level < 9 {
				p.fail("not ready for the relief")
			}
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp", "sun_road", "sun_camp")
			p.checkpoint("Saffron Quay")
			t.Logf("RELIEF %s L%d %d XP %.1fs", name, p.v.Level, p.f.Progress.XP, p.f.Elapsed)
			pilotRelief(p, i+1)
		})
	}
}

func pilotRelief(p *pilgrimage, route int) {
	c := p.campaign
	d := &c.f.secondToll.pier.rota
	q := d.Quest
	clock := c.f.Elapsed
	c.acceptQuest(q.ID)
	mintGuide(p, q.ID, d.Site, true)
	c.visit(d.Site)
	say := func(action string) {
		c.t.Helper()
		card := c.v.Council
		if card == nil {
			c.fail("missing quay board")
		}
		for _, r := range card.Replies {
			if strings.HasSuffix(r.ID, ":"+action) {
				old := c.f.quayShift()
				c.turn("reply:" + r.ID)
				current := c.f.quayShift()
				c.turn("reply:" + r.ID)
				if old == current || current != c.f.quayShift() {
					c.fail("stale rota")
				}
				return
			}
		}
		c.fail("no such shift task " + action)
	}
	say("break")
	say("prep")
	say("prep")
	if c.f.quayShift().late() != 1 || c.v.Council.Question != d.Missed[0] || c.f.progress(q) != 0 {
		c.fail("missed first boat")
	}
	say("retry")
	premium := c.f.Marks["side_payday:premium"]
	plan := []string{"pfbpfbf", "ppfbpfb", "pfbpfpf"}[premium-1]
	for i, ch := range plan {
		if i == 3 {
			p.checkpoint("Third bell")
			c.visit(d.Site)
		}
		switch ch {
		case 'p':
			say("prep")
		case 'f':
			say("finish")
		case 'b':
			say("break")
		}
	}
	if c.f.progress(q) != 1 || c.f.Marks[rotaBell] != 7 || c.f.Marks[rotaBreaks] != 2 || c.v.Council == nil || c.v.Council.Clue != d.Done {
		c.fail("unfinished shift")
	}
	c.visit(q.NPC)
	xp := c.f.Progress.XP
	stock := map[string]int{}
	b := d.Branches[route-1]
	for _, id := range b.Gift {
		stock[id] = c.f.count(id)
	}
	c.claim(q.ID)
	p.checkpoint("Clocked out")
	if c.f.Progress.XP != xp+q.XP || !c.f.done(q.ID) || c.f.questAction("quest:"+q.ID) {
		c.fail("incorrect shift credit")
	}
	for id, n := range stock {
		if c.f.count(id) != n+1 {
			c.fail("wrong shift gift " + id)
		}
	}
	c.visit(d.Site)
	if c.v.Council == nil || c.v.Council.Quest != c.f.wageBranch().Name || len(c.v.Council.Replies) == 0 {
		c.fail("stall closed")
	}
	action := "reply:" + c.v.Council.Replies[0].ID
	gold := c.f.Gold
	n := c.f.count("mill_soup")
	before := 0
	for _, g := range c.f.Equipment {
		before += g.Upgrade
	}
	c.turn(action)
	c.visit(d.Site)
	c.turn(action)
	if route == 1 {
		if c.f.count("mill_soup") != n+1 || c.f.Gold != gold-c.f.wage.Price {
			c.fail("soup price or duplicate")
		}
	} else {
		after := 0
		for _, g := range c.f.Equipment {
			after += g.Upgrade
		}
		if after != before+1 || c.f.Gold >= gold {
			c.fail("could not reinforce gear")
		}
	}
	p.checkpoint("Quay service")
	c.t.Logf("QUAY service=%d premium=%d L%d %.1fs %d XP spent %d gold", route, premium, c.v.Level, c.f.Elapsed-clock, q.XP, gold-c.f.Gold)
	p.route("sun_back", "camp", "story:visit:sol", "side_payday_board")
	if !strings.Contains(c.f.Progress.Message, b.News) {
		c.fail("missing wage board news")
	}
	c.turn("story:leave")
}
func TestQuayRelief(t *testing.T) {
	for i := range 3 {
		t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			route := 1 + i%2
			f := contractParty(t, "sol")
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.Gold = 20
			f.warp(f.place("pass_factor").point)
			f.questItem("done:wage_table", 1)
			f.questItem("wage_service", route)
			if len(f.appendRota(nil)) != 0 {
				t.Fatal("premature shift")
			}
			f.questItem("done:side_payday", 1)
			f.questItem("side_payday:premium", i+1)
			f = reloadOrders(t, f)
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, low: 100}
			pilotRelief(&pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "quay.json")}, route)
		})
	}
}
