package main

import "testing"

func TestCombatPositionBackWall(t *testing.T) {
	for _, tc := range []struct {
		name  string
		party func(*testing.T) *fieldSession
	}{
		{"standard", marchingTrio},
		{"hybrids", mixedParty},
	} {
		for _, shape := range []string{"wedge", "column", "spread"} {
			t.Run(tc.name+"/"+shape, func(t *testing.T) {
				f := tc.party(t)
				f.Formation = shape
				gap := 1.35
				if shape == "column" {
					gap = .8
				}
				e := positionParty(f, point{X: 1.5})
				// One metre between the tank and the wall, with open flanks.
				// The second layout closes one flank, leaving room on the other.
				for _, z := range []float64{0, 15} {
					f.mesh = makeMesh([]fieldRect{{point: point{X: 11, Z: z}, W: 24, D: 32}}, nil)
					f.warp(point{})
					f.Target = e.ID
					settleParty(t, f)
					if f.anchor() != (point{}) || f.Members[striker].dist(f.Members[healer]) < gap || !f.aidVisible(healer, tank) {
						t.Fatal("lost tank, separation or healing line", f.Members)
					}
					for _, i := range []int{striker, healer} {
						at := f.Members[i]
						if d := e.dist(at); d < 4.5-1e-6 || d >= f.attackReach(i) || !f.mesh.clear(at, e.point) || at.X > e.X {
							t.Fatal("expected a clear ranged flank", i, d, f.Members)
						}
					}
				}
			})
		}
	}
}
