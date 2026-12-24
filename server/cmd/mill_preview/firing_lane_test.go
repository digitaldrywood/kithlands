package main

import "testing"

func TestFiringLaneNearIdlePack(t *testing.T) {
	for _, target := range []string{"mill_bat", "wood_wolf"} {
		t.Run(target, func(t *testing.T) {
			checkIdlePack(t, target)
		})
	}
}

func checkIdlePack(t *testing.T, target string) {
	t.Helper()
	f := marchingTrio(t)
	f.warp(point{X: 5})
	bat, wolf := f.foe("mill_bat"), f.foe("wood_wolf")
	bat.Chasing = true
	bat.Timer = 240
	wolf.point, wolf.Pause = point{X: 11.4}, 240
	f.selectTarget(target)
	for range 60 {
		f.move(.05)
		for _, i := range []int{striker, healer} {
			if at := f.Members[i]; wolf.dist(at) <= wolf.Aggro && f.mesh.clear(at, wolf.point) {
				t.Fatalf("companion %d entered detection range at %v", i, at)
			}
		}
	}
	for _, i := range []int{striker, healer} {
		if at := f.Members[i]; bat.dist(at) >= f.attackReach(i) || bat.dist(at) < 4 || !f.mesh.clear(at, bat.point) {
			t.Fatalf("companion %d lost its firing lane at %v", i, at)
		}
	}
	f.handoff(striker)
	f.fight(.05)
	if wolf.Chasing || f.Target != bat.ID {
		t.Fatal("switching to the back line pulled the wolf")
	}
}

func TestSpreadAtSpan(t *testing.T) {
	f := tideParty(t)
	f.Formation = "spread"
	f.warp(point{712.165, 120.011})
	f.Members[striker] = point{708.223, 116.006}
	f.Members[healer] = point{709.816, 115.240}
	e := &f.Foes[0]
	e.point, e.Chasing = point{712.417, 120.805}, true
	f.Target = e.ID
	for range 60 {
		f.move(combatStep)
	}
	if gap := f.Members[striker].dist(f.Members[healer]); gap <= f.rules.Resonance.Radius {
		t.Fatalf("shared aftershock at %.3fm: %v", gap, f.Members)
	}
	for _, i := range []int{striker, healer} {
		at := f.Members[i]
		if at.dist(e.point) >= f.attackReach(i) || !f.mesh.clear(at, e.point) || !f.mesh.clear(at, f.anchor()) {
			t.Fatal("lost firing lane", i, at)
		}
	}
	before := f.Members
	for range 20 {
		f.move(combatStep)
	}
	if before != f.Members {
		t.Fatal("unstable spread", before, f.Members)
	}
}

func TestMobileFiringLane(t *testing.T) {
	f := marchingTrio(t)
	f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, []fieldRect{{point: point{1, -.8}, W: .6, D: .8}})
	f.warp(point{})
	f.Facing = point{1, 0}
	f.Formation = "wedge"
	f.Doctrine = map[string]int{"rook": 3, "mira": 3}
	e := &f.Foes[0]
	f.Target = e.ID
	e.point = point{7.6, 0}
	for range 20 {
		f.move(.05)
	}
	if f.Members[striker].dist(e.point) < f.attackReach(striker) {
		t.Fatal("advanced on an idle target")
	}
	e.Chasing = true
	for range 35 {
		before := f.Members
		f.move(.05)
		for _, i := range []int{striker, healer} {
			if before[i].dist(f.Members[i]) > .283 || !f.mesh.clear(before[i], f.Members[i]) {
				t.Fatal("crossed wall or step budget", before, f.Members)
			}
		}
	}
	for _, i := range []int{striker, healer} {
		if f.Members[i].dist(e.point) >= f.attackReach(i) || !f.mesh.clear(f.Members[i], e.point) {
			t.Fatal("missed open lane", i, f.Members)
		}
	}
	if f.anchor() != (point{}) || f.Target != e.ID {
		t.Fatal("moved leader or retargeted")
	}
	at := f.Members
	for range 10 {
		f.move(.05)
	}
	if at != f.Members {
		t.Fatal("unstable formation", at, f.Members)
	}
	e.Chasing = false
	for range 24 {
		f.move(.05)
	}
	if f.Members[striker].X >= 0 || f.Members[healer].X >= 0 {
		t.Fatal("failed to regroup", f.Members)
	}
}

func TestPatrolCrossingBeyondCover(t *testing.T) {
	f := marchingTrio(t)
	guard := patrolZone{point{0, 4}, 5}
	lane := []patrolZone{guard}
	start, end := point{-8, 0}, point{8, 0}
	ground := []fieldRect{{W: 24, D: 24}}
	f.mesh = makeMesh(ground, []fieldRect{{point: point{-4, 2}, W: 1, D: 1}})
	if f.mesh.clear(start, guard.point) || !f.mesh.clear(point{}, guard.point) || !f.mesh.clear(start, end) {
		t.Fatal("expected only the approach to be concealed")
	}
	for _, pair := range [][2]point{{start, end}, {end, start}} {
		if f.patrolRisk(pair[0], pair[1], lane) != 1 || f.safePatrolStep(pair[0], pair[1], lane) {
			t.Errorf("missed exposed crossing from %v to %v", pair[0], pair[1])
		}
	}
	f.mesh = makeMesh(ground, []fieldRect{{point: point{0, 2}, W: 1, D: 1}})
	if f.patrolRisk(start, end, lane) != 1 {
		t.Fatal("narrow cover concealed the middle but not both approaches")
	}
	f.mesh = makeMesh(ground, []fieldRect{{point: point{0, 2}, W: 6, D: 1}})
	if f.patrolRisk(start, end, lane) != 0 || !f.safePatrolStep(start, end, lane) {
		t.Fatal("rejected route screened throughout detection range")
	}
}
