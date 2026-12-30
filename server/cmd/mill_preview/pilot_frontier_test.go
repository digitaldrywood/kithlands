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
	if !f.wild.Reach.inside(f.anchor()) {
		p.route("salt_out")
	}
	pilotWood(p, dir, side, f.woodIndex())
	report("wood")
	pilotWoodSchool(p)
	report("school")
	pilotShelf(p, dir, side)
	report("shelf")
	if f.level() < 21 {
		c.fail("level 21 unavailable after both shores")
	}
	pilotWoodYardUntil(p, dir, side, side, 4)
	report("barrel")
	if c.f != f || !p.continuous || c.wipes != 0 || !f.done("wood_hoop") || !f.done(shelfWatch) || f.Marks[woodIron] != side+1 || f.Progress.XP-xp < 2745 {
		c.fail("lost the earned opening route")
	}
	pilotFrontierToBasin(p, dir, side)
	report("basin")
	if c.f != f || !p.continuous || !f.near(f.place(woodHome)) || f.level() < 24 || c.wipes != 0 {
		c.fail("lost the party before the punt")
	}

}

func pilotWoodSchool(p *pilgrimage) {
	c, f := p.campaign, p.f
	pierChoice(c, woodCart, ":cross")
	for _, i := range []int{8, 13, woodTokens} {
		q := f.secondToll.wood.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			pierChoice(c, s.Site, ":"+f.woodToken(i, n, s.Correct))
			if f.progress(q) != n+1 {
				c.fail("missing progress at " + s.Site)
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	pierChoice(c, woodHome, ":cross")
}
