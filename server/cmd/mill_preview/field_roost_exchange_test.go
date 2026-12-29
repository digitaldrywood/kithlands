package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRoostExchange(t *testing.T) {
	for rule := 1; rule <= 2; rule++ {
		t.Run(fmt.Sprint(rule), func(t *testing.T) {
			c := eliteFixture(t, "kest", "side_parcel", 9, true)
			c.f.openSchool()
			c.f.questItem("done:roost_martens", 1)
			c.f.questItem("done:lift_tariff", 1)
			c.f.questItem("lift_tariff", rule)
			c.f.questItem("side_parcel_book", 3-rule)
			pilotRoostExchange(c, rule, 3-rule, false)
		})
	}
}

func TestEarnedRoostExchange(t *testing.T) {
	src := os.Getenv("KITHLANDS_PARCEL_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh traders or KITHLANDS_PARCEL_SAVES to two consignment saves")
	}
	for rule := 1; rule <= 2; rule++ {
		t.Run(fmt.Sprint(rule), func(t *testing.T) {
			if src == "" {
				p := pilotConsignment(t, rule, rule)
				pilotRoostExchange(p.campaign, rule, rule, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("parcel%d.json", rule)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_parcel") || !f.done("lift_tariff") || f.done(exchangeQuest) || f.Marks["lift_tariff"] != rule {
				t.Fatal("expected a completed delivery under each lift tariff")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotRoostExchange(c, rule, rule, true)
		})
	}
}

func pilotRoostExchange(c *campaign, rule, plan int, earned bool) {
	c.t.Helper()
	const prefix = exchangeQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "parcel.json"), previous: c.f.Elapsed}
	c.turn("story:visit:kest:" + exchangeQuest)
	s := newHomelandPilot(c, "H05", "kest", prefix, "finch", false)
	v := func() exchangeView { return c.v.Side[exchangeQuest].(exchangeView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("exchange%d%t%s.json", plan, earned, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	reply := func(site string, k int) string {
		card := c.v.Council
		if c.f.detourHost != prefix+site || card == nil {
			card = s.open(site)
		}
		if k >= len(card.Replies) {
			c.fail("missing reply at " + site + " " + c.v.Message)
		}
		token := "reply:" + card.Replies[k].ID
		c.turn(token)
		return token
	}
	s.offer(exchangeQuest, 9)
	save("Finch")
	c.approachQuest("use:" + prefix + "rates")
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+"rates" {
		c.fail(fmt.Sprintf("wrong permit prompt %+v", c.v.Nearby))
	}
	if v().Signal != plan || v().Rule != rule {
		c.fail("lost Cloudbreak signals")
	}
	if !earned {
		reply("rates", 2-plan)
		if v().Step != 0 {
			c.fail("wrong wagon accepted")
		}
	}
	reply("rates", plan-1)
	reply("rates", plan-1)
	if v().Plan != plan || v().Crates != 6 {
		c.fail("wrong supplier")
	}
	c.turn("story:leave")
	c.turn("pin:" + exchangeQuest)
	walkToFerry(c)
	sites := []string{"malt", "felt", "roof"}
	bids := []int{2, 1, 2}
	legs := []string{"", "brine_down", "rowan_down"}
	pay, gift := "apple", "honey"
	back := "clinker_back"
	if plan == 2 {
		sites = []string{"wick", "oil", "fog"}
		bids = []int{1, 2, 0}
		legs = []string{"brine_down", "rowan_down", "clinker_down"}
		pay, gift = "sage", "redcap"
		back = "rime_back"
	}
	for i, id := range sites {
		if legs[i] != "" {
			c.visit(legs[i])
		}
		if s.row(exchangeQuest).Action != "use:"+prefix+id {
			c.fail("bad market directions " + id)
		}
		c.approachQuest("use:" + prefix + id)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+id {
			c.fail(fmt.Sprintf("wrong exchange prompt %s %+v", id, c.v.Nearby))
		}
		if i == 1 {
			save("Market")
			before := v()
			reply(id, plan-1)
			if v() != before {
				c.fail("spent eggs on impossible order")
			}
			p.checkpoint("Declined bid")
			if v() != before {
				c.fail("lost eggs on reload")
			}
		}
		stale := reply(id, bids[i])
		traded := c.f.Marks[prefix+id]
		c.turn(stale)
		if c.f.Marks[exchangeQuest] != 3+i || traded != bids[i]+1 || c.f.Marks[prefix+id] != traded {
			c.fail("missing or duplicate exchange " + id)
		}
	}
	c.visit(back)
	c.visit("camp")
	c.turn("story:visit:kest:" + exchangeQuest)
	if v().Crates != 0 || v().First != 3+plan || v().Second != 3 || v().Ready {
		c.fail("wrong order")
	}
	fare := 2
	if plan == 1 && rule == 1 {
		fare = 1
	}
	reply("rates", 0)
	if v().Step != 5 {
		c.fail("tariff bypassed")
	}
	reply("rates", fare)
	reply("stall", 0)
	if v().Ready {
		c.fail("early trade")
	}
	s.finish(exchangeQuest)
	c.turn("story:leave")
	p.checkpoint("Siv opens her booth")
	c.turn("story:visit:kest")
	if !v().Ready || !v().Done || v().Plan != plan {
		c.fail("booth closed after travel")
	}
	c.approachQuest("use:" + prefix + "stall")
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+"stall" {
		c.fail(fmt.Sprintf("wrong trade prompt %+v", c.v.Nearby))
	}
	act := "use:" + c.v.Nearby[0].ID
	if !earned {
		c.f.setCount(pay, 1)
		c.tick(act)
		if !v().Ready || c.f.count(pay) != 1 {
			c.fail("traded short basket")
		}
		c.f.setCount(pay, 4)
	}
	cost, n := c.f.count(pay), c.f.count(gift)
	save("Stall")
	c.tick(act)
	c.tick(act)
	p.checkpoint("Dawn trade")
	c.tick(act)
	if c.f.count(pay) != cost-2 || c.f.count(gift) != n+1 || v().Ready {
		c.fail(fmt.Sprintf("wrong daily trade %d %s for %s, %s", cost, pay, gift, c.v.Message))
	}
	if !earned {
		c.f.RestMinutes += 1440
		c.tick(act)
		if c.f.count(pay) != 0 || c.f.count(gift) != n+2 {
			c.fail("no new trade")
		}
	}
}
