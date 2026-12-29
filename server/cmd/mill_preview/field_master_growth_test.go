package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMasterSeedlings(t *testing.T) {
	masterRoutes(t, "bloom", []string{"mira", "kest", "oren"}, pilotSled)
}

func pilotSled(c *campaign) { runSled(c, nil) }

func runSled(c *campaign, save func(string)) {
	runPatient(c, save, "CL11", 760)
}

func TestMasterShoots(t *testing.T) {
	f, _, q := trialMaster(t, "oren", "bloom", healer)
	armMaster(t, f, q)
	f.Progress.HP[tank] = 20
	f.Members[healer] = point{}
	f.Members[tank] = point{1, 0}
	f.Cooldowns["disease:"+f.Lineup[tank]] = 2.1
	amounts := f.mendAmounts(healer, 20, true, false)
	if amounts[tank] != 22 {
		t.Fatal("initial heal", amounts)
	}
	f.castMend(20, false)
	hp := f.Progress.HP[tank]
	var party impactParty
	for _, at := range []float64{.3, 1, 1.1, 2.3, 3, 4} {
		party.previewGreen(f, at)
	}
	if party[tank].greenSpent != 3 || party[tank].recovered != 2*woundHealing(5, 30)+5 {
		t.Fatal("forecast", party[tank])
	}
	for range 90 {
		f.tickCooldowns(.05)
		f.greenTick(.05)
	}
	if f.Progress.HP[tank] != hp+party[tank].recovered {
		t.Fatal("pulses", hp, f.Progress.HP, party[tank])
	}
	f.castMend(20, false)
	f.resetActions()
	if f.Cooldowns[greenKey+f.Lineup[tank]] > 0 {
		t.Fatal("stale growth")
	}
}

func TestEarnedSeedlings(t *testing.T) {
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	earnedHealerDrill(t, filepath.Join(source, "trio", "roof.json"), "mira", "bloom", runSled)
}
