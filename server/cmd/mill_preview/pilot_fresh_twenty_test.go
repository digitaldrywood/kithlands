package main

import (
	"os"
	"testing"
)

func TestFreshTwenty(t *testing.T) {
	if os.Getenv("KITHLANDS_FRESH_TWENTY") != "1" {
		t.Skip("set KITHLANDS_FRESH_TWENTY=1 for an uninterrupted expedition from a blank roster")
	}
	for _, key := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+key, "1")
	}
	for _, key := range []string{"COAL", "HOUSE", "CROWN_BAIT", "HANDLINE", "PRESS"} {
		t.Setenv("KITHLANDS_"+key, "")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			c := pilotFounderRules(t, "cleave", &journeyBudget{}, trialGame20(t), dir)
			f := c.f
			c.provisioned = side == 0
			p := pilotWinterRules(c, name, false, dir)
			if !f.done("salt_wages") || f.Progress.Size != 1+2*side || f != p.f || !p.continuous {
				p.fail("lost the fresh journey before leaving the Mint")
			}
			t.Logf("Mint %.1fs L%d XP %d downs %d wipes %d", f.Elapsed, p.v.Level, f.Progress.XP, p.downs, p.wipes)
			p.provisioned = true
			pilotShoals(p, dir, side)
			pilotLightship(p, dir, side)
			if !f.done("shoal_light") || f != p.f || p.v.Level != 20 || f.Progress.XP < f.rules.Levels[19] {
				p.fail("incomplete fresh journey")
			}
			t.Logf("Lightship %.1fs L%d XP %d combat %.1fs kills %d downs %d wipes %d", f.Elapsed, p.v.Level, f.Progress.XP, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.downs, p.wipes)
			p.continuous = false
			p.checkpoint("Fresh lightship return")
		})
	}
}
