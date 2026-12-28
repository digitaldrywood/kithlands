package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPilotPierRoute(t *testing.T) {
	if os.Getenv("KITHLANDS_PIER") != "1" {
		t.Skip("set KITHLANDS_PIER=1 for the fresh founder route")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	c.visit("camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pier.json"), bonds: 1}
	p.checkpoint("First supplies")
	c.collectNearby = true
	for _, id := range []string{"rook", "mira"} {
		p.visit("camp")
		p.recruit(id)
	}
	p.orders()
	p.route("market", "buy:mint", "millrace")
	p.vale()
	p.visit("camp")
	pilotPier(c)
	p.checkpoint("Second pier")
	if c.f.pierContract() == nil || !c.f.done(c.f.secondToll.pier.Run.ID) {
		c.fail("lost supplier")
	}
}

func pilotPier(c *campaign) {
	c.t.Helper()
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	choose := func(site, suffix string) {
		c.t.Helper()
		c.visit(site)
		card := c.v.Council
		if card == nil {
			c.fail("missing dialogue at " + site)
		}
		i := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, suffix) })
		if i < 0 {
			c.fail("missing choice " + site + " " + suffix)
		}
		c.turn("reply:" + card.Replies[i].ID)
	}
	for _, j := range c.f.secondToll.pier.Jobs {
		c.acceptQuest(j.Quest.ID)
		choose(j.Source, ":fetch")
		choose(j.Post, ":right")
		c.visit(j.Quest.NPC)
		c.claim(j.Quest.ID)
		if j.Voucher != "" {
			choose(j.Post, ":redeem")
		}
	}
	p := &c.f.secondToll.pier
	c.acceptQuest(p.Run.ID)
	choose(p.Desk, ":bill:"+p.Jobs[1].Quest.ID)
	choose(p.Stall, ":unload")
	c.visit(p.Run.NPC)
	c.claim(p.Run.ID)
	before := c.f.count(p.Jobs[1].Goods[0].ID)
	choose(p.Stall, "")
	if c.f.count(p.Jobs[1].Goods[0].ID) != before+1 {
		c.fail("no new bandage")
	}
	c.visit("camp")
	c.t.Logf("Pier workers · %.1fs, XP %d to %d, %d fights", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}
