package main

import (
	"path/filepath"
	"testing"
)

func TestDefeatClearsPendingActions(t *testing.T) {
	f, first := profileParty(t)
	// The first foe remains engaged until the second foe downs the last
	// survivor. No pre-wipe ally cast or hostile target should reach camp.
	second := &f.Foes[1]
	second.point, second.Chasing, second.Returning = first.point, true, false
	f.Progress.HP = [3]int{0, 0, 1}
	f.Leader = 2
	f.Support[2] = supportCast{Owner: f.Lineup[2], ID: "mend", fieldCast: fieldCast{Cast: "Mend", Remaining: .7, Duration: 1}}
	f.posts = map[string]point{f.Lineup[1]: first.point}
	f.Attack[2] = 1
	f.markCast(second, "Last ring", .1, 2, f.anchor())
	f.fight(.1)
	if f.anchor() != f.rules.Spawn || f.inBattle() {
		t.Fatal("not at camp", second)
	}
	if f.Target != "" || f.Support != ([3]supportCast{}) || len(f.posts) != 0 || f.Attack != ([3]float64{}) {
		t.Fatal("combat state at camp", f.Target, f.Support, f.posts, f.Attack)
	}
	file := filepath.Join(t.TempDir(), "camp.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	r, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if r.Target != "" || r.Leader != f.Leader || r.Lineup != f.Lineup || r.Support != f.Support || r.Progress.HP != f.Progress.HP {
		t.Fatal("changed on reload")
	}
}
