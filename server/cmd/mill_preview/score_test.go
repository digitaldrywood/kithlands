package main

import "testing"

func TestEncounterScore(t *testing.T) {
	f := fresh(t)
	seen := 0
	for i := range f.Foes {
		e := &f.Foes[i]
		spec := f.rules.Foes[e.Kind]
		if !spec.Boss && len(spec.Phases) == 0 {
			continue
		}
		seen++
		hp := e.HP
		e.HP = 1
		f.Target = e.ID
		if f.frame(false).Climax {
			t.Fatalf("selected %s outside battle", e.ID)
		}
		e.Chasing = true
		if !f.frame(false).Climax {
			t.Fatalf("missing boss music on %s", e.ID)
		}
		e.HP = 0
		if f.frame(false).Climax {
			t.Fatalf("defeated %s", e.ID)
		}
		e.HP = hp
		e.Chasing = false
	}
	if seen < 5 {
		t.Fatalf("only %d guardians tested", seen)
	}
}
