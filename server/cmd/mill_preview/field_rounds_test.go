package main

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
)

func walkToLesson(t *testing.T, f *fieldSession) {
	t.Helper()
	v := f.skyReport().Instructor
	if v == nil || !v.Active {
		t.Fatal("missing accepted lesson")
	}
	goal := f.anchor().add(point{v.DX, v.DZ})
	if v.Distance != int(math.Ceil(math.Hypot(v.DX, v.DZ))) {
		t.Fatal("inconsistent lesson distance", v)
	}
	pulse(f, fieldCommand{Go: true, point: goal})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	arrival := f.skyReport().Instructor
	if arrival == nil || !arrival.Active || f.anchor().dist(goal) > .1 || math.Hypot(arrival.DX, arrival.DZ) > .1 {
		t.Fatal("lesson bearing did not track movement", goal, f.anchor(), arrival)
	}
}

func TestGuildRounds(t *testing.T) {
	for id := range fresh(t).almanac.rounds.Towns {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			center := f.almanac.Places[id].center
			if id != "vale" {
				pulse(f, fieldCommand{Action: "story:" + id})
			}
			for i := 0; i < 4; i++ {
				f.warp(center)
				f.skyAction(f.almanac.Watches[i].Name)
				v := f.skyReport().Instructor
				if v == nil || v.Watch != i || !v.Can || v.Count != i {
					t.Fatalf("visit %d: %+v", i, v)
				}
				w := f.almanac.rounds.Towns[id].Shifts[i]
				t.Logf("%d %s %.1fm", i, v.Stop, w.length)
				if w.length < 1 || w.position(w.length).dist(w.stop.point) > 1.31 {
					t.Fatalf("bad route %v", w)
				}
				for k := 1; k < len(w.route); k++ {
					if !f.mesh.clear(w.route[k-1], w.route[k]) {
						t.Fatalf("obstructed leg %d %v", k, w.route)
					}
				}
				cmd := fmt.Sprintf("round:%s:%d:", id, i)
				f.Foes[0].Chasing = true
				f.skyAction(cmd + "join")
				f.Foes[0].Chasing = false
				f.skyAction("round:elsewhere:0:join")
				if f.skyReport().Instructor.Active {
					t.Fatal("unsafe start")
				}
				xp, stock := f.Trades[w.Trade], f.count(w.Item)
				pulse(f, fieldCommand{Action: "sky:" + cmd + "join"})
				if !f.skyReport().Instructor.Active || len(f.path) != 0 || f.pending != "" || f.anchor() != center {
					t.Fatal("join failed or moved the party")
				}
				f.skyAction(cmd + "supply")
				f.skyAction(f.almanac.Watches[(i+1)%4].Name)
				if i == 0 {
					turn := f.skyReport().Instructor
					file := filepath.Join(t.TempDir(), "round.json")
					if err := f.save(file); err != nil {
						t.Fatal(err)
					}
					var err error
					f, err = testGame(t).newField(fieldShared, file)
					if err != nil {
						t.Fatal(err)
					}
					resumed := f.skyReport().Instructor
					if turn.Heading == nil || resumed == nil || resumed.Heading == nil || *turn.Heading != *resumed.Heading || turn.point != resumed.point {
						t.Fatal("lost turn on reload", turn, resumed)
					}
				}
				f.Elapsed += 50
				v = f.skyReport().Instructor
				if !v.Active || !v.Arrived || v.Watch != i || f.count(w.Item) != stock {
					t.Fatalf("lost shift %+v", v)
				}
				if !v.Can {
					f.skyAction(cmd + "train")
					f.skyAction(cmd + "supply")
					if !f.skyReport().Instructor.Active || f.Trades[w.Trade] != xp || f.count(w.Item) != stock {
						t.Fatal("remote lesson payout")
					}
				}
				walkToLesson(t, f)
				if !f.skyReport().Instructor.Can {
					t.Fatalf("guide blocked at %s", v.Stop)
				}
				if f.place(w.stop.ID).point != w.stop.point {
					t.Fatal("shift moved permanent site")
				}
				pick := "train"
				if i%2 == 1 {
					pick = "supply"
				}
				pulse(f, fieldCommand{Action: "sky:" + cmd + pick})
				f.skyAction(f.almanac.Watches[i].Name)
				f.skyAction(cmd + "join")
				f.skyAction(cmd + "train")
				f.skyAction(cmd + "supply")
				j := f.Rounds[id]
				if j.Pending != 0 || j.Results[i] != 1+i%2 {
					t.Fatalf("bad round %+v", j)
				}
				if i%2 == 1 {
					stock++
				} else if f.Trades[w.Trade]-xp < 2 {
					t.Fatal("no practice")
				}
				if stock != f.count(w.Item) || i%2 == 1 && xp != f.Trades[w.Trade] {
					t.Fatal("duplicate reward")
				}
			}
		})
	}
}

func lateSmithLesson(t *testing.T, f *fieldSession) {
	t.Helper()
	f.Elapsed, f.RestMinutes = 0, 0
	f.warp(f.almanac.Places["vale"].center)
	f.skyAction("round:vale:1:join")
	f.Elapsed = float64((f.almanac.Watches[2].Hour - 8) * 60)
	w := f.almanac.rounds.Towns["vale"].Shifts[1]
	f.warpInFormation(w.position(max(0, w.length-2.6)))
	r := f.skyReport()
	if r.Watch != 2 || !r.Instructor.Active || !r.Instructor.Can || r.Instructor.Watch != 1 {
		t.Fatal("expected a late lesson", r.Instructor)
	}
}

func TestRoundPartyClearance(t *testing.T) {
	for _, hz := range []int{30, 60, 120} {
		f := marchingTrio(t)
		lateSmithLesson(t, f)
		stop := f.skyReport().Instructor.point
		f.skyAction("round:vale:1:train")
		last := stop
		clearance := [3]float64{100, 100, 100}
		for tick := 0; tick < 12*hz; tick++ {
			f.Elapsed += 1 / float64(hz)
			r := skyReport{Place: "vale", Watch: 2, Minute: 1020 + tick/hz}
			f.reportRound(&r, true)
			at := r.Instructor.point
			if at.dist(last) > f.almanac.rounds.Speed/float64(hz)+.00001 || !f.mesh.clear(last, at) {
				t.Fatalf("invalid instructor step %v to %v", last, at)
			}
			for i, p := range f.Members {
				clearance[i] = min(clearance[i], guideClearance(last, at, p))
			}
			if tick == 3*hz {
				f = reloadOrders(t, f)
				back := f.skyReport().Instructor
				if back.dist(at) > .001 || back.returnTime <= 0 {
					t.Fatal("lost detour while saving", at, back)
				}
			}
			last = at
		}
		w := f.almanac.rounds.Towns["vale"].Shifts[1]
		t.Logf("%d Hz, arc %d, closest passes %v", hz, f.Rounds["vale"].returnArc(), clearance)
		for i, gap := range clearance {
			if gap < residentRoom {
				t.Errorf("passed within %.3f m of hero %d", gap, i)
			}
		}
		if last.dist(w.position(0)) > .001 {
			t.Fatal("instructor did not return home", last)
		}
	}
}

func TestRoundMountAfterTraining(t *testing.T) {
	f := marchingTrio(t)
	lateSmithLesson(t, f)
	f.questItem("mount:alden", 1)
	f.skyAction("round:vale:1:train")
	last := f.skyReport().Instructor.point
	for tick := range 160 {
		var cmd fieldCommand
		if tick == 2 {
			cmd.Action = "mount:ride:alden"
		}
		pulse(f, cmd)
		if tick == 12 {
			if f.rider != "alden" {
				t.Fatal("mount failed", f.Progress.Message)
			}
			before := f.skyReport().Instructor
			restored := reloadOrders(t, f)
			if back := restored.skyReport().Instructor; back == nil || back.dist(before.point) > .001 || math.Abs(before.returnTime-back.returnTime) > .001 {
				t.Fatal("reload changed the instructor's route")
			}
		}
		view := f.skyReport().Instructor
		if view == nil || view.dist(last) > f.almanac.rounds.Speed*.1+.001 {
			t.Fatal("instructor jumped after mount", tick, last, view)
		}
		if view.returnTime == 0 {
			if tick <= 12 || view.dist(f.almanac.rounds.Towns["vale"].Shifts[1].position(0)) > .001 {
				t.Fatal("instructor missed the end of the route", tick, view)
			}
			return
		}
		if view.Heading == nil {
			if view.Travel == nil || view.add(*view.Travel).dist(last) <= view.dist(last) {
				t.Fatal("missing homeward travel", tick, view)
			}
			for i, p := range f.Members {
				room := residentRoom
				if i == f.Leader {
					room = 1.5
				}
				if gap := guideClearance(last, view.point, p); gap < room {
					t.Fatalf("tick %d passed hero %d at %.3f m, want %.2f", tick, i, gap, room)
				}
			}
		}
		last = view.point
	}
	t.Fatal("instructor did not return")
}

func TestRoundPassingRoom(t *testing.T) {
	f := fresh(t)
	f.rider = f.Lineup[f.Leader]
	f.Members[f.Leader] = point{X: 4.5}
	for _, width := range []float64{.5, 8} {
		f.mesh = makeMesh([]fieldRect{{point: point{X: 4}, W: 10, D: width}}, nil)
		w := roundShift{route: []point{{}, {X: 9}}, length: 8}
		arc := f.returnArc(&w)
		if width < 1 {
			if arc != 0 {
				t.Fatal("left a narrow lane", arc)
			}
			continue
		}
		path := w.homePath(f.mesh, arc)
		if arc == 0 || path.position(path.length).dist(w.position(w.length)) > .001 {
			t.Fatal("mounted crossing lost the worksite", arc)
		}
		for i, p := range path.route[1:] {
			if guideClearance(path.route[i], p, f.anchor()) < 1.5 {
				t.Fatal("approached the mount too closely", arc)
			}
		}
		f.Members[f.Leader] = w.position(w.length)
		if f.returnArc(&w) != 0 {
			t.Fatal("turning away from the only occupied point needs no detour")
		}
	}
}

func TestRoundWatchBoundary(t *testing.T) {
	f := fresh(t)
	for id, town := range f.almanac.rounds.Towns {
		for watch := range town.Shifts {
			until := (watch + 1) % len(town.Shifts)
			end := f.almanac.Watches[until].Hour * 60
			for _, done := range []int{0, 1} {
				j := roundWork{}
				j.Results[watch] = done
				f.Rounds = map[string]roundWork{id: j}
				var last point
				for tick := -900; tick <= 30; tick++ {
					f.Elapsed = 1440 + float64(tick)/10
					minute := (end + int(f.Elapsed)) % 1440
					r := skyReport{Place: id, Watch: watch, Minute: minute}
					if tick >= 0 {
						r.Watch = until
					}
					f.reportRound(&r, true)
					if tick > -900 && r.Instructor.dist(last) > f.almanac.rounds.Speed*.1+.0001 {
						t.Fatalf("%s watch %d completed %d jumped at %d from %v to %v", id, watch, done, tick, last, r.Instructor.point)
					}
					last = r.Instructor.point
				}
			}
		}
	}
}

func TestRoundLateLesson(t *testing.T) {
	f := fresh(t)
	f.warp(f.almanac.Places["vale"].center)
	f.skyAction("round:vale:1:join")
	f.Elapsed = float64((f.almanac.Watches[2].Hour-8)*60) - 1
	stop := f.skyReport().Instructor.point
	f.warp(stop)
	f.skyAction("round:vale:1:train")
	if v := f.skyReport().Instructor; v.Result != 1 || v.point.dist(stop) > .001 || v.Heading == nil {
		t.Fatal("missing return turn", v)
	}
	f.Elapsed += 1.5
	r := f.skyReport()
	if r.Watch != 2 || !r.Instructor.Can || r.Instructor.dist(stop) > .001 {
		t.Fatal("lost instructor at handoff", r.Instructor)
	}
	f.skyAction("round:vale:2:join")
	f.Elapsed += f.almanac.rounds.Turn - 1.5 + .25
	v := f.skyReport().Instructor
	if !v.Active || v.Arrived || v.Watch != 2 || v.returnTime <= 0 || v.dist(stop) < .1 {
		t.Fatal("new lesson interrupted return", v)
	}
	f = reloadOrders(t, f)
	if back := f.skyReport().Instructor; !back.Active || back.dist(v.point) > .001 {
		t.Fatal("lost return on reload", back)
	}
	t.Run("rest during return", func(t *testing.T) {
		rested := reloadOrders(t, f)
		rested.warp(rested.almanac.Places["vale"].center)
		rested.skyAction(rested.almanac.Watches[3].Name)
		rested = reloadOrders(t, rested)
		atHome := rested.skyReport()
		if atHome.Watch != 3 || !atHome.Instructor.Active || atHome.Instructor.Watch != 2 || atHome.Instructor.returnTime > 0 || atHome.Instructor.Heading == nil {
			t.Fatal("rest lost the pending turn", atHome.Instructor)
		}
		rested.Elapsed += rested.almanac.rounds.Turn + .25
		departed := rested.skyReport().Instructor
		if math.Abs(departed.offset-.25*rested.almanac.rounds.Speed) > .001 {
			t.Fatal("rest repeated the return delay", departed)
		}
	})
	last := v.point
	for i := 0; i < 600; i++ {
		f.Elapsed += .05
		v = f.skyReport().Instructor
		if v.dist(last) > f.almanac.rounds.Speed*.05+.0001 || !v.Active || v.Watch != 2 {
			t.Fatal("interrupted route", last, v)
		}
		last = v.point
		if v.Arrived {
			f.warp(v.point)
			f.skyAction("round:vale:2:supply")
			if f.Rounds["vale"].Results != [4]int{0, 1, 2, 0} {
				t.Fatal("wrong rewards", f.Rounds["vale"])
			}
			return
		}
	}
	t.Fatal("never reached next worksite")
}

func TestRoundDepartures(t *testing.T) {
	f := fresh(t)
	b := f.almanac.rounds
	for id, town := range b.Towns {
		for watch := range town.Shifts {
			t.Run(fmt.Sprintf("%s/%d", id, watch), func(t *testing.T) {
				report := func(at float64) skyReport {
					f.Elapsed = at
					r := skyReport{Place: id, Watch: watch, Minute: f.almanac.Watches[watch].Hour*60 + int(at), Gather: true}
					f.reportRound(&r, true)
					return r
				}
				delete(f.Rounds, id)
				if report(0).Instructor.Heading != nil {
					t.Fatal("early turn")
				}
				w := town.Shifts[watch]
				half := b.Pause + w.length/b.Speed
				for _, departure := range []float64{b.Pause, half + b.Pause} {
					wait := report(departure - b.Turn/2).Instructor
					next := report(departure + .25/b.Speed).Instructor
					ahead := report(departure + .5/b.Speed).Instructor
					if wait.Travel != nil || next.Travel == nil || next.add(*next.Travel).dist(ahead.point) > .001 {
						t.Fatal("missing travel after departure", wait, next)
					}
					if wait.Heading == nil || wait.add(*wait.Heading).dist(next.point) > .001 || next.Heading != nil {
						t.Fatal("departure does not match route", wait, next)
					}
				}
				for _, at := range []float64{1, b.Pause + .1, half + b.Pause + .1} {
					delete(f.Rounds, id)
					r := report(at)
					f.roundAction(r, fmt.Sprintf("round:%s:%d:join", id, watch))
					v := report(at + .1).Instructor
					if !v.Active {
						t.Fatal("lesson missing")
					}
					if at > b.Pause && at < half {
						if v.Heading != nil || v.Travel == nil || v.offset <= r.Instructor.offset {
							t.Fatal("outbound instructor interrupted")
						}
						continue
					}
					if v.Heading == nil || v.point != r.Instructor.point || v.Can {
						t.Fatal("expected turn before heading to lesson")
					}
					next := report(at + b.Turn + .25/b.Speed).Instructor
					if v.add(*v.Heading).dist(next.point) > .001 {
						t.Fatal("facing away from lesson")
					}
				}
			})
		}
	}
}

func TestRoundRejectsFollow(t *testing.T) {
	f := fresh(t)
	f.warp(f.almanac.Places["vale"].center)
	f.skyAction("day")
	f.skyAction("round:vale:1:join")
	f.pending = "market"
	f.path = []point{f.place("market").point}
	f.skyAction("round:vale:1:follow")
	if f.pending != "market" || len(f.path) != 1 || f.path[0] != f.place("market").point {
		t.Fatal("overrode quest routing")
	}
	f.pending = ""
	f.path = nil
	start := f.anchor()
	v := f.skyReport().Instructor
	w := f.almanac.rounds.Towns["vale"].Shifts[1]
	if !v.Active || v.Arrived || start.add(point{v.DX, v.DZ}).dist(w.position(w.length)) > .001 {
		t.Fatal("expected bearing to lesson while instructor is walking", v)
	}
	pulse(f, fieldCommand{Action: "sky:round:vale:1:follow"})
	if len(f.path) != 0 || f.pending != "" || f.anchor() != start {
		t.Fatal("obsolete follow action moved the party")
	}
	walkToLesson(t, f)
	waitFor(t, f, func() bool { return f.skyReport().Instructor.Can })
	pulse(f, fieldCommand{Action: "sky:round:vale:1:train"})
	if f.Rounds["vale"].Results[1] != 1 {
		t.Fatal("missing local practice")
	}
}

func TestRoundMigration(t *testing.T) {
	f := fresh(t)
	if !f.validRounds(nil) {
		t.Fatal("missing calendar must remain valid")
	}
	for _, bad := range []roundWork{{HomeArc: 1}, {HomeFrom: 1, HomeAt: 10, HomeArc: -4, Results: [4]int{1}}, {HomeFrom: 1, HomeAt: 10, HomeArc: 3, HomeWide: 3, Results: [4]int{1}}, {HomeFrom: -1}, {HomeFrom: 5, HomeAt: 10}, {HomeFrom: 1, HomeAt: 10}, {HomeAt: -1}, {Pending: 5}, {Start: -2}, {Offset: -1}, {Pending: 1, Results: [4]int{1}}, {Results: [4]int{0, 3}}} {
		if f.validRounds(map[string]roundWork{"vale": bad}) {
			t.Errorf("accepted malformed %+v", bad)
		}
	}
}

func BenchmarkRoundView(b *testing.B) {
	g, err := loadGame(fieldShared)
	if err != nil {
		b.Fatal(err)
	}
	f, err := g.newField(fieldShared, "")
	if err != nil {
		b.Fatal(err)
	}
	r := skyReport{Place: "vale", Watch: 1, Minute: 480}
	f.reportRound(&r, true)
	b.ReportAllocs()
	for b.Loop() {
		f.Elapsed += .1
		r.Minute = 480 + int(f.Elapsed)%420
		f.reportRound(&r, true)
	}
}

func TestMillInstructorClearance(t *testing.T) {
	f := fresh(t)
	camp, bench := f.place("camp").point, f.place("bench").point
	f.warp(camp)
	for i, watch := range f.almanac.Watches {
		f.skyAction(watch.Name)
		v := f.skyReport().Instructor
		shift := f.almanac.rounds.Towns["vale"].Shifts[i]
		home := shift.position(0)
		if v == nil || !v.Can || camp.dist(home) > 5 || !f.mesh.clear(camp, home) {
			t.Fatalf("watch %d lost line of sight or access from camp: %+v", i, v)
		}
		for step := 0.; step < shift.length; step += .1 {
			if shift.position(step).dist(bench) < 2.8 {
				t.Fatalf("watch %d crosses the workbench at %.1f", i, step)
			}
		}
		for n := range 16 {
			speed, side := math.Sincos(float64(n) * math.Pi / 8)
			at := home.add(point{speed, side}.mul(2.3))
			if !f.mesh.clear(at, home) {
				t.Fatalf("watch %d obstructed from %+v", i, at)
			}
		}
	}
}
