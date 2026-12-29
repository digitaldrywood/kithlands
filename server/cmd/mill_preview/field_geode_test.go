package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGeode(t *testing.T) {
	for _, deep := range []bool{false, true} {
		f := fresh(t)
		l := &f.studiesB.geode
		q := orderTrial(t, f, "geode", l, &l.tradeOrder)
		f.Refill["crystal"], f.Refill["mill_iron"] = 1e5, 1e5
		site, source, bonus := f.place(l.Post), "mill_iron", "wedge"
		if deep {
			site, source, bonus = f.place(l.Extra[0]), "crystal", "riftglass"
		}
		f.warp(site.point)
		f.visitWorkshop(site)
		if deep {
			var bat foeState
			bat.ID, bat.HP = l.Guard, 10
			f.Foes = []foeState{bat}
			if c := f.workshopCard(); c == nil || len(c.Replies) != 0 || c.Question != l.Blocked {
				t.Fatal("missing guard warning")
			}
			f.Foes = nil
		} else {
			f.setCount("iron", 2)
			act := trialReply(t, f, 0)
			f.take("iron", 1)
			f.kilnReply(act)
			if f.Marks[q.Event] != 0 {
				t.Fatal("stale braces")
			}
			f.setCount("iron", 2)
		}
		act := trialReply(t, f, 0)
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Marks[q.Event] != 1 || f.count(l.Stone) != 1 || !deep && f.count("iron") != 0 {
			t.Fatal("wrong crystal delivery")
		}
		if f.Progress.Message != fmt.Sprintf(l.Ink, l.Price) || f.detourHost != site.ID {
			t.Fatal("missing ink directions", f.Progress.Message)
		}
		f.Gold = l.Price
		act = trialReply(t, f, 0)
		f.kilnReply(act)
		f.kilnReply(act)
		if f.count("ironink") != 1 || f.Gold != 0 || f.Progress.Message != l.Find || f.detourHost != "" {
			t.Fatal("bad ink quote")
		}
		f.warp(f.place(q.To).point)
		f.setCount(l.Amber, 1)
		f.commerce("make:" + l.Recipe)
		if f.Marks[q.Event] != 2 || f.count(l.Amber) != 0 {
			t.Fatal("missing rubbing", f.Progress.Message)
		}
		f.warp(f.place(q.NPC).point)
		before := f.count(bonus)
		f.recordSurveyCut(source)
		if f.count(bonus) != before || !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("wrong shipment")
		}
		f.recordSurveyCut(source)
		f.recordSurveyCut(source)
		if f.count(bonus) != before+1 {
			t.Fatal("duplicate crew grant")
		}
		f.RestMinutes += 1440
		f.recordSurveyCut(source)
		if f.count(bonus) != before+2 {
			t.Fatal("lost crew grant")
		}
	}
}
func TestFounderGeode(t *testing.T) {
	if os.Getenv("KITHLANDS_GEODE") != "1" {
		t.Skip("set KITHLANDS_GEODE=1 for the earned guard")
	}
	c := pilotFounder(t, "cleave")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "geode.json")}
	c.collectNearby = true
	p.visit("camp")
	pilotLesson(c)
	p.visit("camp")
	p.recruit("mira")
	p.visit("camp")
	p.turn("trade:learn:Enchanting")
	pilotMining(c)
	p.checkpoint("Before guard survey")
	p.route("ridge_iron", "barrow", "silver", "crystal", "iron", "market", "buy:sage", "bench", "make:guild_ironink", "smith")
	id := p.project("Mining", false)
	p.turn("equip:" + id)
	p.checkpoint("Fitted Geode guard")
	for _, g := range c.f.Equipment {
		if g.ID == id && g.OwnerID == "alden" && c.f.tradeLevel("Mining") >= 3 && c.f.completedProject(c.f.economy.Projects["Mining"]) {
			t.Logf("Mining XP %d", c.f.tradeXP("Mining"))
			return
		}
	}
	c.fail("missing guard")
}
