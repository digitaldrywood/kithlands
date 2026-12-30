package main

import "testing"

// An add can join after approval and before a chained strike lands. The
// paid primary hit survives the handoff. A bounce is a fresh targeting choice.
func TestProfileChainLateArrival(t *testing.T) {
	for _, scenario := range []string{"unclaimed", "claimed", "tank-down", "manual", "risk", "handoff", "safe-alternative", "late-alternative", "lost-alternative", "over-cap"} {
		t.Run(scenario, func(t *testing.T) {
			f := marchingTrio(t)
			f.unlock("kest")
			f.swap("kest")
			f.awardXP(300)
			f.rest(&f.Progress)
			if f.hero(f.Lineup[striker]).Trait != "chain" || !f.signatures() {
				t.Fatal(f.Lineup)
			}
			e, add := &f.Foes[0], &f.Foes[1]
			f.warp(e.point)
			f.Target = e.ID
			e.HP, e.MaxHP, e.Chasing, e.Threat[tank] = 900, 900, true, 250
			add.point = e.point
			add.HP, add.MaxHP, add.Chasing = 400, 400, false
			third := &f.Foes[2]
			third.point, third.HP, third.MaxHP = e.point, 500, 500
			third.Threat[tank] = 250
			third.Chasing = scenario == "safe-alternative" || scenario == "lost-alternative" || scenario == "over-cap"
			add.Chasing = third.Chasing
			if scenario == "over-cap" {
				add.Threat[tank], add.Threat[striker] = 100, 100
			}
			p := f.profilePair(striker).Normal
			p.Target = "focus"
			p.Cooldowns = "ready"
			p.Avoid = scenario != "risk"
			setProfile(t, f, striker, "normal", p)
			if scenario == "manual" {
				f.cast("spark")
				f.handoff(healer)
			} else {
				f.assist(.1, e)
			}
			if f.Support[striker].ID != "spark" {
				t.Fatal("no paid channel", f.Support[striker], f.decisions)
			}
			paid := f.Mana[striker]
			add.Chasing = true
			switch scenario {
			case "late-alternative":
				third.Chasing = true
			case "lost-alternative":
				third.Threat[tank] = 0
			case "claimed":
				add.Threat[tank] = 200
			case "tank-down":
				f.Progress.HP[tank] = 0
				f.Leader = healer
			case "handoff":
				f.handoff(striker)
				f.Cooldowns["slash"] = 5 // isolate the chain from the outgoing tank’s automatic sweep
			}
			f.assist(2, e)
			if e.HP >= 900 || f.Mana[striker] != paid || f.Support[striker].ID != "" {
				t.Fatal("lost or double-charged primary", e.HP, f.Mana[striker])
			}
			wantThird := scenario == "safe-alternative" || scenario == "late-alternative" || scenario == "over-cap"
			if wantThird && (f.decisions[striker] == "Waiting for tank" || f.decisions[striker] == "Holding for threat") {
				t.Fatal("stale threat warning", f.decisions)
			}
			if (third.HP < 500) != wantThird || f.Target != e.ID {
				t.Fatalf("alternative hp=%d focus=%s decisions=%v", third.HP, f.Target, f.decisions)
			}
			want := scenario == "claimed" || scenario == "manual" || scenario == "risk"
			if (add.HP < 400) != want {
				t.Fatalf("late bounce hp=%d threat=%v", add.HP, add.Threat)
			}
		})
	}
}

func TestProfileMendAlreadyPaid(t *testing.T) {
	for _, scenario := range []string{"companion", "takeover", "handoff", "other-owner"} {
		t.Run(scenario, func(t *testing.T) {
			f, e := profileParty(t)
			p := f.profilePair(healer).Normal
			setProfile(t, f, healer, "normal", p)
			f.Attack[healer] = 0
			f.Progress.HP[tank] = 4
			if scenario == "other-owner" {
				f.Cooldowns["mend"] = 5
				f.cast("spark")
			} else {
				f.cast("mend")
			}
			if f.Casting.Remaining <= 0 {
				t.Fatal("missing cast")
			}
			switch scenario {
			case "takeover":
				f.handoff(healer)
			case "handoff":
				f.handoff(striker)
			}
			paid := f.Mana[healer]
			f.fight(.1)
			if scenario == "other-owner" {
				if f.Progress.HP[tank] <= 4 {
					t.Fatal("blocked independent basic heal")
				}
				return
			}
			if f.Progress.HP[tank] != 4 || f.Mana[healer] < paid {
				t.Fatal("issued another heal during Mend", f.Progress.HP, f.Mana)
			}
			for range 13 {
				f.fight(.1)
			}
			if f.Progress.HP[tank] <= 4 || e.HP <= 0 {
				t.Fatal("lost cast")
			}
		})
	}
}
func TestProfileRecoveryBetweenPulls(t *testing.T) {
	f, _ := profileParty(t)
	f.Foes, f.Target = nil, ""
	p := f.profilePair(healer).Normal
	p.Heal, p.Mana, p.Cooldowns = 75, 40, "hold"
	setProfile(t, f, healer, "normal", p)
	cutoff := f.member(f.Progress, tank).MaxHP * p.Heal / 100
	check := func(hp, mp int, want bool) {
		t.Helper()
		f.Attack[healer] = 0
		f.Progress.HP[tank] = hp
		f.Mana[healer] = float64(mp)
		f.fight(.05)
		if (f.Progress.HP[tank] > hp) != want || (f.Mana[healer] < float64(mp)) != want {
			t.Fatalf("leader %d expected heal=%t, HP %d→%d mana %d→%.1f", f.Leader, want, hp, f.Progress.HP[tank], mp, f.Mana[healer])
		}
	}
	check(cutoff+1, 100, false)
	check(cutoff, p.Mana+basicHealMana-1, false)
	if f.decision(healer) != "Saving mana" {
		t.Fatal(f.decision(healer))
	}
	check(cutoff, p.Mana+basicHealMana, true)
	f.handoff(healer)
	check(cutoff+1, 100, false)
	check(cutoff, p.Mana, false)
	f.handoff(tank)
	check(cutoff, p.Mana, false)
	p.Heal = 0
	setProfile(t, f, healer, "normal", p)
	check(4, 100, false)
	f.command(fieldOrder{Mode: "switch", Hero: f.Lineup[healer], Switch: "preset"})
	check(cutoff+1, p.Mana, true)
}

func TestProfileCombatReserveAndManualMend(t *testing.T) {
	f, _ := profileParty(t)
	p := f.profilePair(healer).Normal
	p.Mana, p.Heal, p.Cooldowns = 100, 60, "hold"
	setProfile(t, f, healer, "normal", p)
	f.Attack[healer] = 0
	f.Progress.HP[tank] = 4
	f.fight(.1)
	if f.Progress.HP[tank] <= 4 || f.Mana[healer] >= 100 {
		t.Fatal("reserved mana blocked combat heal")
	}
	f.Foes, f.Target = nil, ""
	p.Heal = 0
	setProfile(t, f, healer, "normal", p)
	f.handoff(healer)
	f.Progress.HP[tank] = 4
	before := f.Mana[healer]
	f.cast("mend")
	if f.Casting.Remaining <= 0 || f.Mana[healer] >= before {
		t.Fatal("manual Mend blocked", f.Progress.Message, f.Casting)
	}
	f.handoff(tank)
	for range 15 {
		f.fight(.1)
	}
	if f.Progress.HP[tank] <= 4 {
		t.Fatal("handoff cancelled paid Mend")
	}
}

func TestProfileHealingWhileOutOfReach(t *testing.T) {
	f, e := profileParty(t)
	p := f.profilePair(healer).Normal
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	f.Members[healer] = e.add(point{8, 0})
	f.Attack[healer] = 0
	f.Progress.HP[tank]--
	for range 3 {
		// Repeat chip damage on successive basic-heal opportunities.
		before := f.Progress.HP[tank]
		for range 33 {
			f.fight(.1)
			if f.Progress.HP[tank] != before || f.Mana[healer] != 100 {
				t.Fatal("out-of-range offense bypassed healing threshold", f.Progress.HP, f.Mana)
			}
		}
		f.Progress.HP[tank]--
	}
	f.Progress.HP[tank] = 4
	f.Cooldowns["mend"] = 6
	f.fight(.1)
	if f.Progress.HP[tank] <= 4 {
		t.Fatal("held emergency basic heal")
	}
}

func TestProfileBossReserve(t *testing.T) {
	f, e := profileParty(t)
	p := f.profilePair(striker).Boss
	p.Mana, p.Cooldowns = 40, "boss"
	setProfile(t, f, striker, "boss", p)
	f.command(fieldOrder{Mode: "switch", Hero: f.Lineup[striker], Switch: "boss"})
	e.Threat[tank] = 250
	f.assist(.1, e)
	if f.Cooldowns["spark"] > 0 {
		t.Fatal("pin bypassed encounter requirement")
	}
	f.Hunting = map[string]int{e.ID: 1}
	skill := f.ability(f.tacticSkill("spark"))
	f.Mana[striker] = float64(p.Mana+skill.Cost) - .1
	f.assist(.1, e)
	if f.Cooldowns["spark"] > 0 || f.Support[striker].Remaining > 0 {
		t.Fatal("spent reserve")
	}
	f.Mana[striker] = float64(p.Mana + skill.Cost)
	f.assist(.1, e)
	if f.Support[striker].Remaining <= 0 || f.Mana[striker] != float64(p.Mana) {
		t.Fatal("expected exact-cost channel", f.Support, f.Mana)
	}
	f.assist(2, e)
	if f.allowBasic(striker, e, p) {
		t.Fatal("ranged basic spent reserved mana")
	}
	// The reserve protects offensive spending. An emergency heal may use it.
	h := f.profilePair(healer).Boss
	h.Mana = 90
	setProfile(t, f, healer, "boss", h)
	f.Mana[healer] = float64(f.ability(f.tacticSkill("mend")).Cost)
	f.Progress.HP[tank] = 1
	f.assist(.1, e)
	if f.Support[healer].ID != "mend" || f.Mana[healer] != 0 {
		t.Fatal("reserve blocked life-saving cast")
	}
}

func TestProfileProtectExposedHealer(t *testing.T) {
	for _, scenario := range []string{"duo", "tank down", "idle selection"} {
		t.Run(scenario, func(t *testing.T) {
			f, e := profileParty(t)
			if scenario == "duo" {
				f, e = pairFight(t, "Surge")
				f.rest(&f.Progress)
			} else {
				f.Progress.HP[tank] = 0
				e.Threat[tank] = 900
			}
			f.Leader = f.roleIndex(healer)
			i := f.roleIndex(striker)
			e.Threat[f.Leader] = 1
			if scenario == "idle selection" {
				idle := &f.Foes[1]
				idle.point = e.add(point{X: 12})
				f.Target = idle.ID
				f.Attack[f.Leader] = 1
			}
			if f.frontliner() >= 0 || f.leadingThreat(e, false) != f.Leader {
				t.Fatal("expected exposed healer")
			}
			p := f.profilePair(i).Normal
			p.Damage, p.Avoid = false, true
			if f.allowBasic(i, e, p) {
				t.Fatal("ignored support only")
			}
			p.Damage = true
			setProfile(t, f, i, "normal", p)
			f.Mana[i] = 100
			f.Attack[i] = 0
			e.HP, e.MaxHP = 900, 900
			f.fight(.1)
			if f.leadingThreat(e, false) != i || !f.allowBasic(i, e, p) {
				t.Fatal("striker left the healer exposed", e.Threat, f.decisions)
			}
			if scenario == "idle selection" && (f.Target != f.Foes[1].ID || f.Foes[1].Chasing) {
				t.Fatal("changed or engaged the idle selection")
			}
			if scenario == "tank down" {
				f.Progress.HP[tank] = 20
				e.Threat[tank] = 0
				if f.allowBasic(i, e, p) {
					t.Fatal("ignored returning tank")
				}
			}
		})
	}
}

func TestProfileTankDownThreat(t *testing.T) {
	f, e := profileParty(t)
	f.Leader = striker
	f.Progress.HP[tank] = 0
	e.Threat[tank] = 900
	p := f.profilePair(healer).Normal
	p.Avoid, p.Damage, p.Threat = true, true, 75
	if f.allowBasic(healer, e, p) {
		t.Fatal("counted dead tank as cover")
	}
	e.Threat[striker] = 200
	if !f.allowBasic(healer, e, p) {
		t.Fatal("ignored surviving ally's threat")
	}
	add := &f.Foes[1]
	add.point = e.point
	add.Chasing = true
	if f.allowBasic(healer, add, p) {
		t.Fatal("used threat from another enemy")
	}
}

func TestCompanionReaction(t *testing.T) {
	for _, mode := range []string{"long", "short", "manual", "clear", "takeover", "approaching"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			p := f.profilePair(tank).Normal
			p.Moves = []string{"interrupt", "guard"}
			setProfile(t, f, tank, "normal", p)
			f.handoff(healer)
			duration := 2.
			if mode == "short" {
				duration = 1
			}
			f.markCast(e, "Bell", duration, 2, e.point)
			if mode == "manual" {
				f.cast("interrupt")
			} else {
				f.assist(combatStep, e)
			}
			if mode == "manual" || mode == "short" {
				if liveBlast(e) || f.Cooldowns["interrupt"] <= 0 {
					t.Fatal("delayed direct or urgent command")
				}
				return
			}
			for range 7 {
				f.fight(combatStep)
			}
			if !liveBlast(e) || f.Shield > 0 || f.Mana[tank] != 100 || f.Cooldowns["interrupt"] > 0 {
				t.Fatal("countered before the warning was visible", e.Remaining, f.Shield, f.Mana, f.Cooldowns)
			}
			switch mode {
			case "clear":
				e.AOEX += 10
			case "takeover":
				f.handoff(tank)
			case "approaching":
				e.Remaining = 1.05
				e.Duration = 1.1
			}
			f.fight(combatStep)
			if mode == "clear" || mode == "takeover" {
				if !liveBlast(e) || f.Cooldowns["interrupt"] > 0 || f.Shield > 0 {
					t.Fatal("spent a counter after conditions changed")
				}
			} else if liveBlast(e) || f.Cooldowns["interrupt"] <= 0 || f.Shield > 0 {
				t.Fatal("missed automatic counter", e.Remaining, f.Cooldowns)
			}
		})
	}
}

func TestProfileInterruptOnHandoff(t *testing.T) {
	f, e := profileParty(t)
	other := &f.Foes[1]
	other.point = e.point
	other.Chasing = true
	other.HP, other.MaxHP = 900, 900
	f.markCast(e, "slow", 2, 2, e.point)
	f.markCast(other, "fast", .7, 2, e.point)
	p := f.profilePair(tank).Normal
	p.Moves = []string{"interrupt"}
	p.Mana, p.Cooldowns = 100, "burst"
	setProfile(t, f, tank, "normal", p)
	f.Progress.HP[tank] = 2
	f.cast("mend")
	f.handoff(healer)
	if f.CastID != "mend" {
		t.Fatal("handoff lost heal")
	}
	f.assist(.1, e)
	paid := f.Mana[tank]
	if other.Remaining != 0 || e.Remaining != 2 || f.Target != e.ID || paid >= 100 || f.Cooldowns["interrupt"] == 0 {
		t.Fatal("did not protect the party during the heal", f.Cooldowns, e, other)
	}
	f.handoff(tank)
	f.handoff(healer)
	f.assist(.1, e)
	if f.Mana[tank] != paid || e.Remaining != 2 || f.Support[healer].ID != "mend" {
		t.Fatal("handoff repeated interrupt or lost channel")
	}
}

func TestInterruptAnnouncedPhase(t *testing.T) {
	f, i := bossWindup(t, "warden_hound", releaseCase{cast: "Briar circle", hp: 100})
	e := &f.Foes[i]
	briar := f.announcedPower(e)
	e.HP = e.MaxHP / 2
	if f.announcedPower(e) != briar {
		t.Fatal("crossing into Wildfire changed an incoming Briar circle")
	}
	e.Cast = "Wildfire"
	if f.announcedPower(e) <= briar {
		t.Fatal("ignored additional Wildfire impact")
	}
}

func TestInterruptIntercedeExpiry(t *testing.T) {
	f := mixedParty(t)
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
	f.warp(point{})
	f.Members[striker] = point{X: 4}
	first, second := &f.Foes[0], &f.Foes[1]
	first.point, second.point = point{X: 1}, point{X: 2}
	first.Chasing, second.Chasing = true, true
	f.markCast(first, "first", .5, 1, f.Members[tank])
	f.markCast(second, "second", 1.8, 1, f.Members[striker])
	hit := f.incomingDamage(second, striker, f.announcedPower(second), true, false)
	if hit <= 1 || hit >= f.Progress.HP[striker] {
		t.Fatal("invalid impact", hit)
	}
	skill := f.ability(f.tacticSkill("interrupt"))
	key := "intercede:" + f.Lineup[striker]
	for _, tc := range []struct {
		hp   int
		ward float64
		want *foeState
	}{
		{hit + 1, 0, first},
		{hit, 0, second},
		{hit, 1, second},
		{hit, 3, first},
		{1, 3, second},
	} {
		f.Progress.HP[striker], f.Cooldowns[key] = tc.hp, tc.ward
		got := f.interruptTarget(tank, first, skill, false)
		if got != tc.want || f.Cooldowns[key] != tc.ward || f.Progress.HP[striker] != tc.hp {
			t.Fatalf("HP %d, Intercede %.1f, chose %s instead of %s or consumed protection", tc.hp, tc.ward, got.ID, tc.want.ID)
		}
	}
}

func TestInterruptStaggeredRescue(t *testing.T) {
	for _, mode := range []string{"fatal pair", "survives", "ward", "ward expired", "manual", "reversed", "outside reach"} {
		t.Run(mode, func(t *testing.T) {
			f, bait := startProfileFight(t, mixedParty(t))
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			f.Members[healer], f.Members[striker] = point{X: 4}, point{X: 7}
			early, late := &f.Foes[1], &f.Foes[2]
			if mode == "reversed" {
				early, late = late, early
			}
			bait.point = point{X: 1}
			f.Target = bait.ID
			f.markCast(bait, "bait", .25, 1, f.Members[tank])
			damage := 0
			for i, e := range []*foeState{early, late} {
				e.point, e.Chasing, e.HP = point{X: float64(i + 2)}, true, 100
				f.markCast(e, "pair", .6+float64(i)*.5, 1, f.Members[healer])
				damage += f.incomingDamage(e, healer, f.announcedPower(e), true, false)
			}
			if damage > f.Progress.HP[healer] {
				t.Fatal("pair exceeds full health", damage)
			}
			f.Progress.HP[healer] = damage
			want := early
			switch mode {
			case "survives":
				f.Progress.HP[healer]++
				want = bait
			case "ward":
				f.Cooldowns["intercede:"+f.Lineup[healer]] = 2
				want = bait
			case "ward expired":
				f.Cooldowns["intercede:"+f.Lineup[healer]] = .4
			case "manual":
				want = bait
			case "outside reach":
				early.X = 14
				late.X = 2
				want = late
			}
			if mode == "manual" {
				f.cast("interrupt")
			} else {
				p := f.profilePair(tank).Normal
				p.Moves = []string{"interrupt"}
				setProfile(t, f, tank, "normal", p)
				f.handoff(healer)
				f.assist(.05, bait)
			}
			if want.Stun <= 0 || f.Target != bait.ID {
				t.Fatalf("wanted %s, focus %s, stunned bait/early/late %v/%v/%v", want.ID, f.Target, bait.Stun, early.Stun, late.Stun)
			}
		})
	}
}

func TestInterruptSimultaneousRescue(t *testing.T) {
	for _, mode := range []string{"larger hit", "two allies", "out of reach", "manual"} {
		t.Run(mode, func(t *testing.T) {
			f, first := profileParty(t)
			second := &f.Foes[1]
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			f.Members[healer] = point{X: 4}
			f.Members[striker] = point{X: 6}
			first.point, second.point, second.Chasing = point{X: 1}, point{X: 2}, true
			f.Target = first.ID
			second.Level = first.Level + 4
			if mode == "out of reach" {
				second.X = 12
			}
			f.markCast(first, "first", .8, 1, f.Members[healer])
			f.markCast(second, "second", .8, 2.5, f.Members[healer])
			light := f.incomingDamage(first, healer, f.announcedPower(first), true, false)
			heavy := f.incomingDamage(second, healer, f.announcedPower(second), true, false)
			if light >= heavy || heavy >= f.Progress.HP[healer] {
				t.Fatal("invalid strike pair", light, heavy)
			}
			f.Progress.HP[healer] = heavy
			if mode == "two allies" {
				f.Progress.HP[healer]++
				f.Progress.HP[striker] = 1
			}
			if mode == "manual" {
				f.cast("interrupt")
			} else {
				p := f.profilePair(tank).Normal
				p.Moves = []string{"interrupt"}
				setProfile(t, f, tank, "normal", p)
				f.handoff(healer)
				f.assist(.05, first)
			}
			if f.Target != first.ID || f.Cooldowns["interrupt"] == 0 {
				t.Fatal("lost focus or failed to interrupt", f.Target, f.Cooldowns, f.Progress.Message)
			}
			if mode == "manual" || mode == "out of reach" {
				if first.Stun <= 0 || second.Remaining <= 0 {
					t.Fatal("overrode manual target or range limit")
				}
				return
			}
			if second.Stun <= 0 || first.Remaining <= 0 {
				t.Fatal("stopped the wrong attack", first.Stun, second.Stun)
			}
			f.applyHit(first, healer, f.announcedPower(first), true, first.Cast, 0)
			if f.Progress.HP[healer] <= 0 || f.Progress.HP[striker] <= 0 {
				t.Fatal("failed to save the party", f.Progress.HP)
			}
		})
	}
}

func TestProfileInterruptCoverage(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		level                        int
		shield                       float64
		mixed, far, manual, stopLate bool
	}{
		{"both exposed", 4, 0, false, false, false, false},
		{"lethal second", 4, 0, false, false, false, true},
		{"lethal through shield", 4, 3, false, false, false, true},
		{"lethal out of range", 4, 0, false, true, false, false},
		{"two lethal", 4, 0, false, false, false, false},
		{"lethal manual", 4, 0, false, false, true, false},
		{"expires between hits", 4, 1, false, false, false, true},
		{"critical tank", 4, 1, false, false, false, false},
		{"both shielded", 4, 3, false, false, false, false},
		{"personal guard", 3, 3, false, false, false, true},
		{"partly protected group", 3, 3, true, false, false, false},
		{"out of reach", 4, 1, false, true, false, false},
		{"manual focus", 4, 1, false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, early := profileParty(t)
			f.Progress.XP = f.rules.Levels[tc.level-1]
			f.rest(&f.Progress)
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			f.Members[tank], f.Members[healer], f.Members[striker] = point{}, point{X: 4}, point{X: 5}
			late := &f.Foes[1]
			early.point, late.point, late.Chasing = point{X: 1}, point{X: 2}, true
			if tc.far {
				late.X = 8
			}
			f.Target = early.ID
			f.Shield = tc.shield
			switch tc.name {
			case "lethal second", "lethal through shield", "lethal out of range", "two lethal", "lethal manual":
				f.Progress.HP[healer] = 1
			}
			if tc.name == "critical tank" || tc.name == "two lethal" {
				f.Progress.HP[tank] = 1
			}
			radius := 1.0
			if tc.mixed {
				radius = 5
			}
			f.markCast(early, "first", .5, radius, f.Members[tank])
			f.markCast(late, "second", 1.8, 1, f.Members[healer])
			if tc.manual {
				f.cast("interrupt")
			} else {
				p := f.profilePair(tank).Normal
				p.Moves = []string{"interrupt"}
				setProfile(t, f, tank, "normal", p)
				f.handoff(healer)
				f.assist(.1, early)
			}
			stopped, live := early, late
			if tc.stopLate {
				stopped, live = late, early
			}
			if stopped.Stun <= 0 || stopped.Remaining > 0 || live.Remaining <= 0 || f.Target != early.ID || f.Cooldowns["interrupt"] == 0 {
				t.Fatalf("wrong counter: first %.1f, second %.1f, focus %s", early.Remaining, late.Remaining, f.Target)
			}
			if tc.stopLate {
				f.world.Patrols[0].point = early.point
				before := f.Progress.HP
				expected := f.incomingDamage(early, tank, f.announcedPower(early), true, f.shieldCoversImpact(early))
				for early.Remaining > 0 {
					f.Shield -= combatStep
					f.advanceFoe(0, combatStep)
				}
				damage := before[tank] - f.Progress.HP[tank]
				if damage <= 0 || damage != expected || f.Progress.HP[tank] == 0 || f.Progress.HP[healer] != before[healer] {
					t.Fatal("expected only a survivable hit on the tank", damage, expected, f.Progress.HP)
				}
			}
		})
	}
}

func TestProfileChainCarry(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		power, damage, limit int
	}{
		{"hold", 6, 34, 33},
		{"release", 10, 37, 37},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.unlock("kest")
			f.unlock("mira")
			f, first := startProfileFight(t, f)
			track := f.Masteries["kest"]
			track.Lessons[f.rules.Mastery.Trees.Classes["chain"].Slot] = 2
			f.Masteries["kest"] = track
			level := f.heroLevel("kest")
			if level != 5 || f.talent(striker, "ambush") != .08 || !f.signatures() {
				t.Fatal("expected level five Fletching")
			}
			f.Equipment = append(f.Equipment, fieldItem{OwnerID: "kest", Slot: "main_hand", Equipped: true, Power: tc.power})
			p := f.profilePair(striker).Normal
			p.Cooldowns = "ready"
			p.Avoid, p.Damage, p.Threat, p.Target = true, true, 70, "focus"
			setProfile(t, f, striker, "normal", p)
			first.Threat[tank] = 200
			add := &f.Foes[1]
			add.point, add.HP, add.MaxHP, add.Chasing = first.point, 400, 400, true
			add.Threat[tank], add.Threat[striker] = 100-tankThreat, float64(70-tc.limit)
			before := partyFractions(f)
			skill := fieldSkill{ID: "spark"}
			for range 2 {
				got := f.safeStrikeTarget(striker, p, skill, first, first)
				if (tc.damage > tc.limit && got != nil) || (tc.damage <= tc.limit && got != first) {
					t.Errorf("approved=%v for %d damage at %d remaining threat", got != nil, tc.damage, tc.limit)
				}
			}
			if before != partyFractions(f) {
				t.Fatal("preview spent talent fractions")
			}
			mana := f.Mana[striker]
			if tc.damage > tc.limit {
				f.assist(.1, first)
				if f.Support[striker].Remaining > 0 || f.Mana[striker] != mana || f.Cooldowns["spark"] > 0 {
					t.Fatal("spent resources on an unsafe bounce")
				}
				third := &f.Foes[2]
				third.point, third.HP, third.MaxHP, third.Chasing = first.point, 400, 400, true
				third.Threat = add.Threat
				if f.safeStrikeTarget(striker, p, skill, first, first) != nil {
					t.Fatal("rejected target changed rounding for the next candidate")
				}
				third.Threat[tank] += 2
				if f.safeStrikeTarget(striker, p, skill, first, first) != first {
					t.Fatal("skipped safe alternate target")
				}
				third.Chasing = false
				add.Threat[tank] += 2
			}
			if f.safeStrikeTarget(striker, p, skill, first, first) != first {
				t.Fatal("did not resume after tank gained threat")
			}
			hold := add.Threat
			f.assist(combatStep, first)
			if f.channeling(striker) || f.Mana[striker] != mana || f.Cooldowns["spark"] > 0 || f.decisions[striker] != "Holding for threat" {
				t.Fatal("a bounce safe now would cross the cap before landing", f.decisions)
			}
			if add.Threat != hold || before != partyFractions(f) {
				t.Fatal("threat forecast changed the target or consumed talent fractions")
			}
			add.Threat[tank] += 8
			f.assist(combatStep, first)
			cast := f.Support[striker]
			if cast.ID != "spark" || cast.Target != first.ID || f.Mana[striker] >= mana {
				t.Fatal("expected one paid shot", cast, f.decisions)
			}
			for remaining := cast.Remaining; remaining > impactTolerance; remaining -= combatStep {
				f.threatTarget(first, combatStep)
				f.threatTarget(add, combatStep)
				f.assist(combatStep, first)
			}
			if percent := f.threatPercent(striker, add, 0); percent > p.Threat {
				t.Fatalf("bounce reached %d%% threat with a %d%% cap", percent, p.Threat)
			}
			if got := add.MaxHP - add.HP; got != tc.damage {
				t.Fatalf("second hit dealt %d, want %d", got, tc.damage)
			}
		})
	}
}
