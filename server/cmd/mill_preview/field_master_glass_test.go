package main

import (
	"os"

	"testing"
)

func TestMasterWagon(t *testing.T) {
	masterRoutes(t, "barrier", []string{"fenn", "vara"}, pilotAxle)
}

func pilotAxle(c *campaign) { runAxle(c, nil) }

func runAxle(c *campaign, save func(string)) {
	runPatient(c, save, "CL10", 400)
}

func TestMasterGlass(t *testing.T) {
	f, d, q := trialMaster(t, "fenn", "barrier", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(f.place(d.Steps[0].Site).point)
	e.Chasing = true
	e.Remaining, e.Radius = 4, 2
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("early cover")
	}
	e.Chasing = false
	e.endWindup()
	f.Shield = 0
	ordinary := f.veilDuration(healer)
	armMaster(t, f, q)
	e = &f.Foes[0]
	initial := f.incomingDamage(e, tank, 80, true, true)
	f.castMend(20, false)
	if f.Shield != ordinary-1 || f.Cooldowns[cutGlass] != f.Shield {
		t.Fatal("wrong protection", ordinary, f.Shield, f.Cooldowns)
	}
	f.Shield = 4
	bonus := f.incomingDamage(e, tank, 80, true, true)
	if bonus != (initial*60+50)/100 {
		t.Fatal("wrong mitigation", initial, bonus)
	}
	e.Remaining = 2
	var after impactSequence
	if amount := after.add(f, tank, e, 80, true); amount != initial {
		t.Fatal("extended by guard", amount)
	}
	e.Remaining = .45
	var now impactSequence
	if amount := now.add(f, tank, e, 80, true); amount != bonus {
		t.Fatal("forecast omitted barrier", amount)
	}
}

func TestEarnedWagon(t *testing.T) {
	source := os.Getenv("KITHLANDS_SKALD_HAVEN")
	if source == "" {
		t.Skip("requires skald-haven.json from TestEarnedSkaldRecruit")
	}
	earnedHealerDrill(t, source, "fenn", "barrier", runAxle)
}
