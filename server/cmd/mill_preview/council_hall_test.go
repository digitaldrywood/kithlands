package main

import "testing"

func TestCouncilHallRoutes(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			n := d.Hall.point
			side := point{n.Z, -n.X}
			inside := f.place(d.stepID(-2)).point
			outside := inside.sub(n.mul(6.75))
			if !f.mesh.clear(inside, outside) {
				t.Fatal("doorway is blocked")
			}
			for _, offset := range []float64{-2, 2} {
				from := outside.add(side.mul(offset))
				to := inside.add(side.mul(offset))
				if f.mesh.clear(from, to) {
					t.Fatal("can pass straight through wall")
				}
				if len(f.mesh.route(from, to)) < 2 || len(f.mesh.route(to, from)) < 2 {
					t.Fatal("missing path through door")
				}
			}
		})
	}
}
