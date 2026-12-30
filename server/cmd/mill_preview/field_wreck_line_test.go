package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedWreckLine(t *testing.T) {
	root := os.Getenv("KITHLANDS_WRECK_MINT")
	ready := os.Getenv("KITHLANDS_WRECK_REPLAY")
	if root == "" && ready == "" {
		t.Skip("requires Mint departures or Wreck line saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"preset", "auto", "solo"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(ready, mode+"-line.json")
			if ready == "" {
				side, name, size := 1, "trio", 3
				if mode == "solo" {
					side, name, size = 0, "solo", 1
				}
				p := trialMintRoad(t, filepath.Join(root, name+"183.json"), dir, size)
				p.continuous, p.skipBunks = true, true
				p.roles = &roadRoles{}
				p.pressure = &partyPressure{}
				if mode != "solo" {
					p.roadOrders(mode)
				}
				pilotShoalRoute(p, dir, side, nil, "", "shoal_tow")
				s := p.f.shoalStep(7, 0)
				pierChoice(p.campaign, s.Site, ":"+p.f.shoalAnswer(7, 0, s.Correct, s))
				path = filepath.Join(t.TempDir(), mode+"-line.json")
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					path = filepath.Join(out, mode+"-line.json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
				}
				if err := p.f.save(path); err != nil {
					t.Fatal(err)
				}
			}
			approaches := []string{"active", "idle"}
			if mode != "solo" {
				approaches = append(approaches, "spread")
			}
			for _, approach := range approaches {
				t.Run(approach, func(t *testing.T) {
					p, save := earnedDrillWithGame(t, trialGame20(t), dir, path, mode+"-"+approach)
					c := p.campaign
					f := c.f
					c.pressure = &partyPressure{}
					c.patrolCasts = map[string]int{}
					c.patrolImpacts = map[string]int{}
					c.patrolStops = map[string]int{}
					c.companionsOnly = approach != "active"
					c.soloBasics = approach != "active"
					if mode != "solo" {
						c.roles = &roadRoles{}
					}

					rock := f.place(f.shoalStep(7, 1).Site).point
					c.input(fieldCommand{Go: true, point: rock})
					snapped := false
					for k := 0; k < 500 && c.wipes == 0; k++ {
						if c.v.Combat {
							if e := f.foe(wreckHound); !snapped && e != nil && f.lineTaut(e) {
								snapped = true
								save("snap")
								if approach == "spread" {
									c.input(fieldCommand{Formation: "spread"})
								}
							}
							c.fight()
						} else if c.combat > 0 {
							break
						} else {
							c.tick("")
						}
					}
					t.Logf("Wreck %s %s kills=%d downs=%d wipes=%d low=%d duration=%.1fs hp=%v mana=%.1f casts=%v hits=%v stops=%v", mode, approach, c.kills, c.downs, c.wipes, c.low, float64(c.combat)/10, f.Progress.HP, f.Mana[2], c.patrolCasts, c.patrolImpacts, c.patrolStops)
					if approach == "active" && (c.wipes != 0 || c.kills != 1) {
						c.fail("lost line")
					}
					if mode == "solo" && c.patrolCasts[f.secondToll.shoals.Hawser.Snap.Name] > 0 {
						c.fail("solo snagged line")
					}
					if mode == "preset" && c.kills == 1 {
						followWreckToReef(c, approach)
					}
				})
			}
		})
	}
}

func followWreckToReef(c *campaign, approach string) {
	f := c.f
	c.soloBasics, c.companionsOnly = false, false
	start := f.Elapsed
	q := f.secondToll.shoals.Jobs[7].Quest
	for n := 1; n < q.Goal; n++ {
		s := f.shoalStep(7, n)
		pierChoice(c, s.Site, ":"+f.shoalAnswer(7, n, s.Correct, s))
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	c.acceptQuest("shoal_reef")
	s := f.shoalStep(8, 0)
	pierChoice(c, s.Site, ":"+f.shoalAnswer(8, 0, s.Correct, s))
	c.t.Logf("Bell after %s %.1fs later HP=%v mana=%.1f outside heals=%d", approach, f.Elapsed-start, f.Progress.HP, f.Mana[2], c.pressure.out)
	s = f.shoalStep(8, 1)
	pierChoice(c, s.Site, ":"+f.shoalAnswer(8, 1, s.Correct, s))
	if c.wipes != 0 || f.progress(f.secondToll.shoals.Jobs[8].Quest) != 2 {
		c.fail("failed reef crossing")
	}
}

func TestWreckLine(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "line.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	i, dog := f.liveFoe(wreckHound)
	if dog == nil {
		t.Fatal("missing wreck guard")
	}
	h := f.secondToll.shoals.Hawser
	patrol := f.currentPatrol(i)
	center := dog.add(point{X: -3})
	f.warpInFormation(center)
	f.Target = dog.ID
	dog.Chasing = true
	dog.Hits = 2
	dog.Threat[0] = 10
	f.Members[1] = center.add(point{X: -3})
	f.Members[2] = center.add(point{X: -6})
	f.markCast(dog, patrol.Opener.Name, .1, patrol.Opener.Radius, center)
	warning := f.frame(false).Enemies[i]
	if !warning.PriorityWarning || warning.CastWarning != fmt.Sprintf(h.Warn, h.Snap.Radius) {
		t.Fatal("missing line warning", warning.CastWarning)
	}
	f.advanceFoe(i, .1)
	warning = f.frame(false).Enemies[i]
	if !f.lineTaut(dog) || !warning.PriorityWarning || warning.CastWarning != fmt.Sprintf(h.Snap.Warning, h.Brace) || warning.ImpactSlots&2 == 0 {
		t.Fatal("missing burn", dog.Cast, warning.CastWarning, warning.ImpactSlots)
	}
	trialCheckpoint(p, dir)
	f = p.f
	dog = f.foe(wreckHound)
	if !f.lineTaut(dog) || f.currentPatrol(i).FollowUp.Name != h.Snap.Name {
		t.Fatal("lost warning during rescue")
	}
	ordinary := f.strikeWithBalance(dog, 0, 100, "attack", &talentFractions{}, dog.Remaining+1)
	braced := f.strikeWithBalance(dog, 0, 100, "attack", &talentFractions{}, 0)
	if braced >= ordinary {
		t.Fatal("taut line has no protection")
	}
	if f.stopCast(dog) != h.Snap.Name || f.lineTaut(dog) {
		t.Fatal("interrupt failed")
	}
	dog.Stun = 0
	f.Members[1] = center.add(point{X: -6})
	f.markCast(dog, patrol.Opener.Name, .1, patrol.Opener.Radius, center)
	f.advanceFoe(i, .1)
	if dog.Cast != patrol.FollowUp.Name {
		t.Fatal("isolated leap lost original bite", dog.Cast)
	}
}
