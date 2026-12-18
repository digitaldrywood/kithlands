package main

import (
	"math"
	"testing"
)

func TestArrivalFormation(t *testing.T) {
	f := marchingTrio(t)
	stops := []point{f.place("roads").point, f.place("weir_boat").point, f.place("sedge_boat").point, f.wild.Delta.Sunwash.Landing}
	for _, r := range f.wild.Regions {
		stops = append(stops, r.Arrival)
	}
	for _, landing := range stops {
		for _, shape := range []string{"wedge", "spread", "column"} {
			f.Formation = shape
			for turn := range 8 {
				f.Leader = turn % 3
				angle := float64(turn) * math.Pi / 4
				f.Facing = point{math.Cos(angle), math.Sin(angle)}
				f.warpInFormation(landing)
				if f.anchor() != landing {
					t.Fatal("leader moved off landing")
				}
				for i, member := range f.Members {
					if !f.mesh.clear(landing, member) {
						t.Fatal("blocked arrival", landing, member)
					}
					for _, other := range f.Members[:i] {
						if member.dist(other) < .7 {
							t.Fatal("crowded landing", landing, shape, turn, f.Members)
						}
					}
				}
			}
		}
	}
}

func TestStationaryHandoff(t *testing.T) {
	for _, shape := range []string{"wedge", "spread", "column"} {
		t.Run(shape, func(t *testing.T) {
			f := marchingTrio(t)
			f.Foes = nil
			f.Formation = shape
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			f.direction = point{X: 1}
			for range 30 {
				f.move(.05)
			}
			f.direction = point{}
			for range 30 {
				f.move(.05)
			}
			start := f.Members
			for _, next := range []int{2, 0, 1} {
				pulse(f, fieldCommand{Leader: &next})
				for range 20 {
					f.move(.05)
				}
				if f.Leader != next || f.Members != start {
					t.Fatalf("switch to %d moved party %v -> %v", next, start, f.Members)
				}
			}
			for range 15 {
				pulse(f, fieldCommand{DZ: 1})
			}
			for i, at := range f.Members {
				if at.dist(start[i]) < 1 {
					t.Fatalf("hero %d stayed behind after departure", i)
				}
			}
		})
	}
}

func TestStationaryHandoffInterrupted(t *testing.T) {
	for _, action := range []string{"formation", "ambush"} {
		t.Run(action, func(t *testing.T) {
			f := marchingTrio(t)
			e := positionParty(f, point{X: 5})
			e.Chasing = false
			f.Target = ""
			f.Formation = "wedge"
			f.Members = [3]point{{}, {-1.18, -.94}, {-1.18, .94}}
			f.handoff(2)
			start := f.Members
			f.move(.05)
			if f.Members != start {
				t.Fatal("party moved before interruption")
			}
			if action == "formation" {
				f.Formation = "column"
			} else {
				e.Chasing = true
				f.Target = e.ID
			}
			f.move(.05)
			if f.Members == start || f.handoffLine != nil {
				t.Fatal("party ignored", action)
			}
		})
	}
}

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

func TestMountedFormation(t *testing.T) {
	for _, shape := range []string{"column", "wedge", "spread"} {
		t.Run(shape, func(t *testing.T) {
			f := mountCompany(t)
			f.Foes = nil
			f.Formation = shape
			f.Facing = point{Z: 1}
			pulse(f, fieldCommand{Action: "mount:buy:alden"})
			pulse(f, fieldCommand{Action: "mount:ride:alden"})
			for _, heading := range []point{{Z: 1}, {Z: -1}, {X: 1}, {X: -1}} {
				f.Facing = heading
				for tick := range 48 {
					before := f.Members
					f.move(combatStep)
					for i, at := range f.Members {
						if at.dist(before[i]) > combatStep*f.moveSpeed(i)+1e-7 || !f.mesh.clear(before[i], at) {
							t.Fatal("invalid step", i, before, f.Members)
						}
					}
					if tick > 42 && f.Members != before {
						t.Fatal("formation did not settle", before, f.Members)
					}
				}
				t.Logf("%v spacing %.2f, %.2f, rear gap %.2f", heading, f.Members[1].dist(f.anchor()), f.Members[2].dist(f.anchor()), f.Members[1].dist(f.Members[2]))
				for _, at := range f.Members[1:] {
					if at.dist(f.anchor()) < 2.2 {
						t.Error("mounted leader crowded", f.Members)
					}
				}
				if f.Members[1].dist(f.Members[2]) < .9 {
					t.Error("companions stacked", f.Members)
				}
			}
		})
	}
}

func TestMountedNarrowPass(t *testing.T) {
	f := mountCompany(t)
	f.Foes = nil
	f.Formation = "column"
	f.Facing = point{X: 1}
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	pulse(f, fieldCommand{Action: "mount:ride:alden"})
	start := f.anchor()
	f.mesh = makeMesh([]fieldRect{{start.add(point{X: 2.35}), 10, 1.6}}, nil)
	f.Members = [3]point{start, start.add(point{X: -1}), start.add(point{X: -2})}
	for range 24 {
		f.move(combatStep)
	}
	if f.Members[1].dist(f.Members[2]) < .9 {
		t.Fatal("rear rank stacked in narrow passage", f.Members)
	}
	f.direction = point{X: 1}
	for range 14 {
		f.move(combatStep)
	}
	f.direction = point{}
	for range 24 {
		f.move(combatStep)
	}
	if f.Members[1].dist(f.anchor()) < 2.2 || f.Members[2].dist(f.Members[1]) < .9 {
		t.Fatal("column failed to reopen", f.Members)
	}
	pulse(f, fieldCommand{Action: "mount:off"})
	for range 24 {
		f.move(combatStep)
	}
	if math.Abs(f.Members[1].dist(f.anchor())-1.25) > .001 {
		t.Fatal("dismount did not restore normal spacing", f.Members)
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
