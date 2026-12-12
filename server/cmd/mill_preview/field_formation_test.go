package main

import "testing"

func TestFormationTurns(t *testing.T) {
	for _, shape := range []string{"wedge", "spread", "column"} {
		t.Run(shape, func(t *testing.T) {
			f := fresh(t)
			f.unlock("oren")
			f.unlock("vara")
			f.Formation = shape
			f.mesh = makeMesh([]fieldRect{{W: 100, D: 100}}, nil)
			f.direction = point{X: 1}
			f.Members = [3]point{}
			for range 47 {
				f.move(.05)
			}
			for _, dir := range []point{{X: -1}, {Z: -1}, {Z: 1}, {X: 1}} {
				f.direction = dir
				for tick := range 27 {
					prior := f.Members
					f.move(.05)
					for i := 1; i < 3; i++ {
						if prior[i].dist(f.Members[i]) > 5.65*.05+.000001 {
							t.Fatalf("member %d exceeded step budget %v -> %v", i, prior, f.Members)
						}
						for k := 0; k < i; k++ {
							if d := f.Members[i].dist(f.Members[k]); d < .63 {
								t.Fatalf("turn %v tick %d gap %.2fm %v -> %v", dir, tick, d, prior, f.Members)
							}
						}
					}
				}
			}
			f.direction = point{}
			for range 50 {
				f.move(.05)
			}
			before := f.Members
			for range 10 {
				f.move(.05)
			}
			if f.Members != before {
				t.Fatalf("did not settle %v -> %v", before, f.Members)
			}
		})
	}
}

func TestFormationDoorway(t *testing.T) {
	f := fresh(t)
	f.unlock("oren")
	f.unlock("vara")
	f.mesh = makeMesh([]fieldRect{{point{-6, 0}, 8, 9}, {point{}, 4, 1.6}, {point{6, 0}, 8, 9}}, nil)
	f.Members = [3]point{{-5, 0}, {-5, -2}, {-5, 2}}
	f.Formation = "spread"
	for tick := range 110 {
		prior := f.Members
		f.direction = point{}
		if tick < 48 {
			f.direction = point{X: 1}
		}
		f.move(.05)
		for i, p := range f.Members {
			if !f.mesh.clear(prior[i], p) {
				t.Fatalf("crossed wall %v -> %v", prior, f.Members)
			}
		}
	}
	for _, p := range f.Members {
		if p.X <= 2 {
			t.Fatal("party failed to emerge", f.Members)
		}
	}
	if f.Members[1].dist(f.Members[2]) < 5.3 {
		t.Fatal("spread did not reopen", f.Members)
	}
}

func TestFormationNearWall(t *testing.T) {
	f := fresh(t)
	f.unlock("oren")
	f.unlock("vara")
	f.Formation = "column"
	f.mesh = makeMesh([]fieldRect{{W: 10, D: 10}}, nil)
	f.Facing = point{1, 0}
	f.Members = [3]point{{-3.75, 0}, {-4.9, 0}, {-4.8, 1}}
	for range 60 {
		f.move(.05)
	}
	if f.Members[1].dist(f.Members[2]) < .8 {
		t.Fatal("rear rank stacked against wall", f.Members)
	}
	before := f.Members
	for range 15 {
		f.move(.05)
	}
	if f.Members != before {
		t.Fatal("column kept changing at wall", before, f.Members)
	}
}
