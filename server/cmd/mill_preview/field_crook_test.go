package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCrookOrder(t *testing.T) {
	for route := range 2 {
		f := fresh(t)
		l := &f.studiesB.crook
		q := orderTrial(t, f, "crook", l, &l.tradeOrder)
		visit := func(id string) { t.Helper(); s := f.place(id); f.warp(s.point); f.visitWorkshop(s) }
		visit(l.Post)
		f.kilnReply(trialReply(t, f, 1-route))
		visit(l.Extra[1-route])
		old := trialReply(t, f, 0)
		f.kilnReply(trialReply(t, f, 1))
		visit(l.Extra[route])
		f.kilnReply(old)
		if f.Marks[q.Event] != 0 {
			t.Fatal("used the abandoned track")
		}
		pick := trialReply(t, f, 0)
		f.kilnReply(pick)
		f.kilnReply(pick)
		chosen := l.Choices[route]
		other := l.Choices[1-route]
		if f.Marks[q.Event] != 1 || f.count(chosen.Grant) != 1 || f.count(other.Grant) != 0 {
			t.Fatal("timber charged twice")
		}
		f.setCount(other.Grant, 1)
		f.warp(f.place(q.To).point)
		f.commerce("make:" + l.Recipe)
		if f.Marks[q.Event] != 2 || f.count(chosen.Grant) != 0 || f.count(other.Grant) != 0 {
			t.Fatal("missing crook", f.Progress.Message)
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payment")
		}
		before := f.count(chosen.Bonus)
		f.crookBonus(other.At)
		if f.count(chosen.Bonus) != before {
			t.Fatal("other woodlot paid")
		}
		f.crookBonus(chosen.At)
		f.crookBonus(chosen.At)
		if f.count(chosen.Bonus) != before+1 {
			t.Fatal("missing daily grant")
		}
	}
}
func TestFounderCrook(t *testing.T) {
	if os.Getenv("KITHLANDS_CROOK") != "1" {
		t.Skip("set KITHLANDS_CROOK=1 for the earned crook")
	}
	c := pilotFounder(t, "spring")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "crook.json")}
	c.collectNearby = true
	pilotLesson(c)
	p.visit("camp")
	p.recruit("brin")
	p.visit("camp")
	p.checkpoint("Before logging")
	pilotLogging(c)
	f := c.f
	for _, id := range []string{"moss_east", "apple", "redcap", "moss"} {
		if f.Refill[id] <= f.Elapsed {
			p.visit(id)
		}
	}
	if f.count("deadfall") < 2 || f.count("heartwood") == 0 {
		c.fail("missing wood")
	}
	p.route("bench", "make:split_plank")
	id := p.project("Logging", false)
	p.turn("equip:" + id)
	p.checkpoint("TR09 Pilgrim crook equipped")
	for _, g := range c.f.Equipment {
		if g.ID == id && g.OwnerID == "alden" && c.f.tradeLevel("Logging") >= 3 {
			t.Logf("Logging XP %d", c.f.tradeXP("Logging"))
			return
		}
	}
	c.fail("missing crook or training")
}
