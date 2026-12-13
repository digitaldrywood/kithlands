package main

import "testing"

func TestImpactWarnings(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Members[1].X += 5
	f.Progress.HP[2] = 0
	for i := range 2 {
		e := &f.Foes[i]
		e.Remaining = float64(2 - i)
		e.Chasing = true
		e.AOEX, e.AOEZ = f.anchor().X, f.anchor().Z
		e.Radius = 2
	}
	v := f.frame(false)
	if v.Party[0].Impact != 1 || v.Party[1].Impact != 0 || v.Party[2].Impact != 0 {
		t.Fatal("incorrect incoming strike")
	}
	f.Foes[1].endWindup()
	if f.frame(false).Party[0].Impact != 2 {
		t.Fatal("lost second threat")
	}
	f.Members[0].X += 5
	if f.frame(false).Party[0].Impact != 0 {
		t.Fatal("warning after dodging")
	}
}

func TestImpactProtection(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.rest(&f.Progress)
	f.warp(f.anchor())
	f.Shield = 1.5
	for i := range 2 {
		e := &f.Foes[i]
		e.Chasing = true
		f.markCast(e, "Sweep", float64(2-i), 2, f.anchor())
	}
	check := func(impact float64, covered [3]bool) {
		t.Helper()
		for j, m := range f.frame(false).Party {
			if m.Impact != impact || m.ImpactGuarded != covered[j] {
				t.Fatalf("member %d: impact %v, protection %t, want %v and %t", j, m.Impact, m.ImpactGuarded, impact, covered[j])
			}
		}
	}
	check(1, [3]bool{true, false, false})
	f.awardXP(f.rules.Levels[3])
	check(1, [3]bool{true, true, true})
	f.Foes[1].endWindup()
	check(2, [3]bool{})
	f.Shield = 2.01
	check(2, [3]bool{})
	f.Foes[0].endWindup()
	check(0, [3]bool{})
}
