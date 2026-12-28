package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFloodRunners(t *testing.T) {
	for _, craft := range []bool{true, false} {
		f := fresh(t)
		l := &f.studiesB.boots
		q := orderTrial(t, f, "flood_runners", l, &l.tradeOrder)
		start, end := f.place(l.Post), f.place(l.Extra[0])
		visit := func(s fieldSite) { t.Helper(); f.warp(s.point); f.visitWorkshop(s) }
		if _, ok := f.siteAction(end); ok {
			t.Fatal("early guide")
		}
		visit(start)
		f.kilnReply(trialReply(t, f, 0))
		if f.Marks[q.Event] != 0 || f.workshopCard().Question != l.Retry {
			t.Fatal("wrong track advanced")
		}
		f.kilnReply(trialReply(t, f, 1))
		visit(end)
		if c := f.workshopCard(); c == nil || len(c.Replies) != 0 {
			t.Fatal("no boots")
		}
		f.detourHost = ""
		if craft {
			f.setCount("riverhide", 1)
			f.setCount("silver", 1)
			f.setCount("honey", 1)
			f.warp(f.place(q.To).point)
			f.commerce("make:" + l.Recipe)
		} else {
			f.rollGear(l.pattern.Output, 1)
		}
		g := f.trailBoots()
		if g == nil || craft && !strings.HasPrefix(g.Name, l.pattern.Name) {
			t.Fatal("missing boots", f.Progress.Message)
		}
		visit(end)
		act := trialReply(t, f, 0)
		g.Locked = true
		f.kilnReply(act)
		if f.Marks[q.Event] != 1 {
			t.Fatal("lent locked boots")
		}
		g.Locked = false
		id := g.ID
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Marks[q.Event] != 2 || f.trailBoots() == nil || f.trailBoots().ID != id || f.runnerDest(l.Post) != "" {
			t.Fatal("loan or early crossing")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout")
		}
		visit(start)
		for _, s := range []fieldSite{end, start} {
			f.kilnReply(trialReply(t, f, 0))
			if !f.near(s) {
				t.Fatal("lost crossing", s.ID)
			}
			f.visitWorkshop(s)
		}
	}
}
func TestFounderRunners(t *testing.T) {
	if os.Getenv("KITHLANDS_RUNNERS") != "1" {
		t.Skip("set KITHLANDS_RUNNERS=1 for the earned boots route")
	}
	c := pilotFounder(t, "chain")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "boots.json")}
	c.collectNearby = true
	p.visit("camp")
	pilotLesson(c)
	p.visit("camp")
	p.recruit("mira")
	p.visit("camp")
	pilotToll(c, tollClerk)
	p.patrolQuests("letter")
	if c.v.Level < 5 {
		p.patrolQuests("watch")
	}
	p.visit("camp")
	p.checkpoint("Before Tess")
	pilotLeather(c)
	p.checkpoint("Before runners")
	p.turn("trade:learn:Mining")
	p.learnSecondary("Farming")
	f := c.f
	for range 4 {
		if f.tradeLevel("Leatherworking") >= 3 && f.count("riverhide") >= 1 {
			break
		}
		p.route("market", "buy:trout", "buy:sage", "bench", "make:guild_riverhide")
	}
	p.route("apiary", "silver")
	if f.count("silver") == 0 || f.count("honey") == 0 || f.tradeLevel("Leatherworking") < 3 {
		c.fail("missing silver or honey or training")
	}
	before := len(f.Equipment)
	p.route("bench", "make:project_leatherworking")
	if len(f.Equipment) != before+1 {
		c.fail("no runners")
	}
	g := f.Equipment[before]
	p.turn("equip:" + g.ID)
	p.checkpoint("Fitted runners")
	if c.f.Equipment[before].OwnerID != "alden" || !strings.HasPrefix(c.f.Equipment[before].Name, "Cobbler’s") {
		c.fail("lost boots")
	}
}
