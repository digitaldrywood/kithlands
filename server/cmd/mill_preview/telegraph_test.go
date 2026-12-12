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
