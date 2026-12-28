package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDewOrder(t *testing.T) {
	for route := range 2 {
		f := fresh(t)
		l := &f.studiesB.dew
		q := orderTrial(t, f, "dew", l, &l.tradeOrder)
		wild, bed := f.place(l.Post), f.place(l.Extra[0])
		visit := func(s fieldSite) { t.Helper(); f.warp(s.point); f.visitWorkshop(s) }
		f.Gold = l.Price
		f.setCount(l.Stock, 1)
		f.setCount(l.Seed, 1)
		before := f.count("dewheart")
		visit(wild)
		wrong, right := trialReply(t, f, 0), trialReply(t, f, 1)
		f.kilnReply(wrong)
		if f.Marks[q.Event] != 0 || f.workshopCard().Question != l.Retry {
			t.Fatal("clear sap accepted")
		}
		if route == 1 {
			f.Refill[l.Node] = f.Elapsed + 10
			f.kilnReply(right)
			if f.Marks[q.Event] != 0 || f.workshopCard().Clue != l.Empty {
				t.Fatal("collected twice")
			}
			visit(bed)
			order := trialReply(t, f, 0)
			f.take(l.Stock, 1)
			f.kilnReply(order)
			if f.Gold != l.Price || f.count(l.Seed) != 1 {
				t.Fatal("stale order spent sap")
			}
			f.give(l.Stock, 1)
			f.kilnReply(order)
			f.kilnReply(order)
			if f.Gold != 0 || f.count(l.Stock) != 0 || f.count(l.Seed) != 0 {
				t.Fatal("wrong nursery charge")
			}
		} else {
			f.kilnReply(right)
			if f.Gold != l.Price || f.count(l.Stock) != 1 || f.count(l.Seed) != 1 {
				t.Fatal("charged wild route")
			}
		}
		f.recordHerbSample(l.Node)
		if f.Marks[q.Event] != 1 || f.count("dewheart") != before {
			t.Fatal("duplicate sample")
		}
		visit(bed)
		plant := trialReply(t, f, route)
		f.kilnReply(plant)
		f.kilnReply(plant)
		if f.Marks[q.Event] != 2 || f.dewCrop(q) != "" {
			t.Fatal("early harvest")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout")
		}
		item := l.Beds[route].Item
		n := f.count(item)
		visit(bed)
		pick := trialReply(t, f, 0)
		f.kilnReply(pick)
		f.kilnReply(pick)
		if f.count(item) != n+1 || f.dewCrop(q) != "" {
			t.Fatal("extra crop")
		}
		f.RestMinutes += 1440
		visit(bed)
		f.kilnReply(pick)
		if f.count(item) != n+1 {
			t.Fatal("stale harvest")
		}
		f.kilnReply(trialReply(t, f, 0))
		if f.count(item) != n+2 {
			t.Fatal("no crop after dawn")
		}
	}
}
func TestFounderDew(t *testing.T) {
	if os.Getenv("KITHLANDS_DEW") != "1" {
		t.Skip("set KITHLANDS_DEW=1 for fresh herbalism")
	}
	c := pilotFounder(t, "spring")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "dew.json")}
	c.collectNearby = true
	p.visit("camp")
	pilotLesson(c)
	p.visit("camp")
	p.recruit("brin")
	p.visit("camp")
	p.checkpoint("Before herb lesson")
	pilotHerbs(c)
	p.route("well", "fern", "moss", "moss_east", "distillery")
	before := c.f.count("dewheart")
	if before < 1 {
		c.fail("no Dewheart after survey")
	}
	id := p.project("Herbalism", false)
	p.turn("equip:" + id)
	p.checkpoint("Mothwing pendant")
	for _, g := range c.f.Equipment {
		if g.ID == id && g.OwnerID == "alden" && c.f.tradeLevel("Herbalism") >= 3 && c.f.count("dewheart") == before-1 {
			t.Logf("Herbalism XP %d", c.f.tradeXP("Herbalism"))
			return
		}
	}
	c.fail("missing pendant or training")
}
