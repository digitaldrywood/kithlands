package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFreshTwenty(t *testing.T) {
	orchard := os.Getenv("KITHLANDS_FRESH_TWENTY") == "orchard"
	if !orchard && os.Getenv("KITHLANDS_FRESH_TWENTY") != "1" {
		t.Skip("set KITHLANDS_FRESH_TWENTY=1 or orchard for an uninterrupted expedition from a blank roster")
	}
	for _, key := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+key, "1")
	}
	for _, key := range []string{"COAL", "HOUSE", "CROWN_BAIT", "HANDLINE", "PRESS"} {
		t.Setenv("KITHLANDS_"+key, "")
	}
	frontier := os.Getenv("KITHLANDS_CROSS_FRONTIER") == "1"
	var dir string
	if frontier {
		dir = frontierBandDir(t)
	} else {
		dir = trialBandDir(t)
	}
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			var g *game
			if frontier {
				g, _ = frontierGame(t, dir)
			} else {
				g = trialGame20(t)
			}
			c := pilotFounderRules(t, "cleave", &journeyBudget{}, g, dir)
			f := c.f
			c.provisioned = side == 0
			c.fullStories = os.Getenv("KITHLANDS_FULL_STORIES") == "1"
			if os.Getenv("KITHLANDS_MANEUVER") == "1" {
				c.maneuvers = &maneuverLog{name: name}
			}
			if side == 1 && os.Getenv("KITHLANDS_PARTY_KIT") == "1" {
				c.partyKit = &partyKitPilot{suggest: true, members: map[string]*kitPressure{}}
			}
			p := pilotWinterRules(c, name, false, dir)
			if !f.done("salt_wages") || f.Progress.Size != 1+2*side || f != p.f || !p.continuous {
				p.fail("lost the fresh journey before leaving the Mint")
			}
			t.Logf("Mint %.1fs L%d XP %d downs %d wipes %d", f.Elapsed, p.v.Level, f.Progress.XP, p.downs, p.wipes)
			if out := os.Getenv("KITHLANDS_MINT_SOURCES"); out != "" {
				if p.v.Level != 15 || f.done("coal_wind") || f.done(shoalPass) {
					t.Fatal("expected level 15 at the Mint before departure")
				}
				source := filepath.Join(out, name+"183.json")
				if err := f.writeSave(source, os.Link); err != nil {
					t.Fatal(err)
				}
				snapshot, err := trialGame20(t).newField(dir, source)
				if err != nil {
					t.Fatal(err)
				}
				if snapshot.level() != 15 || !snapshot.done("salt_wages") || snapshot.Lineup != f.Lineup || snapshot.Progress.Size != f.Progress.Size || snapshot.Progress.XP != f.Progress.XP || snapshot.XPCredit != f.XPCredit {
					t.Fatal("lost Mint progress when opening the trial snapshot")
				}
				for id, before := range f.Masteries {
					if snapshot.Masteries[id] != before {
						t.Fatal("changed hero at the Mint", id)
					}
				}
			}
			p.provisioned = true
			p.roadStories = c.fullStories || os.Getenv("KITHLANDS_ROAD_STORIES") == "1"
			p.skipBunks = os.Getenv("KITHLANDS_CARRY_SUPPLIES") == "1"
			before := *p.budget
			end, road := "shoal_light", "Lightship"
			if orchard {
				end, road = "coal_roof", "Orchard"
				if side == 1 {
					p.roadOrders("auto")
					p.roadAid = &roadRecovery{packed: true}
					p.fittings = roadFittings(false)
				}
				if frontier {
					orchardToReach(p, dir, side, bandReserve{}, true)
				} else {
					orchardPassage(p, dir, side, bandReserve{}, true)
				}
			} else {
				if side == 1 && os.Getenv("KITHLANDS_FIXED_FITTINGS") != "1" {
					p.fittings = roadFittings(true)
				}
				pilotShoals(p, dir, side)
				pilotLightship(p, dir, side)
			}
			if !f.done(end) || f != p.f || p.v.Level < 20 || !frontier && p.v.Level != 20 || f.Progress.XP < f.rules.Levels[19] {
				p.fail("incomplete fresh journey")
			}
			t.Logf("%s %.1fs L%d XP %d combat %.1fs kills %d downs %d wipes %d", road, f.Elapsed, p.v.Level, f.Progress.XP, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.downs, p.wipes)
			b := p.budget
			t.Logf("After Mint %s %s stops=%d meals=%d drinks=%d aid=%d downs=%d wipes=%d", road, name, b.rests-before.rests, b.food-before.food, b.water-before.water, b.aid-before.aid, p.downs, p.wipes)
			if log := c.maneuvers; log != nil {
				t.Logf("Class actions by rank %v", log.counts)
				if log.counts[0] == 0 || log.counts[1] == 0 {
					p.fail("missing class rank")
				}
			}
			if kit := c.partyKit; kit != nil {
				fits := kit.choices
				if fits == 4 {
					if replacement := f.payrollFitting(); replacement != "" {
						t.Logf("Party fitting in place of salt_cove: %s", replacement)
						fits++
					}
				}
				t.Logf("Party fittings %d", fits)
				if fits < 5 {
					p.fail("missed fitting choices")
				}
				for _, h := range p.v.Party {
					worn := len(f.rewardLoadout(f.hero(h.HeroID)).worn)
					t.Logf("Return %s worn %d pressure %+v", h.HeroID, worn, kit.members[h.HeroID])
					if worn < 2 {
						p.fail("companion without an upgrade")
					}
				}
			}
			if frontier {
				pilotFrontier(p, dir, side)
				snapshot := func(stage string) {
					if out := os.Getenv("KITHLANDS_FRONTIER_SOURCES"); out != "" {
						file := filepath.Join(out, road+"-"+name+"-"+stage+".json")
						if err := f.writeSave(file, os.Link); err != nil {
							t.Fatal(err)
						}
					}
				}
				snapshot("punt")
				pilotUpperShelf(p, dir, side)
				if p.f != f || !p.continuous || f.Progress.Size != 1+2*side || !f.done("basin_relief") || f.level() < 26 || p.wipes > 0 {
					p.fail("lost the fresh journey before the second rescue")
				}
				snapshot("relief")
				pilotBasinKitchen(p, dir, side)
				if p.f != f || !p.continuous || f.Progress.Size != 1+2*side || p.wipes != 0 {
					p.fail("lost the fresh party on the tow")
				}
				snapshot("tow")
				if os.Getenv("KITHLANDS_FISH_LADDER") == "1" {
					pilotTowReturn(p, dir, side, snapshot)
					snapshot("refuge")
					if os.Getenv("KITHLANDS_PALE_LOAD") == "1" {
						pilotPaleLoad(p, dir, side, snapshot)
						if p.f != f || !p.continuous || f.Progress.Size != 1+2*side || p.wipes != 0 {
							p.fail("lost the crew on the crossing")
						}
						snapshot("crossing")
					}
				}
			}
			p.continuous = false
			p.checkpoint("Fresh " + road + " return")
			if os.Getenv("KITHLANDS_PALE_LOAD") == "1" && (!p.f.done(paleCase) || p.f.level() < 29 || p.f.Marks[palePip] != f.Marks[palePip] || p.f.Marks[paleFruit] != f.Marks[paleFruit]) {
				t.Fatal("lost shipment on reload")
			}
			if frontier && os.Getenv("KITHLANDS_FISH_LADDER") == "1" && (!p.f.done(combQuest) || p.f.level() < 28 || p.f.Marks[combCut] != f.Marks[combCut] || p.f.Progress.XP != f.Progress.XP) {
				t.Fatal("lost fish ladder on reload")
			}
			if frontier && (p.f.level() < 27 || p.f.Marks[sieveSupper] != 1 || !p.f.done(p.f.secondToll.basin.Jobs[basinTow].Quest.ID) || !p.f.done("basin_relief") || !p.f.done(shelfBell) || !p.f.done(shelfPost) || p.f.level() != f.level() || p.f.TalentPlan.OpenThrough != len(f.rules.Levels)) {
				t.Fatal("lost frontier build")
			}
			if c.fullStories && os.Getenv("KITHLANDS_APPRENTICE_ROUTE") != "" && (!p.f.done(acrossID) || !p.f.done(doorQuest)) {
				p.fail("missing apprentice or rescue on return")
			}
			if c.fullStories && (!p.f.done(lineQuest) || !p.f.done(stitchQuest) || !p.f.knowsPattern(p.f.secondToll.works.rescue.Recipe) || !orchard && !p.f.done(flagQuest)) {
				p.fail("lost rescue or quarantine progress on return")
			}
			if p.roadStories {
				if orchard {
					if !p.f.done(sliceQuest) || !p.f.knowsPattern(p.f.secondToll.coal.slice.Recipe) || p.f.Marks[sliceCrew] != side+1 {
						p.fail("lost crew or crust after return")
					}
				} else if !p.f.done(holdRescue) || p.f.PaidQuests[holdRescue].GearID == "" {
					p.fail("lost hold rescue on return")
				}
			}
		})
	}
}
