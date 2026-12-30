package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFrontierCrossing(t *testing.T) {
	root := os.Getenv("KITHLANDS_SHELF_CAMPAIGN")
	if root == "" {
		t.Skip("requires earned solo-home.json and active-home.json Lightship returns")
	}
	dir := frontierBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			g, _ := frontierGame(t, dir)
			src := filepath.Join(root, name+"-home.json")
			p, _ := earnedDrillWithGame(t, g, dir, src, "crossing-"+name)
			f := p.f
			if !f.done("shoal_light") || f.Progress.Size != 1+2*side || f.level() != 20 || f.done("wood_rings") || f.done("shelf_parallax") {
				t.Fatal("expected earned first return", f.level(), f.Progress.XP)
			}
			p.budget = &journeyBudget{level: p.v.Level}
			p.continuous = true
			pilotFrontier(p, dir, side)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.level() != f.level() || p.f.TalentPlan.OpenThrough != 30 {
				t.Fatal("lost progression on return")
			}
		})
	}
}

func pilotFrontier(p *pilgrimage, dir string, side int) {
	c := p.campaign
	f := c.f
	start, xp, kills, combat, walk := f.Elapsed, f.Progress.XP, c.kills, c.combat, c.travel
	report := func(stage string) {
		c.t.Logf("Frontier %s L%d XP %d (+%d) elapsed %.1fs kills %d combat %.1fs travel %.1fs downs %d", stage, f.level(), f.Progress.XP, f.Progress.XP-xp, f.Elapsed-start, c.kills-kills, float64(c.combat-combat)*fieldPulse.Seconds(), float64(c.travel-walk)*fieldPulse.Seconds(), c.downs)
	}
	report("start")
	p.route("salt_out")
	pilotWood(p, dir, side, f.woodIndex())
	report("wood")
	pilotShelf(p, dir, side)
	report("shelf")
	pierChoice(c, shelfSail, ":cross")
	pilotShelfBell(p, dir, side)
	report("bell")
	pilotShelfHaven(p, dir, side)
	pierChoice(c, shelfBack, ":cross")
	report("haven")
	if c.f != f || !p.continuous || c.wipes != 0 || !f.wild.Reach.inside(f.anchor()) || f.level() < 22 || !f.done("wood_grate") || !f.done(shelfWatch) {
		c.fail("incomplete frontier journey")
	}
}
