package main

import (
	"strings"
	"testing"
)

func TestBulwarkTiming(t *testing.T) {
	f := fresh(t)
	f.creating = true
	f.creationStep(fieldCommand{Action: "create:brin:ward"})
	f.awardXP(f.rules.Levels[1])
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	f.markCast(e, "Sweep", 4.3, 2, f.Members[tank])
	guard := f.readiness(f.ability(f.tacticSkill("guard")))
	if f.guardNeeded(e, guard) {
		t.Fatal("recommended a shield that ends before impact")
	}
	id := f.Lineup[tank]
	track := f.Masteries[id]
	track.Lessons[f.rules.Mastery.Trees.Classes["ward"].Slot] = 2
	f.Masteries[id] = track
	guard = f.readiness(f.ability(f.tacticSkill("guard")))
	if !strings.Contains(guard.Description, "4.6s") || !f.guardNeeded(e, guard) {
		t.Fatal("missing trained duration", guard.Description)
	}
	f.resolveCast("guard", e)
	if f.Shield != 4.6 || !f.shieldCoversImpact(e) || f.guardNeeded(e, guard) {
		t.Fatal("guard and forecast disagree", f.Shield)
	}
}

func TestBulwarkCoverage(t *testing.T) {
	for _, tc := range []struct {
		name                string
		size, level         int
		mark                string
		wantHint, wantGuard bool
	}{
		{"duo ally only", 2, 4, "ally", false, false},
		{"early trio ally only", 3, 3, "ally", false, false},
		{"duo tank inside", 2, 2, "tank", true, true},
		{"full protection", 3, 4, "ally", true, true},
		{"no survivor", 3, 4, "fatal", false, false},
		{"protect remaining ally", 3, 4, "mixed", false, true},
		{"second caster marks tank", 2, 4, "second", false, true},
		{"everyone escaped", 3, 4, "empty", false, false},
		{"injury independent of cast", 2, 4, "injured", false, true},
		{"legacy cast without circle", 2, 2, "legacy", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			if tc.size == 3 {
				f.unlock("mira")
			}
			f.awardXP(f.rules.Levels[tc.level-1])
			f.rest(&f.Progress)
			e := &f.Foes[0]
			f.warp(e.point)
			e.Chasing = true
			f.Leader, f.Target = striker, e.ID
			f.assignPlan(tank, 1) // Sentinel
			f.Cooldowns["interrupt"] = 4
			f.Mana[tank] = 100
			// The player stays in the warning after the companion steps out.
			f.markCast(e, "Sweep", 1.5, .5, f.Members[striker])
			f.Members[tank].X += 1
			const original = 1<<striker | 1<<tank
			if f.level() != tc.level || e.Marked&original != original || !f.mesh.clear(e.point, f.Members[tank]) {
				t.Fatalf("unexpected setup: level %d, marks %b", f.level(), e.Marked)
			}
			switch tc.mark {
			case "fatal", "mixed":
				f.Progress.HP[striker] = 1
				if tc.mark == "fatal" {
					f.Members[healer] = f.Members[tank]
				} else {
					f.Members[healer] = f.Members[striker]
				}
			case "tank":
				f.Members[tank] = f.Members[striker]
			case "second":
				other := &f.Foes[1]
				other.Chasing = true
				f.markCast(other, "Burst", 1, .5, f.Members[tank])
			case "empty":
				e.AOEX += 10
			case "injured":
				f.Progress.HP[tank] = 1
			case "legacy":
				e.Radius = 0
			}
			skills := []fieldSkill{f.readiness(f.ability(f.tacticSkill("guard")))}
			f.counterHint(skills)
			if skills[0].Counter != tc.wantHint {
				t.Errorf("guard hint = %t, want %t", skills[0].Counter, tc.wantHint)
			}
			f.assist(.1, e)
			if (f.Shield > 0) != tc.wantGuard || (f.Cooldowns["guard"] > 0) != tc.wantGuard || (f.Mana[tank] < 100) != tc.wantGuard {
				t.Errorf("want guard %t, shield %v, cooldown %v, mana %v", tc.wantGuard, f.Shield, f.Cooldowns["guard"], f.Mana[tank])
			}
		})
	}
}

func TestGuardHintSurvival(t *testing.T) {
	f, e := profileParty(t)
	f.Leader = tank
	f.Cooldowns["interrupt"] = 4
	f.markCast(e, "Sweep", 1.5, .5, f.Members[striker])
	f.Members[tank].X += 1
	f.Members[healer] = f.Members[tank]
	check := func(want string) {
		t.Helper()
		frame := f.frame(false)
		if !frame.Party[striker].ImpactLethal && f.Progress.HP[striker] == 1 {
			t.Fatal("expected exposed striker")
		}
		var got string
		for _, s := range frame.Skills {
			if s.Counter {
				got = s.ID
			}
		}
		if got != want || f.Shield != 0 {
			t.Fatalf("counter %q, want %q, shield %.2f", got, want, f.Shield)
		}
	}
	f.Progress.HP[striker] = 1
	check("")
	delete(f.Cooldowns, "interrupt")
	check("interrupt")
	f.Cooldowns["interrupt"] = 4
	damage := f.incomingDamage(e, striker, f.announcedPower(e), true, true)
	f.Progress.HP[striker] = damage + 1
	check("guard")
	other := &f.Foes[1]
	other.point, other.Chasing = e.point, true
	f.markCast(other, "Burst", 1.5, .5, f.Members[striker])
	check("")
	other.Remaining = 2
	check("guard")
}

func TestShieldThroughImpact(t *testing.T) {
	for _, tc := range []struct {
		name          string
		shield        float64
		refresh, auto bool
	}{
		{"expires first", .08, true, true},
		{"exact tie", .098, true, true},
		{"same tick", .099, true, true},
		{"covered", .2, false, true},
		{"manual without refresh", .098, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, i := veteranGuardian(t)
			e := &f.Foes[i]
			f.markCast(e, "Bell", .098, 2, f.anchor())
			f.Shield = tc.shield
			f.Attack = [3]float64{20, 20, 20}
			f.Cooldowns["interrupt"] = 4
			f.Mana[tank] = 100
			f.assignPlan(tank, 1)
			skills := []fieldSkill{f.readiness(f.ability(f.tacticSkill("guard")))}
			f.counterHint(skills)
			if skills[0].Counter != tc.refresh {
				t.Errorf("counter = %t", skills[0].Counter)
			}
			if tc.auto {
				f.handoff(healer)
			}
			before := f.Progress.HP
			f.fight(combatStep)
			if (f.Cooldowns["guard"] > 0) != (tc.auto && tc.refresh) {
				t.Errorf("unexpected guard cooldown %v", f.Cooldowns["guard"])
			}
			f.fight(combatStep)
			for j := range f.Progress.Size {
				wounded := f.Cooldowns["wound:"+f.Lineup[j]] > 0
				if f.Progress.HP[j] >= before[j] || wounded == tc.auto {
					t.Errorf("hero %d hp %d -> %d, wound %v", j, before[j], f.Progress.HP[j], wounded)
				}
			}
		})
	}
}

func TestOverlappingGuard(t *testing.T) {
	damages := map[bool][2]int{}
	for _, tc := range []struct {
		name               string
		second             float64
		trigger, wantGuard bool
	}{
		{"control", .8, false, false},
		{"later warning", .8, true, true},
		{"same deadline", .1, true, false},
		{"single warning", 0, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, first := profileParty(t)
			f.Cooldowns["interrupt"] = 4
			f.markCast(first, "Sweep", .05, 3, f.anchor())
			if tc.second > 0 {
				second := &f.Foes[1]
				second.point, second.Chasing = first.point, true
				f.markCast(second, "Burst", tc.second, 3, f.anchor())
				f.Target = second.ID
			}
			s := []fieldSkill{f.readiness(f.ability(f.tacticSkill("guard")))}
			f.counterHint(s)
			if !s[0].Counter {
				t.Fatal("missing guard hint", s)
			}
			action := ""
			if tc.trigger {
				action = "guard"
			}
			before := f.Progress.HP[tank]
			frame := pulse(f, fieldCommand{Action: action})
			hit, guards := false, 0
			for _, event := range frame.Events {
				if event.Actor == first.ID && event.Kind == "hit" && event.Target == "0" {
					hit = true
				}
				if event.Kind == "guard" {
					guards++
					if !hit || guards > 1 {
						t.Fatal("retroactive or repeated guard", frame.Events)
					}
				}
			}
			if !hit || (guards == 1) != tc.wantGuard {
				t.Fatal(frame.Events)
			}
			if before <= f.Progress.HP[tank] || first.Remaining > 0 || (f.Shield > 0) != tc.wantGuard || (f.Cooldowns["guard"] > 0) != tc.wantGuard || (f.Mana[tank] < 100) != tc.wantGuard {
				t.Fatalf("shield %.3f cooldown %.3f mana %.3f", f.Shield, f.Cooldowns["guard"], f.Mana[tank])
			}
			if tc.second == .8 {
				g := reloadOrders(t, f)
				if g.Shield != f.Shield || g.Cooldowns["guard"] != f.Cooldowns["guard"] || g.Mana[tank] != f.Mana[tank] || g.Foes[1].Remaining != f.Foes[1].Remaining {
					t.Fatal("guard state changed on reload")
				}
				g.step(fieldCommand{Init: true}, f.last)
				for range 7 {
					pulse(g, fieldCommand{})
				}
				if g.Foes[1].Remaining > 0 {
					t.Fatal("missing second hit")
				}
				damages[tc.trigger] = [2]int{before - f.Progress.HP[tank], f.Progress.HP[tank] - g.Progress.HP[tank]}
			}
		})
	}
	if len(damages) == 2 {
		control, guarded := damages[false], damages[true]
		if control[0] != guarded[0] || guarded[1] <= 0 || guarded[1] >= control[1] {
			t.Fatalf("incoming damage with guard %v, without %v", guarded, control)
		}
	}
}

func TestGuardHintChain(t *testing.T) {
	f := choirPilot(t, trialBandDir(t), false).f
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	f.Marks[cartSignal] = cartDefend
	f.revivePatrol(cartThief)
	f.warpInFormation(f.place(cartStart).point)
	f.Target = cartThief
	i, e := f.liveFoe(cartThief)
	e.Chasing = true
	p := f.currentPatrol(i)
	check := func(cast string, interrupt bool, want string) {
		t.Helper()
		f.markCast(e, cast, 1.5, 3, f.anchor())
		skills := []fieldSkill{f.readiness(f.ability(f.tacticSkill("guard")))}
		if interrupt {
			skills = append(skills, fieldSkill{ID: "interrupt", Learned: true})
		}
		f.counterHint(skills)
		got := ""
		for _, s := range skills {
			if s.Counter {
				got += s.ID
			}
		}
		if got != want {
			t.Fatalf("%s prompted %q, want %q", cast, got, want)
		}
	}
	check(p.Opener.Name, false, "")
	check(p.Opener.Name, true, "interrupt")
	check(p.FollowUp.Name, false, "guard")
	check(f.rules.Foes[e.Kind].Cast, false, "guard")
}
