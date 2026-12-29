package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOven(t *testing.T) {
	for rule := 1; rule <= 2; rule++ {
		t.Run(fmt.Sprint(rule), func(t *testing.T) {
			c := eliteFixture(t, "brin", "side_freight", 9, true)
			c.f.openSchool()
			c.f.questItem("done:plumb_brace", 1)
			c.f.questItem("done:quorum_vote", 1)
			c.f.questItem("quorum_rule", rule)
			pilotOven(c, rule, 3-rule, false)
		})
	}
}

func TestEarnedOven(t *testing.T) {
	src := os.Getenv("KITHLANDS_OVEN_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh cooks or KITHLANDS_OVEN_SAVES to two first cart saves")
	}
	for rule := 1; rule <= 2; rule++ {
		t.Run(fmt.Sprint(rule), func(t *testing.T) {
			if src == "" {
				p := pilotFirstCart(t, rule)
				pilotOven(p.campaign, rule, rule, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("oven%d.json", rule)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_freight") || !f.done("quorum_vote") || f.done(ovenQuest) || f.Marks["quorum_rule"] != rule {
				t.Fatal("expected a completed delivery under each voting rule")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotOven(c, rule, rule, true)
		})
	}
}

func pilotOven(c *campaign, rule, plan int, earned bool) {
	c.t.Helper()
	const prefix = ovenQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "oven.json"), previous: c.f.Elapsed}
	c.turn("story:visit:brin:" + ovenQuest)
	s := newHomelandPilot(c, "H04", "brin", prefix, "oma", false)
	v := func() ovenView { return c.v.Side[ovenQuest].(ovenView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("oven%d%t%s.json", plan, earned, label))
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
	s.offer(ovenQuest, 9)
	save("Oma")
	if !earned {
		reply("tally", rule-1)
		if v().Step != 0 {
			c.fail("vote bypassed")
		}
	}
	token := reply("tally", 2-rule)
	c.turn(token)
	if v().Step != 1 || v().Rule != rule {
		c.fail("wrong or duplicate vote")
	}
	reply("tally", plan-1)
	if v().Plan != plan || v().Built {
		c.fail("bad charter")
	}
	c.turn("story:leave")
	c.turn("pin:" + ovenQuest)
	walkToFerry(c)
	c.visit("brine_down")
	sites := []string{"cooper", "stump", "steam", "jig"}
	rack, item, n := "cart", "cider_rings", 2
	trays := []int{2, 0, 1, 1, 2, 0}
	if plan == 2 {
		c.visit("rowan_down")
		sites = []string{"sweep", "stack", "lintel", "draft"}
		rack, item, n = "hearth", "squash_cakes", 1
		trays = []int{2, 2, 0, 0, 1, 1}
	}
	for i, id := range sites {
		if s.row(ovenQuest).Action != "use:"+prefix+id {
			c.fail("lost route to " + id)
		}
		s.say(id, i%2)
		if i == 1 {
			p.checkpoint("Halfway to the oven")
		}
	}
	if plan == 1 {
		c.visit("rowan_back")
	} else {
		c.visit("clinker_back")
	}
	c.visit("camp")
	c.turn("story:visit:brin:" + ovenQuest)
	q := newHomelandPilot(c, "H04", "brin", "quorum_", "board", false)
	if plan == 1 {
		q.say("near", 0)
	}
	reply(rack, plan-1)
	if v().Ready || !v().Built || v().Capacity != plan*2+2 {
		c.fail("premature food")
	}
	if !earned {
		reply(rack, 2)
		reply(rack, 1)
		if plan == 2 {
			reply(rack, 1)
		}
		if v().Batches != 0 || v().Load != 0 || v().Waiting != [3]int{2, 2, 2} {
			c.fail("lost pans during retry")
		}
	}
	for i, k := range trays {
		stale := reply(rack, k)
		before := v()
		c.turn(stale)
		if before != v() {
			c.fail("repeat tray")
		}
		if i == 2 {
			p.checkpoint("Oven layout")
			if v() != before {
				c.fail("lost batch")
			}
			save("Load")
		}
	}
	if v().Ready || v().Batches != 3 || v().Waiting != [3]int{} {
		c.fail("layout incomplete")
	}
	if plan == 1 {
		q.say("far", 0)
	}
	s.finish(ovenQuest)
	c.turn("story:leave")
	p.checkpoint("Both cooks ate")
	c.turn("story:visit:brin")
	if !v().Done || !v().Ready || v().Plan != plan {
		c.fail("lost kitchen")
	}
	if plan == 1 {
		q.say("near", 0)
	}
	action := "use:" + prefix + rack
	c.approachQuest(action)
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+rack {
		c.fail(fmt.Sprintf("wrong meal prompt at %s: %+v", rack, c.v.Nearby))
	}
	action = "use:" + c.v.Nearby[0].ID
	save("Kitchen")
	before := c.f.count(item)
	c.tick(action)
	c.tick(action)
	p.checkpoint("Ordered meal")
	c.tick(action)
	if c.f.count(item) != before+n || v().Ready {
		c.fail("duplicate or missing food")
	}
	if !earned {
		c.f.RestMinutes += 1440
		c.tick(action)
		if c.f.count(item) != before+2*n {
			c.fail("no new food")
		}
	}
}
