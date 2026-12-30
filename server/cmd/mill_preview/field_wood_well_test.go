package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRootboundWell(t *testing.T) { woodBranchRuns(t, "shaft", pilotRootboundWell) }

func pilotRootboundWell(p *pilgrimage, dir string, homes, shaft int) {
	c := p.campaign
	c.t.Helper()
	pierChoice(c, c.f.woodCradle(false), ":cross")
	pierChoice(c, upperCage, ":leave")
	if !c.f.near(c.f.place(upperCage)) || c.f.anchor().Z < c.f.place(c.f.woodCradle(true)).Z {
		c.fail("early descent")
	}
	for _, j := range c.f.secondToll.wood.Jobs[2:8] {
		c.f.questItem(j.Quest.Event, j.Quest.Goal)
		c.f.questItem("done:"+j.Quest.ID, 1)
	}
	c.f.questItem(woodShaft, shaft+1)
	c.tick("")
	runRootboundWell(p, dir, homes, shaft)
}

func TestReserveWell(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the trio183.json directory")
	}
	dir := trialBandDir(t)
	p, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
	c := p.campaign
	start := c.f.Elapsed
	if c.f.Progress.Size != 3 || !c.f.done("salt_wages") || c.f.done("shoal_writ") {
		c.fail("expected post-Mint trio")
	}
	pilotShoals(p, dir, 1)
	pilotLightship(p, dir, 1)
	trialCheckpoint(p, dir)
	if c.v.Level != 20 || c.wipes > 0 {
		c.fail("missed level 20")
	}
	reserveGear(p, hold)
	mintGuide(p, "wood_rings", "salt_out", false)
	p.route("salt_out")
	pilotWood(p, dir, 1, c.f.woodIndex())
	trialCheckpoint(p, dir)
	pilotWoodYard(p, dir, 1, 1)
	trialCheckpoint(p, dir)
	reserveGear(p, hold)
	if !c.f.done("wood_line") || c.f.Marks[woodShaft] != 2 || c.f.Marks[woodRoute] != 2 {
		c.fail("missing earned tram")
	}
	pierChoice(c, woodCart, ":cross")
	pierChoice(c, c.f.woodCradle(false), ":cross")
	runRootboundWell(p, dir, 1, 1)
	trialCheckpoint(p, dir)
	reserveGear(p, hold)
	t.Logf("Earned well %.1fs XP %d lifetime %d kills %d wipes %d", c.f.Elapsed-start, c.f.Progress.XP, c.f.Progress.XP+hold.Company, c.kills, c.wipes)
}

func runRootboundWell(p *pilgrimage, dir string, homes, shaft int) {
	c := p.campaign
	c.t.Helper()
	if c.f.Progress.Size == 3 {
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: c.f.Lineup[c.f.Leader], Switch: "auto"}})
		if !c.f.allAutomatic() {
			c.fail("companions stayed on manual")
		}
	}
	start, xp, kills, travel := c.f.Elapsed, c.f.Progress.XP, c.kills, c.travel
	hunt := homes == 1 && shaft == 1
	id := fmt.Sprintf("%d%d", homes, shaft)
	for i := 21; i < 25; i++ {
		q := c.f.secondToll.wood.Jobs[i].Quest
		if i == 22 {
			mintGuide(p, q.ID, upperCage, true)
			pierChoice(c, upperCage, ":cross")
		}
		c.acceptQuest(q.ID)
		if i == 21 {
			mintGuide(p, q.ID, upperCage, true)
			yardFixture(c, "cage"+id, c.f.place(upperCage).point)
			pierChoice(c, upperCage, ":cross")
			if !c.f.near(c.f.place(lowerCage)) {
				c.fail("lift missed landing")
			}
			trialCheckpoint(p, dir)
		}
		for n := range q.Goal {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) {
				token := c.f.woodToken(i, n, k)
				if c.v.Council != nil && c.f.detourHost == s.Site {
					c.turn("reply:toll:" + s.Site + ":" + token)
				} else {
					pierChoice(c, s.Site, ":"+token)
				}
			}
			pick := 0
			switch {
			case i == 21 && n == 1 || i == 22 && n == 2 || i == 24 && n == 0:
				pick = c.f.woodIndex()
				if i == 22 {
					pick = shaft
				}
				if i == 24 {
					pick = 1
				}
				press(1 - pick)
				if c.f.progress(q) != n || c.v.Council == nil || c.v.Council.Question == "" {
					c.fail("missing correction at " + s.Site)
				}
			case i == 22 && n == 0:
				if hunt {
					pick = 1
				}
			case i == 22 && n == 1:
				if hunt {
					fightRootGuards(c)
				} else if c.f.Marks["wood:quiet"] == 0 {
					c.fail("running water failed to divert the guards")
				}
			case i == 23 && n == 1:
				for range 3 {
					press(0)
				}
				if c.f.progress(q) != n || c.f.wellDepth() != 0 {
					c.fail("bucket failed to tip")
				}
				old := "reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 0)
				press(0)
				c.turn(old)
				trialCheckpoint(p, dir)
				if c.f.wellDepth() != 3 {
					c.fail("duplicate stroke or lost water")
				}
				yardFixture(c, "inlet"+id, c.f.place(s.Site).point)
				press(0)
				if shaft == 1 {
					press(1)
					if c.f.progress(q) != n {
						c.fail("sling used press height")
					}
					press(0)
				}
				pick = 1
			case i == 24 && n == 2:
				pick = shaft ^ homes
				yardFixture(c, "graft"+id, c.f.place(s.Site).point)
				item := []string{"ration", "honey"}[pick]
				count := c.f.count(item)
				press(pick)
				c.turn("reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 1-pick))
				trialCheckpoint(p, dir)
				if c.f.count(item) != count+2 || c.f.Marks["wood:graft"] != pick+1 || c.f.progress(q) != n+1 {
					c.fail("graft choice or supplies lost")
				}
				continue
			}
			press(pick)
			if c.f.progress(q) != n+1 {
				c.fail("lost step " + s.Site)
			}
		}
		if i == 21 {
			mintGuide(p, q.ID, lowerCage, true)
			pierChoice(c, lowerCage, ":cross")
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	trialCheckpoint(p, dir)
	if !c.f.done("wood_graft") || c.wipes != 0 || !hunt && c.kills != kills {
		c.fail("failed graft return")
	}
	yardFixture(c, "linnet"+id, c.f.place("wood_linnet").point)
	if homes == 1 {
		pilotDrawroot(p, dir, shaft, id)
	} else if c.f.wellActive() || c.f.wellDefeated() {
		c.fail("forced Drawroot encounter")
	}
	pierChoice(c, lowerCage, ":cross")
	if !c.f.near(c.f.place(upperCage)) || c.f.anchor().Z < c.f.place(c.f.woodCradle(true)).Z {
		c.fail("lost ascent")
	}
	c.t.Logf("Rootbound Well homes=%d shaft=%d elapsed=%.1f travel=%.1f xp=%d kills=%d low=%d%%", homes, shaft, c.f.Elapsed-start, float64(c.travel-travel)/10, c.f.Progress.XP-xp, c.kills-kills, c.low)
}

func fightRootGuards(c *campaign) {
	c.t.Helper()
	kills := c.kills
	c.turn("engage:" + wellGnawer)
	linked := false
	for range 350 {
		if c.wipes != 0 || c.f.wellGuardsClear() {
			break
		}
		if bat, wolf := c.f.foe(wellBat), c.f.foe(wellGnawer); bat != nil && wolf != nil && bat.Chasing && wolf.Chasing {
			linked = true
		}
		if c.v.Combat {
			c.fight()
		} else if c.f.engaging == "" && linked {
			break
		} else {
			c.turn("")
		}
	}
	if !linked || !c.f.wellGuardsClear() || c.kills != kills+2 || c.wipes != 0 {
		c.fail("linked guards")
	}
}

func pilotDrawroot(p *pilgrimage, dir string, shaft int, id string) {
	c := p.campaign
	c.t.Helper()
	q := c.f.secondToll.wood.Jobs[25].Quest
	c.acceptQuest(q.ID)
	site := c.f.woodStep(25, 0).Site
	c.input(fieldCommand{Formation: "spread"})
	mintGuide(p, q.ID, site, true)
	yardFixture(c, "strike"+id, c.f.place(site).point)
	pierChoice(c, site, ":"+c.f.woodToken(25, 0, 0))
	check := ":" + c.f.woodToken(25, 1, 0)
	pierChoice(c, site, check)
	if c.f.progress(q) != 1 || !c.f.wellActive() || c.f.wellDefeated() {
		c.fail("premature knocker recovery")
	}
	pierChoice(c, lowerCage, ":cross")
	mintGuide(p, q.ID, upperCage, true)
	trialCheckpoint(p, dir)
	pierChoice(c, upperCage, ":cross")
	mintGuide(p, q.ID, site, true)
	c.visit(site)
	boss := c.f.foe(drawroot)
	if boss == nil || !c.f.wellActive() || c.f.progress(q) != 1 {
		c.fail("retreat lost the hunt")
	}
	phases := c.f.combatSpec(boss.fieldEnemy).Phases
	if len(phases) != 3 || phases[2].ResonateOnHit != (shaft == 1) {
		c.fail("wrong machine counter")
	}
	yardFixture(c, "awakened"+id, c.f.place(site).point)
	start, kills := c.f.Elapsed, c.kills
	c.turn("engage:" + drawroot)
	for range 660 {
		if c.wipes != 0 || c.f.wellDefeated() && !c.v.Combat {
			break
		}
		if c.v.Combat {
			for i, skill := range c.v.Skills {
				if skill.Owner != c.f.Leader {
					c.v.Skills[i].Locked = true
				}
			}
			c.fight()
		} else if c.f.engaging == "" && c.f.foe(drawroot) != nil {
			c.turn("engage:" + drawroot)
		} else {
			c.tick("")
		}
	}
	if c.wipes != 0 || c.kills-kills != 1 || c.f.wellActive() || !c.f.wellDefeated() || c.f.progress(q) != 1 {
		c.fail("unfinished hunt")
	}
	c.t.Logf("Drawroot shaft=%d elapsed=%.1f low=%d%% downs=%d", shaft, c.f.Elapsed-start, c.low, c.downs)
	trialCheckpoint(p, dir)
	if c.f.foe(drawroot) != nil || !c.f.wellDefeated() {
		c.fail("Drawroot revived")
	}
	pierChoice(c, site, check)
	c.visit(q.NPC)
	yardFixture(c, "knot"+id, c.f.place(q.NPC).point)
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail("missing Knot choice")
	}
	c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[shaft].ID)
	trialCheckpoint(p, dir)
	if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
		c.fail("lost Knot receipt")
	}
}

func TestWrenhookWellIndependence(t *testing.T) {
	dir := trialBandDir(t)
	for _, stage := range []string{"fresh", "legacy pipe", "legacy well", "tipped"} {
		t.Run(stage, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.Marks = map[string]int{}

			p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "water.json")}
			switch stage {
			case "fresh":
				f.Marks[woodWater] = 2
			case "legacy pipe":
				f.Marks["walk:spout"] = 2
				f.Marks[legacyWoodWater] = 2
			case "legacy well", "tipped":
				f.Marks["wood:strokes"] = 1
				f.Marks[legacyWoodWater] = 3
			}
			trialCheckpoint(p, dir)
			f = p.f
			if stage == "legacy well" || stage == "tipped" {
				if f.wellDepth() != 3 || f.ridgeState().Water != 0 {
					t.Fatal("misread unfinished dial")
				}
				f.Marks[woodWater] = 2
				if stage == "tipped" {
					for range 2 {
						f.rootWork(23, 1, 0, riverStep{})
					}
					trialCheckpoint(p, dir)
					f = p.f
					if f.wellDepth() != 0 {
						t.Fatal("reused legacy water after tipping")
					}
				}
			} else if f.wellDepth() != 0 {
				t.Fatal("pipe changed starting water")
			}
			if f.wellDepth() == 0 {
				f.rootWork(23, 1, 0, riverStep{})
			}
			f.rootWork(23, 1, 0, riverStep{})
			if !f.rootWork(23, 1, 1, riverStep{}) {
				t.Fatal("not calibrated")
			}
			trialCheckpoint(p, dir)
			if p.f.wellDepth() != 4 || p.f.ridgeOutlet() != 1 || p.f.ridgeState().Water != 2 {
				t.Fatal("lost the well or school choice")
			}
		})
	}
}
