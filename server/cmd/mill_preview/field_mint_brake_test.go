package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func startMintBrake(t *testing.T, f *fieldSession, valve int) (int, *foeState) {
	t.Helper()
	i, e := f.liveFoe(mintSeizer)
	f.warp(e.point)
	f.Target = e.ID
	f.Marks[mintValve] = valve
	e.HP, e.Hits, e.Timer, e.Chasing = e.MaxHP/2, 2, 0, true
	e.Threat[0] = 100
	f.advanceFoe(i, .01)
	if !e.BraceSpent || e.Cast != f.bracedTraps[e.ID].FollowUp.Name {
		t.Fatal("lone combatant skipped the return", e.Cast)
	}
	return i, e
}

func TestMintBrakeClasses(t *testing.T) {
	seen := map[string]bool{}
	for _, h := range fresh(t).heroes {
		for _, opt := range h.Classes {
			if seen[opt.ID] {
				continue
			}
			seen[opt.ID] = true
			t.Run(opt.ID, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + opt.ID + ":Rowan"})
				f.endSolo()
				f.awardXP(f.rules.Levels[13] - f.Progress.XP)
				f.rest(&f.Progress)
				if f.hero(h.ID).ClassID != opt.ID || f.Company[0].Role != opt.Role {
					t.Fatal("wrong class")
				}
				pressMintBrake(t, f)

			})
		}
	}
}

func TestMintBrakePartyCasts(t *testing.T) {
	for _, lead := range []int{striker, healer} {
		f := mintPilot(t, true).f
		f.handoff(lead)
		pressMintBrake(t, f)
	}
}

func pressMintBrake(t *testing.T, f *fieldSession) {
	t.Helper()
	i, e := startMintBrake(t, f, 1)
	f.Progress.HP[0] /= 2
	id := [3]string{"guard", "spark", "mend"}[f.roleOrder(f.Company[f.Leader].Role)]
	skill := f.readiness(f.ability(f.tacticSkill(id)))
	hint := f.frame(false).Enemies[i]
	if hint.WarningSkill != id || !hint.PriorityWarning || !strings.Contains(hint.CastWarning, skill.Name) || !strings.Contains(f.mintStep(1, 2).Line, hint.CastWarning) {
		t.Fatal("missing class warning", hint.CastWarning, skill.Name)
	}
	if skill.Reason != "" {
		t.Fatal(skill.Name, skill.Reason)
	}
	wait := skill.Duration + f.secondToll.mint.Brake.Window/2
	if wait > e.Remaining {
		t.Fatal("no cast window", skill.Name)
	}
	t.Logf("%s duration %.2f, press at %.2f remaining", skill.Name, skill.Duration, wait)
	f.advanceFoe(i, e.Remaining-wait)
	f.cast(id)
	for f.Casting.Remaining > 0 && liveBlast(e) {
		f.advanceManualCasts(combatStep)
		f.advanceFoe(i, combatStep)
	}
	if liveBlast(e) || e.Stun <= 0 || f.events[len(f.events)-1].StoppedCast != f.bracedTraps[e.ID].FollowUp.Name || f.Progress.Message != f.secondToll.mint.Brake.Stopped {
		t.Fatal("missed counter", e.Cast, e.Remaining, e.Stun, f.Progress.Message)
	}
}

func TestMintBrakeVent(t *testing.T) {
	for _, v := range []int{1, 2} {
		f := mintPilot(t, true).f
		i, e := startMintBrake(t, f, v)
		f.Members[2].X += 5
		f.resolveCast("guard", e)
		if !liveBlast(e) {
			t.Fatal("early guard prevented return")
		}
		f.advanceFoe(i, e.Remaining-1)
		f.resolveCast("mend", e)
		if !liveBlast(e) {
			t.Fatal("healing at full health caught the rake")
		}
		f.advanceFoe(i, e.Remaining)
		vent := f.mintVent()
		if e.Cast != vent.Name || e.Remaining != vent.Windup || f.frame(false).Enemies[i].CastWarning != vent.Warning {
			t.Fatalf("missed vent %q, %v", e.Cast, e.Remaining)
		}
		if (e.AOEX == f.Members[2].X) != (v == 1) {
			t.Fatal("wrong pressure lane", e.AOEX)
		}
		f = reloadOrders(t, f)
		e = f.foe(mintSeizer)
		if e.Cast != vent.Name || !e.BraceSpent {
			t.Fatal("reload lost consequence")
		}
		for j := range f.Progress.Size {
			f.Members[j].Z += 5
		}
		before := f.Progress.HP
		f.advanceFoe(i, e.Remaining)
		if f.Progress.HP != before || liveBlast(e) || f.pressureReturn(e, f.bracedTraps[e.ID]) {
			t.Fatal("dodge did not clear the pressure")
		}
	}
	f := mintPilot(t, false).f
	_, e := startMintBrake(t, f, 1)
	f.resolveCast("interrupt", e)
	if liveBlast(e) || f.Progress.Message != f.secondToll.mint.Brake.Stopped {
		t.Fatal("opening interrupt failed")
	}
}

func TestEarnedMintBrake(t *testing.T) {
	dir := os.Getenv("KITHLANDS_MINT_BRAKE")
	if dir == "" {
		t.Skip("Set KITHLANDS_MINT_BRAKE to earned Mint payroll starts")
	}
	for _, size := range []int{1, 3} {
		for _, v := range []int{1, 2} {
			for _, mode := range []string{"active", "idle", "brake"} {
				name := fmt.Sprintf("%d-%d", size, v)
				t.Run(name+"/"+mode, func(t *testing.T) {
					c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(dir, name+"-pre.json")))
					f := c.f
					c.dodgeWarnings, c.provisioned = true, true
					c.pressure = &partyPressure{}
					c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
					dest := f.place(f.mintStep(2, 0).Site)
					if f.Marks[mintValve] != v || !f.saltGuardAlive(mintSeizer) {
						t.Fatal("wrong start")
					}
					out := os.Getenv("KITHLANDS_DRILL_SAVES")
					until := f.Elapsed + 80
					caught := false
					for f.Elapsed < until && c.wipes == 0 && c.v.Afterlife == nil && f.saltGuardAlive(mintSeizer) {
						e := f.foe(mintSeizer)
						switch {
						case c.v.Combat:
							if out != "" && e.Cast == f.bracedTraps[e.ID].FollowUp.Name {
								if err := f.save(filepath.Join(out, name+"-"+mode+"-return.json")); err != nil {
									t.Fatal(err)
								}
								out = ""
							}
							if mode == "idle" {
								c.tick("")
								continue
							}
							if mode == "brake" && !caught {
								switch e.Cast {
								case f.bracedTraps[e.ID].Opener.Name:
									if size == 1 {
										c.fight()
									} else {
										c.tick("interrupt")
									}
								case f.bracedTraps[e.ID].FollowUp.Name:
									id := "guard"
									if size == 1 {
										id = "spark"
									}
									s := f.ability(f.tacticSkill(id))
									if e.Remaining <= s.Duration+1.2 {
										c.tick(id)
									} else {
										c.tick("")
									}
								default:
									c.tick("")
								}
								for _, ev := range c.v.Events {
									if ev.Label == f.secondToll.mint.Brake.Credit && ev.StoppedCast == f.bracedTraps[e.ID].FollowUp.Name {
										caught = true
									}
								}
								continue
							}
							c.fight()
						case len(f.path) > 0:
							c.tick("")
						case f.near(dest):
							c.tick("engage:" + mintSeizer)
						default:
							c.input(fieldCommand{Go: true, point: dest.point})
						}
					}
					p := c.pressure
					t.Logf("BRAKE %s %s damage=%d low=%d heals=%d mana=%.0f downs=%d clear=%t caught=%t casts=%v stops=%v hits=%v", name, mode, p.damage, p.low, p.heal, p.mana, c.downs, !f.saltGuardAlive(mintSeizer), caught, c.patrolCasts, c.patrolStops, c.patrolImpacts)
					if p.episodes == 0 || mode != "idle" && (c.wipes > 0 || f.saltGuardAlive(mintSeizer)) || mode == "brake" && !caught {
						t.Fatal("unresolved brake trial")
					}
				})
			}
		}
	}
}
