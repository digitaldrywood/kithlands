package main

import (
	"path/filepath"
	"testing"
)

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

func TestAidGeometryFlank(t *testing.T) {
	f, _ := profileParty(t)
	e := positionParty(f, point{X: 1.5})
	e.Timer = 20
	f.Formation = "wedge"
	f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, []fieldRect{{point: point{-4.59, -1.35}, W: 1.1, D: 1}})
	post := point{-4.59, -3.3}
	f.Members[striker] = post
	f.Members[healer] = point{-4.59, 1.35}
	f.posts = map[string]point{f.Lineup[striker]: post}
	p := f.profilePair(healer).Normal
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	f.Progress.HP[striker]--
	settleParty(t, f)
	start := f.Members[healer]
	if f.aidVisible(healer, striker) || !f.aidVisible(healer, tank) {
		t.Fatal("expected cover between the two wings", f.Members)
	}
	f.Progress.HP[striker] = 2
	f.posts[f.Lineup[healer]] = start
	settleParty(t, f)
	if f.Members[healer] != start {
		t.Fatal("left a held position")
	}
	delete(f.posts, f.Lineup[healer])
	settleParty(t, f)
	if !f.aidVisible(healer, striker) || !f.aidVisible(healer, tank) || f.Members[striker] != post || f.anchor() != (point{}) || e.dist(f.Members[healer]) < 4.5 {
		t.Fatal("healer failed to find a safe view of both allies", f.Members)
	}
	f.Attack[healer] = 0
	f.Cooldowns["mend"] = 8
	f.fight(.1)
	if f.Progress.HP[striker] <= 2 || f.decisions[healer] != "Healing" {
		t.Fatal("missed the basic heal", f.Progress.HP, f.decisions)
	}
}

func TestAidGeometryCorridor(t *testing.T) {
	for _, turn := range []bool{false, true} {
		f, _ := profileParty(t)
		e := positionParty(f, point{X: 1.5})
		e.Timer = 20
		f.Formation = "wedge"
		lanes := []fieldRect{
			{point: point{-1.5, 0}, W: 9, D: 2},
			{point: point{-1.5, -2}, W: 1.8, D: 5},
		}
		post := point{-1.4, -3.5}
		if turn {
			lanes[1] = fieldRect{point: point{-2, -2}, W: 2.4, D: 5}
			lanes = append(lanes, fieldRect{point: point{-4, -4}, W: 4, D: 2})
			post = point{-5, -4}
		}
		f.mesh = makeMesh(lanes, nil)
		f.Members[striker] = post
		f.Members[healer] = point{-4.59, .8}
		f.posts = map[string]point{f.Lineup[striker]: post}
		p := f.profilePair(healer).Normal
		p.Heal = 60
		p.Moves = []string{}
		setProfile(t, f, healer, "normal", p)
		f.Progress.HP[striker]--
		settleParty(t, f)
		start := f.Members[healer]
		if f.aidVisible(healer, striker) || e.dist(start) < 4.5 {
			t.Fatalf("expected a screened ally before injury, turn=%t at %v", turn, start)
		}
		f.Progress.HP[striker] = 2
		settleParty(t, f)
		at := f.Members[healer]
		if !f.aidVisible(healer, striker) || !f.aidVisible(healer, tank) || e.dist(at) < foeMeleeReach+.55 || f.Members[striker] != post || f.anchor() != (point{}) {
			t.Errorf("no safe lane to both allies, turn=%t at %v", turn, at)
			continue
		}
		if f.mesh.clear(at, e.point) == turn {
			t.Errorf("unexpected enemy sight, turn=%t at %v", turn, at)
		}
		f.Attack[healer] = 0
		f.fight(.1)
		if f.Progress.HP[striker] <= 2 {
			t.Fatal("missed the heal", f.Progress.HP, f.decisions)
		}
		f.rest(&f.Progress)
		settleParty(t, f)
		if f.Members[healer] != start {
			t.Fatal("did not return to range", start, f.Members[healer])
		}
	}
}

func TestAidGeometryWoodWolf(t *testing.T) {
	f, first := profileParty(t)
	first.Chasing = false
	e := f.foe("wood_wolf")
	f.Target = e.ID
	e.Chasing, e.Timer = true, 20
	e.Threat[tank] = 400
	f.Formation = "wedge"
	f.Members = [3]point{{9.63745, -4.50407}, {6.72568, -2.00763}, {6.04682, -.80279}}
	f.Progress.HP[striker] = 2
	f.Attack[healer] = 1
	p := f.profilePair(healer).Normal
	p.Moves = []string{}
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	if f.aidVisible(healer, striker) {
		t.Fatal("expected blocked sightline at the bend")
	}
	start := f.Members
	for range 15 {
		f.move(.1)
		f.fight(.1)
	}
	if f.Progress.HP[striker] <= 2 || f.Members[tank] != start[tank] || f.Members[striker].dist(start[striker]) > .01 || !f.aidVisible(healer, tank) {
		t.Fatal("expected a heal without moving the other two heroes", f.Progress.HP, f.Members)
	}
}

func TestAidGeometryPostedAlly(t *testing.T) {
	f, first := profileParty(t)
	first.Chasing = false
	e := f.foe("wood_wolf")
	e.Chasing, e.Timer, e.Threat[tank] = true, 20, 400
	f.Target = e.ID
	f.Formation = "wedge"
	f.Members = [3]point{{11, -3.5}, {5, -6.5}, {12.35, 1.09}}
	f.Progress.HP[striker] = 2
	f.Attack[healer] = .6
	p := f.profilePair(healer).Normal
	p.Moves = []string{}
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	path := filepath.Join(t.TempDir(), "corner.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	if g.aidVisible(healer, striker) {
		t.Fatal("expected cover before moving")
	}
	g.command(fieldOrder{Mode: "hold", Hero: g.Lineup[striker]})
	start := g.Members
	for range 45 {
		pulse(g, fieldCommand{})
		if g.Members[striker] != start[striker] || g.Members[tank] != start[tank] {
			t.Fatal("displaced leader or held ally", g.Members)
		}
		if g.Progress.HP[striker] > 2 {
			return
		}
	}
	t.Fatal("ally stayed wounded", g.Members, g.Progress.HP, g.decisions)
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

func TestAidGeometryDodge(t *testing.T) {
	f, _ := profileParty(t)
	e := positionParty(f, point{X: 1.5})
	f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, []fieldRect{{point: point{-4, -1.7}, W: .75, D: .6}})
	f.Members[striker] = point{-4, -3.5}
	start := point{-4, 0}
	f.Members[healer] = start
	p := f.profilePair(healer).Normal
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	e.AOEX, e.AOEZ, e.Radius, e.Remaining = -4, -.55, 1.55, 2
	if f.blastAt(start) != e || f.aidVisible(healer, striker) {
		t.Fatal("expected a blast behind cover")
	}
	dodge := func() point {
		at := start
		for tick := 0; tick < 20 && f.blastAt(at) != nil; tick++ {
			at = f.evade(healer, at, at, at, f.moveSpeed(healer)*.1, e)
		}
		return at
	}
	healthy := dodge()
	f.Progress.HP[striker]--
	if dodge() != healthy {
		t.Fatal("minor injury changed the escape route")
	}
	f.Progress.HP[striker] = 2
	e.Remaining = .19
	urgent := f.evade(healer, start, start, start, f.moveSpeed(healer)*e.Remaining, e)
	if f.blastAt(urgent) != nil {
		t.Fatal("risked an impact to gain sight of the patient", urgent)
	}
	e.Remaining = 2
	safe := dodge()
	f.Members[healer] = safe
	if f.blastAt(safe) != nil || !f.aidVisible(healer, tank) || !f.aidVisible(healer, striker) {
		t.Fatal("lost healing lane after dodge", healthy, safe)
	}
	f.Attack[healer] = 0
	f.Cooldowns["mend"] = 8
	f.fight(.1)
	if f.Progress.HP[striker] <= 2 || f.decisions[healer] != "Healing" {
		t.Fatal("missed the heal after escaping", f.Progress.HP, f.decisions)
	}
}
