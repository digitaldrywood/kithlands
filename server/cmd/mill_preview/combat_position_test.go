package main

import (
	"fmt"
	"math"
	"testing"
)

// Exercise movement with a stationary threat. The foe clock is deliberately
// frozen so its own pursuit cannot hide a failure to close or to keep range.
func positionParty(f *fieldSession, target point) *foeState {
	f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, nil)
	f.warp(point{})
	f.Facing = point{X: 1}
	f.Foes = f.Foes[:1]
	e := &f.Foes[0]
	e.point, e.Chasing = target, true
	f.Target = e.ID
	return e
}

func settleParty(t *testing.T, f *fieldSession) {
	t.Helper()
	for range 55 {
		before := f.Members
		f.approachTarget()
		f.move(.05)
		for i := range f.Progress.Size {
			if before[i].dist(f.Members[i]) > f.moveSpeed(i)*.05+1e-6 || !f.mesh.clear(before[i], f.Members[i]) {
				t.Fatalf("illegal step for member %d: %v to %v", i, before[i], f.Members[i])
			}
		}
	}
	before := f.Members
	f.move(.05)
	if before != f.Members {
		t.Fatal("formation did not settle", before, f.Members)
	}
}

func TestBacklineBlockedByCast(t *testing.T) {
	for _, tc := range []struct {
		name               string
		knockedOut, member int
	}{
		{"healer", striker, healer},
		{"tank down", tank, healer},
		{"ranged damage", healer, striker},
	} {
		t.Run(tc.name, func(t *testing.T) {
			member := tc.member
			f := marchingTrio(t)
			f.Progress.HP[tc.knockedOut] = 0
			if tc.knockedOut == tank {
				f.Leader = striker
			}
			e := positionParty(f, point{X: 1.5})
			f.Formation = "wedge"
			f.Members[member] = point{X: -7.7, Z: 1.35}
			wing := point{Z: 1}
			goal := f.combatPosition(member, e, wing)
			f.markCast(e, "Rockfall", 2.4, 2.35, goal)
			start := f.anchor()
			step := f.moveSpeed(member) * .05
			for range 46 {
				at := f.Members[member]
				next := f.mobileStep(member, (member-f.Leader+3)%3, wing, step, e, true)
				if at.dist(next) > step+1e-6 || f.blastAt(next) != nil || !f.mesh.clear(at, next) {
					t.Fatal("unsafe move", at, next)
				}
				f.Members[member] = next
			}
			at := f.Members[member]
			if f.anchor() != start || e.dist(at) >= f.attackReach(member) || e.dist(at) < 4.5 || !f.mesh.clear(at, e.point) {
				t.Fatal("blocked member failed to take an open flank", at, e.dist(at))
			}
			e.endWindup()
			if next := f.mobileStep(member, (member-f.Leader+3)%3, wing, step, e, true); next.dist(goal) >= at.dist(goal) {
				t.Fatal("member failed to return after warning", next)
			}
		})
	}
}

func TestBacklinePressedAtWarning(t *testing.T) {
	for _, member := range []int{striker, healer} {
		f := marchingTrio(t)
		f.Formation = "wedge"
		f.Progress.HP[3-member] = 0
		e := positionParty(f, point{X: 1.5})
		f.Members[member] = point{.5, 1}
		f.markCast(e, "Rockfall", 2.4, 2.35, point{-2.4, 1})
		step := f.moveSpeed(member) * .05
		for range 40 {
			at := f.Members[member]
			next := f.mobileStep(member, member, point{Z: 1}, step, e, true)
			if next.dist(at) > step+1e-6 || f.blastAt(next) != nil || !f.mesh.clear(at, next) {
				t.Fatal("unsafe escape", member, at, next)
			}
			f.Members[member] = next
			e.Remaining -= .05
		}
		if d := e.dist(f.Members[member]); d < 4.5 || d >= f.attackReach(member) {
			t.Errorf("member %d stuck %.2fm from foe at %v", member, d, f.Members[member])
		}
	}
}

func TestCombatPositionRoles(t *testing.T) {
	for _, shape := range []string{"wedge", "column", "spread"} {
		t.Run(shape, func(t *testing.T) {
			f := marchingTrio(t)
			f.Formation = shape
			e := positionParty(f, point{X: 1.5})
			f.Facing = point{Z: 1}
			settleParty(t, f)
			gap := 1.35
			if shape == "column" {
				gap = .8
			}
			if f.anchor() != (point{}) || f.Members[striker].dist(f.Members[healer]) < gap {
				t.Fatal("leader moved or ranged allies stacked", f.Members)
			}
			for _, i := range []int{striker, healer} {
				d := e.dist(f.Members[i])
				if d < 4.5 || d >= f.attackReach(i) || !f.mesh.clear(e.point, f.Members[i]) || f.Members[i].X >= 0 {
					t.Fatal("expected clear back line", i, d, f.Members)
				}
			}
			f.handoff(striker)
			here := f.anchor()
			settleParty(t, f)
			if f.Members[striker].dist(f.Members[healer]) < gap || here != f.anchor() || e.dist(f.Members[tank]) >= f.attackReach(tank) || !f.aidVisible(healer, tank) {
				t.Fatal("lost the front line on handoff", f.Members)
			}
		})
	}
}

func TestCombatPositionInspectBeyondReach(t *testing.T) {
	for _, lead := range []int{healer, striker} {
		f := marchingTrio(t)
		f.Leader = lead
		enemy := positionParty(f, point{X: 9.4})
		f.Members[tank] = point{X: 8}
		settleParty(t, f)
		idle := *enemy
		idle.ID, idle.Chasing, idle.point = "watcher", false, point{Z: 13}
		f.Foes = append(f.Foes, idle)
		f.selectTarget(idle.ID)
		settleParty(t, f)
		if f.Target != idle.ID || f.Foes[1].Chasing || f.anchor() != (point{}) {
			t.Fatal("inspection changed the pull", f.Target, f.Members)
		}
		if f.Foes[0].dist(f.Members[tank]) >= f.attackReach(tank) {
			t.Fatal("inspection recalled the engaged tank", lead, f.Members)
		}
		if d := f.Foes[0].dist(f.Members[3-lead]); d < 4.5 || d >= f.attackReach(3-lead) {
			t.Fatal("ranged companion lost firing position", lead, d)
		}
		f.direction = point{X: -1}
		if f.formationTarget() != nil {
			t.Fatal("fallback prevented retreat")
		}
		f.direction = point{}
		f.Foes[0].Returning = true
		if f.formationTarget() != nil {
			t.Fatal("kept pursuing a returning enemy")
		}
	}
}

func TestCombatPositionRushRoute(t *testing.T) {
	for _, lead := range []int{tank, striker, healer} {
		t.Run(fmt.Sprint(lead), func(t *testing.T) {
			f := marchingTrio(t)
			f.awardXP(f.rules.Levels[5])
			e := positionParty(f, point{X: 5})
			e.HP, e.MaxHP = 1000, 1000
			if lead != tank {
				f.handoff(lead)
			}
			dest := point{X: -6}
			f.path = f.groundRoute(dest)
			f.walkLeader(.05)
			before := f.anchor()
			if before.X >= 0 || len(f.path) == 0 {
				t.Fatal("retreat never started", before, f.path)
			}
			f.cast("rush")
			if e.HP >= e.MaxHP || math.Abs(e.dist(f.Members[tank])-1.1) > 1e-6 {
				t.Fatal("tank failed to rush", f.Members, f.Progress.Message)
			}
			if lead == tank {
				if len(f.path) != 0 {
					t.Fatal("direct rush kept the old destination", f.path)
				}
				return
			}
			f.walkLeader(.05)
			if f.anchor().X >= before.X || len(f.path) == 0 || f.path[len(f.path)-1] != dest {
				t.Fatal("companion rush stopped the leader", before, f.anchor(), f.path)
			}
		})
	}
}

func TestCombatPositionHandoff(t *testing.T) {
	for _, shape := range []string{"wedge", "column", "spread"} {
		t.Run(shape, func(t *testing.T) {
			f := marchingTrio(t)
			f.Formation = shape
			e := positionParty(f, point{X: 1.5})
			settleParty(t, f)
			start := f.Members
			for range 3 {
				for _, lead := range []int{healer, striker, tank} {
					f.handoff(lead)
					for range 45 {
						f.move(.05)
						if f.Members != start {
							t.Fatal("switch moved the party", lead, start, f.Members)
						}
					}
				}
			}
			f.handoff(healer)
			e.X += 1.2
			settleParty(t, f)
			if f.Members[healer] != start[healer] || e.dist(f.Members[tank]) >= f.attackReach(tank) {
				t.Fatal("tank did not pursue after switching", f.Members)
			}
		})
	}
}

func TestCombatPositionHandoffStop(t *testing.T) {
	f := marchingTrio(t)
	positionParty(f, point{X: 1.5})
	settleParty(t, f)
	start := f.Members
	f.direction = point{X: -1}
	next := int(healer)
	f.step(fieldCommand{Leader: &next}, f.last)
	f.move(.05)
	if f.Leader != next || f.Members != start {
		t.Fatalf("stopped switch moved formation: %v to %v", start, f.Members)
	}
}

func TestCombatPositionHandoffSurvivor(t *testing.T) {
	for _, mode := range []string{"guard", "hold"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			e := positionParty(f, point{X: 1.5})
			settleParty(t, f)
			id := f.Lineup[striker]
			f.command(fieldOrder{Hero: id, Mode: mode, point: f.Members[striker].add(point{X: 1})})
			f.command(fieldOrder{Hero: f.Lineup[healer], Mode: "hold"})
			if len(f.posts) != 2 {
				t.Fatal("missing initial orders", f.posts)
			}
			f.Progress.HP[tank] = 1
			f.hurt(e, tank, 1000, true)
			if f.Leader != striker || len(f.posts) != 1 || f.frame(false).Party[striker].Post != nil {
				t.Fatalf("takeover by %d left orders %v", f.Leader, f.posts)
			}
			f.direction = point{X: -1}
			for range 6 {
				f.move(.05)
			}
			next := int(healer)
			f.step(fieldCommand{Leader: &next}, f.last)
			if f.Leader != healer || len(f.posts) != 0 {
				t.Fatal("old post survived release", f.posts)
			}
		})
	}
}

func TestCombatPositionRangedDodge(t *testing.T) {
	for _, shape := range []string{"wedge", "spread", "column"} {
		for _, member := range []int{healer, striker} {
			t.Run(fmt.Sprintf("%s/%d", shape, member), func(t *testing.T) {
				f := marchingTrio(t)
				f.Formation = shape
				e := positionParty(f, point{X: 1.5})
				settleParty(t, f)
				post := f.Members[member]
				f.Doctrine = map[string]int{f.Lineup[member]: 3}
				f.markCast(e, "Shattered chime", 1.9, 3, post)
				for range 38 {
					at := f.Members[member]
					f.move(.05)
					next := f.Members[member]
					if next.dist(at) > .05*f.moveSpeed(member)+1e-6 || !f.mesh.clear(at, next) {
						t.Fatal("illegal escape", at, next)
					}
					e.Remaining -= .05
				}
				end := f.Members[member]
				if end.dist(post) <= 3 || e.dist(end) < 4.5 || e.dist(end) >= f.attackReach(member) || !f.aidVisible(healer, tank) {
					t.Fatalf("lost firing lane from %v to %v at distance %.2f", post, end, e.dist(end))
				}
				e.endWindup()
				settleParty(t, f)
				if f.Members[member].dist(post) > .1 && shape != "column" || math.Abs(f.Members[member].X-post.X) > .1 || f.Members[healer].dist(f.Members[striker]) < .8 {
					t.Fatal("did not recover firing lane", post, f.Members[member])
				}
			})
		}
	}
}

func TestCombatPositionHandoffDanger(t *testing.T) {
	f := marchingTrio(t)
	e := positionParty(f, point{X: 1.5})
	settleParty(t, f)
	f.Doctrine = map[string]int{f.Lineup[healer]: 3}
	f.handoff(striker)
	post := f.Members[healer]
	e.fieldCast = fieldCast{"test", 1, 1}
	e.AOEX, e.AOEZ, e.Radius = post.X, post.Z, 2.35
	for range 20 {
		f.move(.05)
	}
	if f.blastAt(f.Members[healer]) != nil {
		t.Fatal("handoff stopped healer from dodging")
	}
}

func TestCombatPositionHandoffEscape(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		start, center, windup float64
		outward               bool
	}{
		{"separated", 9.5, 9.5, 1.5, false},
		{"time to regroup", 6.5, 5, 1.5, false},
		{"last moment", 6.5, 5, .2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			e := positionParty(f, point{X: 1.5})
			f.Leader = healer
			f.Members[healer] = point{X: tc.start}
			f.Doctrine = map[string]int{f.Lineup[healer]: 3}
			f.markCast(e, "Warning", tc.windup, 2, point{X: tc.center})
			f.handoff(tank)
			f.command(fieldOrder{Hero: f.Lineup[striker], Mode: "hold"})
			start := f.Members
			for tick := 0; tick < int(math.Round(tc.windup/.05)); tick++ {
				at := f.Members[healer]
				f.move(.05)
				next := f.Members[healer]
				if at.dist(next) > .05*f.moveSpeed(healer)+1e-6 || !f.mesh.clear(at, next) || !tc.outward && next.dist(f.anchor()) > math.Max(6.8, at.dist(f.anchor()))+1e-6 {
					t.Fatalf("invalid escape step %v to %v", at, next)
				}
				e.Remaining -= .05
			}
			end := f.Members[healer]
			if f.insideImpact(healer, point{X: tc.center}, 2) || (end.X > tc.start) != tc.outward {
				t.Fatalf("healer at impact %v after starting at %v", end, start[healer])
			}
			if f.Members[tank] != start[tank] || f.Members[striker] != start[striker] {
				t.Fatal("escape moved the controlled tank or held companion")
			}
			e.endWindup()
			e.Chasing = false
			settleParty(t, f)
			if f.Members[healer].dist(f.anchor()) > 3 {
				t.Fatal("healer failed to regroup after impact", f.Members)
			}
		})
	}
}

func TestCombatPositionHandoffFlanker(t *testing.T) {
	f := marchingTrio(t)
	e := positionParty(f, point{X: 1.5})
	settleParty(t, f)
	f.handoff(striker)
	before := f.Members
	add := *e
	add.ID, add.Kind, add.point = "flanker", "wolf", before[healer]
	f.Foes = append(f.Foes, add)
	settleParty(t, f)
	if f.Members[striker] != before[striker] || add.dist(f.Members[healer]) <= foeMeleeReach {
		t.Fatal("handoff exposed healer to new threat", f.Members)
	}
}

func TestCombatPositionHandoffIndependentLanes(t *testing.T) {
	for _, lead := range []int{striker, healer} {
		for _, shape := range []string{"wedge", "column", "spread"} {
			t.Run(fmt.Sprintf("%d/%s", lead, shape), func(t *testing.T) {
				f := marchingTrio(t)
				f.Formation = shape
				e := positionParty(f, point{X: 1.5})
				settleParty(t, f)
				ally := 3 - lead
				f.Members[ally] = e.add(point{Z: 1.2})
				f.handoff(lead)
				before := f.Members
				for range 48 {
					f.move(.05)
					if f.Members[tank] != before[tank] || f.anchor() != before[lead] {
						t.Fatal("safe lane lost during withdrawal", before, f.Members)
					}
				}
				if d := e.dist(f.Members[ally]); d < 4.5 || d >= f.attackReach(ally) {
					t.Fatal("ranged ally lost firing distance", d)
				}
				e.Threat[tank] = 25
				e.X += 1.7
				settleParty(t, f)
				if e.dist(f.Members[tank]) >= f.attackReach(tank) {
					t.Fatal("tank failed to pursue", f.Members)
				}
			})
		}
	}
}

func TestCombatPositionHandoffOrders(t *testing.T) {
	f := marchingTrio(t)
	positionParty(f, point{X: 1.5})
	settleParty(t, f)
	f.handoff(healer)
	before := f.Members
	f.command(fieldOrder{Hero: f.Lineup[striker], Mode: "hold"})
	f.direction = point{X: -1}
	for range 6 {
		f.move(.05)
	}
	if f.Members[tank].X >= before[tank].X || f.Members[striker] != before[striker] {
		t.Fatal("retreat or explicit hold lost on switch", f.Members)
	}
}

func TestCombatPositionStrafe(t *testing.T) {
	for _, shape := range []string{"wedge", "spread", "column"} {
		for _, click := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/click=%t", shape, click), func(t *testing.T) {
				f := marchingTrio(t)
				f.Formation = shape
				e := positionParty(f, point{X: 1.6})
				settleParty(t, f)
				closest := 10.
				start := f.Members
				for _, z := range []float64{1.15, -1.15, 1.15, 0} {
					dest := point{Z: z}
					if click {
						f.path = []point{dest}
					} else {
						f.direction = point{Z: math.Copysign(1, z-f.anchor().Z)}
					}
					for tick := 0; f.anchor().dist(dest) > .001; tick++ {
						if tick > 12 {
							t.Fatal("leader missed destination", f.Members)
						}
						before := f.Members
						f.move(.05)
						if f.anchor().dist(dest) >= before[tank].dist(dest) {
							t.Fatal("leader movement interrupted", f.Members)
						}
						for _, i := range []int{striker, healer} {
							if before[i].dist(f.Members[i]) > f.moveSpeed(i)*.05+1e-6 {
								t.Fatal("exceeded step budget", i, f.Members)
							}
							closest = min(closest, e.dist(f.Members[i]))
							if f.Members[healer].dist(f.Members[striker]) < .65 {
								t.Fatal("back line crossed", f.Members)
							}
						}
					}
				}
				t.Logf("nearest back line %.2fm", closest)
				if shape != "column" && (start[healer].Z-start[striker].Z)*(f.Members[healer].Z-f.Members[striker].Z) < 0 {
					t.Fatal("swapped sides", start, f.Members)
				}
				if closest < 4.5 {
					t.Fatal("strafing dragged ranged allies toward the fight", f.Members)
				}
			})
		}
	}
}

func TestCombatPositionEdgeStrafe(t *testing.T) {
	for _, shape := range []string{"wedge", "spread", "column"} {
		for _, recruit := range []string{"mira", "rook", "both"} {
			for _, click := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/click=%t", shape, recruit, click), func(t *testing.T) {
					f := fresh(t)
					if recruit == "both" {
						f.unlock("rook")
						f.unlock("mira")
					} else {
						f.unlock(recruit)
					}
					f.Formation = shape
					e := positionParty(f, point{X: 2.4})
					settleParty(t, f)
					across := point{Z: 1}
					angled := point{X: -.35, Z: math.Sqrt(1 - .35*.35)}
					for _, strafe := range []point{across, across.mul(-1), angled, angled.mul(-1), angled.mul(-1), angled} {
						dest := f.anchor().add(strafe.mul(1.15))
						if click {
							f.path = []point{dest}
						} else {
							f.direction = strafe.mul(.25)
						}
						for tick := 0; f.anchor().dist(dest) > .001; tick++ {
							if tick >= 21 {
								t.Fatal("leader stalled")
							}
							f.move(.05)
							for i := 1; i < f.Progress.Size; i++ {
								if gap := e.dist(f.Members[i]); gap < 4.5 || gap >= f.attackReach(i) {
									t.Fatalf("lost firing lane at %.2fm, members %v", gap, f.Members)
								}
							}
						}
					}
					f.direction = point{X: -1}
					if f.formationTarget() != nil {
						t.Fatal("retreat kept the party in combat formation")
					}
					f.direction = point{}
					f.path = []point{{X: -9}}
					if f.formationTarget() != nil {
						t.Fatal("long move kept the party in combat formation")
					}
				})
			}
		}
	}
}

func TestCombatPositionMovingCaster(t *testing.T) {
	for _, lead := range []int{healer, striker} {
		for _, speed := range []float64{.22, 1} {
			f := marchingTrio(t)
			f.Leader = lead
			e := positionParty(f, point{X: 5.8})
			settleParty(t, f)
			f.direction = point{Z: speed}
			for range 6 {
				f.move(.05)
				if e.dist(f.Members[tank]) >= f.attackReach(tank) {
					t.Fatal("sidestep recalled tank", lead, speed, f.Members)
				}
			}
			before := f.Members[tank]
			f.direction = point{X: -speed}
			f.move(.05)
			if f.Members[tank].X >= before.X {
				t.Fatal("retreat left tank behind", lead, speed, f.Members)
			}
		}
	}
}

func TestCombatPositionHealerEdgeStrafe(t *testing.T) {
	f := marchingTrio(t)
	f.Leader = healer
	reach := f.attackReach(healer)
	e := positionParty(f, point{X: reach - .2})
	settleParty(t, f)
	f.direction = point{Z: 1}
	for range 12 {
		f.move(.05)
	}
	if e.dist(f.anchor()) <= reach || !f.canIntercept(e) {
		t.Fatal("sidestep missed the edge of healing caster range", f.Members)
	}
	if d := e.dist(f.Members[tank]); d >= f.attackReach(tank) {
		t.Fatalf("healer sidestep recalled tank to %.2fm from foe at %.2fm healer range", d, e.dist(f.anchor()))
	}
	f.direction = point{}
	f.path = []point{{Z: 3}}
	if f.formationTarget() != e {
		t.Fatal("short lateral click recalled tank")
	}
	f.path = []point{{Z: 10}}
	if f.formationTarget() != nil {
		t.Fatal("long move left tank behind")
	}
	f.path = nil
	f.direction = point{X: 1}
	if f.formationTarget() != e {
		t.Fatal("return to range recalled tank")
	}
	f.direction = point{X: -1}
	before := f.Members[tank]
	f.move(.05)
	if f.Members[tank].X >= before.X {
		t.Fatal("retreat left tank behind", f.Members)
	}
}

func TestCombatPositionEngage(t *testing.T) {
	for _, lead := range []int{striker, healer, tank} {
		f := marchingTrio(t)
		f.Leader = lead
		e := positionParty(f, point{X: 12})
		e.Chasing = false
		f.engage(e.ID)
		if len(f.path) != 1 || math.Abs(e.dist(f.path[0])-(f.attackReach(lead)-.2)) > .001 {
			t.Fatal("approach route ends outside the correct range", lead, f.path)
		}
		settleParty(t, f)
		if !e.Chasing || f.engaging != "" || len(f.path) > 0 || math.Abs(e.dist(f.anchor())-(f.attackReach(lead)-.2)) > .001 {
			t.Fatal("did not stop in attack range", lead, f.Members)
		}
		if e.dist(f.Members[tank]) >= f.attackReach(tank) || e.dist(f.Members[healer]) < 4.5 {
			t.Fatal("incorrect engagement distances", lead, f.Members)
		}
	}
}

func TestCombatPositionTankless(t *testing.T) {
	f := mixedParty(t)
	f.Leader = striker
	e := positionParty(f, point{X: 7.6})
	settleParty(t, f)
	if e.dist(f.Members[healer]) < 4.5 || e.dist(f.Members[tank]) >= f.attackReach(tank) {
		t.Fatal("Oathkeeper should support a living tank", f.Members)
	}
	f.Progress.HP[tank] = 0
	settleParty(t, f)
	if e.dist(f.Members[healer]) >= f.attackReach(healer) || f.attackReach(healer) > 3 {
		t.Fatal("Oathkeeper did not take point", f.Members)
	}
	f.Progress.HP[tank] = 1
	settleParty(t, f)
	if e.dist(f.Members[healer]) < 4.5 {
		t.Fatal("Oathkeeper did not return to support", f.Members)
	}
}

func TestCombatPositionSafeMeleeHandoff(t *testing.T) {
	for _, role := range []int{tank, striker} {
		f := marchingTrio(t)
		if role == striker {
			f.unlock("vara")
			f.swap("vara")
		}
		f.Leader = healer
		idle := f.Foes[1]
		positionParty(f, point{X: 6.7})
		settleParty(t, f)
		preferred := f.Members[role]
		radius := f.combatSpec(idle.fieldEnemy).Aggro
		idle.point = preferred.add(point{Z: math.Copysign(radius-.25, preferred.Z)})
		f.world.Patrols = append([]patrol(nil), f.world.Patrols[:2]...)
		f.world.Patrols[1].point = idle.point
		f.world.Patrols[1].Group = ""
		f.Foes = append(f.Foes, idle)
		f.Members[role] = f.anchor()
		settleParty(t, f)
		f.handoff(role)
		f.advanceFoe(1, .05)
		if f.Foes[1].Chasing || idle.dist(f.anchor()) <= radius || f.Foes[0].dist(f.anchor()) >= f.attackReach(role) {
			t.Errorf("role %d handed off in patrol range or lost contact: preferred %v, actual %v, patrol %v range %.2f", role, preferred, f.anchor(), idle.point, radius)
		}
	}
}

func TestCombatPositionMeleeOverlap(t *testing.T) {
	for _, lead := range []int{tank, striker, healer} {
		for _, angle := range []float64{0, 1.2, 3.1, 5.4} {
			f := marchingTrio(t)
			f.unlock("vara")
			f.swap("vara")
			axis := point{math.Cos(angle), math.Sin(angle)}
			e := positionParty(f, axis.mul(1.25))
			f.Members[healer] = axis.mul(-5)
			f.Members[striker] = f.Members[tank]
			f.Leader = striker
			if lead != striker {
				f.handoff(lead)
			}
			anchor := f.anchor()
			settleParty(t, f)
			if f.anchor() != anchor || e.dist(f.Members[healer]) < 4.5 {
				t.Fatal("moved leader or exposed healer", lead, f.Members)
			}
			for _, role := range []int{tank, striker} {
				if e.dist(f.Members[role]) >= f.attackReach(role) {
					t.Fatal("lost melee contact", role, f.Members)
				}
			}
			if gap := f.Members[tank].dist(f.Members[striker]); gap < 1.1 {
				t.Errorf("leader %d at %.1f radians left %.3fm between fighters", lead, angle, gap)
			}
		}
	}
}

func TestCombatPositionMeleeLeaderNearPatrol(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		f := marchingTrio(t)
		f.unlock("vara")
		f.swap("vara")
		idle := f.Foes[1]
		f.Leader = striker
		positionParty(f, point{X: 1.25})
		f.Members[healer] = point{X: -5}
		idle.point = point{Z: side * (idle.Aggro + .8)}
		f.world.Patrols = append([]patrol(nil), f.world.Patrols[:2]...)
		f.world.Patrols[1].point = idle.point
		f.world.Patrols[1].Group = ""
		f.Foes = append(f.Foes, idle)
		settleParty(t, f)
		guard := f.Members[tank]
		if guard.Z*side >= 0 || guard.dist(f.anchor()) < 1.1 || f.Foes[0].dist(guard) >= f.attackReach(tank) {
			t.Fatal("tank missed the clear flank", side, f.Members)
		}
		f.handoff(tank)
		f.advanceFoe(1, .05)
		if f.Foes[1].Chasing {
			t.Fatal("handoff pulled the idle patrol", side, guard)
		}
	}
}

func TestCombatPositionPatrolBetweenTankAndTarget(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		f := marchingTrio(t)
		idle := f.Foes[1]
		f.Leader = healer
		positionParty(f, point{X: 7})
		f.Members[tank] = point{}
		idle.point = point{X: 1.05, Z: side * (idle.Aggro + .04)}
		f.world.Patrols = append([]patrol(nil), f.world.Patrols[:2]...)
		f.world.Patrols[1].point = idle.point
		f.world.Patrols[1].Group = ""
		f.Foes = append(f.Foes, idle)
		for step := range 38 {
			f.move(.05)
			at := f.Members[tank]
			if idle.dist(at) <= idle.Aggro {
				t.Fatalf("side %v step %d tank at %v entered patrol %v radius %.2f", side, step, at, idle.point, idle.Aggro)
			}
		}
		if f.Foes[0].dist(f.Members[tank]) >= f.attackReach(tank) {
			t.Fatal("tank never reached the target", f.Members)
		}
	}
}

func TestCombatPositionSharedFlank(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		f := marchingTrio(t)
		f.unlock("vara")
		f.swap("vara")
		f.Leader = healer
		idle := f.Foes[1]
		positionParty(f, point{X: 6.7})
		idle.point = point{X: 5.435, Z: side * (idle.Aggro + .3)}
		f.Foes = append(f.Foes, idle)
		settleParty(t, f)
		for _, role := range []int{tank, striker} {
			at := f.Members[role]
			if idle.dist(at) <= idle.Aggro || f.Foes[0].dist(at) >= f.attackReach(role) {
				t.Fatal("lost a safe melee position", role, at)
			}
		}
		if gap := f.Members[tank].dist(f.Members[striker]); gap < 1.1 {
			t.Errorf("fighters crowd each other on side %.0f at %.2f m: %v", side, gap, f.Members)
		}
	}
}

func TestCombatPositionMeleeAndOrders(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("vara")
	f.swap("vara")
	f.Leader = healer
	e := positionParty(f, point{X: 6.7})
	f.command(fieldOrder{Hero: f.Lineup[striker], Mode: "hold"})
	settleParty(t, f)
	if f.Members[striker] != (point{}) || e.dist(f.Members[tank]) >= f.attackReach(tank) {
		t.Fatal("did not respect a held post", f.Members)
	}
	f.command(fieldOrder{Mode: "rally"})
	settleParty(t, f)
	if !f.meleeDPS(striker) || e.dist(f.Members[striker]) >= f.attackReach(striker) || f.Members[tank].dist(f.Members[striker]) < .8 {
		t.Fatal("melee striker did not flank", f.Members)
	}
	before := f.Members[tank]
	f.direction = point{X: -1}
	for range 12 {
		f.move(.05)
	}
	if f.anchor().X >= 0 || f.Members[tank].X >= before.X {
		t.Fatal("manual retreat did not recall the front line", f.Members)
	}
}

func TestCombatPositionLineOfSight(t *testing.T) {
	f := marchingTrio(t)
	f.Leader = striker
	e := positionParty(f, point{X: 6.5})
	e.Chasing = false
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, []fieldRect{{point: point{X: 2}, W: .8, D: 2}})
	f.engage(e.ID)
	if f.engaging == "" || e.Chasing || len(f.path) == 0 {
		t.Fatal("attempted to fire through a wall")
	}
	settleParty(t, f)
	if !e.Chasing || !f.mesh.clear(f.anchor(), e.point) || e.dist(f.anchor()) < 4 || e.dist(f.anchor()) >= f.attackReach(striker) {
		t.Fatal("did not stop on a clear firing line", f.Members)
	}
	for i := range f.Progress.Size {
		if !f.mesh.clear(f.Members[i], e.point) || f.Members[i].dist(e.point) >= f.attackReach(i) {
			t.Fatal("companion has no clear attack", i, f.Members)
		}
	}
}

func TestCombatPositionSecondThreat(t *testing.T) {
	for _, member := range []int{healer, striker} {
		f := marchingTrio(t)
		target := positionParty(f, point{X: 1.5})
		settleParty(t, f)
		post := f.Members[member]
		add := *target
		add.ID, add.Kind, add.point = "flanker", "wolf", post
		f.Foes = append(f.Foes, add)
		settleParty(t, f)
		at := f.Members[member]
		if at.dist(post) <= foeMeleeReach || at.dist(target.point) >= f.attackReach(member) ||
			!f.mesh.clear(at, target.point) || !f.aidVisible(healer, tank) || f.Target != target.ID {
			t.Fatal("failed to escape melee while supporting the party", member, post, f.Members)
		}
		f.Foes[1].Returning = true
		settleParty(t, f)
		if f.Members[member] != post {
			t.Fatal("still avoiding a retreating foe", member, post, f.Members)
		}
	}
}

func TestCombatPositionUninvolvedFoes(t *testing.T) {
	f := marchingTrio(t)
	target := positionParty(f, point{X: 1.5})
	settleParty(t, f)
	posts := f.Members
	nearby := *target
	nearby.ID, nearby.Kind, nearby.point = "nearby", "wolf", posts[healer]
	for _, state := range []string{"patrolling", "defeated", "ranged"} {
		foe := nearby
		switch state {
		case "patrolling":
			foe.Chasing = false
			foe.X -= foe.Aggro + .5
		case "defeated":
			foe.HP = 0
		case "ranged":
			foe.Kind = "goblin"
		}
		f.Foes = append(f.Foes[:1], foe)
		settleParty(t, f)
		if f.Members != posts {
			t.Fatal("unnecessary formation change", state, posts, f.Members)
		}
	}
}

func TestCombatPositionPatrolReachesHealer(t *testing.T) {
	f := marchingTrio(t)
	target := positionParty(f, point{X: 1.5})
	settleParty(t, f)
	patrol := *target
	patrol.ID, patrol.Kind, patrol.point, patrol.Chasing = "nearby", "wolf", f.Members[healer], false
	f.Foes = append(f.Foes, patrol)
	settleParty(t, f)
	for _, i := range []int{healer, striker} {
		if patrol.dist(f.Members[i]) <= patrol.Aggro || f.Foes[0].dist(f.Members[i]) > f.attackReach(i) {
			t.Fatal("unsafe or unreachable position", i, f.Members)
		}
	}
}

func TestCombatPositionSurrounded(t *testing.T) {
	f := marchingTrio(t)
	target := positionParty(f, point{X: 1.5})
	settleParty(t, f)
	posts := f.Members
	// Cover every reachable position, including both flanks. Once no
	// safe shot remains, retain the original firing and healing lines.
	for x := -7; x <= 7; x += 2 {
		for z := -7; z <= 7; z += 2 {
			foe := *target
			foe.ID, foe.Kind = fmt.Sprintf("wolf-%d-%d", x, z), "wolf"
			foe.point = point{X: float64(x), Z: float64(z)}
			f.Foes = append(f.Foes, foe)
		}
	}
	settleParty(t, f)
	if f.Members != posts || !f.aidVisible(healer, tank) {
		t.Fatal("surrounded party lost formation", posts, f.Members)
	}
}

func TestBacklineWithdrawal(t *testing.T) {
	for _, member := range []int{healer, striker} {
		for _, shape := range []string{"wedge", "column", "spread"} {
			t.Run(fmt.Sprint(member, "/", shape), func(t *testing.T) {
				f := marchingTrio(t)
				f.Formation = shape
				f.storyHosts = nil
				e := positionParty(f, point{X: 3})
				e.Kind = "wolf"
				f.Members[member] = point{X: 5.5}
				f.direction = point{X: -1}
				closest := math.Inf(1)
				for range 52 {
					before := f.Members[member]
					f.move(.05)
					at := f.Members[member]
					closest = min(closest, e.dist(at))
					if before.dist(at) > .05*f.moveSpeed(member)+1e-6 || !f.mesh.clear(before, at) {
						t.Fatal("invalid retreat", before, at)
					}
				}
				if closest <= foeMeleeReach || f.Members[member].X >= 0 || f.anchor().X > -11 || f.Target != e.ID {
					t.Fatal("withdrawal crossed melee or left companion behind", closest, f.Members)
				}
			})
		}
	}
}

func TestBacklineWithdrawalThroughChoke(t *testing.T) {
	f := marchingTrio(t)
	e := positionParty(f, point{X: 3})
	e.Kind = "wolf"
	f.Formation = "column"
	f.mesh = makeMesh([]fieldRect{{W: 48, D: 2.6}}, nil)
	f.Members[healer] = point{X: 5.5}
	f.direction = point{X: -1}
	for range 45 {
		before := f.Members[healer]
		f.move(.05)
		at := f.Members[healer]
		if before.dist(at) > .05*f.moveSpeed(healer)+1e-6 || !f.mesh.clear(before, at) {
			t.Fatal("crossed corridor wall", before, at)
		}
	}
	if f.Members[healer].X >= 0 || f.Members[healer].dist(f.anchor()) > formationTether {
		t.Fatal("healer stranded in choke", f.Members)
	}
}

func TestBacklineBreakContact(t *testing.T) {
	for _, member := range []int{healer, striker} {
		f := marchingTrio(t)
		e := positionParty(f, point{X: 1.5})
		e.Kind = "wolf"
		settleParty(t, f)
		f.Members[member] = e.add(point{X: 1.2})
		for range 2 {
			before := f.Members[member]
			f.move(.2 / f.moveSpeed(member))
			if before.dist(f.Members[member]) > .200001 {
				t.Fatal("escaped faster than movement speed", member)
			}
		}
		if distance := e.dist(f.Members[member]); distance <= foeMeleeReach {
			t.Errorf("member %d still within reach after two steps at %.3f m", member, distance)
		}
		settleParty(t, f)
		if distance := e.dist(f.Members[member]); distance < 4.5 || distance >= f.attackReach(member) || !f.aidVisible(healer, tank) {
			t.Fatal("lost firing position or healing lane", member, f.Members)
		}
	}
}

func TestBacklineDeadEndHandoff(t *testing.T) {
	for _, member := range []int{healer, striker} {
		for _, facing := range []float64{-1, 1} {
			f := marchingTrio(t)
			e := positionParty(f, point{X: facing})
			e.Kind = "wolf"
			f.mesh = makeMesh([]fieldRect{{point: point{X: facing * 5.5}, W: 11, D: 2.6}}, nil)
			f.Formation = "column"
			f.Leader = member
			f.Members[member] = e.point
			other := healer + striker - member
			f.Members[other] = point{X: facing * 5.5}
			held := f.Members[other]
			f.handoff(tank)
			settleParty(t, f)
			post := f.Members[member]
			if d := e.dist(post); d < 4.5 || d >= f.attackReach(member) || post.dist(f.anchor()) > formationTether {
				t.Fatal("lost clear shot in passage", member, e.point, f.Members)
			}
			if f.Members[other] != held || post.dist(held) < .8 || !f.aidVisible(healer, tank) || f.anchor() != (point{}) {
				t.Fatal("lost formation", member, e.point, f.Members)
			}
		}
	}
}

func TestBacklineDeadEndHazards(t *testing.T) {
	for _, hazard := range []string{"blast", "melee", "patrol", "crossing"} {
		t.Run(hazard, func(t *testing.T) {
			f := marchingTrio(t)
			e := positionParty(f, point{X: 1})
			e.Kind = "wolf"
			f.mesh = makeMesh([]fieldRect{{point: point{X: 5.5}, W: 11, D: 2.6}}, nil)
			f.Members[healer] = e.point
			f.Members[striker] = point{X: 5.5}
			if post := f.combatPosition(healer, e, point{}); post.X <= e.X {
				t.Fatal("missing unobstructed escape", post)
			}
			switch hazard {
			case "blast":
				f.markCast(e, "Warning", 1, 1.2, point{X: 3})
			case "melee", "patrol":
				block := *e
				block.ID, block.point = "flanker", point{X: 3.5}
				if hazard == "patrol" {
					block.Chasing, block.Aggro = false, 2
				}
				f.Foes = append(f.Foes, block)
			case "crossing":
				f.Members[healer] = point{X: .3}
			}
			if post := f.combatPosition(healer, e, point{}); post.X > e.X {
				t.Fatal("unsafe escape through hostile ground", post)
			}
		})
	}
}

func TestBacklineBlockedRetreat(t *testing.T) {
	for _, hazard := range []string{"blast", "wall", "melee", "patrol", "tether"} {
		t.Run(hazard, func(t *testing.T) {
			f := marchingTrio(t)
			e := positionParty(f, point{})
			e.Kind = "wolf"
			at, goal := point{X: 1.2}, point{X: -5}
			switch hazard {
			case "blast":
				e.AOEX, e.Radius, e.Remaining = 2.3, 1, 1
			case "wall":
				f.mesh = makeMesh([]fieldRect{{W: 2.6, D: 10}}, nil)
			case "melee", "patrol":
				other := *e
				other.ID, other.point = "flanker", point{X: 3}
				if hazard == "patrol" {
					other.Chasing, other.Aggro = false, 4
					other.X = at.X + f.detectionRange(other.ID, f.world.Patrols[1], other.Aggro) + .25
				}
				f.Foes = append(f.Foes, other)
			case "tether":
				f.Members[f.Leader] = point{X: at.X - formationTether}
			}
			next := f.skirtMelee(at, at.toward(goal, .2), goal)
			if next.X > at.X || next.dist(at) > .200001 || !f.mesh.clear(at, next) {
				t.Fatal("unsafe retreat", at, next)
			}
		})
	}
}

func TestBacklineCrossing(t *testing.T) {
	for _, member := range []int{healer, striker} {
		for _, obstacle := range []string{"target", "add", "shooter"} {
			t.Run(fmt.Sprint(member, "/", obstacle), func(t *testing.T) {
				f := marchingTrio(t)
				e := positionParty(f, point{X: 1.5})
				e.Kind = "wolf"
				if obstacle == "shooter" {
					e.Kind = "goblin"
				}
				settleParty(t, f)
				post := f.Members[member]
				center := e.point
				if obstacle == "add" {
					center = post.add(point{Z: math.Copysign(2.2, post.Z)})
					add := *e
					add.ID, add.point = "flanker", center
					f.Foes = append(f.Foes, add)
				}
				f.Members[member] = center.add(center.sub(post))
				closest := math.Inf(1)
				for range 80 {
					before := f.Members[member]
					f.move(.05)
					at := f.Members[member]
					closest = min(closest, center.dist(at))
					if before.dist(at) > .05*f.moveSpeed(member)+1e-6 || !f.mesh.clear(before, at) {
						t.Fatal("invalid detour step", before, at)
					}
				}
				// The nearer wing can change when crossing behind the leader.
				at := f.Members[member]
				f.move(.05)
				if closest <= foeMeleeReach || f.Members[member] != at ||
					e.dist(at) < 4.5 || e.dist(at) >= f.attackReach(member) || !f.aidVisible(healer, tank) || f.Target != e.ID {
					t.Fatal("crossed melee or missed post", closest, f.Members[member], post)
				}
			})
		}
	}
}

func TestBacklineSteward(t *testing.T) {
	f := stewardParty(t)
	e := f.foe("lock_captain")
	f.Target = e.ID
	e.HP = e.MaxHP
	f.Members[healer] = e.add(point{-2, -2})
	for range 70 {
		f.move(.05)
		at := f.Members[healer]
		if e.dist(at) <= foeMeleeReach || f.foe("lock_scribe").dist(at) <= foeMeleeReach {
			t.Fatal("walked into melee", at)
		}
	}
	if at := f.Members[healer]; e.dist(at) < 4.5 || !f.aidVisible(healer, tank) {
		t.Fatal("stranded behind the steward", at)
	}
}
