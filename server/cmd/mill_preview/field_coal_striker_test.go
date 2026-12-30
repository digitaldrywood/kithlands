package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func saveStrikerWater(c *campaign) bool {
	return c.provisioned && c.f.done("coal_water") && !c.f.done("coal_interval") && os.Getenv("KITHLANDS_STRIKER") == "wet"
}

func pilotSendFlask(c *campaign, site string) {
	c.t.Helper()
	f := c.f
	packForKiln(c, site)
	c.visit(site)
	saveFerra(c, "dispatch")
	water := f.secondToll.coal.Choir.Crew.Water
	held := f.count(water)
	verb := fmt.Sprintf("dispatch:%d", held)
	replyPier(c, site, ":"+verb)
	if f.Marks[strikerFlask] != 1 || f.count(water) != held-1 {
		c.fail("dispatch water")
	}
	f.hoistReply(site, verb)
	if f.count(water) != held-1 {
		c.fail("repeated dispatch")
	}
}

func pilotStriker(c *campaign, site, mode string) {
	c.t.Helper()
	f := c.f
	q := f.secondToll.coal.Choir.Jobs[2].Quest
	d := &f.secondToll.coal.Choir.Crew
	start, xp, coins, stock, kills, downs, wipes := f.Elapsed, f.Progress.XP, f.Gold, f.count(d.Water), c.kills, c.downs, c.wipes
	saveFerra(c, "striker")
	action, gift := 1, wrapDrum
	if mode == "send" {
		if f.Marks[strikerFlask] != 1 {
			c.fail("missing delivery")
		}
		action, gift = 2, coverCrew
	} else if mode == "wet" {
		action, gift = 2, coverCrew
		stock--
	} else if mode != "dry" {
		c.fail("choose wet or dry")
	}
	replyPier(c, site, fmt.Sprintf(":3:%d", action))
	if f.Marks[strikerWave] == 0 || f.count(d.Water) != stock || mode == "send" && f.Marks[strikerFlask] != 2 {
		c.fail("striker start")
	}
	saveFerra(c, "striker-fight")
	for range 180 {
		if !c.v.Combat {
			break
		}
		c.fight()
	}
	c.t.Logf("striker %s %.1fs downs=%d wipes=%d water=%d hp=%v mana=%v", mode, f.Elapsed-start, c.downs-downs, c.wipes-wipes, f.count(d.Water), f.Progress.HP, f.Mana)
	if f.Marks[strikerWave] != 0 || f.Marks[strikerQuiet] != 1 || f.progress(q) != 3 || f.Progress.XP != xp || f.Gold != coins || c.kills != kills || c.wipes != wipes {
		c.fail("striker rescue")
	}
	c.visit(site)
	saveFerra(c, "striker-saved")
	replyPier(c, site, fmt.Sprintf(":felt:%d", gift-1))
	f.kilnChoirReply(site, fmt.Sprintf("felt:%d", 2-gift))
	if f.Marks[strikerFelt] != gift || f.progress(q) != 4 {
		c.fail("striker reward")
	}
}

func TestStrikerRetry(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, false)
	f := p.f
	d := &f.secondToll.coal.Choir
	q := d.Jobs[2].Quest
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.questItem("done:coal_breath", 1)
	f.questItem("done:coal_draw", 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 3)
	f.warpInFormation(f.place(strikerSite).point)
	f.setCount(d.Crew.Water, 0)
	p.tick("")
	pierChoice(p.campaign, strikerSite, ":3:2")
	if f.Marks[strikerWave] != 0 || f.progress(q) != 3 {
		t.Fatal("empty flask started rescue")
	}
	f.give(d.Crew.Water, 1)
	pierChoice(p.campaign, strikerSite, ":3:2")
	if f.Marks[strikerWave] != wickBit || f.count(d.Crew.Water) != 0 {
		t.Fatal("flask did not split")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if !p.v.Combat || f.Marks[strikerWave] != wickBit {
		t.Fatal("lost active rescue")
	}
	p.input(fieldCommand{Go: true, point: f.place(q.NPC).point})
	for range 120 {
		if !p.v.Combat {
			break
		}
		p.tick("")
	}
	if f.Marks[strikerWave] != 0 || f.Marks[strikerQuiet] != 0 || p.wipes != 0 || f.count(d.Crew.Water) != 0 {
		t.Fatal("retreat did not reset")
	}
	trialCheckpoint(p, dir)
	f = p.f
	pierChoice(p.campaign, strikerSite, ":3:1")
	if f.Marks[strikerWave] != wickBit|potBit {
		t.Fatal("retry missing")
	}
	f.scavengerDown(potBit)
	f.foe(oilWick).disengage()
	p.tick("")
	if f.Marks[strikerQuiet] != 0 || f.Marks[strikerWave] != 0 {
		t.Fatal("early firepot kill counted")
	}
	pierChoice(p.campaign, strikerSite, ":3:0")
	if f.progress(q) != 4 || f.Marks[strikerFelt] != 0 {
		t.Fatal("safe route unavailable")
	}
}

func TestStrikerPayoff(t *testing.T) {
	p := choirPilot(t, trialBandDir(t), true)
	f := p.f
	d := &f.secondToll.coal.Choir
	f.questItem(strikerFelt, wrapDrum)
	f.questItem(choirCall, pipeDamped)
	s := foeSpec{}
	f.sowSpec(choirKeeper, &s)
	if s.Phases[1].ResonateOnHit || s.Phases[0].Levy.Warning != d.Striker.Muted || !strings.Contains(f.choirStep(3, 0).Line, d.Crew.Wrapped) {
		t.Fatal("missing double wrap")
	}
	f.revivePatrol(choirKeeper)
	e := f.foe(choirKeeper)
	e.HP = e.MaxHP / 2
	f.choirImpact(e, d.Phases[0].Name, 3)
	if e.HP != e.MaxHP/2 {
		t.Fatal("hammer repaired")
	}
	f.Marks[strikerFelt] = coverCrew
	f.questItem(choirRoof, 1)
	f.questItem(bottleCrew, 1)
	_, items := f.bottleReceipt()
	if items == "" || f.bottleUnits(1, false) == 0 {
		t.Fatal("missing parcel share")
	}
	f.questItem(ferraCaught, 1)
	if _, dup := f.bottleReceipt(); dup != items {
		t.Fatal("double parcel credit")
	}
}

func TestStrikerDelivery(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, false)
	f := p.f
	d := &f.secondToll.coal.Choir
	q := d.Jobs[2].Quest
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.questItem("done:coal_breath", 1)
	f.questItem("done:coal_draw", 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 3)
	f.warpInFormation(f.place(strikerSite).point)
	f.setCount(d.Crew.Water, 0)

	f.give(d.Crew.Water, 2)
	f.dispatchFlask("dispatch:1")
	if f.Marks[strikerFlask] != 0 || f.count(d.Crew.Water) != 2 {
		t.Fatal("stale count")
	}
	f.dispatchFlask("dispatch:2")
	f.dispatchFlask("dispatch:1")
	if f.Marks[strikerFlask] != 1 || f.count(d.Crew.Water) != 1 {
		t.Fatal("repeat send")
	}
	f.setCount(d.Crew.Water, 0)
	p.tick("")
	trialCheckpoint(p, dir)
	f = p.f
	if f.choirStep(2, 3).Choices[2] != d.Crew.Delivered {
		t.Fatal("missing flask")
	}
	pierChoice(p.campaign, strikerSite, ":3:2")
	if f.Marks[strikerWave] != wickBit || f.Marks[strikerFlask] != 2 || f.count(d.Crew.Water) != 0 {
		t.Fatal("failed to spend sent flask")
	}
}
