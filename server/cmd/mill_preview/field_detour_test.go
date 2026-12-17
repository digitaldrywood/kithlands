package main

import "testing"

// A mobile companion should be able to pass a warning separating two
// safe positions. Neither the leader nor a deliberately held ally moves.
func TestTacticsPassWarning(t *testing.T) {
	for _, role := range []int{tank, healer} {
		for _, side := range []int{-1, 0, 1} {
			f := marchingTrio(t)
			f.mesh = makeMesh([]fieldRect{{W: 22, D: 22}}, nil)
			f.warp(point{})
			f.Leader = striker
			f.Facing = point{X: 1}
			f.Formation = "column"
			f.Foes = f.Foes[:2]
			target, blast := &f.Foes[0], &f.Foes[1]
			target.point = point{X: 4.6}
			target.Chasing = true
			blast.point = point{X: 6}
			blast.Chasing = true
			f.Target = target.ID
			f.Doctrine = map[string]int{f.Lineup[role]: 3}
			other := tank + healer - role
			f.command(fieldOrder{Hero: f.Lineup[other], Mode: "hold"})
			center := point{X: 1.2, Z: .25 * float64(side)}
			from := point{X: -1.6}
			if role == healer {
				from = point{X: -5.5}
				center.X = -3.25
			}
			f.Members[role] = from
			f.markCast(blast, "Warning", 1.75, 1.45, center)
			for range 34 {
				at := f.Members[role]
				f.move(.05)
				next := f.Members[role]
				if !f.mesh.clear(at, next) || at.dist(next) > 5.65*.05+1e-6 || f.blastAt(next) != nil {
					t.Fatalf("unsafe step for %d: %v -> %v", role, at, next)
				}
				blast.Remaining -= .05
			}
			if f.anchor() != (point{}) || f.Members[other] != (point{}) || f.Target != target.ID {
				t.Fatal("lost orders", f.Members, f.Target)
			}
			missed := f.Members[role].dist(target.point) >= f.attackReach(role)
			if role == healer {
				missed = f.Members[role].dist(point{X: -1.25}) > .3
			}
			if missed {
				t.Errorf("role %d offset %d stopped short at %v", role, side, f.Members[role])
			}
		}
	}
}

func TestTacticsWarningCorridor(t *testing.T) {
	f := marchingTrio(t)
	f.warp(point{})
	f.Foes = f.Foes[:2]
	e, other := &f.Foes[0], &f.Foes[1]
	e.Chasing = true
	f.markCast(e, "Warning", 2, 1.6, point{})
	goal := point{X: 2.4}
	room := []fieldRect{{W: 20, D: 20}}
	for _, tc := range []string{"north wall", "south wall", "second warning", "no opening", "unsafe goal"} {
		t.Run(tc, func(t *testing.T) {
			other.Chasing = false
			var walls []fieldRect
			end := goal
			switch tc {
			case "north wall", "south wall", "no opening":
				for _, z := range []float64{-2.5, 2.5} {
					if tc == "north wall" && z > 0 || tc == "south wall" && z < 0 {
						continue
					}
					walls = append(walls, fieldRect{point: point{Z: z}, W: 1.8, D: 3})
				}
			case "second warning":
				other.Chasing = true
				f.markCast(other, "Overlap", 2, 1.4, point{Z: -2})
			case "unsafe goal":
				end = point{}
			}
			f.mesh = makeMesh(room, walls)
			at := point{X: -2.4}
			for range 38 {
				next := f.evade(at, at.toward(end, .25), end, .25, f.moveSpeed(healer))
				if at.dist(next) > .250001 || !f.mesh.clear(at, next) || f.blastAt(next) != nil {
					t.Fatal("unsafe step", at, next)
				}
				at = next
			}
			if tc == "no opening" || tc == "unsafe goal" {
				if at.X > -1.6 || at.Z != 0 {
					t.Fatal("should wait on near side", at)
				}
			} else if at.dist(end) > .01 {
				t.Fatal("did not reach goal", at)
			}
		})
	}
}
