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

func TestTacticsEscapePastFlanker(t *testing.T) {
	for _, role := range []int{healer, striker} {
		for _, urgent := range []bool{false, true} {
			f := marchingTrio(t)
			e := positionParty(f, point{X: 1.5})
			f.Members[role] = point{X: -4}
			wolf := *e
			wolf.ID, wolf.Kind, wolf.point = "flanker", "wolf", point{X: -1.9}
			duration := 1.5
			if urgent {
				duration = .31
			}
			f.markCast(e, "Rockfall", duration, 2.35, point{X: -4.65})
			f.Foes = append(f.Foes, wolf)
			e = &f.Foes[0]
			f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "party_profiles", Switch: "auto"})
			for e.Remaining > 0 {
				dt := min(.05, e.Remaining)
				f.move(dt)
				e.Remaining -= dt
				if !urgent && wolf.dist(f.Members[role]) <= foeMeleeReach {
					t.Fatalf("role %d ran into the wolf at %v", role, f.Members[role])
				}
			}
			if !urgent && f.Members[role].dist(point{X: -4.65}) < e.Radius+.5 {
				t.Fatalf("role %d stopped on warning rim at %v", role, f.Members[role])
			}
			if f.insideImpact(role, point{X: -4.65}, e.Radius) {
				t.Fatalf("role %d missed escape, urgent %t at %v", role, urgent, f.Members[role])
			}
		}
	}
}

func TestTacticsDodgeNearPatrol(t *testing.T) {
	for _, role := range []int{striker, healer} {
		for _, urgent := range []bool{false, true} {
			f := marchingTrio(t)
			wolf := *f.foe("wood_wolf")
			wolf.point = point{X: -10.5}
			positionParty(f, point{X: 1.5})
			f.Foes = append(f.Foes, wolf)
			e := &f.Foes[0]
			at, center := point{X: -4.65}, point{X: -4}
			duration := 1.5
			if urgent {
				duration = .32
			}
			f.markCast(e, "Rockfall", duration, 2.35, center)
			for e.Remaining > 0 {
				dt := min(.05, e.Remaining)
				step := dt * f.moveSpeed(role)
				next := f.evade(role, at, at, at, step, e)
				if next.dist(at) > step+1e-6 || !urgent && wolf.dist(next) <= wolf.Aggro {
					t.Fatalf("role %d unsafe dodge from %v to %v", role, at, next)
				}
				at = next
				e.Remaining -= dt
			}
			if at.dist(center) <= e.Radius {
				t.Fatalf("role %d failed escape, urgent %t at %v", role, urgent, at)
			}
		}
	}
}

func TestBacklineDetourAvoidsPatrol(t *testing.T) {
	f := marchingTrio(t)
	positionParty(f, point{})
	f.Foes[0].Kind = "wolf"
	guard := f.Foes[0]
	guard.ID, guard.Chasing, guard.Aggro = "patrol", false, 5.5
	at, goal := point{X: -meleeBuffer - .04}, point{X: 4}
	guard.point = at.add(point{Z: -guard.Aggro - .18})
	f.Foes = append(f.Foes, guard)
	if next := f.skirtMelee(at, at.toward(goal, .25), goal); next.Z <= 0 || next.dist(guard.point) <= guard.Aggro {
		t.Fatal("melee detour entered idle patrol", next)
	}
}

func TestTacticsWarningDetour(t *testing.T) {
	for _, tc := range []struct {
		name string
		role int
		idle bool
	}{
		{"healer avoids melee", healer, false},
		{"hunter avoids melee", striker, false},
		{"healer avoids patrol", healer, true},
		{"tank avoids patrol", tank, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			f.Leader = tank
			if tc.role == tank {
				f.Leader = striker
			}
			caster := positionParty(f, point{X: 4})
			f.markCast(caster, "Rockfall", 2, 2.35, point{})
			at, goal := point{X: -2.4}, point{X: 3}
			blocker := *caster
			blocker.endWindup()
			blocker.ID, blocker.Kind = "flanker", "wolf"
			blocker.Chasing, blocker.Aggro = !tc.idle, 5.5
			radius := meleeBuffer
			if tc.idle {
				radius = blocker.Aggro
			}
			blocker.point = at.add(point{Z: -radius - .18})
			f.Foes = append(f.Foes, blocker)
			f.Members[tc.role] = at
			step := .25
			next := f.evade(tc.role, at, at.toward(goal, step), goal, step, nil)
			if next.Z <= 0 || at.dist(next) > step+1e-6 || f.blastAt(next) != nil {
				t.Fatalf("failed to take the clear flank from %v to %v, threat at %v", at, next, blocker.point)
			}
			for tick := 1; tick < 40 && next != goal; tick++ {
				before := next
				next = f.evade(tc.role, before, before.toward(goal, step), goal, step, nil)
				if next.dist(before) > step+1e-6 || next.dist(blocker.point) <= radius || f.blastAt(next) != nil {
					t.Fatalf("unsafe detour at tick %d: %v to %v", tick, before, next)
				}
			}
			if next != goal {
				t.Fatal("failed to finish detour", next)
			}
			blocker.ID, blocker.Z = "second", -blocker.Z
			f.Foes = append(f.Foes, blocker)
			if next := f.evade(tc.role, at, at.toward(goal, step), goal, step, nil); next != at {
				t.Fatalf("walked into a threat with both exits blocked: %v", next)
			}
		})
	}
}

func TestTacticsWarningRim(t *testing.T) {
	f := marchingTrio(t)
	e := positionParty(f, point{X: -4})
	f.markCast(e, "Rockfall", 1, 2.35, point{})
	at := point{X: 2.4}
	advance := func() point {
		return f.evade(healer, at, point{X: 2.2}, point{}, .2, nil)
	}
	if f.blastAt(at) != nil || advance() != (point{X: 2.6}) {
		t.Fatal("expected a legal step away from the rim", advance())
	}
	other := *e
	other.ID, other.Kind, other.point = "flanker", "wolf", point{X: 4.3}
	other.endWindup()
	f.Foes = append(f.Foes, other)
	if advance() != at {
		t.Fatal("extra clearance entered melee", advance())
	}
	f.Foes[1].point = point{X: 8.1}
	f.Foes[1].Chasing = false
	f.Foes[1].Aggro = 5.5
	if advance() != at {
		t.Fatal("extra clearance entered an idle patrol")
	}
	f.Foes[1].Chasing = true
	f.Foes[1].point = point{X: 7}
	f.markCast(&f.Foes[1], "Second", .5, 1, point{X: 3.5})
	if advance() != at {
		t.Fatal("extra clearance entered another blast", advance())
	}
	f.Foes[1].endWindup()
	f.mesh = makeMesh([]fieldRect{{W: 5, D: 8}}, nil)
	if advance() != at {
		t.Fatal("extra clearance crossed the wall", advance())
	}
}

func TestNormalProfileRockfall(t *testing.T) {
	for _, mode := range []string{"auto", "hold", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "party_profiles", Switch: "auto"})
			for i := range f.Progress.Size {
				if p, ok := f.activeProfile(i); !ok || !p.Evade {
					t.Fatal("expected normal dodge", i, p)
				}
			}
			e := f.foe("slate")
			f.warp(e.add(point{X: 4.8}))
			for i := range f.Progress.Size {
				f.Members[i] = f.anchor()
			}
			start := f.anchor()
			switch mode {
			case "hold":
				f.command(fieldOrder{Hero: f.Lineup[striker], Mode: "hold"})
			case "disabled":
				p := f.profilePair(striker).Normal
				p.Evade = false
				setProfile(t, f, striker, "normal", p)
			}
			e.Chasing = true
			f.Target = e.ID
			f.markCast(e, f.rules.Foes[e.Kind].Cast, 1.5, 2.35, start)
			for range 28 {
				f.move(.05)
			}
			if f.anchor() != start || f.insideImpact(healer, start, e.Radius) || f.insideImpact(striker, start, e.Radius) != (mode != "auto") {
				t.Fatal("incorrect dodge", mode, start, f.Members)
			}
			e.endWindup()
			e.Chasing = false
			f.Target = ""
			for range 40 {
				f.move(.05)
			}
			if f.Members[healer].dist(start) > 2.35 || f.Members[striker].dist(start) > 2.35 {
				t.Fatal("did not return to formation", start, f.Members)
			}
		})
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

func TestTacticsCorridorEscape(t *testing.T) {
	for n := range 4 {
		f := marchingTrio(t)
		direction := 1. - 2*float64(n%2)
		f.mesh = makeMesh([]fieldRect{{point: point{X: -direction}, W: 7, D: 1.2}}, nil)
		f.Foes = f.Foes[:2]
		f.world.Patrols = append([]patrol(nil), f.world.Patrols[:2]...)
		for i := range f.Foes {
			f.world.Patrols[i].point = point{}
			f.Foes[i].point = point{}
			f.Foes[i].Chasing = true
		}
		f.warp(point{})
		f.Members[healer] = point{X: 1.8 * direction}
		f.Doctrine = map[string]int{"mira": 3}
		before := f.Progress.HP[healer]
		early, late := &f.Foes[n/2], &f.Foes[1-n/2]
		f.markCast(early, "First", .1, 2, point{})
		f.markCast(late, "Second", 1, 2.75, point{X: 2.4 * direction})
		for tick := range 20 {
			at := f.Members[healer]
			f.move(combatStep)
			next := f.Members[healer]
			if at.dist(next) > combatStep*f.moveSpeed(healer)+1e-6 || !f.mesh.clear(at, next) {
				t.Fatal("illegal step", n, tick, at, next)
			}
			for i := range f.Foes {
				if f.Foes[i].Remaining > 0 {
					f.advanceFoe(i, combatStep)
				}
			}
			if f.Progress.HP[healer] != before {
				t.Fatalf("run %d caught on step %d at %v", n, tick+1, next)
			}
		}
		if early.Remaining > 0 || late.Remaining > 0 {
			t.Fatal("both impacts must resolve")
		}
	}
}

func TestTacticsStaggeredBlasts(t *testing.T) {
	base := marchingTrio(t)
	base.mesh = makeMesh([]fieldRect{{W: 22, D: 22}}, nil)
	base.Foes = base.Foes[:2]
	base.world.Patrols = append([]patrol(nil), base.world.Patrols[:2]...)
	for i := range base.Foes {
		base.world.Patrols[i].point = point{}
		base.Foes[i].point = point{}
	}
	base.Doctrine = map[string]int{"mira": 3}
	for n := range 48 {
		f := copyCareer(t, base)
		f.events = nil
		before := f.Progress.HP
		s, c := math.Sincos(float64(n) * math.Pi / 12)
		axis := point{c, s}
		f.warp(point{})
		f.Members[healer] = axis.mul(1.8)
		early, late := &f.Foes[n%2], &f.Foes[1-n%2]
		early.Chasing, late.Chasing = true, true
		f.markCast(early, "First", .1, 2, point{})
		const ticks = 16
		casting := n >= 24
		if casting {
			f.Support[healer].Remaining = 2
		}
		f.markCast(late, "Second", float64(ticks)*combatStep, 2.75, axis.mul(2.4))
		for tick := range ticks {
			at := f.Members[healer]
			f.move(combatStep)
			next := f.Members[healer]
			if at.dist(next) > combatStep*f.moveSpeed(healer)+1e-6 || !f.mesh.clear(at, next) {
				t.Fatal("illegal escape", n, tick, at, next)
			}
			for i := range f.Foes {
				if f.Foes[i].Remaining > 0 {
					f.advanceFoe(i, combatStep)
				}
			}
			if hit := before[healer] > f.Progress.HP[healer]; hit != (casting && tick == ticks-1) {
				t.Fatalf("angle %d casting=%t hit=%t at tick %d, position %v", n%24*15, casting, hit, tick+1, next)
			}
			if tick == 1 && (early.Remaining > 0 || late.Remaining <= 0 || f.Progress.HP[tank] >= before[tank]) {
				t.Fatal("first impact did not hit the stationary leader", n)
			}
		}
		if late.Remaining > 0 || !late.Chasing {
			t.Fatal("second warning did not resolve", n)
		}
	}
}

func BenchmarkDodgeRoute(b *testing.B) {
	game, err := loadGame(fieldShared)
	if err != nil {
		b.Fatal(err)
	}
	f, err := game.newField(fieldShared, "")
	if err != nil {
		b.Fatal(err)
	}
	f.unlock("rook")
	f.unlock("mira")
	f.mesh = makeMesh([]fieldRect{{W: 22, D: 22}}, nil)
	f.warp(point{})
	f.Members[healer] = point{X: 1.8}
	early, late := &f.Foes[0], &f.Foes[1]
	early.Chasing = true
	f.markCast(early, "First", .1, 2, point{})
	f.markCast(late, "Second", .8, 2.75, point{X: 2.4})
	for _, name := range []string{"single", "overlap", "casting"} {
		b.Run(name, func(b *testing.B) {
			late.Chasing = name != "single"
			if name == "casting" {
				f.Support[healer].Remaining = 2
			}
			step := f.moveSpeed(healer) * combatStep
			b.ReportAllocs()
			for range b.N {
				f.mobileStep(healer, 2, point{Z: 1}, step, nil, true)
			}
		})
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

func TestBacklineMovingPatrol(t *testing.T) {
	for _, member := range []int{healer, striker} {
		f := marchingTrio(t)
		e := positionParty(f, point{})
		e.Kind = "wolf"
		f.Members[tank] = point{X: 1.4}
		f.Members[3-member] = point{5.4, -1.5}
		start := point{X: -meleeBuffer - .04}
		f.Members[member] = start
		guard := *e
		guard.ID, guard.Chasing, guard.Aggro = "patrol", false, 5.5
		guard.point = start.add(point{Z: -5})
		f.Foes = append(f.Foes, guard)
		e = &f.Foes[0]
		for tick := range 60 {
			before := f.Members[member]
			f.move(.05)
			next := f.Members[member]
			if guard.dist(before) <= guard.Aggro && guard.dist(next) <= guard.dist(before) {
				t.Fatalf("member %d stuck in patrol at tick %d: %v to %v", member, tick, before, next)
			}
			if guard.dist(before) > guard.Aggro && guard.dist(next) <= guard.Aggro {
				t.Fatalf("member %d returned to patrol at %v", member, next)
			}
			if next.dist(before) > f.moveSpeed(member)*.05+1e-6 || next.dist(e.point) < foeMeleeReach {
				t.Fatalf("member %d unsafe detour %v to %v", member, before, next)
			}
		}
		at := f.Members[member]
		t.Logf("member %d finished %.2f m from target and %.2f m from patrol", member, e.dist(at), guard.dist(at))
		if d := e.dist(at); d < 4.5 || d >= f.attackReach(member) {
			t.Fatalf("member %d stranded at %v", member, at)
		}
	}
}

func TestMovingPatrolDuringBlast(t *testing.T) {
	f := marchingTrio(t)
	caster := positionParty(f, point{X: 4})
	f.markCast(caster, "Rockfall", 2, 2.35, point{})
	at, goal := point{X: -2.4}, point{X: 3}
	guard := *caster
	guard.endWindup()
	guard.ID, guard.Kind, guard.Chasing, guard.Aggro = "patrol", "wolf", false, 5.5
	guard.point = at.add(point{Z: -5})
	f.Foes = append(f.Foes, guard)
	step := .25
	next := func() point {
		return f.evade(healer, at, at.toward(goal, step), goal, step, nil)
	}
	if p := next(); p.Z <= 0 || guard.dist(p) <= guard.dist(at) || f.blastAt(p) != nil || at.dist(p) > step+1e-6 {
		t.Fatal("failed to leave patrol along the safe edge", p)
	}
	guard.ID, guard.Z = "second", -guard.Z
	f.Foes = append(f.Foes, guard)
	if p := next(); p != at {
		t.Fatal("stepped deeper into the opposite patrol", p)
	}
}

func TestBacklineFollowThroughWarning(t *testing.T) {
	f := marchingTrio(t)
	e := positionParty(f, point{X: 3.5})
	e.Kind = "goblin"
	e.Threat[tank] = 30
	f.direction = point{X: -1}
	f.Facing = f.direction
	f.Formation = "wedge"
	if f.formationTarget() != nil {
		t.Fatal("expected companions to follow moving leader")
	}
	for _, i := range []int{striker, healer} {
		f.command(fieldOrder{Hero: f.Lineup[i], Mode: "caster"})
		at := point{X: -2.5}
		f.Members[i] = at
		step := func() point { return f.mobileStep(i, i, point{Z: 1}, .4, nil, false) }
		f.markCast(e, "Rockfall", 1, 2.35, point{})
		if f.blastAt(at) != nil || step() != at {
			t.Fatal("walked into the blast", i, at, step())
		}
		if f.targetPriority(i) != "caster" || f.priorityTarget(i, nil) != e || f.leadingThreat(e, false) != tank {
			t.Fatal("lost target or threat while holding position")
		}
		f.Members[tank] = point{X: 5}
		if step() != at {
			t.Fatal("crossed the warning during a short dodge")
		}
		f.Members[tank] = point{X: 10}
		if step().dist(f.anchor()) >= at.dist(f.anchor()) {
			t.Fatal("left companion behind on retreat")
		}
		f.Members[tank] = point{}
		e.endWindup()
		if step().dist(f.anchor()) >= at.dist(f.anchor()) {
			t.Fatal("did not resume following")
		}
	}
}
