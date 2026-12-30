package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSoloLining(t *testing.T) {
	dir := trialBandDir(t)
	for i, site := range []string{shoalPrefix + "cod", lightFerry} {
		t.Run(site, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "solo.json")}
			trialCheckpoint(p, dir)
			f = p.f
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place(site).point)
			d := &f.secondToll.shoals
			for _, job := range d.Jobs[:10] {
				f.questItem("done:"+job.Quest.ID, 1)
			}
			q := d.Jobs[ferryCutJobs[i]].Quest
			q.Companion = f.Lineup[0]
			g := f.keepsakeGear(q, q.Keepsake.Affixes[i])
			f.Serial++
			f.storeGear(g)
			f.commerce("equip:" + g.ID)
			if _, fits := f.ferryFittings(site); len(fits) > 0 {
				t.Fatal("unreceipted order")
			}
			f.recordPayout(q.ID, questPayout{GearID: g.ID, GearHeroID: q.Companion, Name: q.Name})
			_, fits := f.ferryFittings(site)
			if len(fits) != 1 {
				t.Fatal("no solo order")
			}
			fit := fits[0]
			cost := d.Outfit.Cuts[i].Price
			f.Gold = cost - 1
			review := func() { f.shoalReply(site, fit.ticket) }
			buy := func() { f.shoalReply(site, fit.ticket+":buy") }
			review()
			buy()
			if f.Gold != cost-1 || f.Marks[secondCut] != 0 {
				t.Fatal("charged without gold")
			}
			f.Gold = cost
			review()
			fit.original.Locked = true
			buy()
			fit.original.Locked = false
			review()
			f.stampUpgrade(fit.original)
			fit.original.Gem = f.economy.Artifice.Socket["forge"].Name
			fit.original.Enchant = f.economy.Artifice.Enchant["forge"].Name
			buy()
			if f.Gold != cost || f.Marks[secondCut] != 0 {
				t.Fatal("stale or locked fit")
			}
			_, fits = f.ferryFittings(site)
			if len(fits) != 1 {
				t.Fatal("missing refreshed fitting")
			}
			fit = fits[0]
			review()
			buy()
			buy()
			if f.Gold != 0 || *fit.original != fit.gear || fit.gear.Gem != "Starfall" || fit.gear.Enchant != "Briarsteel" || f.clothWearer() != 0 || f.Marks[sailLining] != i+1 {
				t.Fatal("lost original effects or owner")
			}
			f.commerce("equip:" + g.ID)
			if f.clothWearer() != -1 {
				t.Fatal("kept benefit after removal")
			}
		})
	}
}

func TestEarnedSoloLining(t *testing.T) {
	root := os.Getenv("KITHLANDS_SOLO_LOFT")
	if root == "" {
		t.Skip("set KITHLANDS_SOLO_LOFT to earned solo Lightship ferry saves")
	}
	dir := trialBandDir(t)
	for _, hero := range []string{"rook-flame", "mira-spring"} {
		t.Run(hero, func(t *testing.T) {
			var hits [2]int
			for i, mode := range []string{"free", "lined"} {
				ok := t.Run(mode, func(t *testing.T) {
					p := trialMintRoad(t, filepath.Join(root, hero+"-ferry.json"), dir, 1)
					c, f := p.campaign, p.f
					save := func(tag string) {
						if out := os.Getenv("KITHLANDS_LINING_PROOF"); out != "" {
							if err := p.f.writeSave(filepath.Join(out, hero+"-"+mode+"-"+tag+".json"), os.Link); err != nil {
								t.Fatal(err)
							}
						}
					}
					c.visit(lightFerry)
					_, fits := f.ferryFittings(lightFerry)
					if len(fits) != 1 {
						t.Fatal("missing mantle")
					}
					fit := fits[0]
					cut := f.secondToll.shoals.Outfit.Cuts[1]
					gold, qty := f.Gold, len(f.Equipment)
					replyPier(c, lightFerry, fit.ticket)
					if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, fit.delta) || !strings.Contains(c.v.Council.Clue, cut.Benefit) || !strings.Contains(c.v.Council.Replies[0].Label, fmt.Sprintf("%dg", cut.Price)) {
						c.fail("missing preview")
					}
					if i == 1 {
						replyPier(c, lightFerry, ":buy")
						if f.Gold != gold-cut.Price || len(f.Equipment) != qty || *fit.original != fit.gear || f.clothWearer() != 0 {
							c.fail("wrong fitting or charge")
						}
						save("fitted")
					} else {
						replyPier(c, lightFerry, ":back")
						if f.Gold != gold || f.Marks[secondCut] != 0 || f.clothWearer() != -1 {
							c.fail("lost free route")
						}
					}
					t.Logf("%s offered %s for %dg, spent %dg", hero, fit.delta, cut.Price, gold-f.Gold)
					trialCheckpoint(p, dir)
					f = p.f
					p.continuous = true
					pilotLightshipEnd(p, dir, 0, func() {
						c.visit("shoal_bunk")
						c.visit(lightReturn)
						save("loft")
						shot := filepath.Join(t.TempDir(), "before-shot.json")
						if err := f.writeSave(shot, os.Link); err != nil {
							t.Fatal(err)
						}
						hits[i] = soakLoftShot(t, dir, shot)
						replyPier(c, lightReturn, ":loft:ask")
						replyPier(c, lightReturn, ":loft:call")
						for n := 0; n < 1000 && c.v.Combat && c.wipes == 0; n++ {
							c.fight()
						}
						if f.Marks[loftRun] != loftSafe+2*i || c.wipes != 0 {
							c.fail("lost collector outcome")
						}
					})
					p.continuous = false
					trialCheckpoint(p, dir)
					if p.v.Level != 20 || !p.f.done("shoal_light") {
						t.Fatal("did not reach the end")
					}
				})
				if !ok {
					return
				}
			}
			if hits[0] <= hits[1] || hits[1] <= 0 {
				t.Fatalf("no protection on matched first hit %v", hits)
			}
		})
	}
}

func soakLoftShot(t *testing.T, dir, path string) int {
	t.Helper()
	p := trialMintRoad(t, path, dir, 1)
	c, f := p.campaign, p.f
	pierChoice(c, lightReturn, ":loft:ask")
	replyPier(c, lightReturn, ":loft:call")
	hp := f.Progress.HP[0]
	for n := 0; n < 100 && c.v.Combat && f.Progress.HP[0] == hp; n++ {
		c.tick("")
	}
	hit := hp - f.Progress.HP[0]
	t.Logf("First unguarded hit %d, %d HP left", hit, f.Progress.HP[0])
	return hit
}
