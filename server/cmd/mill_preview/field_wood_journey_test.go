package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedWalkingWood(t *testing.T) {
	source := os.Getenv("KITHLANDS_WOOD_ROAD")
	if source == "" {
		t.Skip("requires earned active Lightship homecoming")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, source, "wood")
	c := p.campaign
	if !c.f.done(diveFinal) || c.f.done("wood_rings") || c.f.Progress.Size != 3 || c.v.Level != 20 {
		c.fail("expected earned Lightship trio")
	}
	p.continuous = true
	start, xp, coins := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
	p.route("salt_out")
	pilotWood(p, dir, 1, c.f.woodIndex())
	pierChoice(c, woodCart, ":cross")
	pilotWoodWatch(p, dir, 1, func(string) {})
	save("lamp")
	pilotWoodMender(p, dir, 1, 0)
	pierChoice(c, woodHome, ":cross")
	pilotWoodYard(p, dir, 1, 1)
	pierChoice(c, woodCart, ":cross")
	save("yard")
	pilotWrenhook(p, dir, 1, 0)
	pilotGarth(p, dir, 1, 1)
	pilotWhale(p, dir, 0, 0, "")
	c.visit("wood_cot")
	save("bell")
	pilotWestBell(p, dir, 1, 0)
	pierChoice(c, c.f.woodCradle(false), ":cross")
	pierChoice(c, c.f.woodWatchStand(), ":watch")
	save("well")
	runRootboundWell(p, dir, 1, 1)
	pierChoice(c, c.f.woodCradle(true), ":cross")
	pilotDew(p, dir, "night", 0)
	pilotBellPull(p, dir, func(string) {}, false)
	p.continuous = false
	trialCheckpoint(p, dir)
	for _, j := range c.f.secondToll.wood.Jobs {
		if !c.f.done(j.Quest.ID) {
			c.fail("unfinished " + j.Quest.ID)
		}
	}
	save("complete")
	t.Logf("Complete Walking Wood %d jobs %.1fs travel %.1fs combat %.1fs kills %d downs %d wipes %d XP %d gold %d", len(c.f.secondToll.wood.Jobs), c.f.Elapsed-start, float64(c.travel)/10, float64(c.combat)/10, c.kills, c.downs, c.wipes, c.f.Progress.XP-xp, c.f.Gold-coins)
}

func TestEarnedSchoolRoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_LAMP_SAVES")
	if root == "" {
		t.Skip("requires solo and active Lightship returns")
	}
	dir := trialBandDir(t)
	bands := frontierBands(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), name)
			c, f := p.campaign, p.f
			if !f.done(diveFinal) || f.done("wood_rings") || f.done("shelf_parallax") || c.v.Level != 20 || f.Progress.Size != 1+2*side {
				c.fail("expected untouched shore jobs")
			}
			p.continuous = true
			start, baseline := f.Elapsed, f.Progress.XP
			p.route("salt_out")
			pilotWood(p, dir, side, f.woodIndex())
			first := f.Progress.XP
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
			extra := f.Progress.XP - first
			pierChoice(c, woodHome, ":cross")
			save("school")
			before := f.Progress.XP
			pilotShelf(p, dir, side)
			if f != c.f || c.wipes != 0 || f.activeLevel() != 20 {
				c.fail("lost the party or exceeded trial")
			}
			xp, handed := 0, 0
			for _, b := range bands[:2] {
				for i, q := range b.jobs {
					r, ok := f.PaidQuests[q.ID]
					if !ok {
						continue
					}
					if b.levels[i] != 20 || r.XP != q.XP {
						c.fail("not a first-level award " + q.ID)
					}
					xp += r.XP
					handed++
				}
			}
			levels := f.rules.Levels
			cost := 2*(levels[19]-levels[18]) - (levels[18] - levels[17])
			earned := f.Progress.XP - baseline
			if handed != 9 || xp != 2220 || earned < xp || xp < cost {
				c.fail("school road requires repeat credit")
			}
			t.Logf("School road %d jobs %.1fs travel %.1fs combat %.1fs kills %d downs %d wipes %d wood %d side jobs %d shelf %d net XP %d, quest XP %d vs projected cost %d", handed, f.Elapsed-start, float64(c.travel)/10, float64(c.combat)/10, c.kills, c.downs, c.wipes, first-baseline, extra, f.Progress.XP-before, earned, xp, cost)
			save("school-return")
			p.continuous = false
			trialCheckpoint(p, dir)
		})
	}
}
