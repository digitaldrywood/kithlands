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
	if n := f.frame(false).Incoming; n == nil || n.Source != e.Name || n.ExposedSlots != 1<<striker {
		t.Fatal("missing warning without a target", n)
	}
	f.Target = e.ID
	f.Members[1].X += 4
	check("")
}

func TestIncomingImpact(t *testing.T) {
	f, target := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
	f.warp(point{})
	f.Target = target.ID
	f.Members[striker] = point{X: -5}
	f.Members[healer] = point{X: 5}
	target.point = point{X: 2}
	other := &f.Foes[1]
	other.point, other.Chasing, other.HP = point{X: -2}, true, 100
	f.markCast(target, "Sweep", .9, 1, f.Members[healer])
	f.markCast(other, "Flank", 1.2, 1, f.anchor())
	check := func(slot int) {
		t.Helper()
		frame := f.frame(false)
		if frame.Target != target.ID || frame.Enemies[1].ExposedSlots != 0 || (f.Shield == 0 && frame.Enemies[0].ExposedSlots == 0) {
			t.Fatal("changed selection or counter", frame.Target)
		}
		n := frame.Incoming
		if slot < 0 {
			if n != nil {
				t.Fatal("unexpected warning", n)
			}
		} else if n == nil || n.ID != other.ID || n.Source != other.Name || n.fieldCast != other.fieldCast || n.ExposedSlots != 1<<slot || n.Exposed != f.impactName(slot) {
			t.Fatal("bad warning", slot, n)
		}
	}
	check(tank)
	f.Shield = 2
	f.Progress.HP[tank] = 1
	check(tank)
	f.Progress.HP[tank] = 100
	f.Shield = 0
	f.markCast(target, "Sweep", 1.2, 1, f.anchor())
	check(-1)
	other.Remaining = .8
	check(tank)
	f.Shield = 1
	check(-1)
	f.Shield = 0
	f.markCast(other, "Flank", .5, 1, f.Members[striker])
	check(-1)
	f.markCast(target, "Sweep", .9, 1, f.Members[healer])
	check(striker)
	before := f.Members
	response := f.step(fieldCommand{Target: f.frame(false).Incoming.ID}, f.last)
	if response.Target != other.ID || response.Incoming != nil || f.Members != before || f.engaging != "" || f.Leader != tank {
		t.Fatal("caster selection moved the party or changed control", response.Target, response.Incoming)
	}
	f.Target = target.ID
	f.stopCast(other)
	check(-1)
}

func TestSecondaryCast(t *testing.T) {
	f, target := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
	f.warp(point{})
	f.Target = target.ID
	f.Members[striker] = point{X: -5}
	f.Members[healer] = point{X: 5}
	f.Progress.HP[tank] = 100
	target.point = point{X: 2}
	flank, burst := &f.Foes[1], &f.Foes[2]
	flank.point, flank.Chasing, flank.HP = point{X: -2}, true, 100
	burst.point, burst.Chasing, burst.HP = point{Z: 2}, true, 100
	f.markCast(target, "Sweep", .5, 1, f.anchor())
	f.markCast(flank, "Flank", 1.4, 1, f.anchor())
	f.markCast(burst, "Burst", .3, 1, f.Members[healer])
	before := f.Members
	check := func(v fieldFrame, selected, threat *foeState, slot int, primary bool) {
		t.Helper()
		if v.Target != selected.ID || f.Members != before || f.Leader != tank || f.engaging != "" || len(f.path) != 0 {
			t.Fatal("cast selection changed party orders", v.Target, f.Members)
		}
		notice, extra := v.SecondaryCast, v.Incoming
		if primary {
			notice, extra = v.Incoming, v.SecondaryCast
		}
		if extra != nil {
			t.Fatal("unexpected competing warning", extra)
		}
		if threat == nil {
			if notice != nil {
				t.Fatal("stale cast warning", notice)
			}
			return
		}
		if notice == nil || notice.ID != threat.ID || notice.Source != threat.Name || notice.fieldCast != threat.fieldCast || notice.ExposedSlots != 1<<slot || notice.Exposed != f.impactName(slot) {
			t.Fatal("wrong off-target cast", threat.ID, notice)
		}
	}
	check(f.frame(false), target, flank, tank, false)
	f.markCast(burst, "Burst", .9, 1, f.anchor())
	check(f.frame(false), target, burst, tank, false)
	check(f.step(fieldCommand{Target: burst.ID}, f.last), burst, target, tank, true)
	burst.Remaining = .4
	check(f.frame(false), burst, target, tank, false)
	f.Shield = 2
	check(f.frame(false), burst, nil, tank, false)
	f.Shield = 0
	target.endWindup()
	check(f.frame(false), burst, flank, tank, false)
	f.markCast(flank, "Flank", .7, 1, f.Members[striker])
	f.markCast(target, "Sweep", 1.1, 1, f.Members[healer])
	check(f.frame(false), burst, flank, striker, false)
	flank.endWindup()
	check(f.frame(false), burst, target, healer, false)
	target.endWindup()
	check(f.frame(false), burst, nil, tank, false)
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

func TestSoloDazeAfterHomecoming(t *testing.T) {
	for _, id := range []string{"mira", "rook"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.Lineup = [3]string{id}
			f.Unlocked = map[string]bool{id: true}
			if err := f.loadRoster(&f.fieldRoster, 1); err != nil {
				t.Fatal(err)
			}
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			e := &f.Foes[0]
			e.point, e.Chasing, e.HP = point{X: 2}, true, 100
			f.Target = e.ID
			f.markCast(e, "Sweep", 1.5, 3, e.point)
			f.Progress.XP = f.rules.Levels[1]
			v := f.frame(false)
			if v.Skills[4].Learned || v.Skills[1].Learned || v.Objective != "Watch enemy casts • Move clear of marked ground" {
				t.Fatal("early counter", v.Skills[4], v.Objective)
			}
			f.Progress.XP = f.rules.Levels[2]
			v = f.frame(false)
			daze := v.Skills[4]
			if !daze.Counter || daze.Owner != 0 || daze.Role != f.Company[0].Role || v.Skills[1].Learned || v.Objective != "Counter with "+daze.Name {
				t.Fatal("missing solo interrupt", daze, v.Objective)
			}
			e.X = daze.Range + 1
			if v = f.frame(false); v.Skills[4].Counter || v.Objective == "Counter with "+daze.Name {
				t.Fatal("out of range")
			}
			e.X = 2
			mana := f.Mana[0]
			f.cast(daze.ID)
			if e.Remaining > 0 || e.Stun <= 0 || f.Mana[0] != mana-float64(daze.Cost) || f.Cooldowns[daze.ID] <= 0 {
				t.Fatal("failed to stop cast")
			}
			if id == "mira" {
				f.unlock("rook")
			} else {
				f.unlock("mira")
			}
			if f.frame(false).Skills[4].Learned {
				t.Fatal("a party needs a tank for Daze")
			}
			f.unlock("alden")
			if s := f.frame(false).Skills[4]; !s.Learned || s.Owner != 0 || f.Lineup[s.Owner] != "alden" || s.Remaining <= 0 {
				t.Fatal("tank handoff lost cooldown", s)
			}
		})
	}
}

func TestColdSnapCounter(t *testing.T) {
	f := fresh(t)
	f.unlock("kest")
	f.changeClass("kest:frost")
	f.swap("kest")
	f.unlock("mira")
	f.openSchool()
	f.Leader = striker
	f, e := startProfileFight(t, f)
	f.Members[striker] = e.point
	f.markCast(e, "Sweep", 3, 3, e.point)
	check := func(want string) {
		t.Helper()
		got := ""
		for _, s := range f.frame(false).Skills {
			if s.Counter {
				got += s.ID
			}
		}
		if got != want {
			t.Fatalf("counter %q, want %q", got, want)
		}
	}
	check("interrupt")
	f.Cooldowns["interrupt"] = 5
	check("spark")
	s := f.readiness(f.ability(f.tacticSkill("spark")))
	e.Remaining = s.Duration
	check("guard")
	e.Remaining = 3
	f.Mana[striker] = 0
	check("guard")
	f.Mana[striker] = 100
	f.Members[striker].X += 9
	check("guard")
	f.Members[striker] = e.point
	check("spark")
	f.cast("spark")
	if f.CastID == "spark" {
		f.finishCast()
	}
	if liveBlast(e) || e.Stun <= 0 {
		t.Fatal("Cold snap did not stop the marked cast")
	}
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
	check := func(lethal, chain bool, wantCounter string) {
		t.Helper()
		frame := f.frame(false)
		m, target := frame.Party[tank], frame.Enemies[0]
		if !m.ImpactGuarded || m.ImpactLethal != lethal {
			t.Fatalf("guarded %t, lethal %t, want guarded with lethal %t", m.ImpactGuarded, m.ImpactLethal, lethal)
		}
		if m.ChainLethal != chain {
			t.Fatalf("chain lethal %t, want %t", m.ChainLethal, chain)
		}
		if lethal || chain {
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
	check(true, false, "interrupt")
	f.Cooldowns["interrupt"] = 3
	check(true, false, "")
	f.Progress.HP[tank]++
	check(false, false, "")
	second := &f.Foes[1]
	second.Chasing = true
	f.markCast(second, "Burst", e.Remaining, 1, f.Members[tank])
	f.Progress.HP[tank] = hit + f.incomingDamage(second, tank, f.announcedPower(second), true, true)
	check(true, false, "")
	second.Remaining -= combatStep
	check(false, true, "")
	f.Progress.HP[tank]++
	check(false, false, "")
}
