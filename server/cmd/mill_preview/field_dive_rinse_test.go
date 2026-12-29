package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestRinsePump(t *testing.T) {
	f := marchingTrio(t)
	f.ExplicitOffers = true
	f.openSchool()
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.dive
	q := d.Jobs[3].Quest
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem("done:"+saltBell, 1)
	f.questItem("accepted:"+q.ID, 1)
	stop := d.Stops[1]
	f.warp(f.place(stop).point)
	use(t, f, stop)
	card := f.tollCard()
	if card == nil || len(card.Replies) != 1 || card.Clue != d.Pump {
		t.Fatal("expected ordinary pump", card)
	}
	stale := "reply:toll:" + stop + ":rinse:high_water_alden"
	f.reply(stale)
	if f.Marks[diveRinse] != 0 {
		t.Fatal("unearned protection")
	}
	f.questItem("done:dyers_daughter_mira", 1)
	if c := f.tollCard(); c == nil || !strings.Contains(c.Clue, f.hero("mira").Name) || len(c.Replies) != 1 {
		t.Fatal("no companion hint", c)
	}
	f.questItem("done:high_water_alden", 1)
	i := 2
	pulse(f, fieldCommand{Leader: &i})
	use(t, f, stop)
	f.reply(stale)
	if f.Marks[diveRinse] != 0 {
		t.Fatal("former leader changed setting")
	}
	card = f.tollCard()
	if card == nil || len(card.Replies) != 2 || !strings.HasSuffix(card.Replies[1].ID, "dyers_daughter_mira") {
		t.Fatal(card)
	}
	f.reply("reply:" + card.Replies[1].ID)
	if f.Marks[diveRinse] != 1 || f.Marks[diveAir] != 2 {
		t.Fatal("companion did not set rinse")
	}
	f = reloadOrders(t, f)
	use(t, f, stop)
	card = f.tollCard()
	if card == nil || card.Clue != d.Rinse.Active {
		t.Fatal("missing refill warning", card)
	}
	f.reply("reply:" + card.Replies[0].ID)
	if f.Marks[diveRinse] != 0 || f.Marks[diveAir] != f.diveCapacity() {
		t.Fatal("recharged with protection")
	}
}

func TestEarnedRinse(t *testing.T) {
	path := os.Getenv("KITHLANDS_RINSE_REPLAY")
	if path == "" {
		t.Skip("requires the court pump with three trained leaders before living ink")
	}
	for lead, name := range []string{"high_water_alden", "winter_hives_kest", "dyers_daughter_mira", "full"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, path, name)
			c := p.campaign
			d := p.f.secondToll.dive
			j := d.Jobs[3]
			stop := d.Stops[1]
			s := j.Steps[0]
			start := p.f.Elapsed
			protected := name != "full"
			if protected {
				p.input(fieldCommand{Leader: &lead})
				p.visit(stop)
				card := p.v.Council
				if card == nil || card.Clue != fmt.Sprintf(d.Rinse.Offer, p.f.diveCapacity(), s.Cost) {
					t.Fatal("missing tradeoff", card)
				}
				save("pump")
				replyPier(c, stop, ":rinse:"+name)
				if p.f.Marks[diveAir] != s.Cost || p.f.Marks[diveRinse] != 1 {
					t.Fatal("wrong pressure")
				}
				tank := 0
				p.input(fieldCommand{Leader: &tank})
			} else {
				pierChoice(c, stop, ":air")
			}
			p.input(fieldCommand{Formation: "wedge"})
			p.roadOrders("preset")
			p.checkpoint("Pump")
			if p.f.Leader != 0 {
				t.Fatal("lost control of tank")
			}
			i, e := p.f.liveFoe(s.Enemy)
			if e == nil {
				t.Fatal("missing ink")
			}
			p.input(fieldCommand{Go: true, point: e.point})
			for range 200 {
				if liveBlast(e) {
					break
				}
				p.tick("")
			}
			if !liveBlast(e) {
				c.fail("no ink warning")
			}
			opener := p.f.currentPatrol(i).Opener
			if (opener.CrowdDrain == 0) != protected || (e.Radius == d.Rinse.Radius) != protected || p.f.world.Patrols[i].Opener.CrowdDrain == 0 {
				t.Fatal("wrong cloud", opener, e.Radius)
			}
			save("cloud")
			before, radius := p.f.Mana, e.Radius
			mark := point{e.AOEX, e.AOEZ}
			p.input(fieldCommand{Go: true, point: mark})
			for _, hero := range p.f.Lineup[1:] {
				p.input(fieldCommand{Order: &fieldOrder{Hero: hero, Mode: "guard", point: mark}})
			}
			for liveBlast(e) {
				p.tick("")
			}
			t.Logf("air %d radius %.2fm mana %v → %v", p.f.Marks[diveAir], radius, before, p.f.Mana)
			if (before[0]-p.f.Mana[0] > 30) == protected {
				t.Fatal("unexpected tank mana after stacked splash", p.f.Mana)
			}
			p.input(fieldCommand{Order: &fieldOrder{Mode: "rally"}})
			p.visit(s.Site)
			if p.f.Marks[diveRinse] != 0 || p.f.Marks["cleared:"+s.Enemy] == 0 || p.f.diveStep(j, 0).Task != d.Rinse.Clear {
				c.fail("lost kill")
			}
			pierChoice(c, s.Site, fmt.Sprintf(":0:%d", s.Correct))
			dest, _ := p.f.diveDestination(j.Steps[1])
			if protected && (p.f.Marks[diveAir] != 0 || dest == s.Site) {
				c.fail("no refill needed")
			}
			if dest != s.Site {
				pierChoice(c, dest, ":air")
			}
			for n := 1; n < 3; n++ {
				a := j.Steps[n]
				pierChoice(c, a.Site, fmt.Sprintf(":%d:%d", n, a.Correct))
			}
			p.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			if p.wipes != 0 || !p.f.done(j.Quest.ID) {
				c.fail("lost receipts")
			}
			t.Logf("returned both rubbings %.1fs min HP %d%%", p.f.Elapsed-start, p.low)
		})
	}
}
