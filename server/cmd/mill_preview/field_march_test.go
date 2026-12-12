package main

import (
	"math"
	"testing"
)

func marchingTrio(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	return f
}

func TestResumeMarch(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.warp(point{X: 5})
	dest := f.place("mint").point
	pulse(f, fieldCommand{Action: "use:mint"})
	for _, i := range []int{striker, healer} {
		pulse(f, fieldCommand{Leader: &i})
		if f.pending != "mint" || len(f.path) == 0 || f.Leader != i {
			t.Fatalf("interrupted interaction %q %v %+v", f.pending, f.path, f.Progress.Message)
		}
	}
	waitFor(t, f, func() bool { return f.pending == "" })
	if f.anchor().dist(dest) > 1.9 {
		t.Fatal("did not reach mint", f.anchor(), dest)
	}
	goal := f.place("bench").point
	pulse(f, fieldCommand{Go: true, point: goal})
	lead := tank
	pulse(f, fieldCommand{Leader: &lead})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if f.anchor().dist(goal) > .01 {
		t.Fatal("lost normal click path")
	}
}

func TestTacticsChannelsIndependentAndPaid(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(300)
	e := &f.Foes[0]
	f.warp(e.point)
	e.HP, e.MaxHP, e.Chasing = 900, 900, true
	f.Target = e.ID
	f.Progress.HP[0] = 1
	f.cyclePlan(healer)
	f.cyclePlan(striker)
	f.cast("spark")
	if f.Casting.Remaining <= 0 {
		t.Fatal("attack must start channel")
	}
	f.Cooldowns["spark"] = 0
	f.assist(.1, e)
	if f.Support[healer].Remaining <= 0 || f.Support[striker].Remaining > 0 {
		t.Fatal("must overlap only independent casters", f.Support)
	}
	cost := f.Mana[healer]
	f.Leader = healer
	f.Doctrine[f.Lineup[healer]] = 0
	f.assist(2, nil)
	if f.Progress.HP[0] <= 1 || f.Mana[healer] != cost || f.Support[healer].Remaining != 0 {
		t.Fatal("paid heal lost on change of orders")
	}
}

func TestTacticsCriticalTriage(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.HP[tank] = 7
	f.Progress.HP[striker] = 3
	if f.triage(healer) != tank {
		t.Fatal("default should prefer largest deficit", f.stats(f.Progress))
	}
	f.Doctrine = map[string]int{"mira": 3}
	if f.triage(healer) != striker {
		t.Fatal("critical ally needs first aid")
	}
	f.Progress.HP[striker] = 0
	if f.triage(healer) != tank {
		t.Fatal("targeted the fallen")
	}
}

func TestTacticsIntercept(t *testing.T) {
	f := marchingTrio(t)
	f.Leader = healer
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 20, D: 20}}, nil)
	e := &f.Foes[0]
	e.point = point{4.9, 0}
	f.Target = e.ID
	f.Doctrine = map[string]int{f.Lineup[tank]: 3}
	for range 20 {
		f.move(.05)
	}
	if f.Members[tank].dist(e.point) < f.attackReach(tank) {
		t.Fatal("pulled a neutral target")
	}
	e.Chasing = true
	for range 26 {
		f.move(.05)
	}
	if f.Members[tank].dist(e.point) >= f.attackReach(tank) || f.anchor().dist(f.Members[tank]) > 4 {
		t.Fatal("failed to intercept", f.Members)
	}
}

func TestTacticsHoldAndDodge(t *testing.T) {
	f := marchingTrio(t)
	e := &f.Foes[0]
	f.warp(e.point)
	f.mesh = makeMesh([]fieldRect{{point: e.point, W: 20, D: 20}}, nil)
	e.Chasing = true
	e.fieldCast = fieldCast{"test", 1, 1}
	e.AOEX, e.AOEZ, e.Radius = e.X, e.Z, 2.35
	f.Doctrine = map[string]int{f.Lineup[tank]: 3, "mira": 3, "rook": 3}
	f.command(fieldOrder{Hero: "rook", Mode: "hold"})
	before := f.Progress.HP
	for range 20 {
		f.move(.05)
		f.advanceFoe(0, .05)
	}
	if f.Progress.HP[tank] >= before[tank] || f.Progress.HP[striker] >= before[striker] || f.Progress.HP[healer] != before[healer] {
		t.Fatal("leader and held ally should take damage, mobile healer escapes", f.Progress.HP, before, f.Members)
	}
}

func TestTacticsOverlappingBlasts(t *testing.T) {
	f := marchingTrio(t)
	f.mesh = makeMesh([]fieldRect{{W: 16, D: 16}}, []fieldRect{{point: point{-2, 0}, W: .5, D: 10}})
	f.warp(point{})
	f.Foes = f.Foes[:2]
	f.Doctrine = map[string]int{"mira": 3}
	for n := range 144 {
		angle := float64(n) * math.Pi / 36
		f.Members[healer] = point{}
		for i := range f.Foes {
			e := &f.Foes[i]
			e.Chasing, e.Remaining, e.Radius = true, 1.1, 2.4
			if n >= 72 && i == 0 {
				e.Radius = 1.1
			}
			e.AOEX, e.AOEZ = float64(i)*math.Cos(angle), float64(i)*math.Sin(angle)
		}
		for range 22 {
			at := f.Members[healer]
			f.move(.05)
			next := f.Members[healer]
			if !f.mesh.clear(at, next) || next.dist(at) > .05*5.65+1e-6 {
				t.Fatal("illegal step", at, next)
			}
		}
		if f.blastAt(f.Members[healer]) != nil {
			t.Fatal("still exposed", n, f.Members[healer])
		}
	}
}

func TestTacticsDuoWithoutTank(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.Size = 2
	f.Lineup = [3]string{"rook", "mira"}
	if err := f.loadRoster(&f.fieldRoster, 2); err != nil {
		t.Fatal(err)
	}
	f.Leader = 1
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 20, D: 20}}, nil)
	f.Facing = point{X: 1}
	e := &f.Foes[0]
	e.Chasing, e.point = true, point{2.8, 0}
	f.Target = e.ID
	for range 12 {
		f.move(.05)
	}
	if f.Members[0].X >= 0 {
		t.Fatal("ranged ally charged as if the first slot were always a tank", f.Members)
	}
}

func TestTacticsShortWarningStillHits(t *testing.T) {
	f := marchingTrio(t)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.fieldCast = fieldCast{"test", .05, .05}
	e.AOEX, e.AOEZ, e.Radius = e.X, e.Z, 2.35
	f.Doctrine = map[string]int{"mira": 3}
	before := f.Progress.HP[healer]
	f.move(.05)
	f.advanceFoe(0, .05)
	if f.Progress.HP[healer] >= before {
		t.Fatal("evasion should not grant damage immunity")
	}
}

func TestInterruptedTrip(t *testing.T) {
	f := fresh(t)
	f.warp(f.Foes[0].point)
	f.pending = "market"
	f.path = []point{f.place("market").point}
	f.advanceFoe(0, .05)
	if !f.Foes[0].Chasing || f.interrupted != "market" || f.pending != "" || len(f.path) > 0 || f.frame(false).Interrupted != nil {
		t.Fatal("travel did not pause on contact", f.Foes[0].ID, f.interrupted)
	}
	f.Foes = nil
	option := f.frame(false).Interrupted
	if option == nil || option.ID != "market" || f.pending != "" {
		t.Fatal("must offer, never force, travel after combat", option)
	}
	pulse(f, fieldCommand{Action: "use:" + option.ID})
	if f.pending != "market" || len(f.path) == 0 || f.interrupted != "" {
		t.Fatal("resume didn't start")
	}
	f.path = nil
	f.pending = ""
	f.interrupted = "mint"
	if f.frame(false).Interrupted != nil {
		t.Fatal("revealed a plant")
	}
	f.interrupted = "market"
	pulse(f, fieldCommand{DX: 1})
	if f.interrupted != "" {
		t.Fatal("manual movement did not clear trip")
	}
	f.interrupted = "market"
	f.warp(f.place("camp").point)
	if f.interrupted != "" {
		t.Fatal("trip leaked through warp")
	}
}
