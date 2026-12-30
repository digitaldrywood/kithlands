package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedCoilSling(t *testing.T) {
	root := os.Getenv("KITHLANDS_COIL_MINT")
	replay := os.Getenv("KITHLANDS_COIL_REPLAY")
	if root == "" && replay == "" {
		t.Skip("requires Mint departures or earned tongs saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"preset", "auto", "solo"} {
		t.Run(mode, func(t *testing.T) {
			source := filepath.Join(replay, mode+"-tongs.json")
			if replay == "" {
				side, name := 1, "trio"
				if mode == "solo" {
					side, name = 0, "solo"
				}
				p := wireCrewPilot(t, dir, filepath.Join(root, name+"183.json"), side)
				p.pressure = &partyPressure{}
				if side == 1 {
					p.roles = &roadRoles{}
					p.roadOrders(mode)
				}
				approachYard(p, side)
				pilotYard(p, dir, false, 4)
				pierChoice(p.campaign, coalTram, ":out")
				d := &p.f.secondToll.coal.Sounding
				pitch := d.Jobs[0].Quest
				p.acceptQuest(pitch.ID)
				for n := range pitch.Goal {
					s := p.f.sowStep(&d.Jobs[0], n)
					pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
				}
				p.visit(pitch.NPC)
				p.claim(pitch.ID)
				p.acceptQuest(coilQuest)
				s := p.f.sowStep(&d.Jobs[1], 0)
				pierChoice(p.campaign, s.Site, fmt.Sprintf(":0:%d", s.Correct))
				p.saveMintGuide(mode + "-tongs")
				trialCheckpoint(p, dir)
				source = p.path
			}
			stances := []string{"active", "idle"}
			if mode == "preset" {
				stances = append(stances, "guard")
			}
			for _, stance := range stances {
				t.Run(stance, func(t *testing.T) {
					p, save := earnedDrillWithGame(t, trialGame20(t), dir, source, mode+"-"+stance)
					f := p.f
					c := p.campaign
					if mode != "solo" {
						c.roles = &roadRoles{}
					}
					c.pressure = &partyPressure{}
					c.patrolCasts = map[string]int{}
					c.patrolImpacts = map[string]int{}
					c.patrolStops = map[string]int{}
					c.soloBasics = stance == "idle"
					c.companionsOnly = c.soloBasics
					j := &f.secondToll.coal.Sounding.Jobs[1]
					s := f.sowStep(j, 1)
					c.input(fieldCommand{Go: true, point: f.place(s.Site).point})
					c.ignoreCounters = stance == "guard"
					fired := false
					countered := false
					for k := 0; k < 500 && c.wipes == 0; k++ {
						if c.v.Combat {
							if e := f.foe(sowWire); e != nil && e.Cast == f.secondToll.coal.Sounding.Sling.Name {
								if !fired {
									save("shot")
									fired = true
								}
								if c.ignoreCounters {
									if e.Remaining > 1.7 {
										c.tick("")
										continue
									}
									if f.inChallengeReach(e, 0) && c.v.Skills[1].Reason == "" {
										c.turn("guard")
										countered = !liveBlast(e) && f.Shield > 0
										continue
									}

								}
							}
							c.fight()
						} else if c.combat > 0 {
							break
						} else {
							c.tick("")
						}
					}
					t.Logf("Robber %s %s wire=%d kills=%d downs=%d hp=%v mana=%.1f casts=%v hits=%v stops=%v", mode, stance, f.Marks[coilCopperMark], c.kills, c.downs, f.Progress.HP, f.Mana[2], c.patrolCasts, c.patrolImpacts, c.patrolStops)
					if mode == "preset" && stance == "active" && fired && c.patrolStops[f.secondToll.coal.Sounding.Sling.Name] == 0 {
						c.fail("missed parting interrupt")
					}
					if c.ignoreCounters && (!countered || f.Marks[coilCopperMark] != copperSaved) {
						c.fail("failed deliberate counter " + stance)
					}
					if stance == "active" && (c.kills != 1 || c.wipes != 0) {
						c.fail("lost wire")
					}
					if stance == "active" && f.Marks[coilCopperMark] == copperSaved {
						playCopperRelay(c, mode, save)
					}
				})
			}
		})
	}
}

func TestCoilCrossfire(t *testing.T) {
	dir := trialBandDir(t)
	old := marchingTrio(t)
	old.openSchool()
	old.awardXP(old.rules.Levels[14] - old.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: old, low: 100}, path: filepath.Join(t.TempDir(), "robber.json")}
	trialCheckpoint(p, dir)
	f := p.f
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, id := range []string{diveFinal, "coal_brake", "coal_water", "coal_lift", "coal_pitch"} {
		f.questItem("done:"+id, 1)
	}
	f.questItem("accepted:"+coilQuest, 1)
	f.Marks[leatStep], f.Marks[leatBell] = leatClear, 1
	d := &f.secondToll.coal.Sounding
	j := &d.Jobs[1]
	f.questItem(j.Quest.Event, 1)
	i, e := f.liveFoe(sowWire)
	if e == nil || !f.savingCopper() || f.sowStep(j, 1).Task != d.Copper.Lead {
		t.Fatal("missing lead")
	}
	f.warpInFormation(e.add(point{Z: -2}))
	f.Members[1] = e.add(point{Z: -7})
	f.Members[2] = e.add(point{Z: -9})
	e.Chasing = true
	e.HP = e.MaxHP / 2
	e.Hits = 2
	e.Threat[0] = 20
	if f.crossfireShot(e) {
		t.Fatal("sole attacker provoked return fire")
	}
	e.Threat[1] = 5
	e.Bind = 2
	if f.crossfireShot(e) || e.Hits != 3 {
		t.Fatal("root did not stop the shot")
	}
	e.Bind = 0
	e.Hits = 2
	if !f.crossfireShot(e) || e.AOEZ != f.Members[1].Z || e.Remaining < 2 {
		t.Fatal("wrong shooter marked")
	}
	w := f.frame(false).Enemies[i]
	if !w.PriorityWarning || w.CastWarning != d.Copper.Shot || w.ImpactSlots&2 == 0 {
		t.Fatal("shot unclear", w.CastWarning, w.ImpactSlots)
	}
	trialCheckpoint(p, dir)
	f = p.f
	e = &f.Foes[i]
	if e.Cast != d.Sling.Name || !f.savingCopper() {
		t.Fatal("shot lost after reload")
	}
	saved := *e
	f.resolveCast("guard", e)
	f.advanceFoe(i, combatStep)
	if liveBlast(e) || f.Progress.Message != d.Copper.Pinned {
		t.Fatal("failed pin", f.Progress.Message)
	}
	f.Shield = 0
	*e = saved
	f.resolveCast("interrupt", e)
	if liveBlast(e) || f.slingShot(e, f.anchor()) {
		t.Fatal("interrupted shot repeated")
	}
	*e = saved
	for i := range f.Progress.Size {
		f.Members[i] = e.add(point{Z: -1})
	}
	for liveBlast(e) {
		f.advanceFoe(i, combatStep)
	}
	if f.Marks[coilCopperMark] != 0 {
		t.Fatal("avoided shot fused the wire")
	}
	*e = saved
	f.Members[1] = point{e.AOEX, e.AOEZ}
	for liveBlast(e) {
		f.advanceFoe(i, combatStep)
	}
	f.resolveHit(e, 0, e.HP+200, "attack", "", false)
	if f.Marks[coilCopperMark] != copperBurnt || f.sowStep(&f.secondToll.coal.Sounding.Jobs[1], 1).Line != d.Copper.Burnt {
		t.Fatal("shot hit but wire remained usable")
	}
	f.questItem(j.Quest.Event, 1)
	f.setCoilRelay(relayBrace)
	s, ok := f.coilRelayStop()
	if !ok {
		t.Fatal("missing arch")
	}
	f.warpInFormation(f.place(s.Site).point)
	d = &f.secondToll.coal.Sounding
	j = &d.Jobs[1]
	f.setCount(d.Relay.Item, 0)
	for _, v := range []string{"relay:wire", "relay:2:0"} {
		f.coilRelayReply(j, s, s.Site, v)
		if f.Marks[relayProgress] != relayBrace || f.Marks[relayGround] != 0 || f.count(d.Relay.Item) != 0 {
			t.Fatal("accepted missing resource", v)
		}
	}
	f.coilRelayReply(j, s, s.Site, "relay:2:1")
	if f.Marks[relayProgress] != relayDrain {
		t.Fatal("vents unavailable after lost wire")
	}
	f.Marks[coilCopperMark] = copperScreen
	f.Marks[relayProgress] = relayEast
	for i, patrol := range f.world.Patrols {
		if relayEnemy(patrol.ID) < 3 {
			continue
		}
		guard := f.currentPatrol(i)
		if guard.Opener.Warning != d.Copper.Screen || guard.nextStrike(guard.Opener.Name, 3) != nil || guard.Opener.VolleyBeyond != 0 || guard.Opener.FollowOnCrowd || patrol.FollowUp == nil {
			t.Fatal("unprotected east relay", patrol.ID)
		}
	}
}

func playCopperRelay(c *campaign, mode string, save func(string)) {
	c.t.Helper()
	f := c.f
	d := &f.secondToll.coal.Sounding
	s := f.sowStep(&d.Jobs[1], 1)
	if s.Line != d.Copper.Saved {
		c.fail("missing copper result")
	}
	pierChoice(c, s.Site, ":1:1")
	iron, xp := f.count(d.Relay.Item), f.Progress.XP
	for range 5 {
		stage := f.Marks[relayProgress]
		if stage == relaySafe {
			break
		}
		if stage == relayEast {
			checked := false
			for i := range f.Foes {
				if relayEnemy(f.Foes[i].ID) != f.Marks[relayGuard] || f.Marks[relayGuard] == 0 {
					continue
				}
				p := f.currentPatrol(i)
				if (mode == "preset") != (p.FollowUp != nil) || (mode == "preset") != (p.Opener.VolleyBeyond > 0 || p.Opener.FollowOnCrowd) {
					c.fail("east guard volley inconsistent")
				}
				checked = true
			}
			if !checked {
				c.fail("missing east guard")
			}
		}
		s, ok := f.coilRelayStop()
		if !ok {
			c.fail("missing relay")
		}
		c.visit(s.Site)
		s, _ = f.coilRelayStop()
		if stage == relayBrace {
			save("arch")
			if s.Line != d.Copper.Choice {
				c.fail("missing wire choice")
			}
			switch mode {
			case "preset":
				replyPier(c, s.Site, ":relay:wire")
			case "auto":
				replyPier(c, s.Site, ":relay:2:0")
			default:
				replyPier(c, s.Site, ":relay:2:1")
			}
			continue
		}
		replyPier(c, s.Site, fmt.Sprintf(":relay:%d:%d", stage, s.Correct))
	}
	spent := iron - f.count(d.Relay.Item)
	c.t.Logf("Relay %s ground=%d copper=%d spent=%d iron hp=%v mana=%.1f", mode, f.Marks[relayGround], f.Marks[coilCopperMark], spent, f.Progress.HP, f.Mana[2])
	if f.Marks[relayProgress] != relaySafe || f.Progress.XP != xp || c.wipes != 0 || mode == "auto" && spent != 1 || mode != "auto" && spent != 0 || mode == "preset" && f.Marks[coilCopperMark] != copperGround || mode != "preset" && f.Marks[coilCopperMark] != copperScreen {
		c.fail("wrong ground")
	}
}
