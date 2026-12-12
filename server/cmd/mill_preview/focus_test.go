package main

import "testing"

func TestFocusReach(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Leader = 1
	foe := &f.Foes[0]
	spec := f.rules.Foes[foe.Kind]
	spec.Aggro = .01
	f.rules.Foes[foe.Kind] = spec
	source := foe.point
	f.warp(source.add(point{X: 3.5}))
	if f.anchor().dist(source) < 2.55 || !f.mesh.clear(source, f.anchor()) {
		t.Fatal("blocked test fixture", f.anchor(), source)
	}
	f.Target = foe.ID
	v := f.frame(false)
	if v.Focus == nil || v.Focus.Reach != 8 || !v.Focus.Clear {
		t.Fatal(v.Focus)
	}
	f.Leader = 0
	f.Members[0] = f.Members[1]
	if f.focusReadout().Reach != 2.3 {
		t.Fatal("leader range")
	}
	f.Leader = 1
	hp := foe.HP
	f.fight(.1)
	if !foe.Chasing || foe.HP >= hp {
		t.Fatal("selected foe inside basic reach stayed idle", foe.HP, hp, f.anchor(), foe.point)
	}
	f.Target = ""
	if f.focusReadout() != nil {
		t.Fatal("stale target")
	}
}

func TestSkillApproach(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Leader = 1
	e := &f.Foes[0]
	f.warp(e.point)
	f.Members[0] = e.add(point{X: 3.5})
	s := fieldSkill{Owner: 0, Range: 2.55}
	got := f.readinessAt(s, e, false)
	if got.Approach != "1.0 m" || got.Reason == "" || got.Locked {
		t.Fatalf("expected gap for caster: %+v", got)
	}
	f.Members[0] = e.point
	if next := f.readinessAt(s, e, false); next.Approach != "" || next.Reason != "" {
		t.Fatal(next)
	}
	f.Members[0] = f.place("cf01").point
	if next := f.readinessAt(s, e, false); next.Approach != "Blocked" {
		t.Fatal(next)
	}
	if next := f.readinessAt(s, nil, false); next.Approach != "" {
		t.Fatal(next)
	}
}
