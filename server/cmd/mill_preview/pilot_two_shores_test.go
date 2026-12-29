package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedTwoShores(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned post-Mint solo183.json and trio183.json")
	}
	dir := trialBandDir(t)
	next := frontierBands(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			c := p.campaign
			f := c.f
			if f.Progress.Size != 1+2*side || !f.done("salt_wages") || f.done("shoal_writ") {
				t.Fatal("expected an earned post-Mint departure")
			}
			p.continuous = true
			start := f.Elapsed
			pilotShoals(p, dir, side)
			pilotLightship(p, dir, side)
			if c.v.Level != 20 || c.wipes != 0 || !f.done("shoal_light") {
				p.fail("no lightship passage")
			}
			landed, baseline := f.Elapsed, f.Progress.XP
			mintGuide(p, "wood_rings", "salt_out", false)
			p.route("salt_out")
			pilotWood(p, dir, side, f.woodIndex())
			first := f.Progress.XP
			pilotShelf(p, dir, side)
			if f != c.f || !f.done("wood_grate") || !f.done("shelf_watch") || c.wipes != 0 {
				p.fail("interrupted frontier passage")
			}
			quests := 0
			for _, band := range next[:2] {
				for _, q := range band.jobs[:3] {
					if r, ok := f.PaidQuests[q.ID]; !ok || r.XP != q.XP {
						t.Fatal("missing frontier payment", q.ID)
					}
					quests += q.XP
				}
			}
			earned := f.Progress.XP - baseline
			if earned < quests {
				t.Fatal("lost XP at cap", earned, quests)
			}
			levels := f.rules.Levels
			target := levels[19] + 2*(levels[19]-levels[18]) - (levels[18] - levels[17])
			t.Logf("Both shores %.1fs since Mint, %.1fs after lightship, XP %d + %d wood + %d shelf, jobs %d, projected 21 margin %+d, downs %d", f.Elapsed-start, f.Elapsed-landed, baseline, first-baseline, f.Progress.XP-first, quests, f.Progress.XP-target, c.downs)
			crossings := []string{woodCart, shelfSail}
			returns := []string{woodHome, shelfBack}
			carving := f.Elapsed
			for _, shore := range []int{side, 1 - side} {
				pierChoice(c, crossings[shore], ":cross")
				pilotWhale(p, dir, shore, side, "")
				if shore == side {
					pierChoice(c, returns[shore], ":cross")
				}
			}
			whaleReunion(p, dir, 1-side, side, "")
			if f != c.f || f.Progress.XP < target || c.wipes != 0 {
				p.fail("carving route did not fund projected level 21")
			}
			t.Logf("Reunion %.1fs, XP %d, projected 21 margin %+d", f.Elapsed-carving, f.Progress.XP, f.Progress.XP-target)
			p.continuous = false
			trialCheckpoint(p, dir)
			reserveGear(p, hold)
		})
	}
}
