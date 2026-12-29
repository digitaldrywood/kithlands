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
	if os.Getenv("KITHLANDS_WINCH") == "1" {
		pilotWinch(c)
		p.checkpoint("Winch secured")
		if !p.f.done("two_hooks") || p.f.Marks[ropeActive] != 0 {
			c.fail("lost winch defense after reload")
		}
	}
	if os.Getenv("KITHLANDS_CLAIMS") == "1" || os.Getenv("KITHLANDS_CHARTER") == "1" || os.Getenv("KITHLANDS_SURVEY") == "1" {
		p.prepared = true
		p.orders()
		p.vaults()
		if os.Getenv("KITHLANDS_CLAIMS") == "1" {
			c.visit("roads")
			pilotTern(c, ternWest, false)
			c.visit("brine_down")
			pilotClaims(p, ternHart, false)
			pierChoice(c, ternHart, ":winter")
			c.visit("brine_back")
		}
		if os.Getenv("KITHLANDS_SURVEY") == "1" {
			pilotSurveyLift(p)
		}
		if os.Getenv("KITHLANDS_CHARTER") == "1" {
			pilotCharter(p)
		}
	}
}

func pilotPier(c *campaign) {
	c.t.Helper()
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for _, j := range c.f.secondToll.pier.Jobs {
		c.acceptQuest(j.Quest.ID)
		pierChoice(c, j.Source, ":fetch")
		pierChoice(c, j.Post, ":right")
		c.visit(j.Quest.NPC)
		c.claim(j.Quest.ID)
		if j.Voucher != "" {
			pierChoice(c, j.Post, ":redeem")
		}
	}
	p := &c.f.secondToll.pier
	c.acceptQuest(p.Run.ID)
	pierChoice(c, p.Desk, ":bill:"+p.Jobs[1].Quest.ID)
	pierChoice(c, p.Stall, ":unload")
	c.visit(p.Run.NPC)
	c.claim(p.Run.ID)
	before := c.f.count(p.Jobs[1].Goods[0].ID)
	pierChoice(c, p.Stall, "")
	if c.f.count(p.Jobs[1].Goods[0].ID) != before+1 {
		c.fail("no new bandage")
	}
	c.visit("camp")
	c.t.Logf("Pier workers · %.1fs, XP %d to %d, %d fights", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}

func pierChoice(c *campaign, site, suffix string) {
	c.t.Helper()
	c.visit(site)
	replyPier(c, site, suffix)
}

func replyPier(c *campaign, site, suffix string) {
	c.t.Helper()
	if c.f.Marks[kitchenRoute] != 0 && c.roles != nil && c.roles.matched != nil && os.Getenv("KITHLANDS_KITCHEN") != "" {
		pilotKitchenStop(c, site)
	}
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
func pilotCharter(p *pilgrimage) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	h := c.f.secondToll.pier.Charter
	j := c.f.pierContract()
	q := h.Quest
	c.acceptQuest(q.ID)
	c.visit(h.Ferry)
	pierChoice(c, h.Receiver, ":declare:"+j.Quest.ID)
	p.checkpoint("Charter signed")
	pierChoice(c, h.Receiver, ":back")
	p.claim(q.ID)
	p.checkpoint("Charter filed")
	pierChoice(c, h.Road, ":ride")
	r := c.f.charterRegion()
	p.visit(r.Hunt.Host)
	p.turn("reply:accept:" + r.Hunt.Host)
	p.completeDistrictHunt(r)
	for n, step := range r.Steps {
		for attempt := 0; attempt < 4 && c.f.wildStep(r) == n; attempt++ {
			if step.Source != "" && !c.f.hasRouteSupply(step) {
				p.visit(step.Source)
			}
			p.visit(step.Site)
			c.answerWildStory(r, n)
		}
		if c.f.wildStep(r) != n+1 {
			c.fail("could not follow " + step.Site)
		}
	}
	for i, lead := range c.f.freightLeads() {
		id := j.Goods[i].ID
		before := c.f.count(id)
		pierChoice(c, h.Receiver, ":parcel:"+lead.id)
		if c.f.count(id) != before+h.Amount {
			c.fail("missing parcel " + lead.id)
		}
	}
	pierChoice(c, h.Receiver, ":back")
	p.checkpoint("Charter complete")
	c.t.Logf("Charter and both leads · %.1fs, XP %d to %d, %d fights", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}
