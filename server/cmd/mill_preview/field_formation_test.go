package main

import (
	"encoding/json"
	"math"
	"os"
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

func checkLanding(t *testing.T, f *fieldSession, at point) {
	t.Helper()
	if f.anchor() != at {
		t.Fatal("leader off landing", f.Formation, f.Leader, at, f.Members)
	}
	for i, p := range f.Members {
		if !f.mesh.clear(at, p) {
			t.Fatal("blocked arrival", f.Formation, f.Leader, at, p)
		}
		for _, other := range f.Members[:i] {
			if p.dist(other) < .7 {
				t.Fatal("overlap", f.Formation, f.Leader, at, f.Members)
			}
		}
	}
}

func TestFerryFormation(t *testing.T) {
	f := marchingTrio(t)
	f.questItem(passage, 1)
	f.questItem(deltaDone, 1)
	for _, routes := range []map[string]string{f.wild.Crossing.Gates, f.wild.Delta.Tale.Ferries} {
		for from, to := range routes {
			for _, shape := range []string{"wedge", "spread", "column"} {
				f.Formation = shape
				for turn := range 8 {
					f.Leader = turn % 3
					angle := float64(turn) * math.Pi / 4
					f.Facing = point{math.Cos(angle), math.Sin(angle)}
					f.warp(f.place(from).point)
					if f.wild.Crossing.Gates[from] != "" {
						f.visitCrossing(from)
					} else {
						f.visitDelta(from)
					}
					checkLanding(t, f, f.place(to).point)
				}
			}
		}
	}
}

func TestRescueFormation(t *testing.T) {
	f := tideParty(t)
	for _, shape := range []string{"wedge", "spread", "column"} {
		f.Formation = shape
		for leader := range 3 {
			f.Leader = leader
			f.Facing = point{Z: 1}
			for index, step := range f.rescue.Stages {
				if !step.Checkpoint {
					continue
				}
				f.warp(f.rules.Spawn)
				f.Rescue = rescueState{Index: index, Secured: map[string]bool{}, Reckoning: index >= f.rescue.Boundary}
				f.frontierAction(f.frame(false).Frontier.Action)
				if !f.Rescue.Active {
					t.Fatal("failed to embark", index)
				}
				checkLanding(t, f, f.place(f.frontierCheckpoint()).point)
				at := f.place(step.ID).point
				f.warpInFormation(at)
				ally := (leader + 1) % 3
				f.Members[ally].Z -= .2
				before := f.Members
				f.advanceFrontier()
				if f.Members != before {
					t.Fatal("checkpoint teleported party", step.ID, before, f.Members)
				}
				f.frontierAction("frontier:leave")
				checkLanding(t, f, f.rules.Spawn)
				for slot := range f.Progress.Size {
					f.Leader = slot
					if !f.canSwap() {
						t.Fatal("outside camp after switching leaders", shape, leader, slot, f.Members)
					}
				}
				f.Leader = leader
			}
		}
	}
}

func TestRescueCheckpointRecovery(t *testing.T) {
	f := tideParty(t)
	f.Rescue.Active, f.Rescue.Reckoning = true, true
	f.Leader = 2
	at := f.place(f.frontierStage().ID).point
	f.warp(at)
	f.Progress.HP[0] = 0
	f.Members[0].X += 12
	f.Members[1].Z -= 9
	f.advanceFrontier()
	for i, p := range f.Members {
		if f.Progress.HP[i] != f.member(f.Progress, i).MaxHP || f.Mana[i] != 100 || !f.mesh.clear(at, p) || p.dist(at) > formationTether {
			t.Fatal("lost companion", i, p, at)
		}
		for _, other := range f.Members[:i] {
			if p.dist(other) < .7 {
				t.Fatal("stacked recovery", f.Members)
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

func TestFormationAtShop(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	for _, id := range []string{"farmer", "warden", "hermit", "market", "shaft"} {
		host := f.place(id)
		for _, shape := range []string{"wedge", "column", "spread"} {
			for turn := range 8 {
				f.Formation = shape
				angle := float64(turn) * math.Pi / 4
				f.Facing = point{math.Cos(angle), math.Sin(angle)}
				start := host.add(point{Z: 1.1})
				f.warpInFormation(start)
				check := func() {
					t.Helper()
					for i, at := range f.Members {
						if i != f.Leader && host.dist(at) < .82 {
							t.Fatalf("%s %s turn %d companion %d stands %.3fm from host", id, shape, turn, i, host.dist(at))
						}
					}
				}
				check()
				f.direction = point{X: -1}
				for tick := range 60 {
					if tick == 10 {
						f.direction = point{}
					}
					before := f.Members
					f.move(.05)
					check()
					for i, at := range f.Members {
						if at.dist(before[i]) > .05*f.moveSpeed(i)+.000001 || !f.mesh.clear(before[i], at) {
							t.Fatalf("%s %s turn %d illegal step for %d", id, shape, turn, i)
						}
					}
				}
				last := f.Members
				f.move(.05)
				if last != f.Members || f.anchor().dist(start) < 1.5 || !f.restingFormation() {
					t.Errorf("%s %s turn %d party did not settle %v -> %v", id, shape, turn, last, f.Members)
				}
			}
		}
	}
}

func TestFormationAtRegionalHosts(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	for _, site := range f.world.Sites {
		host := site.point
		if site.Prop == "npc" && (site.Kind == "wild" || site.Kind == "merchant") {
			host.Z -= .87
		} else if !site.storyHost() {
			continue
		}
		for _, shape := range []string{"column", "wedge", "spread"} {
			t.Run(site.ID+"/"+shape, func(t *testing.T) {
				f.Formation = shape
				f.direction = point{}
				f.Facing = point{Z: 1}
				start := host.add(point{Z: 1.25})
				if !f.mesh.clear(host, start) {
					f.Facing = point{Z: -1}
					start = host.add(point{Z: -1.25})
				}
				f.warpInFormation(start)
				if !f.near(site) {
					t.Fatal("leader cannot interact from approach", start, site.point)
				}
				check := func() {
					t.Helper()
					for i, at := range f.Members {
						if i != f.Leader && at.dist(host) < .82 {
							t.Fatalf("companion %d is %.3fm from resident", i, at.dist(host))
						}
					}
				}
				check()
				f.direction = point{X: 1}
				for tick := range 60 {
					if tick == 6 {
						f.direction = point{}
					}
					before := f.Members
					f.move(.05)
					check()
					for i, at := range f.Members {
						if at.dist(before[i]) > .05*f.moveSpeed(i)+.000001 || !f.mesh.clear(before[i], at) {
							t.Fatalf("illegal step for %d at tick %d", i, tick)
						}
					}
				}
				if f.anchor().dist(start) < 1 || !f.restingFormation() {
					t.Fatal("party did not settle", f.Members)
				}
			})
		}
	}
}

func TestFormationAtSquareWorkers(t *testing.T) {
	checkSquareWorkers(t, fresh(t), "")
}
func checkSquareWorkers(t *testing.T, f *fieldSession, only string) {
	t.Helper()
	f.unlock("kest")
	f.unlock("fenn")
	f.Foes = nil
	if _, ok := f.almanac.Circles["coal"]; !ok || len(f.almanac.Circles) != len(f.almanac.Places) || f.Lineup != [3]string{"alden", "kest", "fenn"} {
		t.Fatalf("got %d squares and lineup %v", len(f.almanac.Circles), f.Lineup)
	}
	const dt = .05
	const crossing, settling = 24, 50
	traces := make(map[string]map[string][][3]point)
	for id, circle := range f.almanac.Circles {
		if only != "" && id != only {
			continue
		}
		center := f.almanac.Places[id].center.add(circle.point)
		workers := [2]point{center.add(point{X: -.74}), center.add(point{X: .74})}
		traces[id] = make(map[string][][3]point)
		for _, shape := range []string{"wedge", "spread", "column"} {
			t.Run(id+"/"+shape, func(t *testing.T) {
				f.Formation = shape
				f.Facing = point{X: 1}
				start := center.add(point{X: -2.3, Z: 1.1})
				end := start.add(point{X: crossing * dt * f.moveSpeed(f.Leader)})
				if !f.mesh.clear(start, end) {
					t.Fatal("blocked crossing", start, end)
				}
				f.warpInFormation(start)
				walk := func(heading float64, destination point) [][3]point {
					t.Helper()
					f.direction = point{X: heading}
					path := make([][3]point, 1, crossing+settling+1)
					path[0] = f.Members
					gaps := [2]float64{math.Inf(1), math.Inf(1)}
					for tick := range crossing + settling {
						if tick == crossing {
							f.direction = point{}
						}
						before := f.Members
						f.move(dt)
						path = append(path, f.Members)
						for i, at := range f.Members {
							if at.dist(before[i]) > dt*f.moveSpeed(i)+.000001 || !f.mesh.clear(before[i], at) {
								t.Fatalf("member %d illegal step %d from %v to %v", i, tick, before[i], at)
							}
							if i != f.Leader {
								for j, worker := range workers {
									gaps[j] = min(gaps[j], guideClearance(before[i], at, worker))
								}
							}
						}
					}
					if gaps[0] < .82 || gaps[1] < .82 {
						t.Errorf("companion clearance at %v heading %.0f was %.3f and %.3f", center, heading, gaps[0], gaps[1])
					}
					if f.anchor().dist(destination) > .1 || !f.restingFormation() || path[len(path)-5] != f.Members {
						t.Errorf("party did not settle at %v: %v", destination, f.Members)
					}
					return path
				}
				outbound := walk(1, end)
				inbound := walk(-1, start)
				traces[id][shape] = append(outbound, inbound[1:]...)
			})
		}
	}
	if path := os.Getenv("KITHLANDS_SQUARE_ROUTES"); only == "" && path != "" {
		data, err := json.Marshal(traces)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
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
