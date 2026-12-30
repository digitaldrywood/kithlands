package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWinterBoat(t *testing.T) {
	for _, bank := range []string{ternWest, ternEast} {
		t.Run(bank, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[3] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("winter_pilot").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			pilotTern(c, bank, true)
		})
	}
}

func TestPilotWinterBoat(t *testing.T) {
	if os.Getenv("KITHLANDS_TERN") != "1" {
		t.Skip("set KITHLANDS_TERN=1 for the fresh Candlefen route")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	c.visit("camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "winter.json")}
	p.checkpoint("First supplies")
	c.visit("roads")
	pilotTern(c, ternWest, false)
	p.checkpoint("Lantern lit")
	if c.v.Tern != ternWest || !c.f.done("winter_light") {
		c.fail("lost the Tern on reload")
	}
}

func TestPilotTernHealer(t *testing.T) {
	if os.Getenv("KITHLANDS_TERN") != "1" {
		t.Skip("set KITHLANDS_TERN=1 and KITHLANDS_SIDE=1 for the healer route")
	}
	p := sideFounder(t, "mira", "spring", pilotApiaryRoute)
	p.refit()
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	p.visit("roads")
	pilotTern(p.campaign, ternEast, false)
	p.checkpoint("Eastern light")
	if p.v.Tern != ternEast || !p.f.done("winter_light") {
		p.fail("eastern landing lost on reload")
	}
}

func pilotTern(c *campaign, bank string, expire bool) {
	c.t.Helper()
	pilotTernBrake(c, bank, expire, nil)
}

func pilotTernBrake(c *campaign, bank string, expire bool, atBrake func()) {
	c.t.Helper()
	start, xp, encounters := c.f.Elapsed, c.f.Progress.XP, c.encounters
	pilotTernStart(c)
	c.visit("toll_pier_ice_reed")
	if atBrake != nil {
		atBrake()
	}
	replyPier(c, "toll_pier_ice_reed", ":winter_brake:0:0")
	if expire {
		for i := 0; i < 500 && c.f.Elapsed < float64(c.f.Marks[ternDeadline])+1; i++ {
			c.tick("")
		}
		if _, _, s := c.f.winterAction("toll_pier_ice_boat"); s.Site != "" {
			c.fail("expired cable available")
		}
		pierChoice(c, "toll_pier_ice_reed", ":winter_brake:1:0")
	}
	pierChoice(c, "toll_pier_ice_boat", ":winter_brake:1:0")
	pilotTernLamp(c, bank)
	pierChoice(c, bank, ":winter_light:1:0")
	pilotTernFinish(c, bank)
	c.t.Logf("Tern %s %.1fs XP %d→%d encounters %d minHP %d%% downs %d", bank, c.f.Elapsed-start, xp, c.f.Progress.XP, c.encounters-encounters, c.low, c.downs)
}

func pilotTernStart(c *campaign) {
	c.acceptQuest("winter_oar")
	pierChoice(c, ternBow, ":winter_oar:0:0")
	pierChoice(c, "toll_pier_ice_shed", ":winter_oar:1:0")
	pierChoice(c, "toll_pier_ice_shed", ":winter_oar:1:1")
	pierChoice(c, "toll_pier_ice_boat", ":winter_oar:2:0")
	c.visit("winter_pilot")
	c.claim("winter_oar")
	c.acceptQuest("winter_brake")
}

func pilotTernLamp(c *campaign, bank string) {
	c.visit("winter_pilot")
	c.claim("winter_brake")
	c.acceptQuest("winter_light")
	plate := "0"
	if bank == ternEast {
		plate = "1"
	}
	pierChoice(c, "toll_pier_ice_lamp", ":winter_light:0:"+plate)
}

func pilotTernFinish(c *campaign, bank string) {
	c.visit("winter_pilot")
	c.claim("winter_light")
	if c.v.Tern != bank || c.f.questAction("quest:winter_light") {
		c.fail("incorrect Tern outcome")
	}
	pierChoice(c, ternBow, ":sail")
	if !c.f.near(c.f.place(bank)) {
		c.fail("wrong transfer")
	}
	pierChoice(c, bank, ":sail")
	if !c.f.near(c.f.place(ternBow)) {
		c.fail("wrong return")
	}
}
