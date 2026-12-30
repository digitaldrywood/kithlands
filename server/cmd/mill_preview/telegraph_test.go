package main

import "testing"

func TestDodgeExit(t *testing.T) {
	f := mixedParty(t)
	e := positionParty(f, point{X: 2})
	f.markCast(e, "Sweep", 1, 2, f.anchor())
	at := f.anchor()
	preview := f.frame(false)
	exit := preview.Party[f.Leader].DodgeExit
	if exit == nil || exit.X >= -2 || exit.dist(at) > f.moveSpeed(f.Leader) || f.anchor() != at || len(f.path) != 0 {
		t.Fatal("expected a reachable exit away from the caster without moving", exit)
	}
	for i, m := range preview.Party {
		if i != f.Leader && m.DodgeExit != nil {
			t.Fatal("showed an exit for an uncontrolled companion")
		}
	}
	f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, []fieldRect{{point: point{X: -1}, W: .4, D: 4}})
	if hint := f.dodgeExit(1); hint == nil || !f.mesh.clear(at, *hint) || hint.dist(at) <= 2 {
		t.Fatal("failed to route around a wall", hint)
	}
	f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, nil)
	second := *e
	second.ID = "second"
	f.markCast(&second, "Burst", 1.3, 1, point{X: -1.8})
	f.Foes = append(f.Foes, second)
	hint := f.frame(false).Party[f.Leader].DodgeExit
	if hint == nil || guideClearance(at, *hint, point{X: -1.8}) <= 1 || f.blastAt(*hint) != nil {
		t.Fatal("directed leader through the second strike", hint)
	}
	f.Foes[0].Remaining = .1
	if f.frame(false).Party[f.Leader].DodgeExit != nil {
		t.Fatal("recommended an unreachable exit")
	}
	f.Foes[0].Remaining = 1
	f.mesh = makeMesh([]fieldRect{{W: 2, D: 2}}, nil)
	if f.dodgeExit(1) != nil {
		t.Fatal("suggested walking outside the arena")
	}
}

func TestDodgeExitPartyRange(t *testing.T) {
	f := marchingTrio(t)
	for _, i := range []int{striker, healer} {
		f.Leader = i
		e := positionParty(f, point{X: 6.25})
		f.Members[i] = point{}
		f.Members[tank] = point{X: 5}
		for _, channel := range []float64{0, 2} {
			f.Support[i].Remaining = channel
			f.markCast(e, "Sweep", 1.8, 3.15, f.anchor())
			hint := f.dodgeExit(e.Remaining)
			if hint == nil || hint.dist(f.anchor()) > f.moveSpeed(i)*(e.Remaining-combatStep) || f.blastAt(*hint) != nil || e.dist(*hint) > f.attackReach(i) || e.dist(*hint) < 4.5 || !f.mesh.clear(*hint, e.point) {
				t.Fatalf("member %d reach %v channel %v: lost firing lane on dodge %v", i, f.attackReach(i), channel, hint)
			}
		}
		e.Remaining = 1.2
		if hint := f.dodgeExit(e.Remaining); hint != nil {
			t.Fatalf("channeling member %d cannot reach exit %v", i, hint)
		}
		f.Support[i].Remaining = 0
	}
}

func TestDodgeExitPartyPursuit(t *testing.T) {
	f := mixedParty(t)
	e := positionParty(f, point{X: pursuitRange - 1})
	e.ID = rushCrown
	f.world.Patrols[0] = patrol{ID: e.ID, point: e.point}
	f.markCast(e, "Sweep", 2, 4, f.anchor())
	exit := f.dodgeExit(2)
	if exit == nil || e.dist(*exit) > pursuitRange || exit.dist(f.anchor()) <= 4 {
		t.Fatal("expected a safe exit within pursuit range", exit)
	}
}

func TestDodgeExitEliteLeash(t *testing.T) {
	f := mixedParty(t)
	e := positionParty(f, point{X: 1})
	e.ID = rushCrown
	p := patrol{ID: e.ID, point: point{X: 12.5}, ToX: 15}
	f.world.Patrols[0] = p
	f.markCast(e, "Sweep", 1, 2, f.anchor())
	if !f.bossEngaged() {
		t.Fatal("Crown missing from elite tactics")
	}
	if hint := f.dodgeExit(1); hint == nil || p.beyondLeash(*hint) || hint.dist(f.anchor()) <= 2 {
		t.Fatal("expected safe lateral exit", hint)
	}
	f.mesh = makeMesh([]fieldRect{{point: point{X: -2}, W: 6, D: .65}}, nil)
	if hint := f.dodgeExit(1); hint == nil || !p.beyondLeash(*hint) || hint.X >= -2 {
		t.Fatal("preferred leash to only safe dodge", hint)
	}
	f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, nil)
	f.world.Patrols[0].ToX = -1
	if hint := f.dodgeExit(1); hint == nil || hint.X >= -2 {
		t.Fatal("ignored other end of patrol", hint)
	}
	f.world.Patrols[0] = p
	e.ID = "ordinary"
	f.world.Patrols[0].ID = e.ID
	if hint := f.dodgeExit(1); hint == nil || hint.X >= -2 {
		t.Fatal("redirected ordinary dodge", hint)
	}
}

func TestDodgeExitAnchorCourt(t *testing.T) {
	for _, path := range []string{"spring", "oath"} {
		t.Run(path, func(t *testing.T) {
			f := fresh(t)
			f.warp(f.place("camp").point)
			f.changeClass("alden:" + path)
			f.awardXP(f.rules.Levels[13] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe(soundTax)
			home := f.currentPatrol(i)
			at := home.add(point{X: -11.4})
			f.warp(at)
			e.point = at.add(point{X: 5.7})
			e.Chasing = true
			f.Target = e.ID
			f.questItem(soundRig, 2)
			f.markLevy(e, f.combatSpec(e.fieldEnemy).Phases[0], f.Leader)
			if f.hero("alden").ClassID != path || !f.bossEngaged() || e.Cast != "Weigh anchor" || !home.beyondLeash(at.add(point{X: -e.Radius})) {
				t.Fatal("expected a ranged anchor at the patrol boundary", f.anchor(), e.fieldCast)
			}
			v := f.frame(false)
			exit := v.Party[f.Leader].DodgeExit
			if exit == nil || home.beyondLeash(*exit) || exit.dist(at) <= e.Radius || !f.travelMesh().clear(at, *exit) {
				t.Fatal("lost Anchor Court during a recommended dodge", exit)
			}
		})
	}
}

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
	if m := f.frame(false).Party[tank]; m.ImpactLethal || !m.ChainLethal || m.ImpactTotal != total || m.ImpactDamage != f.incomingDamage(first, tank, f.announcedPower(first), true, false) {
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
	if m := f.frame(false).Party[tank]; m.ImpactLethal || m.ChainLethal || m.ImpactTotal != 0 {
		t.Fatal("counted a stunned attacker")
	}
	second.Stun = 0
	f.fight(combatStep)
	if f.Progress.HP[tank] <= total || f.Progress.HP[striker] != 1 || f.frame(false).Party[tank].ImpactLethal {
		t.Fatal("did not rescue the threatened tank", f.Progress.HP, f.Support)
	}
}

func TestImpactWithinStep(t *testing.T) {
	f, first := profileParty(t)
	second := &f.Foes[1]
	second.Chasing = true
	second.point = first.point
	for j := range f.Progress.Size {
		f.Mana[j] = 0
	}
	total := 0
	for i, e := range []*foeState{first, second} {
		f.markCast(e, f.combatSpec(e.fieldEnemy).Cast, .02*float64(i+1), 1, f.anchor())
		total += f.incomingDamage(e, tank, f.announcedPower(e), true, false)
	}
	f.Progress.HP[tank] = total
	warning := f.frame(false).Party[tank]
	f.fight(combatStep)
	lost := total - f.Progress.HP[tank]
	if lost != total || warning.ImpactDamage != lost || !warning.ImpactLethal {
		t.Fatalf("warned %d lethal=%t, lost %d of %d HP", warning.ImpactDamage, warning.ImpactLethal, lost, total)
	}
}

func pairedImpacts(t *testing.T, lightAt, heavyAt, mana float64) (*fieldSession, int, int) {
	t.Helper()
	f, first := startProfileFight(t, mixedParty(t))
	second := &f.Foes[1]
	second.point, second.Chasing, second.Level = first.point, true, 5
	f.world.Patrols[1].point = second.point
	f.Members[healer] = f.anchor().add(point{X: -2})
	f.Members[striker] = f.Members[healer]
	f.Progress.HP[striker] = 1
	f.Attack[healer], f.Mana[healer] = 0, mana
	p := f.profilePair(healer).Normal
	p.Heal = 85
	setProfile(t, f, healer, "normal", p)
	f.markCast(first, f.combatSpec(first.fieldEnemy).Cast, lightAt, 1, f.anchor())
	f.markCast(second, f.combatSpec(second.fieldEnemy).Cast, heavyAt, 1, f.anchor())
	f.Cooldowns["intercede:"+f.Lineup[tank]] = 2
	light := f.incomingDamage(first, tank, f.announcedPower(first), true, false)
	heavy := f.incomingDamage(second, tank, f.announcedPower(second), true, false)
	lethal := f.intercedeDamage(light) + heavy
	if lethal <= light+f.intercedeDamage(heavy) || lethal >= f.member(f.Progress, tank).MaxHP {
		t.Fatal("expected protection order to matter", light, heavy, lethal)
	}
	f.Progress.HP[tank] = lethal
	return f, light, heavy
}

func TestImpactSplitStepRescue(t *testing.T) {
	for _, times := range [][2]float64{{.09, .07}, {.07, .09}, {.09, .09}} {
		for _, step := range []float64{.05, .025} {
			f, light, heavy := pairedImpacts(t, times[0], times[1], 0)
			want := f.intercedeDamage(light) + heavy
			if times[1] < times[0] {
				want = light + f.intercedeDamage(heavy)
			}
			hp := f.Progress.HP[tank]
			f.fight(combatStep)
			warning := f.frame(false).Party[tank]
			for elapsed := 0.; elapsed < combatStep; elapsed += step {
				f.fight(step)
			}
			if warning.ImpactDamage != want || warning.ImpactLethal != (want >= hp) || f.Progress.HP[tank] != hp-want {
				t.Errorf("light/heavy %v step %v expected %d damage from %d HP, warned %d and ended at %d HP", times, step, want, hp, warning.ImpactDamage, f.Progress.HP[tank])
			}
		}
	}
}

func TestImpactSplitStepTriage(t *testing.T) {
	for _, step := range []float64{.05, .025} {
		f, light, heavy := pairedImpacts(t, .09, .07, 10)
		want := f.Progress.HP[tank] - light - f.intercedeDamage(heavy)
		f.fight(combatStep)
		if f.Progress.HP[striker] <= 1 {
			t.Fatal("healer overlooked the critical striker when the tank could survive")
		}
		for elapsed := 0.; elapsed < combatStep; elapsed += step {
			f.fight(step)
		}
		if f.Progress.HP[tank] != want {
			t.Errorf("step %v expected tank at %d HP, got %v", step, want, f.Progress.HP)
		}
	}
}

func TestImpactRescueTick(t *testing.T) {
	for _, closing := range []float64{.39, .40, .401} {
		f, light, heavy := pairedImpacts(t, .36, closing, 10)
		third := &f.Foes[2]
		third.point, third.Chasing, third.Level = f.Foes[0].point, true, 3
		f.world.Patrols[2].point = third.point
		f.markCast(third, f.combatSpec(third.fieldEnemy).Cast, .40, 1, f.Members[striker])
		f.Members[healer] = f.anchor().add(point{Z: 2})
		f.Progress.HP[tank] = f.intercedeDamage(light)
		f.Progress.HP[striker] = f.incomingDamage(third, striker, f.announcedPower(third), true, false)
		level := f.heroLevel(f.Lineup[healer])
		if heavy <= basicHealAmount(level) {
			t.Fatal("expected a lethal follow-up", heavy)
		}
		want := striker
		if closing > .4 {
			want = tank
		}
		if got := f.healRescue(healer, level, 100, true, nil); got != want {
			t.Errorf("closing at %g chose %d, expected %d", closing, got, want)
		}
		if closing > .4 {
			continue
		}
		f.Attack[healer] = 0
		for range 8 {
			f.fight(combatStep)
		}
		if f.Progress.HP[striker] <= 0 || f.Progress.HP[tank] > 0 {
			t.Errorf("closing at %g missed the only survivable rescue %v", closing, f.Progress.HP)
		}
	}
}

func TestBasicHealDeadline(t *testing.T) {
	for _, recovery := range []float64{0, .54, .60, 1.8} {
		f := aidBehindWall(t)
		e := &f.Foes[0]
		f.Members[tank] = point{X: 2, Z: -2}
		f.world.Patrols[0].point = e.point
		e.Level = 3
		f.markCast(e, "Strike", .6, 1, f.Members[striker])
		f.Progress.HP[striker] = f.incomingDamage(e, striker, f.announcedPower(e), true, false)
		f.Attack[healer] = recovery
		f.Cooldowns["mend"] = 5
		f.Cooldowns["recovery:"+f.Lineup[healer]] = 5
		p := f.profilePair(healer).Normal
		p.Heal = 80
		setProfile(t, f, healer, "normal", p)
		m := f.frame(false).Party[striker]
		for range 12 {
			f.fight(combatStep)
		}
		saved := f.Progress.HP[striker] > 0
		if !m.ImpactLethal || saved != (recovery < .6) || (m.AutoHealIn != nil) != saved {
			t.Errorf("recovery %g lethal %t advertised %t saved %t", recovery, m.ImpactLethal, m.AutoHealIn != nil, saved)
		}
	}
}

func TestBasicHealInterruptedByLoss(t *testing.T) {
	for _, victim := range []int{healer, striker} {
		f := aidBehindWall(t)
		e := &f.Foes[0]
		e.Level = 3
		f.Progress.HP[striker] = 1
		f.Progress.HP[victim] = 1
		f.Attack[healer] = 0
		f.markCast(e, "Strike", combatStep, 1, f.Members[victim])
		frame := f.frame(false)
		if !frame.Party[victim].ImpactLethal {
			t.Fatal("missing lethal impact")
		}
		for _, member := range frame.Party {
			if member.AutoHealIn != nil {
				t.Fatalf("promised healing during lethal impact on slot %d", victim)
			}
		}
		f.stopCast(e)
		frame = f.frame(false)
		if frame.Party[striker].AutoHealIn == nil && frame.Party[healer].AutoHealIn == nil {
			t.Fatalf("missing heal after interrupt on slot %d", victim)
		}
	}
}

func TestImpactSharedStepRescue(t *testing.T) {
	f, light, heavy := pairedImpacts(t, .09, .09, 10)
	lethal := f.Progress.HP[tank]
	f.fight(combatStep)
	before := f.Progress.HP
	warning := f.frame(false).Party[tank]
	f.fight(combatStep)
	if warning.ImpactDamage != lethal || before[tank] <= lethal || before[striker] != 1 || f.Progress.HP[tank] != before[tank]-lethal {
		t.Fatalf("expected a rescue before %d damage (%d then %d), warned %d, health after heal %v after impact %v", lethal, light, heavy, warning.ImpactDamage, before, f.Progress.HP)
	}
}

func TestImpactGuardedChain(t *testing.T) {
	f, first := profileParty(t)
	second := &f.Foes[1]
	second.Chasing = true
	second.point = first.point
	f.Shield = 2
	f.Target = first.ID
	total := 0
	for i, e := range []*foeState{first, second} {
		f.markCast(e, f.combatSpec(e.fieldEnemy).Cast, .02*float64(i+1), 1, f.anchor())
		total += f.incomingDamage(e, tank, f.announcedPower(e), true, true)
	}
	for _, delay := range []float64{.04, .5} {
		second.Remaining = delay
		for _, hp := range []int{total, total + 1} {
			f.Progress.HP[tank] = hp
			frame := f.frame(false)
			m := frame.Party[tank]
			exposed := frame.Enemies[0].ExposedSlots&(1<<tank) != 0
			if !m.ImpactGuarded || exposed != (hp == total) || exposed != (m.ImpactLethal || m.ChainLethal) {
				t.Fatalf("guard warning at %.2fs with %d HP: exposed=%t, lethal=%t, chain=%t", delay, hp, exposed, m.ImpactLethal, m.ChainLethal)
			}
		}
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
	if m := f.frame(false).Party[tank]; m.ImpactTotal != total || m.ChainLethal || f.Cooldowns[key] != 2 {
		t.Fatal("staggered forecast counted protection twice", m.ImpactTotal, total)
	}
	first.Remaining, second.Remaining = .04, .02
	earlier := damage(first) + f.intercedeDamage(damage(second))
	if m := f.frame(false).Party[tank]; m.ImpactDamage != earlier || m.ImpactTotal != 0 || m.Impact != .02 || f.Cooldowns[key] != 2 {
		t.Fatal("shield should absorb the earlier impact on a shared step", m.ImpactDamage, earlier)
	}
	first.Remaining, second.Remaining = 1, 1+2*combatStep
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

func TestRescueAfterCinderSkin(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(5020)
	for _, local := range []int{0, 1, 2, 6} {
		for range f.rules.Mastery.Trees.Ranks[local] {
			trainNode(t, f, "rook", talentIndex(0, local))
		}
	}
	f.rest(&f.Progress)
	first := positionParty(f, point{X: 3})
	f.Members[striker] = point{X: 2}
	f.Members[healer] = point{X: -3}
	f.markCast(first, "Sweep", .5, 1, f.Members[striker])
	second := *first
	second.ID = "second"
	f.markCast(&second, "Burst", .8, 1, f.Members[tank])
	half := (f.member(f.Progress, striker).MaxHP + 1) / 2
	for first.Level < 100 && f.incomingDamage(first, striker, f.announcedPower(first), true, false) < half {
		first.Level++
	}
	damage := f.incomingDamage(first, striker, f.announcedPower(first), true, false)
	level := f.heroLevel(f.Lineup[healer])
	heal := f.baseHealing(healer, basicHealAmount(level))
	f.Progress.HP[tank] = f.incomingDamage(&second, tank, f.announcedPower(&second), true, false)
	f.Foes = append(f.Foes, second)
	first = &f.Foes[0]
	for _, margin := range []int{0, 1} {
		hp := damage - heal + margin
		f.Progress.HP[striker] = hp
		if hp >= half || f.incomingDamage(first, striker, f.announcedPower(first), true, false) >= damage {
			t.Fatal("expected Cinder skin before healing")
		}
		want := tank
		if margin == 1 {
			want = striker
		}
		before := partyFractions(f)
		if got := f.basicHealPatient(healer, level, 100); got != want || before != partyFractions(f) {
			t.Errorf("margin %d, expected rescue %d, got %d", margin, want, got)
		}
		f.heal(healer, striker, basicHealAmount(level))
		f.applyHit(first, striker, f.announcedPower(first), true, first.Cast, 0)
		if f.Progress.HP[striker] != margin {
			t.Fatalf("expected %d HP after healing and impact, got %d", margin, f.Progress.HP[striker])
		}
	}
}

func TestIntercedeAfterSafeHaven(t *testing.T) {
	f := mixedParty(t)
	f.awardXP(5020)
	for range f.rules.Mastery.Trees.Ranks[2] {
		trainNode(t, f, "alden", talentIndex(0, 2))
	}
	f.rest(&f.Progress)
	first := positionParty(f, point{X: 3})
	f.Members[healer] = point{X: 2}
	f.Members[striker] = point{X: -3}
	first.Level = 4
	f.markCast(first, "Sweep", .5, 1, f.Members[healer])
	second := *first
	second.ID = "second"
	f.markCast(&second, "Burst", .8, 1, f.Members[healer])
	half := (f.member(f.Progress, healer).MaxHP + 1) / 2
	for second.Level < 100 && f.incomingDamage(&second, healer, f.announcedPower(&second), true, false) < half {
		second.Level++
	}
	opening := f.incomingDamage(first, healer, f.announcedPower(first), true, false)
	closing := f.incomingDamage(&second, healer, f.announcedPower(&second), true, false)
	level := f.heroLevel(f.Lineup[healer])
	gain := f.baseHealing(healer, f.mendAmounts(healer, level, true, true)[healer])
	f.Foes = append(f.Foes, second)
	for _, margin := range []int{1, 0} {
		hp := f.intercedeDamage(opening) + closing + margin
		if hp-opening >= half || hp-f.intercedeDamage(opening) < half {
			t.Fatal("first hit must trigger Safe haven only without Intercede")
		}
		f.Progress.HP[tank], f.Progress.HP[healer] = 1, hp-gain
		f.castMend(level, true)
		if got := f.Cooldowns["intercede:alden"] > 0; got != (margin == 1) {
			t.Errorf("margin %d, protected healer %t", margin, got)
		}
		f.clearIntercede()
		f.Cooldowns["intercede:alden"] = f.veilDuration(healer)
		for _, e := range f.Foes {
			f.applyHit(&e, healer, f.announcedPower(&e), true, e.Cast, 0)
		}
		if f.Progress.HP[healer] != margin {
			t.Fatalf("expected %d HP after both hits, got %d", margin, f.Progress.HP[healer])
		}
	}
}

func TestGuardedClosingHit(t *testing.T) {
	for _, margin := range []int{0, 1} {
		f, first := profileParty(t)
		second := &f.Foes[1]
		second.point, second.Chasing = first.point, true
		f.world.Patrols[1].point = second.point
		f.Target = second.ID
		f.Shield = 2
		for j := range f.Progress.Size {
			f.Mana[j] = 0
		}
		f.Members[striker].X += 5
		f.Members[healer].X += 5
		f.markCast(first, "Sweep", .04, 1, f.anchor())
		f.markCast(second, "Strike", .09, 1, f.anchor())
		opening, closing := f.impactLoss(tank, .04), f.impactLoss(tank, .09)
		if opening <= 0 || closing <= 0 {
			t.Fatal("both hits must land", opening, closing)
		}
		f.Progress.HP[tank] = opening
		if f.lethalImpact(tank, .09) {
			t.Fatal("warned about a hit after the tank fell")
		}
		f.Progress.HP[tank] = opening + closing + margin
		frame := f.frame(false)
		member, target := frame.Party[tank], frame.Enemies[1]
		lethal := margin == 0
		if !member.ImpactGuarded || member.ImpactLethal || member.ChainLethal != lethal || (target.ExposedSlots == 1<<tank) != lethal || f.lethalImpact(tank, .09) != lethal {
			t.Fatalf("opening %d closing %d margin %d, chain lethal %t, selected warning %b", opening, closing, margin, member.ChainLethal, target.ExposedSlots)
		}
		f.fight(combatStep)
		if f.Progress.HP[tank] != closing+margin {
			t.Fatal("unexpected first hit", f.Progress.HP)
		}
		f.fight(combatStep)
		if f.Progress.HP[tank] != margin {
			t.Fatal("unexpected second hit", f.Progress.HP)
		}
	}
}

func TestTempestImpactAfterCompanionFalls(t *testing.T) {
	for _, delay := range []float64{.04, .09} {
		f := marchingTrio(t)
		f.awardXP(5020)
		trainNode(t, f, "alden", 1)
		f, first := startProfileFight(t, f)
		f.Tempest = true
		second := &f.Foes[1]
		second.point, second.Chasing = first.point, true
		f.world.Patrols[1].point = second.point
		for j := range f.Progress.Size {
			f.Mana[j] = 0
		}
		f.Progress.HP[striker] = 1
		f.Members[healer] = f.anchor().add(point{X: -2})
		f.markCast(first, f.combatSpec(first.fieldEnemy).Cast, .02, 1, f.anchor())
		f.markCast(second, f.combatSpec(second.fieldEnemy).Cast, delay, 1, f.anchor())
		hp := f.incomingDamage(first, tank, f.announcedPower(first), true, false) + f.incomingDamage(second, tank, f.announcedPower(second), true, false) - 2
		if hp > f.member(f.Progress, tank).MaxHP || !f.tempestActive() || f.talent(tank, "heavy") == 0 {
			t.Fatal("expected a trained tank able to survive both blasts", hp)
		}
		f.Progress.HP[tank] = hp
		before := partyFractions(f)
		warning := f.frame(false).Party[tank]
		survives := f.survivesWarnings(tank, nil)
		losses := f.nextImpactLosses(0, nil)
		closing := f.impactLoss(tank, delay)
		if before != partyFractions(f) {
			t.Fatal("warning spent damage reduction")
		}
		f.fight(combatStep)
		if f.Progress.HP[striker] != 0 || f.Progress.HP[tank] <= 0 {
			t.Fatal("expected only the striker to fall", f.Progress.HP)
		}
		if delay > combatStep {
			if warning.ImpactDamage != hp-f.Progress.HP[tank] {
				t.Fatal("incorrect opening hit", warning.ImpactDamage, hp-f.Progress.HP[tank])
			}
			if closing != warning.ImpactTotal-warning.ImpactDamage {
				t.Errorf("closing hit %d, expected %d", closing, warning.ImpactTotal-warning.ImpactDamage)
			}
			f.fight(combatStep)
		}
		lost := hp - f.Progress.HP[tank]
		if lost >= hp || max(warning.ImpactDamage, warning.ImpactTotal) != lost || warning.ImpactLethal || warning.ChainLethal || !survives || losses != 1 {
			t.Errorf("second hit at %.2fs, warned %d/%d, survived forecast %t, predicted downs %d, actual loss %d from %d HP", delay, warning.ImpactDamage, warning.ImpactTotal, survives, losses, lost, hp)
		}
	}
}

func TestDodgeExitStaggeredCircles(t *testing.T) {
	f := mixedParty(t)
	e := positionParty(f, point{X: 3})
	at := f.anchor()
	speed := f.moveSpeed(f.Leader)
	first := combatStep + 2/speed
	last := combatStep + 3/speed
	f.markCast(e, "Sluice dive", first, 1.65, at)
	second := *e
	second.ID = "second"
	f.markCast(&second, "Sluice burst", last, 2.3, at)
	f.Foes = append(f.Foes, second)
	for range 2 {
		m := f.frame(false).Party[f.Leader]
		if m.DodgeExit == nil || m.ImpactTotal <= m.ImpactDamage || m.Impact != first {
			t.Fatal("missing path past staggered impacts", m.DodgeExit, m.ImpactDamage, m.ImpactTotal, m.Impact)
		}
		for _, foe := range f.Foes {
			position := at.toward(*m.DodgeExit, speed*(foe.Remaining-combatStep))
			if position.dist(at) <= foe.Radius {
				t.Fatal("still in danger at impact", foe.Cast, position)
			}
		}
		f.Foes[0], f.Foes[1] = f.Foes[1], f.Foes[0]
	}
	f.Foes[1].Remaining = first
	if f.dodgeExit(first) != nil {
		t.Fatal("the outer circle lands too early")
	}
	f.Foes[1].Remaining = last
	f.Foes[0].Remaining = combatStep + 1/speed
	if f.dodgeExit(f.Foes[0].Remaining) != nil {
		t.Fatal("a late outer circle cannot extend the inner deadline")
	}
}

func TestImpactCurseChain(t *testing.T) {
	for _, mode := range []string{"applied", "expires", "guarded"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.awardXP(f.rules.Levels[9])
			f.rest(&f.Progress)
			f.Attack[tank] = 10
			f.Foes = f.Foes[:2]
			key := "curse:" + f.Lineup[tank]
			if mode == "expires" {
				f.Cooldowns[key] = combatStep
			}
			if mode == "guarded" {
				f.Shield = combatStep * 2
			}
			for i := range f.Foes {
				e := &f.Foes[i]
				e.point, e.Chasing, e.Level = f.anchor(), true, 4
				f.world.Patrols[i].point = e.point
				if i == 0 {
					e.Kind = "goblin"
					if mode == "expires" {
						e.Level = 3
					}
				}
				f.markCast(e, "Sweep", float64(i+1)*combatStep, 1, f.anchor())
			}
			hp, curse := f.Progress.HP[tank], f.Cooldowns[key]
			warning := f.frame(false).Party[tank]
			if f.Cooldowns[key] != curse || warning.ImpactTotal <= warning.ImpactDamage || warning.ImpactDamage <= 0 {
				t.Fatal("invalid warning or live state mutation", warning.ImpactDamage, warning.ImpactTotal)
			}
			f.fight(combatStep)
			if loss := hp - f.Progress.HP[tank]; loss != warning.ImpactDamage || (f.Cooldowns[key] > 0) != (mode == "applied") {
				t.Fatal("opening strike", warning.ImpactDamage, loss, f.Cooldowns[key])
			}
			f.fight(combatStep)
			if loss := hp - f.Progress.HP[tank]; loss != warning.ImpactTotal {
				t.Fatal("follow-up strike", warning.ImpactTotal, loss)
			}
		})
	}
}

func TestDodgeExitWhiteHowl(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("camp").point)
	f.changeClass("alden:oath")
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	i, e := f.liveFoe(f.secondToll.freight.Guardian)
	at := f.currentPatrol(i).add(point{X: 1})
	f.warp(at)
	e.point = at.add(point{X: 7})
	e.Chasing = true
	f.Target = e.ID
	phase := f.combatSpec(e.fieldEnemy).Phases[1]
	e.HP = e.MaxHP / 3
	f.markLevy(e, phase, f.Leader)
	reach := f.attackReach(f.Leader)
	if !f.bossEngaged() || reach < e.dist(at) || e.dist(at)+e.Radius <= pursuitRange {
		t.Fatal("expected a Whiteout near the pursuit limit", reach, e.dist(at), e.Radius)
	}
	hint := f.frame(false).Party[f.Leader].DodgeExit
	if hint == nil || hint.dist(at) <= e.Radius || e.dist(*hint) > reach || !f.travelMesh().clear(at, *hint) {
		t.Fatal("Whiteout hint would lose the target", hint)
	}
	pulse(f, fieldCommand{Go: true, point: *hint})
	waitFor(t, f, func() bool { return e.Remaining <= 0 })
	if !e.Chasing || e.Returning || f.anchor().dist(at) <= phase.Radius {
		t.Fatal("dodge lost the encounter", f.anchor(), e.point, e.HP)
	}
	for range 55 {
		pulse(f, fieldCommand{DX: -1})
		if e.Returning {
			break
		}
	}
	if !e.Returning || e.Chasing || e.HP != e.MaxHP || e.Phase != 1 {
		t.Fatal("voluntary retreat did not reset White Howl", e.point, e.HP)
	}
	waitFor(t, f, func() bool { return !e.Returning })
	pulse(f, fieldCommand{Action: "engage:" + e.ID})
	waitFor(t, f, func() bool { return e.Chasing })
	if e.Phase != 1 || f.Target != e.ID {
		t.Fatal("failed to retry the encounter", e.Phase, f.Target)
	}
}

func TestWhiteHowlCloseRange(t *testing.T) {
	for home, class := range map[string]string{"mira": "cleave", "vara": "frost"} {
		t.Run(class, func(t *testing.T) {
			f := freshFounderPilot(t, fieldShared, home, class).f
			f.endSolo()
			if f.Progress.Size != 1 || f.Lineup[0] != home {
				t.Fatal("lost the solo founder", f.Lineup)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.freight
			i, e := f.liveFoe(d.Guardian)
			at := f.currentPatrol(i).add(point{X: 1})
			f.warp(at)
			e.point = at.add(point{X: 1.5})
			e.Chasing = true
			f.Target = e.ID
			hint := f.frame(false).Enemies[i].DrillHint
			if (hint != "") != (class == "cleave") || f.attackReach(0) > 3 {
				t.Fatal("incorrect guard advice", hint, f.attackReach(0), f.Company[0].Role)
			}
			f.Cooldowns["guard"] = 4
			if f.frame(false).Enemies[i].DrillHint != "" {
				t.Fatal("suggested unavailable guard")
			}
			phase := f.combatSpec(e.fieldEnemy).Phases[0]
			f.markLevy(e, phase, 0)
			v := f.frame(false)
			tip := v.Party[0].DodgeExit
			if tip == nil || at.dist(*tip) <= e.Radius || e.dist(*tip) > f.attackReach(0) || !v.Enemies[i].FlankExit || v.Enemies[i].CastWarning != d.Flank {
				t.Fatal("missed a clear melee exit", tip, v.Enemies[i].CastWarning)
			}
			e.Remaining = combatStep
			v = f.frame(false)
			if v.Enemies[i].FlankExit || v.Party[0].DodgeExit != nil || v.Enemies[i].CastWarning != phase.Levy.Warning {
				t.Fatal("unreachable flank")
			}
		})
	}
}
