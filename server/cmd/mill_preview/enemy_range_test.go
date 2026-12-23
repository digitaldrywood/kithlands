package main

import (
	"slices"
	"testing"
)

func enemyLane(t *testing.T, kind string, from point, blocks ...fieldRect) (*fieldSession, *foeState) {
	t.Helper()
	f := fresh(t)
	f.mesh = makeMesh([]fieldRect{{W: 30, D: 30}}, blocks)
	f.Members[0] = point{}
	f.world.Patrols[0].point = from
	e := &f.Foes[0]
	e.point, e.Kind, e.Chasing = from, kind, true
	e.Timer = 0
	f.events = nil
	return f, e
}

func TestEnemyBasicReach(t *testing.T) {
	for _, tc := range []struct{ kind, shot string }{
		{"slime", "acid"}, {"goblin", "stone"}, {"archivist", "tide"}, {"wolf", ""}, {"bat", ""},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			f, e := enemyLane(t, tc.kind, point{8, 3})
			hp := f.Progress.HP[0]
			for range 100 {
				f.advanceFoe(0, .1)
				if f.Progress.HP[0] < hp {
					break
				}
			}
			d := e.dist(f.anchor())
			if tc.shot == "" && d > foeMeleeReach || tc.shot != "" && (d < 3 || d > f.rules.Foes[tc.kind].Reach) {
				t.Fatalf("unexpected attack distance %.2fm", d)
			}
			if e.Hits != 1 || !slices.ContainsFunc(f.events, func(ev fieldEvent) bool {
				return ev.Kind == "hit" && ev.Actor == e.ID && ev.Target == "0" && ev.Amount == hp-f.Progress.HP[0] && ev.Projectile == tc.shot && ev.Melee == (tc.shot == "")
			}) {
				t.Fatalf("missing basic hit at %.2fm: %+v", d, f.events)
			}
			post := e.point
			f.events = nil
			f.advanceFoe(0, .1)
			if e.point != post || len(f.events) > 0 {
				t.Fatal("foe moved or attacked during recovery")
			}
			e.Timer = 0
			f.advanceFoe(0, .1)
			if e.Remaining <= 0 {
				t.Fatal("missing second-attack windup")
			}
			f.advanceFoe(0, e.Remaining)
			if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool { return ev.Kind == "hit" && ev.Projectile == "" && !ev.Melee }) {
				t.Fatal("area attack misreported as a basic attack", f.events)
			}
		})
	}
}

func TestEnemyVictimSnapshot(t *testing.T) {
	f, e := profileParty(t)
	f.transferLeadership(healer)
	e.Threat[tank] = 50
	other := &f.Foes[1]
	other.point, other.Chasing, other.HP = e.point, true, 50
	other.Threat[striker] = 100
	check := func(want, second string) {
		t.Helper()
		before, next := *e, *other
		frame := f.frame(false)
		if *e != before || *other != next || e.Victim != "" || other.Victim != "" {
			t.Fatal("snapshot changed saved enemy state")
		}
		if frame.Enemies[0].Victim != want || frame.Enemies[1].Victim != second {
			t.Fatalf("victims %q and %q, want %q and %q", frame.Enemies[0].Victim, frame.Enemies[1].Victim, want, second)
		}
		if frame.Focus != nil && frame.Focus.Pursued != want {
			t.Fatal("selected target disagrees with enemy snapshot")
		}
	}
	check("0", "1")
	f.transferLeadership(striker)
	check("0", "1")
	f.Progress.HP[tank] = 0
	e.Threat[healer] = 100
	check("2", "1")
	e.Stun, other.Remaining = 1, 1
	check("", "")
	e.Stun, other.Remaining = 0, 0
	e.Chasing, other.Returning = false, true
	check("", "")
	e.Chasing, e.HP = true, 0
	check("", "")
}

func TestEnemyShotRequiresSight(t *testing.T) {
	from := point{X: 4}
	f, e := enemyLane(t, "goblin", from, fieldRect{point: point{X: 2}, W: 1, D: 2})
	e.Bind = 2
	hp := f.Progress.HP[0]
	f.advanceFoe(0, .1)
	if e.point != from || f.Progress.HP[0] != hp || e.Hits > 0 {
		t.Fatal("rooted shooter moved or hit through cover")
	}
	e.Bind = 0
	for range 50 {
		f.advanceFoe(0, .1)
		if e.Hits > 0 {
			break
		}
	}
	if e.point == from || !f.mesh.clear(e.point, f.anchor()) || e.Hits != 1 || f.Progress.HP[0] >= hp {
		t.Fatal("shooter never regained sight to fire", e.point, e.Hits)
	}
}

func TestEnemyRootStopsMovementOnly(t *testing.T) {
	f, e := enemyLane(t, "slime", point{X: 4})
	e.Bind = 3
	e.Stun = .1
	f.advanceFoe(0, .1)
	if e.Hits != 0 {
		t.Fatal("stunned shooter fired")
	}
	f.advanceFoe(0, .1)
	if e.Hits != 1 || e.X != 4 {
		t.Fatal("rooted shooter should still fire in range")
	}
}

func TestRangedQuestApproach(t *testing.T) {
	for _, order := range []string{"same quest", "different quest", "on route", "inspect", "manual"} {
		t.Run(order, func(t *testing.T) {
			f, e := enemyLane(t, "goblin", point{X: 4})
			e.Chasing = false
			switch order {
			case "same quest":
				f.pending = e.ID
			case "different quest":
				f.pending = "mint"
			case "on route":
				f.pending = "mint"
				f.path = []point{{X: 8}}
			case "manual":
				f.direction = point{X: -1}
			case "inspect":
				f.selectTarget(e.ID)
			}
			f.advanceFoe(0, .1)
			if !e.Chasing || f.pending != "" {
				t.Fatal("expected aggro to interrupt the pending interaction")
			}
			if order == "same quest" || order == "on route" {
				if f.engaging != e.ID || len(f.path) == 0 || e.dist(f.path[len(f.path)-1]) >= f.attackReach(f.Leader) {
					t.Fatal("melee founder stranded outside reach", f.path)
				}
			} else if f.engaging != "" || len(f.path) != 0 {
				t.Fatal("unexpected movement toward a ranged attacker")
			}
		})
	}
}

func TestSelectThreateningCast(t *testing.T) {
	f, focus := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 90, D: 90}}, nil)
	f.warp(point{})
	f.Members[healer] = point{X: 5}
	f.Members[striker] = point{X: 4}
	focus.point, focus.Threat[tank] = point{X: 1}, 100
	f.Target = focus.ID
	a, b, c := &f.Foes[1], &f.Foes[2], &f.Foes[3]
	for _, e := range []*foeState{a, b, c} {
		e.point, e.HP, e.Chasing = f.Members[healer], 100, true
		e.Threat[healer] = 5000
	}
	a.Timer = .1
	f.markCast(b, "late", 1.5, 2, f.Members[healer])
	f.markCast(c, "early", .8, 1.5, f.Members[healer])
	f.Shield = 3
	v := f.frame(false)
	for _, e := range v.Enemies {
		if e.ID == b.ID || e.ID == c.ID {
			if e.ImpactSlots != 6 || e.ExposedSlots != 0 || e.Victim != "" {
				t.Fatal("wrong off-target coverage", e)
			}
		}
	}
	positions := f.Members
	for _, want := range []string{c.ID, a.ID, b.ID, c.ID} {
		v = f.step(fieldCommand{Target: "attacker:2"}, f.last)
		if v.Target != want || f.Leader != tank || f.Members != positions || f.engaging != "" {
			t.Fatal("wrong target or changed party control", want, v.Target)
		}
	}
	f.Members[healer] = point{X: 10}
	a.Stun = 1
	if f.nextAttacker("2") != "" || f.nextAttacker("1") == "" {
		t.Fatal("impact did not follow remaining exposed members")
	}
	b.X, c.Returning = 35, true
	if f.nextAttacker("1") != "" {
		t.Fatal("returning or distant caster selected")
	}
}

func TestCyclePartyAttackers(t *testing.T) {
	f, focus := profileParty(t)
	focus.Threat[tank] = 100
	a, b := &f.Foes[1], &f.Foes[2]
	for _, e := range []*foeState{a, b} {
		e.point, e.HP, e.Chasing = f.Members[healer], 100, true
		e.Threat[healer] = 80
	}
	a.Timer, b.Timer = 2, .5
	positions := f.Members
	cmd := fieldCommand{Target: "attacker:2"}
	for _, want := range []string{b.ID, a.ID, b.ID} {
		v := f.step(cmd, f.last)
		if v.Target != want || v.Focus == nil || v.Focus.Pursued != "2" || f.Leader != tank || f.Members != positions || f.engaging != "" {
			t.Fatal("wrong attacker or changed control", want, v.Target, v.Focus, f.engaging)
		}
	}
	a.Remaining, b.Stun = 1, 1
	f.engaging = focus.ID
	f.Target = focus.ID
	for _, invalid := range []string{"attacker:", "attacker:1", "attacker:2", "attacker:-1", "attacker:3"} {
		f.step(fieldCommand{Target: invalid}, f.last)
		if f.Target != focus.ID || f.engaging != focus.ID {
			t.Fatal("stale selection interrupted pursuit", invalid, f.Target, f.engaging)
		}
	}
	a.Remaining, b.Stun = 0, 0
	a.X += 50
	b.Returning = true
	if got := f.nextAttacker("2"); got != "" {
		t.Fatal("invalid pursuer", got)
	}
}

func TestPostedAttackerRange(t *testing.T) {
	f, e := profileParty(t)
	f.Members[healer] = e.point
	f.posts = map[string]point{f.Lineup[healer]: e.point}
	e.Threat[healer] = 80
	for _, distance := range []float64{engageRange + 1, engageRange} {
		f.Members[tank] = point{X: e.X + distance, Z: e.Z}
		enemy := f.frame(false).Enemies[0]
		if enemy.Victim != "2" || enemy.OutsideReach != (distance > engageRange) || e.OutsideReach {
			t.Fatalf("distance %g, victim %q, outside reach %v", distance, enemy.Victim, enemy.OutsideReach)
		}
		if selectable := f.nextAttacker("2") == e.ID; selectable == enemy.OutsideReach {
			t.Fatalf("distance %g, selectable %v, outside reach %v", distance, selectable, enemy.OutsideReach)
		}
	}
}
