package main

import (
	"os"
	"path/filepath"
	"strings"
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
			d := p.f.secondToll.mint.Order
			p.visit(d.Site)
			choose := func(prefix string) {
				t.Helper()
				if p.v.Council != nil {
					for _, a := range p.v.Council.Replies {
						if strings.Contains(a.ID, ":"+prefix+":") {
							p.turn("reply:" + a.ID)
							return
						}
					}
				}
				t.Fatal("missing offer", prefix, p.v.Council)
			}
			choose("order")
			p.turn("pin:" + temperRoute)
			row := mintGuideEntry(t, p.v, temperRoute)
			if p.v.Guidance != temperRoute || row.Level != d.Recut.Level || !strings.Contains(row.Description, d.Recut.Missing) || !strings.HasPrefix(row.Objective, p.f.hero(p.f.Lineup[p.f.Leader]).Name+" · ") {
				t.Fatal("missing refit directions", row)
			}
			save("refit")
			p.visit(d.Site)
			choose("recut")
			if p.f.Marks[mintRecut] != 1 || p.v.Pinned == temperRoute || p.f.canTrackPan() {
				t.Fatal("stale pan marker", p.v.Message)
			}
			p.turn("pin:" + temperRoute)
			if p.v.Pinned == temperRoute {
				t.Fatal("reopened finished order")
			}
		})
	}
}
