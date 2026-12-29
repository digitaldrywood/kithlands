package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemperDirections(t *testing.T) {
	root := os.Getenv("KITHLANDS_MILL_REPLAY")
	if root == "" {
		t.Skip("requires earned Quay returns")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"islands", "both"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+".json"), name)
			if p.v.Guidance != "wood_rings" {
				t.Fatal("optional order displaced next road", p.v.Guidance)
			}
			xp, gold := p.f.Progress.XP, p.f.Gold
			p.turn("pin:" + temperRoute)
			check := func(site string, local bool) {
				t.Helper()
				mintGuide(p, temperRoute, site, local)
				if p.v.Pinned != temperRoute || p.v.Guidance != temperRoute || p.f.Progress.XP != xp || p.f.Gold != gold || p.f.Marks[mintOrdered] != 0 {
					t.Fatal("pin changed the order", p.v.Pinned, p.v.Guidance)
				}
			}
			check("salt_out", false)
			save("quay")
			p.visit("salt_out")
			check(mintLift, false)
			trialCheckpoint(p, dir)
			check(mintLift, false)
			save("lift")
			pierChoice(p.campaign, mintLift, ":descend")
			check(p.f.secondToll.mint.Order.Site, true)
			save("pan")
			p.turn("pin:auto")
			if p.v.Pinned != "" || p.v.Guidance == temperRoute {
				t.Fatal("order stayed pinned")
			}
		})
	}
}
