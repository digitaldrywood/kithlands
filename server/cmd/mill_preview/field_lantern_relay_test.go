package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotWestRoad(p *pilgrimage, path int, west string) {
	c := p.campaign
	start, xp, walk := c.f.Elapsed, c.f.Progress.XP, c.walked
	save := func(stage string) {
		if dir := os.Getenv("KITHLANDS_RELAY_SAVES"); dir != "" {
			if err := c.f.writeSave(filepath.Join(dir, fmt.Sprintf("%d-%s-%s.json", path, west, stage)), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("night")
	open := west == "watch"
	if !open && west != "depot" {
		c.fail("set KITHLANDS_WEST_ROAD to watch or depot")
	}
	p.sharesRecovery()
	d := &c.f.secondToll.house.stores
	if c.f.count("bandage") == 0 && c.f.count("ration") < c.f.skiffCost(1)+1 {
		b := c.f.secondToll.dive.Larder.Bundles[0]
		pierChoice(c, courtLarder, ":"+b.action(c.f.Gold))
	}
	pilotLandingOrder(p, path, true, open, func(string) {})
	c.acceptQuest(skiffQuest)
	landing := d.order(c.f).Site
	pierChoice(c, landing, ":skiff:trail")
	c.visit(d.Cart)
	if c.f.saltGuardAlive(d.Guard) {
		c.turn("engage:" + d.Guard)
		for range 250 {
			if !c.f.saltGuardAlive(d.Guard) {
				break
			}
			c.fight()
		}
	}
	care := 0
	if c.f.count("bandage") == 0 {
		care = 1
	}
	pierChoice(c, d.Cart, fmt.Sprintf(":skiff:care%d", care))
	pierChoice(c, landing, ":skiff:carry")
	pierChoice(c, skiffWinch, []string{":skiff:passengers", ":skiff:medicine"}[path-1])
	c.visit(d.Rescue.Quest.NPC)
	c.claim(skiffQuest)
	p.checkpoint("Ned safely home")
	save("maud")
	c.acceptQuest(relayQuest)
	q := d.Relay.Quest
	act := func(site, verb string) {
		p.saltDirection(relayQuest, site, true, false)
		pierChoice(c, site, ":relay:"+verb)
	}
	p.sharesRecovery()
	c.visit(housePrefix + "pyre")
	save("pyre")
	if open {
		act(housePrefix+"pyre", "open")
		c.visit(soundPrefix + "shelf")
		if c.f.saltGuardAlive(soundMoth) {
			c.turn("engage:" + soundMoth)
			for range 300 {
				if !c.f.saltGuardAlive(soundMoth) {
					break
				}
				c.fight()
			}
		}
		act(soundPrefix+"shelf", "clear")
	} else {
		act(housePrefix+"pyre", "covered")
		act(housePrefix+"fork", "lash")
		act(housePrefix+"oar", "lash")
	}
	p.checkpoint("Night boat under tow")
	save("signal")
	colors := []string{"red", "white"}
	act(soundPrefix+"mast", colors[path-1])
	if c.f.progress(q) != 3 {
		c.fail("sent boat into the night ferry")
	}
	act(soundPrefix+"mast", colors[2-path])
	c.visit(relayBench)
	save("crew")
	act(relayBench, west)
	p.checkpoint("Ned assigned")
	linn := "salt_linn"
	p.saltDirection(relayQuest, linn, true, true)
	c.visit(linn)
	save("linn")
	c.claim(relayQuest)
	p.checkpoint("The third oar")
	if !c.f.done(relayQuest) || c.f.PaidQuests[relayQuest].XP != q.XP {
		c.fail("missed relay payout")
	}
	if !open {
		stock := d.Shares[path-1].Item
		before := c.f.count(stock)
		pierChoice(c, relayBench, ":relay:take")
		p.checkpoint("Bench delivery")
		if c.f.count(stock) != before+1 || c.f.Marks[storeTaken] != c.f.provisionDay() {
			c.fail("missing share at bench")
		}
	}
	c.t.Logf("West road %s %.1fs %.0fm XP %d to %d, %d downs", west, c.f.Elapsed-start, c.walked-walk, xp, c.f.Progress.XP, c.downs)
	p.sharesRecovery()
	pilotSaltSound(p, false, path, 2)
	if open {
		p.sharesRecovery()
		j := c.f.secondToll.sound.Jobs[2]
		c.acceptQuest(j.Quest.ID)
		box := j.Steps[0].Site
		c.visit(box)
		save("day")
		pierChoice(c, box, ":signal:review")
		c.turn("reply:toll:" + box + ":signal:confirm")
		for range 300 {
			if c.f.Marks[coveSignal] == signalSafe {
				break
			}
			if c.v.Combat {
				c.fight()
			} else {
				c.turn("engage:" + coveRaider)
			}
		}
		if c.f.Marks[coveSignal] != signalSafe {
			c.fail("spare line guarded")
		}
		pilotCoveTow(p, path, save)
		pierChoice(c, j.Steps[1].Site, fmt.Sprintf(":1:%d", path-1))
		c.visit(j.Quest.NPC)
		c.claim(j.Quest.ID)
		if c.f.Marks[coveSignal] != signalBoth {
			c.fail("failed rescue with Ned")
		}
	} else {
		pilotSaltSound(p, false, path, 3)
	}
	p.checkpoint("Pilots ready")
	save("sound")
}

func TestEarnedLanternRelay(t *testing.T) {
	dir := os.Getenv("KITHLANDS_NIGHT_SAVES")
	if dir == "" {
		t.Skip("requires two earned night ferry crossings")
	}
	for i, mode := range []string{"watch", "depot"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, fieldShared, filepath.Join(dir, fmt.Sprintf("night%d.json", i+1)), mode)
			p.dodgeWarnings = true
			pilotWestRoad(p, i+1, mode)
		})
	}
}

func TestRelayRoutes(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.ExplicitOffers = true
	f.Initiate = ""
	d := &f.secondToll.house.stores
	q := d.Relay.Quest
	for _, id := range []string{houseRoute, storeQuest} {
		f.questItem("done:"+id, 1)
	}
	f.Marks[storePick] = 1
	f.Marks[houseShift] = 1
	f.Marks["accepted:"+q.ID] = 1
	pyre := housePrefix + "pyre"
	f.warp(f.place(pyre).point)
	f.relayReply(pyre, "relay:open")
	if f.progress(q) != 0 {
		t.Fatal("accepted relay without skiff")
	}
	f.questItem("done:"+skiffQuest, 1)
	f.relayReply(pyre, "relay:open")
	f.relayReply(pyre, "relay:open")
	f.relayReply(soundPrefix+"shelf", "relay:clear")
	if f.progress(q) != 1 {
		t.Fatal("duplicate or remote progress")
	}
	f.warp(f.place(soundPrefix + "shelf").point)
	f.relayReply(soundPrefix+"shelf", "relay:clear")
	if f.progress(q) != 1 {
		t.Fatal("skipped moth")
	}
	f.relayReply(soundPrefix+"shelf", "relay:back")
	if f.relayBook().To != housePrefix+"fork" {
		t.Fatal("lost inside route")
	}
	for _, site := range []string{housePrefix + "fork", housePrefix + "oar"} {
		f.warp(f.place(site).point)
		f.relayReply(site, "relay:lash")
	}
	f.warp(f.place(soundPrefix + "mast").point)
	f.relayReply(soundPrefix+"mast", "relay:red")
	if f.progress(q) != 3 {
		t.Fatal("sent signal to occupied channel")
	}
	f.relayReply(soundPrefix+"mast", "relay:white")
	f.warp(f.place(relayBench).point)
	f.questItem("done:salt_cove", 1)
	f.relayReply(relayBench, "relay:watch")
	if f.progress(q) != 4 {
		t.Fatal("sent Ned after Otta")
	}
	f.relayReply(relayBench, "relay:depot")
	before := f.count("ration")
	f.relayReply(relayBench, "relay:take")
	if f.count("ration") != before {
		t.Fatal("received share before check-in")
	}
	f.questItem("done:"+relayQuest, 1)
	f.relayReply(relayBench, "relay:take")
	f.relayReply(relayBench, "relay:take")
	if f.count("ration") != before+1 || f.Marks[storeTaken] != f.provisionDay() {
		t.Fatal("missing or repeated share")
	}
}

func TestFreshWestRoadMint(t *testing.T) {
	if os.Getenv("KITHLANDS_WEST_MINT") != "1" {
		t.Skip("set KITHLANDS_WEST_MINT=1 for both west approaches from an empty roster")
	}
	for _, k := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+k, "1")
	}
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("KITHLANDS_WEST_ROAD", []string{"depot", "watch"}[side])
			c := pilotFounderRules(t, "cleave", &journeyBudget{}, testGame(t), fieldShared)
			c.provisioned = side == 0
			f := c.f
			p := pilotWinterRules(c, name, false, fieldShared)
			if !p.continuous || p.f != f || !f.done("salt_wages") || p.v.Level != 15 || !f.done(relayQuest) || f.done("salt_pans") || p.wipes > 0 {
				p.fail("lost western road to the Mint")
			}
			t.Logf("West Mint %s %.1fs L%d XP %d downs %d wipes %d", name, f.Elapsed, p.v.Level, f.Progress.XP, p.downs, p.wipes)
			p.continuous = false
			p.checkpoint("Night boat at Mint")
			if !p.f.done(relayQuest) || p.f.Marks[relayCrew] != 2-side || !p.f.done("salt_wages") {
				p.fail("lost west road after reload")
			}
		})
	}
}
