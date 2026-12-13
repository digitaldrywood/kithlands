package main

import "testing"

func TestCounterHint(t *testing.T) {
	f, e := profileParty(t)
	check := func(want string) {
		t.Helper()
		got := ""
		for _, s := range f.frame(false).Skills {
			if s.Counter {
				if got != "" || s.Reason != "" {
					t.Fatal("duplicate or unavailable counter", s)
				}
				got = s.ID
			}
		}
		if got != want {
			t.Fatalf("counter %q, want %q", got, want)
		}
	}
	check("")
	f.markCast(e, "Sweep", 1.5, 3, e.point)
	check("interrupt")
	f.Cooldowns["interrupt"] = 3
	check("guard")
	f.Shield = 2
	check("")
	f.Shield = 0
	f.Mana[tank] = 0
	check("")
	f.Mana[tank] = 100
	delete(f.Cooldowns, "interrupt")
	e.AOEX += 10
	check("")
	e.AOEX -= 10
	f.Target = ""
	check("")
	f.Target = e.ID
	e.endWindup()
	check("")
}
