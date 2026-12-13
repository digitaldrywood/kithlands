package main

import "testing"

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
