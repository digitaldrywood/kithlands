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

func TestExposedNamesakes(t *testing.T) {
	f, e := profileParty(t)
	f.Company[tank].Name = f.Company[healer].Name
	f.Members[healer] = e.point
	f.Members[0].X, f.Members[1].X = e.X+5, e.X+5
	f.markCast(e, "Sweep", 1.5, 3, e.point)
	assertThreat := func(slot int) {
		t.Helper()
		foe := f.frame(false).Enemies[0]
		if foe.ExposedSlots != 1<<slot || foe.Exposed != f.Company[slot].Name+" ("+f.Company[slot].Role+")" {
			t.Fatalf("exposure %b %q, want slot %d", foe.ExposedSlots, foe.Exposed, slot)
		}
	}
	assertThreat(healer)
	f.Members[tank], f.Members[healer] = f.Members[healer], f.Members[tank]
	assertThreat(tank)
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

func TestExposedThroughGuard(t *testing.T) {
	f, e := profileParty(t)
	f.Members[striker].X += 5
	f.Members[healer].X += 5
	f.Shield = 2
	f.markCast(e, "Sweep", 1.5, 1, f.Members[tank])
	hit := f.incomingDamage(e, tank, f.announcedPower(e), true, true)
	f.Progress.HP[tank] = hit
	check := func(lethal bool, wantCounter string) {
		t.Helper()
		frame := f.frame(false)
		m, target := frame.Party[tank], frame.Enemies[0]
		if !m.ImpactGuarded || m.ImpactLethal != lethal {
			t.Fatalf("guarded %t, lethal %t, want guarded with lethal %t", m.ImpactGuarded, m.ImpactLethal, lethal)
		}
		if lethal {
			if target.ExposedSlots != 1<<tank || target.Exposed != f.Company[tank].Name {
				t.Fatalf("missing guarded lethal warning: %b %q", target.ExposedSlots, target.Exposed)
			}
		} else if target.ExposedSlots != 0 || target.Exposed != "" {
			t.Fatalf("unnecessary warning: %b %q", target.ExposedSlots, target.Exposed)
		}
		var counter string
		for _, skill := range frame.Skills {
			if skill.Counter {
				counter += skill.ID
			}
		}
		if counter != wantCounter {
			t.Fatalf("counter %q, want %q", counter, wantCounter)
		}
	}
	check(true, "interrupt")
	f.Cooldowns["interrupt"] = 3
	check(true, "")
	f.Progress.HP[tank]++
	check(false, "")
	second := &f.Foes[1]
	second.Chasing = true
	f.markCast(second, "Burst", e.Remaining, 1, f.Members[tank])
	f.Progress.HP[tank] = hit + f.incomingDamage(second, tank, f.announcedPower(second), true, true)
	check(true, "")
	second.Remaining -= combatStep
	check(false, "")
}
