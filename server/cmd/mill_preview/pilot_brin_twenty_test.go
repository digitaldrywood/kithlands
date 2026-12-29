package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshBrinTwenty(t *testing.T) {
	pilotSoloTwenty(t, "brin", "oath", pilotPlumbRoute, nil)
}

func pilotSoloTwenty(t *testing.T, origin, class string, early func(*campaign, bool), lesson func(*campaign)) {
	t.Helper()
	if os.Getenv("KITHLANDS_FRESH_TWENTY") != "1" {
		t.Skip("set KITHLANDS_FRESH_TWENTY=1 to play the solo founder route")
	}
	for _, key := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+key, "1")
	}
	for _, key := range []string{"COAL", "HOUSE", "CROWN_BAIT", "HANDLINE", "PRESS"} {
		t.Setenv("KITHLANDS_"+key, "")
	}
	dir := trialBandDir(t)
	f, err := trialGame20(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, pressure: &partyPressure{}, provisioned: true, collectNearby: true}
	if !c.v.Creating || len(c.v.Party) != 0 {
		t.Fatal("expected blank roster")
	}
	c.tick("create:" + origin + ":" + class + ":Dara")
	checkFounderInventory(t, c.v)
	if c.v.Level != 1 || f.soloID() != origin || f.hero(origin).ClassID != class {
		c.fail("wrong founder")
	}
	early(c, true)
	if c.v.Visiting == origin {
		c.turn("story:leave")
	}
	opening := &pilgrimage{campaign: c, prepared: true, continuous: true, trialDir: dir}
	if !f.completedOrigin(origin) {
		opening.recruit(origin)
	}
	c.visit("camp")
	t.Logf("Founder %s %s %.1fs L%d XP %d downs %d wipes %d", origin, class, f.Elapsed, c.v.Level, f.Progress.XP, c.downs, c.wipes)
	if lesson != nil {
		lesson(c)
	}
	pilotSupply(c)
	p := pilotWinterDeparture(c, "solo", false, dir)
	if !f.done("salt_wages") || f.Progress.Size != 1 || p.f != f || !p.continuous {
		p.fail("lost the solo founder before leaving the Mint")
	}
	t.Logf("Mint %.1fs L%d XP %d downs %d wipes %d", f.Elapsed, c.v.Level, f.Progress.XP, c.downs, c.wipes)
	if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
		path := filepath.Join(out, origin+"-"+class+"-mint.json")
		if err := f.writeSave(path, os.Link); err != nil {
			t.Fatal(err)
		}
	}
	pilotShoals(p, dir, 0)
	pilotLightship(p, dir, 0)
	if !f.done("shoal_light") || p.f != f || p.v.Level != 20 || f.heroLevel(origin) != 20 || f.Lineup[0] != origin || f.hero(origin).ClassID != class || f.Progress.XP < f.rules.Levels[19] {
		p.fail("incomplete solo founder journey")
	}
	t.Logf("Lightship %.1fs L%d XP %d combat %.1fs kills %d downs %d wipes %d", f.Elapsed, p.v.Level, f.Progress.XP, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.downs, p.wipes)
	p.continuous = false
	p.checkpoint(origin + " lightship return")
}
