package main

import "testing"

// Two lanes around a short wall. Alden is four metres from Mira, but
// reaching him requires a detour. Rook has a clear eight-metre lane.
func aidBehindWall(t *testing.T) *fieldSession {
	t.Helper()
	f, _ := profileParty(t)
	f.Foes = f.Foes[:1]
	f.Foes[0].point = point{X: 3}
	f.mesh = makeMesh([]fieldRect{{W: 16, D: 20}}, []fieldRect{{W: 1, D: 4}})
	f.Members[tank] = point{X: -2}
	f.Members[healer] = point{X: 2}
	f.Members[striker] = point{X: 2, Z: 8}
	from := f.Members[healer]
	if !f.signatures() || f.mesh.clear(from, f.Members[tank]) || len(f.mesh.route(from, f.Members[tank])) == 0 || !f.mesh.clear(from, f.Members[striker]) {
		t.Fatal("expected group Mend, a wall between tank and healer, and a clear lane to striker")
	}
	f.Progress.HP[tank] = 1
	return f
}

func TestAidGeometryBasic(t *testing.T) {
	f := aidBehindWall(t)
	f.Foes = nil
	f.Attack[healer] = 0
	f.fight(.1)
	if f.Progress.HP[tank] != 1 || f.Mana[healer] != 100 || f.Attack[healer] > 0 {
		t.Errorf("blocked basic heal: HP %d, mana %.1f, timer %.1f", f.Progress.HP[tank], f.Mana[healer], f.Attack[healer])
	}
}

func TestAidGeometryTriage(t *testing.T) {
	f := aidBehindWall(t)
	f.Foes = nil
	f.Attack[healer] = 0
	f.Progress.HP[striker] = 8
	f.fight(.1)
	if f.Progress.HP[tank] != 1 || f.Progress.HP[striker] <= 8 || f.Mana[healer] != 93 {
		t.Fatalf("expected one basic heal on visible ally at 8m, HP %v, mana %v", f.Progress.HP, f.Mana)
	}
}

func TestAidGeometryManual(t *testing.T) {
	f := aidBehindWall(t)
	if s := f.readiness(f.ability(f.tacticSkill("mend"))); s.Reason == "" || s.Approach != "Blocked" {
		t.Error("Mend shown as ready with only a blocked patient")
	}
	f.cast("mend")
	if f.Casting.Remaining > 0 || f.Mana[healer] != 100 || f.Cooldowns["mend"] > 0 || f.Cooldowns["recovery:"+f.Lineup[healer]] > 0 {
		t.Fatalf("paid for blocked Mend: cast %v, mana %v, cooldowns %v", f.Casting, f.Mana, f.Cooldowns)
	}
	f.Members[tank] = point{X: 3, Z: 1}
	if s := f.readiness(f.ability(f.tacticSkill("mend"))); s.Approach != "" || s.Reason != "" {
		t.Fatal("cleared wall but Mend is still blocked", s.Approach, s.Reason)
	}
	f.cast("mend")
	if f.CastID != "mend" || f.Casting.Remaining <= 0 {
		t.Fatal("Mend rejected despite restored sight", f.Progress.Message)
	}
	f.finishCast()
	if f.Progress.HP[tank] <= 1 {
		t.Fatal("Mend did not restore the newly visible patient")
	}
}

func TestAidGeometryGroup(t *testing.T) {
	f := aidBehindWall(t)
	f.Progress.HP[striker] = 8
	f.cast("mend")
	if f.CastID != "mend" || f.Casting.Remaining <= 0 {
		t.Fatal("group Mend rejected despite visible patient", f.Progress.Message)
	}
	f.finishCast()
	if f.Progress.HP[tank] != 1 || f.Progress.HP[striker] <= 8 {
		t.Fatal("expected only visible ally to benefit from group heal", f.Progress.HP)
	}
}

func TestAidGeometryAuto(t *testing.T) {
	f := aidBehindWall(t)
	p := f.profilePair(healer).Normal
	p.Damage = false
	setProfile(t, f, healer, "normal", p)
	f.assist(.1, &f.Foes[0])
	if f.Support[healer].Remaining > 0 || f.Mana[healer] != 100 || f.Cooldowns["mend"] > 0 {
		t.Fatalf("Auto paid for inaccessible patient: %v, mana %v", f.Support[healer], f.Mana)
	}
	f.Progress.HP[striker] = 8
	f.assist(.1, &f.Foes[0])
	if f.Support[healer].ID != "mend" {
		t.Fatal("Auto failed to start Mend on a visible patient", f.Support[healer])
	}
	// Rook ducks behind the wall and Alden emerges while the cast is in flight.
	f.Members[striker], f.Members[tank] = f.Members[tank], f.Members[striker]
	f.assist(f.Support[healer].Remaining, &f.Foes[0])
	if f.Progress.HP[tank] <= 1 || f.Progress.HP[striker] != 8 {
		t.Fatal("expected Auto to check sight at release", f.Progress.HP)
	}
}

func TestAidGeometryTrinket(t *testing.T) {
	f := aidBehindWall(t)
	gem := treatment{Mend: 4}
	if f.applyTrinket(healer, gem) || f.Progress.HP[tank] != 1 {
		t.Fatal("charm reached through wall")
	}
	f.Progress.HP[striker] -= 5
	before := f.Progress.HP[striker]
	if !f.applyTrinket(healer, gem) || f.Progress.HP[striker] != before+4 || f.Progress.HP[tank] != 1 {
		t.Fatal("charm skipped visible patient", f.Progress.HP)
	}
}

func TestAidGeometryRipple(t *testing.T) {
	f := aidBehindWall(t)
	key := f.rhythmKey(healer)
	f.Cooldowns[key] = f.rules.Rhythms.Window
	f.ripple(tank)
	if f.Progress.HP[tank] != 1 || f.Cooldowns[key] != f.rules.Rhythms.Window {
		t.Fatal("blocked hit spent Ripple")
	}
	f.Progress.HP[healer] -= 5
	before := f.Progress.HP[healer]
	f.ripple(healer)
	if f.Progress.HP[healer] <= before || f.Cooldowns[key] > 0 {
		t.Fatal("self heal failed to spend Ripple")
	}
}
