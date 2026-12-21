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
	if m := f.frame(false).Party[0]; m.Impact != 0 || m.ImpactDamage != 0 {
		t.Fatal("warning after dodging")
	}
}

func TestImpactLethality(t *testing.T) {
	f := mixedParty(t)
	e := positionParty(f, point{X: 1})
	e.Level = 3
	f.markCast(e, "Sweep", 1, 2, f.anchor())
	hit := f.incomingDamage(e, tank, f.announcedPower(e), true, false)
	f.Progress.HP[tank] = hit
	check := func(lethal bool) {
		t.Helper()
		if m := f.frame(false).Party[tank]; m.ImpactLethal != lethal {
			t.Fatalf("impact %v, guard %t, HP %d, expected lethal %t", m.Impact, m.ImpactGuarded, m.HP, lethal)
		}
	}
	check(true)
	f.Progress.HP[tank]++
	check(false)
	f.Progress.HP[tank] = hit
	key := "intercede:" + f.Lineup[tank]
	f.Cooldowns[key] = 2
	check(false)
	if f.Cooldowns[key] != 2 {
		t.Fatal("forecast consumed protection")
	}
	f.Cooldowns[key] = .5
	check(true)
	f.Shield = 2
	check(false)
	f.Shield = .5
	check(true)
	f.Progress.HP[tank] = 1
	f.Shield = 2
	check(true)
	f.Members[tank].Z += 4
	check(false)
}

func TestImpactCombinedRescue(t *testing.T) {
	f, first := profileParty(t)
	second := &f.Foes[1]
	second.Chasing = true
	f.Members[healer] = f.anchor().add(point{X: -2})
	f.Members[striker] = f.Members[healer]
	f.Progress.HP[striker] = 1
	f.Attack[healer] = 0
	total := 0
	for _, e := range []*foeState{first, second} {
		f.markCast(e, "Strike", .6, 1, f.anchor())
		total += f.incomingDamage(e, tank, f.announcedPower(e), true, false)
	}
	f.Progress.HP[tank] = total
	p := f.profilePair(healer).Normal
	p.Heal = 85
	setProfile(t, f, healer, "normal", p)
	if m := f.frame(false).Party[tank]; !m.ImpactLethal || m.ImpactDamage != total {
		t.Fatal("missed combined lethal impact", total, m.ImpactDamage)
	}
	second.Remaining += combatStep
	if m := f.frame(false).Party[tank]; m.ImpactLethal || m.ImpactDamage != f.incomingDamage(first, tank, f.announcedPower(first), true, false) {
		t.Fatal("included a later warning in the first hit", m.ImpactDamage)
	}
	level := f.heroLevel(f.Lineup[healer])
	target := func() int { return f.basicHealPatient(healer, level, p.Heal) }
	if target() != tank {
		t.Fatal("ignored lethal follow-up", target(), total)
	}
	first.Remaining += 2 * combatStep
	if target() != tank {
		t.Fatal("rescue depended on enemy order")
	}
	second.Remaining = first.Remaining
	second.Stun = 1
	if target() != striker {
		t.Fatal("planned rescue for a cancelled follow-up")
	}
	if f.frame(false).Party[tank].ImpactLethal {
		t.Fatal("counted a stunned attacker")
	}
	second.Stun = 0
	f.fight(combatStep)
	if f.Progress.HP[tank] <= total || f.Progress.HP[striker] != 1 || f.frame(false).Party[tank].ImpactLethal {
		t.Fatal("did not rescue the threatened tank", f.Progress.HP, f.Support)
	}
}

func TestImpactSharedProtection(t *testing.T) {
	f := mixedParty(t)
	first, second := &f.Foes[0], &f.Foes[1]
	for _, e := range []*foeState{first, second} {
		e.Chasing = true
		f.markCast(e, "Sweep", 1, 2, f.anchor())
	}
	key := "intercede:" + f.Lineup[tank]
	f.Cooldowns[key] = 2
	damage := func(e *foeState) int {
		return f.incomingDamage(e, tank, f.announcedPower(e), true, false)
	}
	total := f.intercedeDamage(damage(first)) + damage(second)
	f.Progress.HP[tank] = total
	if !f.frame(false).Party[tank].ImpactLethal || f.Cooldowns[key] != 2 {
		t.Fatal("single-use protection should only reduce the first hit")
	}
	f.Progress.HP[tank]++
	if f.frame(false).Party[tank].ImpactLethal {
		t.Fatal("missed protection on the first hit")
	}
	second.Remaining += 2 * combatStep
	f.Cooldowns[key] = first.Remaining + combatStep
	rescue := func() int { return f.healRescue(healer, f.heroLevel(f.Lineup[healer]), 100, true, nil) }
	if rescue() == tank {
		t.Fatal("ignored protection consumed on first hit")
	}
	f.Cooldowns[key] = 0
	if rescue() != tank {
		t.Fatal("missed lethal follow-up without protection")
	}
	f.Cooldowns[key] = 2
	second.Remaining = first.Remaining
	predicted := f.Progress.HP[tank] - f.frame(false).Party[tank].ImpactDamage
	for _, e := range []*foeState{first, second} {
		f.applyHit(e, tank, f.announcedPower(e), true, e.Cast, 0)
	}
	if f.Progress.HP[tank] != 1 || predicted != f.Progress.HP[tank] || f.Cooldowns[key] != 0 {
		t.Fatal("forecast differed from actual damage", total, f.Progress.HP)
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
