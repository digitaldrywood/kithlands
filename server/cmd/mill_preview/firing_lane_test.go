package main

import "testing"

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
