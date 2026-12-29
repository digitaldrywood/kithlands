package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPatrolCircuit(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the earned island saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			pilotShoalRoute(p, dir, side, nil, "", shoalPass)
			pierChoice(p.campaign, shoalFerry, ":cross")
			c := p.campaign
			c.collectNearby, c.provisioned = true, true
			f := c.f
			patrol := []string{"shoal_snare", "shoal_brute"}
			c.low = 100
			start, xp, gold, stock := f.Elapsed, f.Progress.XP, f.Gold, f.count("ration")
			kills, piles := c.kills, c.pilesTaken
			next := 0
			limit := c.ticks + 2100
			for f.Elapsed-start < 180 && c.wipes == 0 && c.ticks < limit {
				id := patrol[next%len(patrol)]
				e := f.foe(id)
				switch {
				case c.v.Combat:
					c.fight()
				case e == nil:
					next++
					c.turn("")
				case f.engaging != "" || len(f.path) != 0:
					c.turn("")
				case e.dist(f.anchor()) <= engageRange:
					c.turn("engage:" + id)
				default:
					c.input(fieldCommand{Go: true, point: e.point})
					c.turn("")
				}
			}
			elapsed := f.Elapsed - start
			gain := f.Progress.XP - xp
			t.Logf("Moving circuit %s %.1fs XP %d (%.1f/min) gold %+d kills %d piles %d rations %d low %d%% wipes %d", name, elapsed, gain, 60*float64(gain)/elapsed, f.Gold-gold, c.kills-kills, c.pilesTaken-piles, stock-f.count("ration"), c.low, c.wipes)
			if c.ticks >= limit || c.wipes == 0 && (c.kills-kills < len(patrol) || next < len(patrol)) {
				c.fail("incomplete patrol circuit")
			}
		})
	}
}
