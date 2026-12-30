package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShelfCampaign(t *testing.T) {
	root := os.Getenv("KITHLANDS_SHELF_CAMPAIGN")
	if root == "" {
		t.Skip("requires earned solo-home.json and active-home.json Lightship returns")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), "shelf-"+name)
			c := p.campaign
			f := c.f
			if !f.done("shoal_light") || !f.done(diveFinal) || f.done("shelf_parallax") || f.Progress.Size != 1+side*2 || c.v.Level != 20 {
				c.fail("expected a fresh earned Lightship return")
			}
			start, xp, gold := f.Elapsed, f.Progress.XP, f.Gold
			c.measureGearWear()
			c.pressure = &partyPressure{}
			c.budget = &journeyBudget{level: c.v.Level}
			c.pacing = &questIntervals{paid: make(map[string]bool), at: start, xp: xp, gold: gold}
			for id := range f.PaidQuests {
				c.pacing.paid[id] = true
			}
			p.continuous = true
			p.route("salt_out")
			pilotShelf(p, dir, side)
			pierChoice(c, shelfSail, ":cross")
			pilotShelfBell(p, dir, side)
			save("bell")
			pilotShelfHaven(p, dir, side)
			save("haven")
			pierChoice(c, shelfBack, ":cross")
			if c.f != f || c.wipes != 0 || f.inShelf(f.anchor()) || !f.wild.Reach.inside(f.anchor()) {
				c.fail("interrupted Shelf return")
			}
			elapsed := f.Elapsed - start
			c.budget.log(c)
			t.Logf("Shelf campaign %s %.1fs, %.1fs combat in %d pulls, %.1fs walking %.1fm, %.1fs recovery wait, %d actions, %d kills, %d downs, low %d%%, XP %d to %d (+%d), gold %+d", name, elapsed, float64(c.combat)*fieldPulse.Seconds(), c.encounters, float64(c.travel)*fieldPulse.Seconds(), c.walked, float64(c.budget.wait.pulses)*fieldPulse.Seconds(), c.actions, c.kills, c.downs, c.low, xp, f.Progress.XP, f.Progress.XP-xp, f.Gold-gold)
			save("home")
			p.continuous = false
			trialCheckpoint(p, dir)
			total, jobs := 0, 0
			for i, j := range c.f.secondToll.shelf.Jobs {
				if i > 7 && (i < havenList || i > havenFinal) {
					continue
				}
				q := j.Quest
				bill, ok := c.f.PaidQuests[q.ID]
				if !ok || !c.f.done(q.ID) || bill.XP != q.XP {
					t.Fatal("lost Shelf payment", q.ID, bill.XP, q.XP)
				}
				total += bill.XP
				jobs++
			}
			if jobs != 13 || c.f.Progress.XP-xp < total || c.f.Marks[havenPort] != side+1 || c.f.Marks[shelfKey] != side+1 {
				c.fail("lost Shelf decisions or XP")
			}
			t.Logf("Shelf payments %d jobs, %d XP, other XP %d", jobs, total, c.f.Progress.XP-xp-total)
		})
	}
}
