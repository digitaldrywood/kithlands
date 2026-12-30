package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pilotFlood(p *pilgrimage, load int, save func(string)) {
	c := p.campaign
	d := c.f.secondToll.hearing.Noon.Flood
	route := c.f.floodRoute()
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	say := func(i, n, k int) {
		s := c.f.floodStep(i, n)
		pierChoice(c, s.Site, fmt.Sprintf(":noon:flood:%d:%d:%d", i, n, k))
	}
	c.acceptQuest(floodLift)
	c.visit(d.Dry.Site)
	save("load")
	say(0, 0, load)
	say(0, 1, 0)
	save("fight")
	p.checkpoint("Salvage hook")
	for range 450 {
		if c.f.progress(d.Jobs[0]) > 2 || c.wipes > 0 {
			break
		}
		c.fight()
	}
	if c.f.progress(d.Jobs[0]) != 3 || c.f.foe(floodBroker) != nil {
		c.fail("load still impounded")
	}
	say(0, 3, load)
	if c.f.progress(d.Jobs[0]) != 3 {
		c.fail("cut the cargo rope")
	}
	say(0, 3, 1-load)
	c.visit(d.Jobs[0].NPC)
	c.claim(floodLift)
	p.checkpoint("Load safe")
	c.acceptQuest(floodFerry)
	if !p.continuous {
		pierChoice(c, d.Launch.Site, ":noon:out")
		if c.f.progress(d.Jobs[1]) != 0 {
			c.fail("ordinary ferry moved a quest load")
		}
		pierChoice(c, d.Banks[route].Site, ":noon:back")
	}
	save("boat")
	say(1, 0, 0)
	if !c.f.near(c.f.place(d.Banks[route].Site)) {
		c.fail("wrong shore")
	}
	save("bank-choice")
	say(1, 1, 0)
	save("bank")
	if card := c.f.tollHearingCard(c.f.place(d.Banks[route].Site)); card == nil || card.Quest != d.Jobs[1].Name || card.Question != d.Routes[route].Tasks[0] {
		c.fail("stale landing directions")
	}
	for n, at := range d.Routes[route].Marks {
		row := c.utilityRow(floodFerry)
		if row.Beacon == nil || row.Beacon.point != at {
			c.fail(fmt.Sprintf("lost shore marker %d", n))
		}
		valeWalk(c, at, "")
		if n == 0 {
			p.checkpoint("First landing")
			if c.f.floodMark() != 1 {
				c.fail("lost shore progress")
			}
			save("land")
			if !p.continuous && route == 1 {
				valeWalk(c, point{X: at.X + 3, Z: at.Z}, "")
				if c.f.floodMark() != 0 {
					c.fail("towline stayed tight after veering")
				}
				valeWalk(c, at, "")
				if c.f.floodMark() != 1 {
					c.fail("could not recover towline")
				}
			}
		}
	}
	if c.f.progress(d.Jobs[1]) != 3 {
		c.fail("failed to unload")
	}
	s := d.Houses[route]
	say(1, 3, 1-s.Correct)
	if c.f.progress(d.Jobs[1]) != 3 {
		c.fail("flood hazard ignored")
	}
	say(1, 3, s.Correct)
	if c.f.floodHouse(s.Site, load+1) {
		c.fail("premature camp")
	}
	pierChoice(c, d.Banks[route].Site, ":noon:back")
	c.visit(d.Jobs[1].NPC)
	c.claim(floodFerry)
	p.checkpoint("Open shelter")
	save("paid")
	for _, site := range []string{d.Launch.Site, d.Banks[route].Site} {
		card := c.f.tollHearingCard(c.f.place(site))
		if card == nil || card.Quest != d.Passage || !strings.Contains(card.Clue, d.Result[load]) || len(card.Replies) != 1 {
			c.fail("missing shelter directions at " + site)
		}
	}
	if !c.f.floodHouse(s.Site, load+1) || c.f.floodHouse(d.Houses[1-route].Site, load+1) || c.f.questAction("quest:"+floodFerry) {
		c.fail("lost flood choice")
	}
	c.t.Logf("Flood route %d load %d %.1fs from XP%d to XP%d, %d kills, L%d", route, load, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.v.Level)
}

func checkFloodService(c *campaign, load int) {
	d := &c.f.secondToll.hearing.Noon.Flood
	site := c.f.place(d.Houses[c.f.floodRoute()].Site)
	pierChoice(c, d.Launch.Site, ":noon:out")
	c.visit(site.ID)
	if load == 0 {
		if c.f.restArea() != site.Name || c.f.workshopSite(site).Kind != "toll" {
			c.fail("no beds at shelter")
		}
		replyPier(c, site.ID, ":noon:rest")
		if c.f.Progress.Message != "Party restored." {
			c.fail("bed not usable")
		}
	} else if station, _ := c.f.facilities(); station.ID != site.ID || station.Kind != "craft" || c.f.floodRest() != "" {
		c.fail("tools not available")
	}
}

func TestNoonFlood(t *testing.T) {
	for route := range 2 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("vale_reeve").point)
			for _, id := range []string{"toll_claim", "toll_accounts", "noon_pay"} {
				f.questItem("done:"+id, 1)
			}
			f.Marks[noonCharter] = route + 1
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "flood.json")}
			pilotFlood(p, 1-route, func(string) {})
			checkFloodService(c, 1-route)
		})
	}
}

func TestEarnedNoonFlood(t *testing.T) {
	dir := os.Getenv("KITHLANDS_PUNT_REPLAY")
	if dir == "" {
		t.Skip("set KITHLANDS_PUNT_REPLAY to TestPilotNoon exports")
	}
	for i, name := range []string{"school", "crew"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, fmt.Sprintf("%d-done.json", i)), name)
			p.prepared, p.campaign.provisioned = true, true
			p.previous = p.f.Elapsed
			pilotFlood(p, i, save)
			if p.v.Level < 10 || p.wipes != 0 {
				p.fail("missed level ten")
			}
			checkFloodService(p.campaign, i)
			save("service")
		})
	}
}

func pilotValeFloodJourney(p *pilgrimage, choice string) {
	i := 0
	if choice == "crew" {
		i = 1
	} else if choice != "school" {
		p.fail("choose school or crew")
	}
	p.visit("camp")
	pilotValeCharter(p, i, false, "")
	pilotFlood(p, i, func(string) {})
	if p.v.Level < 10 {
		p.fail("missed tenth level before departure")
	}
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
}

func TestNoonFerryOffer(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	roads := f.place("roads")
	f.warp(roads.point)
	if f.showNoonFerry() {
		t.Fatal("offer before Nessa's first job")
	}
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.Pinned = "letter"
	f.HideObjective = true
	d := f.secondToll.hearing.Noon.Flood
	if o, ok := f.wildOption(roads); !ok || !strings.Contains(o.Label, d.Sign) {
		t.Fatal("missing offer beside the ferry")
	}
	if !f.wildSite(roads) || !strings.Contains(f.Progress.Message, d.Return) {
		t.Fatal("missing directions back to the Vale")
	}
	view := fieldFrame{}
	f.tollFrame(&view)
	f.wildFrame(&view)
	found := false
	for _, q := range view.Quests {
		if q.ID == "toll_receipts" && q.Offer && q.Action == "use:brine_back" && strings.Contains(q.Description, d.Lead) {
			found = true
		}
	}
	if !found || f.Pinned != "letter" || !f.HideObjective || f.Marks["accepted:toll_receipts"] != 0 {
		t.Fatal("lost the journal offer, accepted it or disturbed the pinned objective")
	}
	f.questItem("accepted:toll_receipts", 1)
	if f.showNoonFerry() {
		t.Fatal("invitation stayed after signing up")
	}
}
