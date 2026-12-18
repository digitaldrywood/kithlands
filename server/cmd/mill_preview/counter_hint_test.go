package main

import "testing"

func TestExposedParty(t *testing.T) {
	f, e := profileParty(t)
	for i := range f.Progress.Size {
		f.Members[i] = e.point
	}
	f.markCast(e, "Sweep", 1.5, 3, e.point)
	check := func(want string) {
		t.Helper()
		if got := f.frame(false).Enemies[0].Exposed; got != want {
			t.Fatalf("exposed %q, want %q", got, want)
		}
	}
	check(f.Company[0].Name + ", " + f.Company[1].Name + ", " + f.Company[2].Name)
	f.Members[0].X += 4
	f.Progress.HP[2] = 0
	check(f.Company[1].Name)
	f.Target = ""
	check("")
	f.Target = e.ID
	f.Members[1].X += 4
	check("")
}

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
