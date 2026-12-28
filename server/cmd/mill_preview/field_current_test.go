package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCurrentOrder(t *testing.T) {
	for route := range 2 {
		f := fresh(t)
		l := &f.studiesB.current
		q := orderTrial(t, f, "current", l, &l.tradeOrder)
		bank := f.fishingLesson.Banks[route]
		cast := func(id string, fail bool) {
			t.Helper()
			f.warp(f.place(id).point)
			f.hook(id)
			for range 10 {
				r, ok := f.Lines[id]
				if !ok {
					return
				}
				action := "a"
				w := f.economy.Husbandry.Waters[id]
				if !fail && r.Step < len(w.Pulls) && r.Tension+w.Pulls[(r.Step+r.Offset)%len(w.Pulls)] >= 4 {
					action = "b"
				}
				f.drawLine(id, r.Turn, action)
			}
			t.Fatal("still fishing")
		}
		cast(bank, true)
		if f.Marks["water:"+q.ID] != 0 {
			t.Fatal("failed line counted")
		}
		first, second := bank, l.Jetty
		if route == 1 {
			first, second = second, first
		}
		cast(first, false)
		cast(first, false)
		if f.Marks[q.Event] != 0 || f.Marks["water:"+q.ID] != f.currentWater(first) {
			t.Fatal("duplicate current")
		}
		cast(second, false)
		if f.Marks[q.Event] != 1 {
			t.Fatal("lost first current")
		}
		post := f.place(l.Post)
		if route == 1 {
			post = f.place(l.Extra[0])
		}
		item := l.Choices[route].Item
		f.setCount(item, 1)
		f.warp(post.point)
		f.visitWorkshop(post)
		act := trialReply(t, f, 0)
		f.take(item, 1)
		f.kilnReply(act)
		if f.Marks[q.Event] != 1 {
			t.Fatal("missing delivery accepted")
		}
		f.give(item, 1)
		f.kilnReply(act)
		f.kilnReply(act)
		if f.count(item) != 0 || f.Marks[q.Event] != 2 {
			t.Fatal("duplicate charge")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout")
		}
		bonus := l.Choices[route].Bonus
		n := f.count(bonus)
		cast(bank, true)
		if f.count(bonus) != n {
			t.Fatal("failed landing paid")
		}
		cast(bank, false)
		cast(l.Jetty, false)
		if f.count(bonus) != n+1 {
			t.Fatal("wrong daily grant")
		}
	}
}
func TestFounderCurrent(t *testing.T) {
	if os.Getenv("KITHLANDS_CURRENT") != "1" {
		t.Skip("set KITHLANDS_CURRENT=1 for earned Pike scales")
	}
	c := pilotFounder(t, "chain")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "current.json")}
	c.collectNearby = true
	pilotLesson(c)
	p.visit("camp")
	p.recruit("mira")
	p.visit("camp")
	p.checkpoint("Before fish lesson")
	pilotFishing(c)
	p.turn("trade:learn:Leatherworking")
	for _, site := range []string{"crossing", "jetty"} {
		c.visit(site)
		for range 10 {
			cmd := troutPull(c.v, site)
			if cmd == "" {
				break
			}
			if site == "crossing" {
				for _, card := range c.v.Angling {
					if card.ID == site && card.Second == "Release" {
						cmd = card.Command + "b"
						break
					}
				}
			}
			c.turn(cmd)
		}
	}
	if c.f.count("riverpearl") == 0 || c.f.count("pike") == 0 {
		c.fail("no pearl or pike")
	}
	p.route("market", "buy:sage", "bench", "make:guild_riverhide")
	id := p.project("Fishing", false)
	p.turn("equip:" + id)
	p.checkpoint("TR10 Pike scales equipped")
	for _, g := range c.f.Equipment {
		if g.ID == id && g.OwnerID == "alden" && c.f.tradeLevel("Fishing") >= 3 {
			t.Logf("Fishing XP %d", c.f.tradeXP("Fishing"))
			return
		}
	}
	c.fail("missing scales or training")
}
