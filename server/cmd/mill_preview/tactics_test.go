package main

import (
	"path/filepath"
	"testing"
)

func TestTactics(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.HP = 900
	e.MaxHP = 900
	f.Progress.HP[0] = 1
	f.assist(.1, e)
	if f.Cooldowns["mend"] > 0 || f.Cooldowns["spark"] > 0 {
		t.Fatal("defaults should be manual")
	}
	for _, hero := range f.Lineup {
		f.command(fieldOrder{Hero: hero, Mode: "tactics"})
	}
	f.Mana[1] = 40
	f.assist(.1, e)
	if f.Cooldowns["spark"] > 0 || f.Support[healer].Remaining <= 0 || f.Cooldowns["guard"] > 0 {
		t.Fatal("mana reserve, healer, leader", f.Cooldowns, f.Support)
	}
	f.Mana[1] = 100
	f.assist(.1, e)
	if f.Support[striker].Remaining <= 0 || f.tacticCard(striker).Channel == nil {
		t.Fatal("no attack cast")
	}
	// Restart while both spells are in flight, after paying their mana costs.
	file := filepath.Join(t.TempDir(), "inflight.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	resumed, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Support != f.Support {
		t.Fatal("lost pending spell on restart")
	}
	f = resumed
	e = &f.Foes[0]
	// Save reconciliation clamps test enemies to their authored maximum.
	e.HP, e.MaxHP = 900, 900
	before := e.HP
	f.assist(2, e)
	if e.HP >= before || f.Progress.HP[0] <= 1 || f.Target != "" {
		t.Fatal("concurrent actions", e.HP, f.Progress.HP, f.Target)
	}
	f.Leader = 1
	e.Remaining = 1
	f.assist(.1, e)
	if e.Remaining != 0 || f.Cooldowns["interrupt"] <= 0 {
		t.Fatal("did not interrupt", f.Cooldowns)
	}
	f.command(fieldOrder{Hero: "rook", Mode: "tactics"})
	path := filepath.Join(t.TempDir(), "plans.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.tacticCard(striker).Mode != 2 || g.tacticCard(healer).Mode != 1 {
		t.Fatal(g.Doctrine)
	}
}

func TestTacticsFinishHealAfterCombat(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	f.Progress.HP[0] = 1
	f.cyclePlan(healer)
	f.assist(.1, e)
	e.Chasing = false
	f.assist(2, nil)
	if f.Progress.HP[0] <= 1 {
		t.Fatal("lost pending heal when the last enemy fell")
	}
}

func TestSentinelCoversAlly(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(300)
	f.warp(f.Foes[0].point)
	f.Leader = striker
	f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "tactics"})
	focus := &f.Foes[0]
	f.Target = focus.ID
	for k := range 4 {
		e := &f.Foes[k]
		e.HP, e.MaxHP, e.Chasing = 900, 900, true
		e.point = f.Members[tank]
		e.AOEX, e.AOEZ, e.Radius = f.Members[healer].X, f.Members[healer].Z, 1
		e.Remaining = 1 / float64(k+1)
	}
	f.Foes[2].X += 12
	f.Foes[3].AOEX += 20
	f.assist(.1, focus)
	if f.Foes[1].Remaining != 0 || f.Foes[1].Stun <= 0 || focus.Remaining == 0 || f.Target != focus.ID {
		t.Fatalf("missed second caster or changed target: %v %v %v", f.Foes[1].Remaining, f.Target, f.Cooldowns)
	}
	if f.Foes[2].Remaining == 0 || f.Foes[3].Remaining == 0 {
		t.Fatal("interrupted a distant or harmless attack")
	}
	f.assist(.1, focus)
	if focus.Remaining == 0 {
		t.Fatal("ignored interrupt cooldown")
	}
}

func TestBasicHealHasteExpiry(t *testing.T) {
	f, _ := profileParty(t)
	f.Haste = 4 * combatStep
	f.Attack[healer] = .31
	if f.basicReadyBeforeImpact(healer, 0, 5*combatStep) {
		t.Fatal("expected only three boosted ticks")
	}
	for range 4 {
		f.fight(combatStep)
	}
	if f.Haste != 0 || f.Attack[healer] <= 0 {
		t.Fatalf("expiry left %g haste and %g recovery", f.Haste, f.Attack[healer])
	}
}

func TestBasicHealRecoveryWindow(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		recovery, haste, warning float64
		rescue                   bool
	}{
		{"ready this tick", .04, 0, .6, true},
		{"ready before impact", .31, 0, .6, true},
		{"haste lasts", .73, 1, .6, true},
		{"haste expires", .73, .1, .6, false},
		{"hasted on impact", .61, 1, .4, false},
		{"hasted before impact", .55, 1, .4, true},
		{"same tick as impact", .44, 0, .45, false},
		{"one tick before impact", .39, 0, .45, true},
		{"ready after impact", .8, 0, .6, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := aidBehindWall(t)
			e := &f.Foes[0]
			f.Members[tank] = point{X: 2, Z: -2}
			f.world.Patrols[0].point = e.point
			e.Level = 3
			f.markCast(e, "Strike", tc.warning, 1, f.Members[striker])
			f.Progress.HP[striker] = f.incomingDamage(e, striker, f.announcedPower(e), true, false)
			p := f.profilePair(healer).Normal
			p.Heal = 80
			setProfile(t, f, healer, "normal", p)
			f.Attack[healer], f.Haste = tc.recovery, tc.haste
			f.fight(combatStep)
			if !tc.rescue {
				if f.Support[healer].ID != "mend" {
					t.Fatal("delayed Mend for an impossible rescue")
				}
				return
			}
			for range 12 {
				f.fight(combatStep)
			}
			if e.Remaining > 0 || f.Progress.HP[striker] <= 0 {
				t.Fatal("missed rescue before impact", f.Support[healer], f.Attack)
			}
		})
	}
}

func TestBasicHealAfterWound(t *testing.T) {
	for _, wound := range []float64{.24, .26} {
		f := aidBehindWall(t)
		e := &f.Foes[0]
		f.Members[tank] = point{X: 2, Z: -2}
		f.world.Patrols[0].point = e.point
		e.Level = 6
		f.markCast(e, "Strike", .6, 1, f.Members[striker])
		hit := f.incomingDamage(e, striker, f.announcedPower(e), true, false)
		heal := f.baseHealing(healer, basicHealAmount(f.heroLevel(f.Lineup[healer])))
		hp := hit - heal + 1
		if hp <= 0 || heal <= 0 || hit >= f.member(f.Progress, striker).MaxHP {
			t.Fatal("expected a survivable hit after healing", hit, heal, hp)
		}
		f.Progress.HP[striker] = hp
		p := f.profilePair(healer).Normal
		p.Heal = 80
		setProfile(t, f, healer, "normal", p)
		f.Cooldowns["wound:"+f.Lineup[striker]] = wound
		f.Attack[healer] = .24
		preview := f.frame(false)
		if (preview.Party[striker].AutoHealIn != nil) != (wound < .25) {
			t.Fatalf("incorrect rescue preview with wound lasting %.2fs", wound)
		}
		f.fight(combatStep)
		if wound > .25 {
			if f.Support[healer].ID != "mend" {
				t.Fatal("expected Mend when the wound lasts through the basic heal")
			}
			continue
		}
		if f.Support[healer].ID != "" {
			t.Fatal("started a slow cast despite a timely basic heal", f.Support[healer])
		}
		for range 11 {
			f.fight(combatStep)
		}
		if e.Remaining > 0 || f.Progress.HP[striker] != 1 {
			t.Fatal("missed the recovery window", f.Progress.HP, e.Remaining)
		}
	}
}

func TestBasicHealRescue(t *testing.T) {
	for _, mode := range []string{"lethal", "late mend", "timely mend", "safe", "blocked", "miss", "threshold", "too strong", "direct"} {
		t.Run(mode, func(t *testing.T) {
			f := aidBehindWall(t)
			e := &f.Foes[0]
			f.Members[tank] = point{X: 2, Z: -2}
			f.world.Patrols[0].point = e.point
			e.Level = 3
			if mode == "blocked" {
				f.Members[striker] = point{X: -2}
			}
			f.markCast(e, "Strike", .6, 1, f.Members[striker])
			hit := f.incomingDamage(e, striker, f.announcedPower(e), true, false)
			f.Progress.HP[striker] = hit
			p := f.profilePair(healer).Normal
			p.Heal = 80
			switch mode {
			case "safe":
				f.Progress.HP[striker]++
			case "miss":
				f.Members[striker].Z -= 3
			case "threshold":
				p.Heal = 100*hit/f.member(f.Progress, striker).MaxHP - 1
			case "too strong":
				e.Level = 50
			case "direct":
				f.Leader = healer
			}
			setProfile(t, f, healer, "normal", p)
			f.Attack[healer] = 0
			if mode == "timely mend" {
				e.Remaining = 2
			} else if mode != "late mend" {
				f.Cooldowns["mend"] = 5
				f.Cooldowns["recovery:"+f.Lineup[healer]] = 5
			}
			before := f.Progress.HP
			if mode == "lethal" && !f.frame(false).Party[striker].ImpactLethal {
				t.Fatal("missing lethal warning")
			}
			f.fight(.1)
			if mode == "timely mend" {
				if f.Support[healer].ID != "mend" || f.Support[healer].Remaining >= e.Remaining || f.Attack[healer] != 0 {
					t.Fatal("expected timely Mend", f.Support[healer])
				}
				return
			}
			if mode == "lethal" && f.frame(false).Party[striker].ImpactLethal {
				t.Fatal("warning persisted after rescue")
			}
			if f.Mana[healer] != 93 || f.Attack[healer] <= 0 {
				t.Fatal("expected a single basic heal", f.Mana, f.Attack)
			}
			if mode == "lethal" || mode == "late mend" {
				if f.Progress.HP[striker] <= hit || f.Progress.HP[tank] != before[tank] {
					t.Fatal("missed instant rescue", before, f.Progress.HP)
				}
				healed := f.Progress.HP[striker]
				f.advanceFoe(0, e.Remaining)
				if f.Progress.HP[striker] != healed-hit {
					t.Fatal("unexpected impact", healed, hit, f.Progress.HP)
				}
			} else if f.Progress.HP[tank] <= before[tank] || f.Progress.HP[striker] != before[striker] {
				t.Fatal("unexpected patient", before, f.Progress.HP)
			}
		})
	}
}

func TestTacticsMendAfterKill(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = f.Foes[:2]
	focus := &f.Foes[0]
	focus.Chasing, focus.Timer = true, 20
	f.Target = focus.ID
	f.Attack = [3]float64{20, 20, 20}
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
	f.warp(point{})
	f.Leader = striker
	f.assignPlan(healer, 2)
	plan := f.profilePair(tank).Normal
	plan.Moves = []string{"slash"}
	plan.Target = "focus"
	setProfile(t, f, tank, "normal", plan)
	f.Members[tank] = point{X: -1}
	f.Members[healer] = point{X: -3}
	focus.point, focus.HP = point{X: -2}, 1
	e := &f.Foes[1]
	e.point, e.Chasing, e.Level = point{X: 4}, true, 2
	f.world.Patrols = append([]patrol(nil), f.world.Patrols[:2]...)
	f.world.Patrols[0].point, f.world.Patrols[1].point = focus.point, e.point
	f.markCast(e, "Strike", .08, 1, f.Members[striker])
	hit := f.incomingDamage(e, striker, f.announcedPower(e), true, false)
	f.Progress.HP[striker] = hit
	f.fight(combatStep)
	if focus.HP > 0 || !e.Chasing || e.Remaining <= 0 {
		t.Fatal("expected the tank to kill the first foe before impact", focus.HP, e.Remaining, f.decisions)
	}
	if f.Progress.HP[striker] <= hit {
		t.Fatal("healer skipped the rescue after a kill", f.decisions)
	}
	f.fight(combatStep)
	if f.Progress.HP[striker] <= 0 || e.Remaining > 0 {
		t.Fatal("rescue failed", f.Progress.HP, e.Remaining)
	}
}

func TestTacticsMendRescue(t *testing.T) {
	for _, mode := range []string{"lethal", "safe", "miss", "manual", "too strong", "threshold"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.assignPlan(healer, 2)
			f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
			f.warp(point{})
			f.Members[striker] = point{X: 4}
			e := &f.Foes[0]
			e.point, e.Chasing, e.Level = point{X: 3}, true, 2
			f.markCast(e, "Strike", 1, 1, f.Members[striker])
			hit := f.incomingDamage(e, striker, f.announcedPower(e), true, false)
			f.Progress.HP[tank], f.Progress.HP[striker] = 2, hit
			switch mode {
			case "safe":
				f.Progress.HP[striker]++
			case "miss":
				f.Members[striker].X += 3
			case "too strong":
				e.Level = 50
			case "threshold":
				f.Progress.HP[striker] = f.member(f.Progress, striker).MaxHP - 1
				e.Level = 13
			}
			before := f.Progress.HP
			if mode == "manual" {
				f.castMendFor(1, false, f.Lineup[tank])
			} else {
				f.assist(.1, e)
			}
			if mode == "lethal" {
				if f.Progress.HP[striker] <= hit || f.Progress.HP[tank] != before[tank] {
					t.Fatal("healed the safe tank instead of the marked striker", before, f.Progress.HP)
				}
				healed := f.Progress.HP[striker]
				f.world.Patrols[0].point = e.point
				f.advanceFoe(0, e.Remaining)
				if f.Progress.HP[striker] != healed-hit {
					t.Fatal("expected to survive the incoming hit", f.Progress.HP)
				}
			} else if f.Progress.HP[tank] <= before[tank] || f.Progress.HP[striker] != before[striker] {
				t.Fatal("unexpected change of patient", before, f.Progress.HP)
			}
		})
	}
}

func TestTacticsMendThreshold(t *testing.T) {
	for _, tc := range []struct {
		mode      int
		threshold int
	}{
		{1, 45},
		{2, 80},
		{3, 70},
	} {
		f := marchingTrio(t)
		f.assignPlan(healer, tc.mode)
		e := &f.Foes[0]
		f.warp(e.point)
		e.Chasing = true
		tankMax := f.member(f.Progress, tank).MaxHP
		strikerMax := f.member(f.Progress, striker).MaxHP
		f.Progress.HP[tank] = tankMax*tc.threshold/100 + 1
		f.Progress.HP[striker] = strikerMax * tc.threshold / 100
		before := f.Progress.HP
		if tankMax-before[tank] <= strikerMax-before[striker] || f.triage(healer) != tank {
			t.Fatal("expected the tank to have the larger deficit", tc.mode, tankMax, strikerMax, before)
		}
		f.assist(.1, e)
		if f.Progress.HP[tank] != before[tank] || f.Progress.HP[striker] <= before[striker] || f.Cooldowns["mend"] <= 0 {
			t.Fatal("expected automatic Mend on the ally inside the threshold", tc.mode, tankMax, strikerMax, before, f.Progress.HP)
		}
		f.Progress.HP = before
		f.Cooldowns["mend"] = 0
		f.Cooldowns["recovery:"+f.Lineup[healer]] = 0
		f.cast("mend")
		if f.Progress.HP[tank] <= before[tank] || f.Progress.HP[striker] != before[striker] {
			t.Fatal("manual Mend must still treat the larger deficit", tc.mode, before, f.Progress.HP)
		}
	}
}
