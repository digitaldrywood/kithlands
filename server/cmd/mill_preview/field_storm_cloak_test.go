package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStormCloak(t *testing.T) {
	for route := range 2 {
		f := fresh(t)
		l := &f.studiesB.cloak
		q := orderTrial(t, f, "storm_cloak", l, &l.tradeOrder)
		site := f.place(l.Post)
		before := len(f.Equipment)
		f.setCount(l.Linen, 2)
		f.setCount("dewheart", 1)
		if route == 0 {
			f.warp(f.place(q.To).point)
			f.commerce("make:" + l.Recipe)
			if f.count("dewheart") != 0 {
				t.Fatal("missing herb charge", f.Progress.Message)
			}
		} else {
			f.warp(site.point)
			f.Gold = l.Price
			f.visitWorkshop(site)
			act := trialReply(t, f, 0)
			f.Gold--
			f.kilnReply(act)
			if f.Marks[q.Event] != 0 || f.count(l.Linen) != 2 {
				t.Fatal("paid with stale quote")
			}
			f.Gold++
			f.kilnReply(act)
			f.kilnReply(act)
			if f.Gold != 0 || f.count("dewheart") != 1 {
				t.Fatal("wrong commission")
			}
		}
		if f.Marks[q.Event] != 1 || f.count(l.Linen) != 0 || len(f.Equipment) != before+1 || !strings.HasPrefix(f.Equipment[before].Name, l.pattern.Name) {
			t.Fatal("missing cloak", f.Progress.Message)
		}
		f.warp(site.point)
		f.visitWorkshop(site)
		act := trialReply(t, f, route)
		f.RestMinutes += 180
		f.kilnReply(act)
		if f.Marks[q.Event] != 1 {
			t.Fatal("weather change committed a stale choice")
		}
		f.RestMinutes -= 180
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Marks[q.Event] != 2 || f.Marks["shelter:"+q.ID] != route+1 {
			t.Fatal("duplicate route")
		}
		f.warp(f.place(l.Routes[route].Site).point)
		if f.stormRest() != "" {
			t.Fatal("unpaid shelter")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout", f.Progress.Message)
		}
		for i, r := range l.Routes {
			f.warp(f.place(r.Site).point)
			if (f.restArea() == r.Name) != (i == route) {
				t.Fatal("wrong shelter", r.Name, f.restArea())
			}
		}
	}
}
func TestFounderStormCloak(t *testing.T) {
	if os.Getenv("KITHLANDS_TAILOR") != "1" {
		t.Skip("set KITHLANDS_TAILOR=1 for the fresh tailoring route")
	}
	c := pilotFounder(t, "cleave")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tailor.json")}
	c.collectNearby = true
	p.visit("camp")
	p.recruit("mira")
	p.visit("camp")
	if c.v.Level < 4 {
		p.patrolQuests("letter")
	}
	p.visit("camp")
	p.checkpoint("Before tailoring")
	pilotTailoring(c)
	p.route("mint", "well", "fern")
	f := c.f
	if f.count("dewheart") == 0 {
		c.fail("no dewheart")
	}
	for i := 0; i < 4 && (f.tradeLevel("Tailoring") < 3 || f.count("flaxlinen") < 2); i++ {
		p.route("market", "buy:flax", "buy:mint", "bench", "make:guild_flaxlinen")
	}
	if f.tradeLevel("Tailoring") < 3 || f.count("flaxlinen") < 2 {
		c.fail("could not train tailoring")
	}
	before := len(f.Equipment)
	p.route("bench", "make:guild_storm_cloak")
	if len(f.Equipment) != before+1 || f.count("dewheart") != 0 {
		c.fail("no storm cloak")
	}
	g := f.Equipment[before]
	if !strings.HasPrefix(g.Name, "Storm cloak") || f.proficiency(f.hero("alden"), g) == "" || f.proficiency(f.hero("mira"), g) != "" {
		c.fail("wrong cloak fit " + f.proficiency(f.hero("mira"), g))
	}
	p.route("market", "outfit:mira:mail:"+g.ID)
	if f.Equipment[before].PackID != "mira" {
		c.fail("delivery failed")
	}
	p.turn("equip:" + g.ID)
	p.checkpoint("Storm cloak for Mira")
	for _, item := range c.f.Equipment {
		if item.ID == g.ID && item.OwnerID == "mira" && item.Name == g.Name {
			return
		}
	}
	c.fail("Mira lost the fitted cloak after reload")
}
