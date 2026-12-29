package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotRoost(c *campaign) {
	c.t.Helper()
	if c.f.errandID() != "kest" || c.f.activeLevel() < 3 {
		c.fail("expected a level three or higher visit to the High Pines")
	}
	pilotRoostRoute(c, false)
}

func pilotRoostRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B05", "kest", "roost_", "ledger", early)
	job := c.f.hero("kest").ClassID
	p.offer("roost_stones", 1)
	baskets := []string{"oats", "wool", "fish"}
	if job == "frost" || job == "anchor" {
		slices.Reverse(baskets)
	}
	for _, site := range baskets {
		card := p.open(site)
		_, manifest, ok := strings.Cut(card.Clue, "Declared goods ")
		var load, tare int
		if n, _ := fmt.Sscanf(manifest, "%d lb · empty basket %d lb", &load, &tare); !ok || n != 2 {
			c.fail("illegible manifest " + card.Clue)
		}
		label := fmt.Sprintf("Set the slider to %d lb", load+tare)
		i := slices.IndexFunc(card.Replies, func(r answer) bool { return r.Label == label })
		if i < 0 {
			c.fail("missing balance mark for " + site)
		}
		c.turn("reply:" + card.Replies[i].ID)
	}
	if c.v.Roost == nil || c.v.Roost.Weighed != 7 {
		c.fail("three baskets not recorded")
	}
	heavy := ""
	for _, line := range strings.Split(p.row("roost_stones").Description, "\n") {
		var site string
		var declared, actual int
		if n, _ := fmt.Sscanf(line, "%s · manifest %d lb · scale %d lb", &site, &declared, &actual); n == 3 && actual > declared {
			if heavy != "" {
				c.fail("two baskets overweight")
			}
			heavy = strings.ToLower(site)
		}
	}
	comparison := p.open(baskets[len(baskets)-1])
	pick := slices.IndexFunc(comparison.Replies, func(r answer) bool { return strings.EqualFold(r.Label, heavy) })
	if pick < 0 || !strings.Contains(comparison.Clue, "manifest") {
		c.fail("missing scale comparison")
	}
	c.turn("reply:" + comparison.Replies[pick].ID)
	if heavy == "" || p.row("roost_stones").Action != "use:roost_"+heavy {
		c.fail("ledger and recorded weights disagree")
	}
	p.say(heavy, 0)
	if c.v.Roost.Opened != "roost_"+heavy {
		c.fail("wrong freight seal broken")
	}
	p.finish("roost_stones")
	p.offer("roost_hookprint", 2)
	if job == "anchor" || p.row("roost_hookprint").Action == "use:roost_glass" {
		p.say("glass", 1)
	} else {
		p.say("wheel", 0)
	}
	if !c.v.Roost.Spotted || c.v.Roost.Imprint {
		c.fail("hook sighting missing or skipped wax")
	}
	p.say("wheel", 1)
	p.say("hook", 0)
	if !c.v.Roost.Imprint {
		c.fail("lost wax on the switchback")
	}
	p.finish("roost_hookprint")
	p.offer("roost_martens", 3)
	p.say("fish", 0)
	p.say("decoy", 0)
	for i := range 2 {
		v := c.v.Roost
		if v == nil || !v.Hung || v.Seconds <= 0 || v.Side == "" {
			c.fail("marten did not approach")
		}
		action := "use:roost_" + v.Side
		if p.row("roost_martens").Action != action {
			c.fail("clapper pointer disagrees with the approach")
		}
		c.approachQuest(action)
		c.turn(action)
		if c.v.Roost.Driven != i+1 {
			c.fail("could not drive off the " + v.Side + " marten")
		}
	}
	if c.v.Roost.Side != "" || c.v.Roost.Latched || c.v.Roost.Reopened {
		c.fail("market opened before fitting latch")
	}
	p.say("fish", 1)
	p.finish("roost_martens")
	if !c.v.Roost.Latched || !c.v.Roost.Reopened || c.v.QuestHosts["roost_ledger"] != "" {
		c.fail("fish stall remains closed")
	}
}

func TestRoostEarly(t *testing.T) {
	for _, job := range []string{"chain", "frost", "bloom", "anchor"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "highpines.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:kest:" + job + ":Lark")
			checkFounderInventory(t, c.v)
			if f.hero("kest").ClassID != job || c.v.Level != 1 || f.soloID() != "kest" {
				c.fail("wrong Kest starting state")
			}
			pilotRoostRoute(c, true)
			if c.v.Visiting == "kest" {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin("kest") {
				p := pilgrimage{campaign: c, path: path}
				p.recruit("kest")
			}
			c.visit("camp")
			if !c.f.completedOrigin("kest") || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early market and origin run")
			}
			c.report("High Pines market · " + job)
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Cliff Market")
			if job == "anchor" {
				pilotIronbound(c)
			}
			pilotToll(c, tollClerk)
			p.patrolQuests("letter")
			p.patrolQuests("watch")
			if c.v.Level < 5 {
				p.route("market", "buy:mint", "buy:brook")
				p.acceptQuest("soup")
				p.visit("hearth")
				p.learnSecondary("Cooking")
				p.route("make:broth", "warden", "quest:soup")
			}
			p.visit("camp")
			p.checkpoint("Before boot repair")
			pilotLeather(c)
			p.visit("camp")
			p.checkpoint("After boot repair")
			c.report("Leatherworking · " + job)
		})
	}
}
