package main

import (
	"strconv"
	"testing"
)

// A legal ranged guard post should not confer immunity just because another
// hero is leading. Exercise the normal post, shot, focus and taunt paths.
func TestGuardPostThreat(t *testing.T) {
	f, e := profileParty(t)
	start := e.point
	for _, distance := range []float64{3, 4, 4.1, 5, 6, 7, 7.9} {
		t.Run(strconv.FormatFloat(distance, 'f', 1, 64), func(t *testing.T) {
			f.warp(start)
			e.point = start
			e.Chasing = true
			f.Target = e.ID
			e.Threat = [3]float64{}
			var goal point
			for _, v := range []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if p := start.add(v.mul(distance)); f.mesh.clear(start, p) {
					goal = p
					break
				}
			}
			if goal == (point{}) {
				t.Fatal("no clear line for fixture")
			}
			f.command(fieldOrder{Mode: "guard", Hero: f.Lineup[striker], point: goal})
			for range 16 {
				f.move(.1)
			}
			if f.Members[striker].dist(goal) > .05 || f.attackReach(striker) <= distance {
				t.Fatal("post not reached", goal, f.Members[striker])
			}
			f.hit(e, striker, 60, "spark")
			if e.Threat[striker] <= tankThreat {
				t.Fatal("no threat from shot")
			}
			if f.threatTarget(e, 0) != striker || f.focusReadout().Pursued != "1" {
				t.Errorf("lost ranged attacker at %.1f m, threat %v", distance, e.Threat)
			}
			if f.threatPercent(tank, e, 10) >= 100 {
				t.Error("forecast ignored posted rival")
			}
			f.challenge()
			if f.threatTarget(e, 0) != tank {
				t.Error("taunt did not recover aggro")
			}
			f.Progress.HP[striker] = 0
			e.Threat[striker] = 300
			if f.threatTarget(e, 0) == striker {
				t.Error("targeted a downed hero")
			}
			f.rest(&f.Progress)
		})
	}
}

func TestPursuitHandoffFrontline(t *testing.T) {
	f, e := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.warp(point{})
	e.point = point{X: 1.5}
	f.Target = e.ID
	post := point{X: -10}
	f.command(fieldOrder{Mode: "guard", Hero: f.Lineup[healer], point: post})
	for range 30 {
		f.move(.1)
	}
	f.hit(e, tank, 25, "strike")
	f.handoff(healer)
	for range 20 {
		f.move(.05)
		if f.anchor() != post || e.dist(f.Members[tank]) > f.attackReach(tank) {
			t.Fatal("taking control of a posted healer broke the front line", f.Members)
		}
	}
	if d := e.dist(f.Members[striker]); d < 4.5 || d >= f.attackReach(striker) {
		t.Fatal("striker lost firing position during healer takeover", d)
	}
	f.direction = point{X: -1}
	for range 10 {
		f.move(.05)
	}
	if f.anchor().X >= post.X || e.dist(f.Members[tank]) <= f.attackReach(tank) {
		t.Fatal("tank ignored explicit retreat", f.Members)
	}
}

func TestHealingThreat(t *testing.T) {
	f, e := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.warp(point{})
	e.point, e.Chasing = point{X: 1.5}, true
	post := point{X: -8}
	f.command(fieldOrder{Mode: "guard", Hero: f.Lineup[healer], point: post})
	for range 30 {
		f.move(.1)
	}
	if f.Members[healer] != post || f.threatCandidate(e, healer) {
		t.Fatal("idle healer should be outside formation")
	}
	f.Progress.HP[tank] -= 6
	f.restoreHealth(tank, tank, 2, true, "")
	f.heal(healer, tank, 30)
	f.heal(healer, tank, 30)
	if e.Threat[healer] != 2 || e.Threat[tank] != 0 || !f.threatCandidate(e, healer) || f.threatTarget(e, 0) != tank {
		t.Fatal("expected only four points of actual healing to count", e.Threat)
	}
	add := &f.Foes[1]
	if add.Chasing || add.Threat[healer] != 0 {
		t.Fatal("healing attracted an idle patrol")
	}
	add.point, add.Chasing, add.HP = point{Z: 1}, true, 100
	f.Progress.HP[tank] -= 8
	f.techniqueHeal(healer, tank, 8)
	if e.Threat[healer] != 4 || add.Threat[healer] != 2 {
		t.Fatal("healing threat did not split across attackers", e.Threat, add.Threat)
	}
	add.Chasing = false
	for range 5 {
		f.Progress.HP[tank] -= 10
		f.heal(healer, tank, 10)
	}
	if f.threatTarget(e, 0) != healer {
		t.Fatal("uncontested healing should draw an unmarked enemy", e.Threat)
	}
	f.Target, f.Shield = e.ID, 1
	e.TauntUntil = f.Elapsed + f.Shield
	if aim := f.focusReadout(); aim.Pursued != "0" || aim.AfterGuard != "2" {
		t.Fatal("missing warning for posted healer", aim)
	}
	open := f.mesh
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, []fieldRect{{point: point{X: -4}, W: 1, D: 4}})
	if aim := f.focusReadout(); aim.AfterGuard != "" {
		t.Fatal("forecast through cover", aim)
	}
	f.mesh = open
	f.hit(e, tank, 10, "strike")
	if aim := f.focusReadout(); aim.AfterGuard != "" {
		t.Fatal("warning survived recovered threat", aim)
	}
	f.Shield = 0
	if f.threatTarget(e, 0) != tank {
		t.Fatal("tank could not recover attention", e.Threat)
	}
	f.Members[healer] = point{X: -10}
	if f.threatCandidate(e, healer) {
		t.Fatal("healing bypassed pursuit range")
	}
}

func TestPursuitHandoff(t *testing.T) {
	f, e := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.warp(point{})
	e.point = point{X: 1.5}
	f.world.Patrols[0].point = e.point
	f.world.Patrols[0].ToX, f.world.Patrols[0].ToZ = 2, 0
	f.Target = e.ID
	post := point{X: -10}
	f.command(fieldOrder{Mode: "guard", Hero: f.Lineup[healer], point: post})
	for range 30 {
		f.move(.1)
	}
	if f.Members[healer] != post || e.dist(post) <= pursuitRange {
		t.Fatal("healer did not reach the rear post", f.Members)
	}
	f.hit(e, tank, 25, "strike")
	hp := e.HP
	e.Threat[healer] = 500
	f.markCast(e, f.combatSpec(e.fieldEnemy).Cast, 1.5, 2, f.anchor())
	f.handoff(healer)
	f.advanceFoe(0, .1)
	if !e.Chasing || e.Returning || e.HP != hp || e.Remaining != 1.4 || f.threatTarget(e, 0) != tank {
		t.Fatal("handoff reset the encounter or attracted an unreachable target", e.Status, e.HP, e.Remaining, e.Threat)
	}
	before := f.Progress.HP[tank]
	for range 14 {
		f.advanceFoe(0, .1)
	}
	if f.Progress.HP[tank] >= before || e.Remaining > 0 {
		t.Fatal("announced attack missed the stationary tank")
	}
	f.Members[tank] = post
	f.advanceFoe(0, .1)
	if !e.Returning || e.HP != e.MaxHP {
		t.Fatal("inactive bystander kept the fight alive")
	}
}

func TestPursuitHandoffGuard(t *testing.T) {
	for _, mode := range []string{"distant", "covered", "exposed"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			e.point = point{}
			f.Members[tank] = point{X: 1.5}
			f.Members[striker] = point{X: 9}
			f.Members[healer] = point{X: pursuitRange}
			var walls []fieldRect
			switch mode {
			case "distant":
				f.Members[healer].X++
			case "covered":
				walls = []fieldRect{{point: point{X: 10}, W: .6, D: 2}}
			}
			f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, walls)
			f.command(fieldOrder{Mode: "hold", Hero: f.Lineup[healer]})
			e.Threat = [3]float64{25, 0, 500}
			want := tank
			if mode == "exposed" {
				want = healer
			}
			for _, leader := range []int{tank, striker, healer, striker, tank} {
				if leader != f.Leader {
					f.handoff(leader)
				}
				if got := f.threatTarget(e, 0); got != want || f.pursuitVictim(e) != want || (f.liveThreat(healer, e) != nil) != (want == healer) {
					t.Fatalf("leader %d changed pursuit to %d, want %d", leader, got, want)
				}
			}
		})
	}
}

func TestPursuitHandoffStrike(t *testing.T) {
	for _, kind := range []string{"wolf", "goblin"} {
		t.Run(kind, func(t *testing.T) {
			f, e := profileParty(t)
			f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, []fieldRect{{point: point{X: 3}, W: 1, D: 4}})
			e.point, e.Kind, e.Timer = point{}, kind, 0
			f.world.Patrols[0].point = e.point
			f.Members = [3]point{{X: 1}, {Z: -2}, {X: 5}}
			e.Threat = [3]float64{25, 0, 500}
			before := f.Progress.HP
			f.handoff(healer)
			f.advanceFoe(0, .1)
			if e.Hits != 1 || f.Progress.HP[tank] >= before[tank] || f.Progress.HP[healer] != before[healer] {
				t.Fatal("switching to a hidden healer diverted the attack", e.Status, f.Progress.HP)
			}
			f.Members[healer] = point{Z: 4}
			if f.pursuitVictim(e) != healer || f.threatTarget(e, 0) != healer {
				t.Fatal("stepping back into view lost earned threat", e.Threat)
			}
		})
	}
}

func TestPursuitBoundaries(t *testing.T) {
	f, e := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.warp(point{X: -12})
	e.point = point{}
	f.world.Patrols[0].point = e.point
	f.world.Patrols[0].ToX, f.world.Patrols[0].ToZ = 1, 0
	f.Members[striker] = point{X: -6}
	f.command(fieldOrder{Mode: "hold", Hero: f.Lineup[striker]})
	if f.canPursueParty(e) {
		t.Fatal("idle guard prolonged pursuit")
	}
	f.hit(e, striker, 10, "spark")
	f.advanceFoe(0, .1)
	if !e.Chasing || f.threatTarget(e, 0) != striker {
		t.Fatal("lost the attacking guard")
	}
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, []fieldRect{{point: point{X: -3}, W: 1, D: 4}})
	if f.canPursueParty(e) {
		t.Fatal("guard behind cover prolonged pursuit")
	}
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.Progress.HP[striker] = 0
	if f.canPursueParty(e) {
		t.Fatal("fallen guard prolonged pursuit")
	}
	f.Progress.HP[striker] = 1
	f.world.Patrols[0].point = point{X: 15}
	f.world.Patrols[0].ToX = 16
	f.advanceFoe(0, .1)
	if !e.Returning || e.Chasing {
		t.Fatal("guard pulled patrol out of its territory")
	}
}

func TestBulwarkRangeAndReload(t *testing.T) {
	f, near := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 60, D: 60}}, nil)
	f.warp(point{})
	f.Members = [3]point{{}, {X: 2}, {X: 1}}
	far, late := &f.Foes[1], &f.Foes[2]
	near.point, far.point, late.point = point{X: 8}, point{X: 8.01}, point{X: 3}
	far.Chasing, late.Chasing = true, false
	for _, e := range []*foeState{near, far, late} {
		e.Threat = [3]float64{5, 100, 0}
	}
	f.resolveCast("guard", near)
	if near.Threat[tank] != 130 || far.Threat[tank] != 5 || late.Threat[tank] != 5 {
		t.Fatal("challenge changed the wrong threats", near.Threat, far.Threat, late.Threat)
	}
	late.Chasing = true
	far.point.X = 4
	near.Threat[striker] = 250
	check := func(f *fieldSession, e *foeState, taunt float64) {
		t.Helper()
		want, after := striker, ""
		if taunt > 0 {
			want, after = tank, "1"
		}
		f.Target = e.ID
		view := f.focusReadout()
		pct := f.liveThreat(striker, e)
		if f.threatTarget(e, 0) != want || view == nil || view.Pursued != strconv.Itoa(want) || view.AfterGuard != after || view.GuardLeft != taunt || pct == nil || (*pct == 100) != (want == striker) {
			t.Fatalf("%s taunt %.1f, wrong pursuit or forecast %+v", e.ID, taunt, view)
		}
	}
	length := f.guardDuration(tank)
	f.Shield += 2
	check(f, near, length)
	check(f, far, 0)
	check(f, late, 0)
	f.Elapsed += .75
	f.Shield -= .75
	length -= .75
	g := reloadOrders(t, f)
	g.mesh, g.Members = f.mesh, f.Members
	for _, e := range []*foeState{near, far, late} {
		g.foe(e.ID).point = e.point
	}
	check(g, g.foe(near.ID), length)
	check(g, g.foe(far.ID), 0)
	g.Elapsed += length
	g.Shield -= length
	check(g, g.foe(near.ID), 0)
	if !g.guarded(striker) {
		t.Fatal("independent protection expired with taunt")
	}
	f.Company[tank].Role = f.Company[striker].Role
	if f.tauntLeft(near) != 0 {
		t.Fatal("taunt transferred to a party without a tank")
	}
	near.disengage()
	if near.TauntUntil != 0 {
		t.Fatal("retreat kept the taunt active")
	}
}

func TestShieldWithoutTaunt(t *testing.T) {
	f, e := profileParty(t)
	f.Shield = 3
	e.Threat = [3]float64{10, 100, 0}
	g := reloadOrders(t, f)
	foe := g.foe(e.ID)
	if !g.guarded(tank) || g.threatTarget(foe, 0) != striker || g.focusReadout().AfterGuard != "" {
		t.Fatal("loading a shield without a taunt changed pursuit")
	}
}
