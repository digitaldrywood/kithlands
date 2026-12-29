package main

import (
	"os"
	"testing"
)

func TestFocusBasicAction(t *testing.T) {
	f, e := profileParty(t)
	check := func(action string) {
		t.Helper()
		view := f.focusReadout()
		if view == nil || view.AutoAction != action {
			t.Fatalf("expected %q, got %+v", action, view)
		}
	}
	f.Attack[tank] = 1.6
	check("strike")
	normal := f.focusReadout().AutoIn
	f.Haste = .5
	partial := f.focusReadout().AutoIn
	f.Haste = 3
	if full := f.focusReadout().AutoIn; full >= partial || partial >= normal || full <= 0 {
		t.Fatal("wrong haste countdown", full, partial, normal)
	}
	f.transferLeadership(striker)
	f.Mana[striker], f.Attack[striker] = 0, 0
	check("shot")
	if f.focusReadout().AutoIn <= 0 {
		t.Fatal("missing mana recovery")
	}
	f.transferLeadership(healer)
	check("shot")
	f.Progress.HP[tank] /= 2
	check("heal")
	f.Mana[healer] = 0
	check("shot")
	f.Support[healer].Remaining = .8
	check("")
	f.Support[healer].Remaining = 0
	e.Chasing = false
	check("")
	e.Chasing = true
	e.X += 10
	check("")
}

func TestSpellManaForecast(t *testing.T) {
	f, _ := profileParty(t)
	s := f.ability(f.tacticSkill("mend"))
	f.Mana[healer] = float64(s.Cost) - 5.5
	f.Cooldowns["mana:"+f.Lineup[healer]] = 2
	f.Cooldowns[s.ID] = 1
	view := f.readiness(s)
	if !view.Locked || view.ManaIn != 2.875 || view.Remaining != 1 || view.Owner != healer {
		t.Fatal("expected a separate mana estimate for the healer", view.ManaIn, view.Remaining, view.Owner)
	}
	f.Mana[healer] = float64(s.Cost)
	if v := f.readiness(s); v.Locked || v.ManaIn != 0 || v.Remaining != 1 {
		t.Fatal("mana recovered before cooldown", v)
	}
	f.Progress.HP[healer] = 0
	f.Mana[healer] = 0
	if v := f.readiness(s); !v.Locked || v.ManaIn > 0 {
		t.Fatal("a fallen hero cannot cast", v)
	}
}

func TestSustainedHealingMana(t *testing.T) {
	f, e := profileParty(t)
	f.transferLeadership(healer)
	f.Attack[healer] = 0
	e.Timer = 120
	_, _, bonus, _, _ := f.memberBonuses(healer)
	heals := 0
	for range 200 {
		f.Progress.HP[tank] = 1
		f.fight(combatStep)
		if f.Progress.HP[tank] > 1 {
			heals++
		}
	}
	t.Logf("%d basic heals over %.1fs, bonus %d, %.2f mana left", heals, 200*combatStep, bonus, f.Mana[healer])
	if heals != 4 || f.Mana[healer] >= 93 {
		t.Fatal("basic heals should consume a sustained caster's reserves")
	}
}

func TestManaRecoveryAfterShot(t *testing.T) {
	f, e := profileParty(t)
	f.transferLeadership(striker)
	f.Mana[striker], f.Attack[striker] = 4, 0
	f.fight(combatStep)
	if f.Mana[striker] >= 1 || f.Attack[striker] == 0 {
		t.Fatal("missing paid shot", f.Mana, f.Attack)
	}
	f.Attack[striker] = 0
	_, _, bonus, _, _ := f.memberBonuses(striker)
	slow := float64(1 + bonus)
	full := float64(4 + bonus)
	need := 4 - f.Mana[striker]
	if got := f.basicActionDelay(striker); got != need/slow {
		t.Fatalf("forecast after shot %.3f, want %.3f", got, need/slow)
	}
	f.Attack[striker] = 20
	start := f.Mana[striker]
	for range 10 {
		f.fight(.1)
	}
	if got := f.Mana[striker] - start; got < slow-.0001 || got > slow+.0001 {
		t.Fatal("combat recovery", got, slow)
	}
	id := e.ID
	f = reloadOrders(t, f)
	f.Mana[striker], f.Attack[striker] = 0, 0
	if got := f.basicActionDelay(striker); got != 4/slow {
		t.Fatal("reloading cleared the slowdown", got)
	}
	f.tickCooldowns(3.5)
	if got, want := f.basicActionDelay(striker), .5+(4-.5*slow)/full; got < want-.0001 || got > want+.0001 {
		t.Fatal("forecast crossing the recovery boundary", got, want)
	}
	f.foe(id).Chasing = false
	if got := f.basicActionDelay(striker); got != 4/full {
		t.Fatal("resting still suppressed mana recovery", got)
	}
}

func TestScoutTurnFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_SCOUT_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_SCOUT_FIXTURE")
	}
	f := marchingTrio(t)
	f.Leader = striker
	f.warp(f.Foes[0].add(point{X: -6}))
	for i := range f.Foes {
		f.Foes[i].Pause = 120
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
}

func TestScoutPreview(t *testing.T) {
	f := fresh(t)
	f.Foes = f.Foes[:3]
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point = f.anchor()
		e.X += []float64{10, 7, 7}[i]
	}
	a, b := &f.Foes[0], &f.Foes[1]
	preview := f.frame(false).ScoutID
	if preview != b.ID {
		t.Fatalf("nearest stable pick %q, want %q", preview, b.ID)
	}
	f.selectTarget("next")
	if f.Target != preview || f.frame(false).ScoutID != "" {
		t.Fatal("Tab and preview disagree or preview remained after selection")
	}
	f.selectTarget("clear")
	a.X -= 5
	f.selectTarget("scout:" + preview)
	if f.Target != preview || f.Scouting != preview || f.engaging != "" || b.Chasing {
		t.Fatal("moving patrol stole preview or selection pulled the target")
	}
	f.selectTarget("clear")
	a.Chasing = true
	f.selectTarget("scout:" + preview)
	if f.Target != "" || f.frame(false).ScoutID != "" {
		t.Fatal("idle patrol offered during combat")
	}
	a.Chasing = false
	b.X += scoutRange
	f.selectTarget("scout:" + preview)
	if f.Target != "" {
		t.Fatal("selected stale patrol beyond scout range")
	}
}

func TestScoutRange(t *testing.T) {
	f := fresh(t)
	f.Foes = f.Foes[:1]
	e := &f.Foes[0]
	e.point = f.anchor()
	e.X += scoutRange + 1
	f.selectTarget("next")
	if f.Progress.Message != "No enemies within 14 m • Move closer to select one" || f.Target != "" || f.engaging != "" {
		t.Fatal("missing range cue", f.Progress.Message, f.Target)
	}
	if f.frame(false).CanScout {
		t.Fatal("distant foe offered for scouting")
	}
	e.X -= 2
	e.Returning = true
	if f.frame(false).CanScout {
		t.Fatal("returning foe offered for scouting")
	}
	e.Returning = false
	if !f.frame(false).CanScout {
		t.Fatal("nearby foe missing from scouting")
	}
	f.selectTarget("next")
	if f.Progress.Message != "" || f.Scouting != e.ID || f.Target != e.ID || f.engaging != "" || e.Chasing {
		t.Fatal("scouting should select without pulling")
	}
}

func TestFocusDuringBattle(t *testing.T) {
	for _, action := range []string{"switch", "death", "cycle", "pursue", "peace", "active"} {
		t.Run(action, func(t *testing.T) {
			f := marchingTrio(t)
			f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, nil)
			f.warp(point{})
			f.Foes = f.Foes[:3]
			for i, x := range []float64{1.5, 6, 9} {
				f.Members[i] = point{}
				e := &f.Foes[i]
				e.Kind = "slime"
				e.HP, e.MaxHP, e.Pause, e.Timer = 100, 100, 10, 10
				e.point = point{X: x}
				f.world.Patrols[i].Group = ""
				f.world.Patrols[i].point = e.point
				f.Attack[i] = 5
			}
			front, idle, far := &f.Foes[0], &f.Foes[1], &f.Foes[2]
			front.Chasing = action != "peace"
			if action == "peace" {
				front.point = point{X: -8}
			}
			f.selectTarget(idle.ID)
			f.fight(.05)
			if idle.Chasing || f.Target != idle.ID || f.inBattle() != (action != "peace") {
				t.Fatal("tank could not inspect idle pack")
			}
			switch action {
			case "switch":
				f.handoff(striker)
			case "death":
				f.Progress.HP[tank] = 1
				f.hurt(front, tank, 999, true)
			case "cycle":
				far.Chasing = true
				for _, want := range []string{front.ID, far.ID, front.ID} {
					f.selectTarget("next")
					if f.Target != want {
						t.Fatalf("cycled to %s, expected %s", f.Target, want)
					}
				}
				return
			case "pursue":
				f.engage(idle.ID)
				f.handoff(striker)
				if f.Target != idle.ID {
					t.Fatal("lost explicit pursuit")
				}
				return
			case "peace":
				f.handoff(striker)
				f.fight(.05)
				if idle.Chasing || f.inBattle() {
					t.Fatal("switching to ranged control pulled the inspected pack")
				}
				if f.Target != idle.ID {
					t.Fatal("lost peaceful selection")
				}
				f.selectTarget(idle.ID)
				f.fight(.05)
				if !idle.Chasing {
					t.Fatal("fresh ranged selection failed to engage")
				}
				return
			case "active":
				far.Chasing = true
				f.selectTarget(far.ID)
				f.handoff(healer)
				if f.Target != far.ID {
					t.Fatal("lost selected attacker")
				}
				return
			}
			f.fight(.05)
			if f.Leader != striker || f.Target != front.ID || idle.Chasing {
				t.Fatalf("leader %d target %s idle pack chasing %v", f.Leader, f.Target, idle.Chasing)
			}
			f.selectTarget(idle.ID)
			f.fight(.05)
			if !idle.Chasing {
				t.Fatal("deliberate ranged opener failed")
			}
		})
	}
}

func TestTabScouting(t *testing.T) {
	for _, order := range []string{"attack", "click", "notice", "reload", "handoff"} {
		t.Run(order, func(t *testing.T) {
			f := marchingTrio(t)
			f.Leader = striker
			e := &f.Foes[0]
			f.warp(e.add(point{X: -6}))
			e.Pause = 10
			start, hp := f.anchor(), e.HP
			v := pulse(f, fieldCommand{Target: "next"})
			if v.Target != e.ID || v.Focus == nil || !v.Focus.Clear || v.Focus.Distance >= v.Focus.Reach {
				t.Fatal("expected a clear ranged target", v.Focus)
			}
			if !v.Focus.Scouting || v.Combat || e.HP != hp || f.anchor() != start {
				t.Fatal("Tab pulled a passive enemy", v.Target, hp, e.HP)
			}
			var input fieldCommand
			switch order {
			case "attack":
				input.Action = "engage:" + e.ID
			case "click":
				input.Target = e.ID
			case "notice":
				e.point = start.add(point{X: 3})
			case "reload":
				f = reloadOrders(t, f)
				e = &f.Foes[0]
			case "handoff":
				f.handoff(healer)
			}
			v = pulse(f, input)
			if order == "reload" || order == "handoff" {
				if v.Target != e.ID || v.Focus == nil || !v.Focus.Scouting || v.Combat || e.HP != hp {
					t.Fatal("scouting became an attack", v.Target, e.HP)
				}
			} else if !v.Combat || !e.Chasing || f.anchor() != start {
				t.Fatal("expected a stationary ranged fight", v.Target, v.Combat, e.Chasing)
			}
		})
	}
}

func TestFocusReach(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Leader = 1
	foe := &f.Foes[0]
	spec := f.rules.Foes[foe.Kind]
	spec.Aggro = .01
	f.rules.Foes[foe.Kind] = spec
	source := foe.point
	f.warp(source.add(point{X: 3.5}))
	if f.anchor().dist(source) < 2.55 || !f.mesh.clear(source, f.anchor()) {
		t.Fatal("blocked test fixture", f.anchor(), source)
	}
	f.Target = foe.ID
	v := f.frame(false)
	if v.Focus == nil || v.Focus.Reach != 8 || !v.Focus.Clear {
		t.Fatal(v.Focus)
	}
	f.Leader = 0
	f.Members[0] = f.Members[1]
	if f.focusReadout().Reach != 2.3 {
		t.Fatal("leader range")
	}
	f.Leader = 1
	hp := foe.HP
	f.fight(.1)
	if !foe.Chasing || foe.HP >= hp {
		t.Fatal("selected foe inside basic reach stayed idle", foe.HP, hp, f.anchor(), foe.point)
	}
	f.Target = ""
	if f.focusReadout() != nil {
		t.Fatal("stale target")
	}
}

func TestSkillApproach(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Leader = 1
	e := &f.Foes[0]
	f.warp(e.point)
	f.Members[0] = e.add(point{X: 3.5})
	s := fieldSkill{Owner: 0, Range: 2.55}
	got := f.readinessAt(s, e, false)
	if got.Approach != "1.0 m" || got.Reason == "" || got.Locked {
		t.Fatalf("expected gap for caster: %+v", got)
	}
	f.Members[0] = e.point
	if next := f.readinessAt(s, e, false); next.Approach != "" || next.Reason != "" {
		t.Fatal(next)
	}
	f.Members[0] = f.place("cf01").point
	if next := f.readinessAt(s, e, false); next.Approach != "Blocked" {
		t.Fatal(next)
	}
	if next := f.readinessAt(s, nil, false); next.Approach != "" {
		t.Fatal(next)
	}
}

// No attack command, selected opponent or skill. Each level-one hero must
// notice a visible threat and return fire on the first simulation tick.
func TestFoundersRespondToProximity(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, hero := range fresh(t).heroes {
		for _, path := range hero.Paths {
			t.Run(hero.ID+"/"+path, func(t *testing.T) {
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + hero.ID + ":" + path})
				e := &f.Foes[0]
				f.warp(e.add(point{-1.75, 0}))
				f.Target = ""
				e.Pause = 2
				before := e.HP
				v := pulse(f, fieldCommand{})
				if v.Target != e.ID || !v.Combat || e.HP >= before || f.Attack[0] <= 0 {
					t.Fatalf("no automatic response: target=%q hp=%d/%d attack=%v", v.Target, e.HP, before, f.Attack)
				}
				hp := e.HP
				pulse(f, fieldCommand{})
				if hp != e.HP {
					t.Fatal("ignored attack timer")
				}
			})
		}
	}
}

func TestFocusThreatWarning(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	e := &f.Foes[0]
	e.point = f.anchor()
	f.Members[1], f.Members[2] = e.point, e.point
	f.Target, e.Chasing = e.ID, true
	e.Threat[0], e.Threat[1], e.Threat[2] = 100-tankThreat, 79, 12
	check := func(target, rival string, pct int) {
		t.Helper()
		before := *e
		got := f.focusReadout()
		if got.Pursued != target || got.Challenger != rival || got.ThreatPct != pct || *e != before {
			t.Fatalf("wanted %q, %q at %d%% without mutation, got %+v", target, rival, pct, got)
		}
	}
	check("0", "", 0)
	e.Threat[1] = 80
	check("0", "1", 80)
	e.Threat[2] = 97
	check("0", "2", 97)
	f.Leader = 2
	check("0", "2", 97)
	f.Leader = 0
	f.Members[2] = e.add(point{X: pursuitRange + 1})
	check("0", "1", 80)
	f.Members[2] = e.point
	e.Threat[2] = 100
	check("0", "2", 100)
	e.Threat[2] = 101
	check("2", "0", 99)
	f.Shield = 1
	e.TauntUntil = f.Elapsed + f.Shield
	check("0", "", 0)
	f.Shield = 0
	e.Remaining = 1
	check("", "", 0)
	e.Remaining = 0
	e.Stun = 1
	check("", "", 0)
	e.Stun = 0
	f.Progress.HP[2] = 0
	check("0", "1", 80)
}

func TestFocusAfterGuard(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	e := &f.Foes[0]
	e.point = f.anchor()
	f.Members[1], f.Members[2] = e.point, e.point
	f.Target, e.Chasing, f.Shield = e.ID, true, 2
	e.TauntUntil = f.Elapsed + f.Shield
	e.Threat[0], e.Threat[1], e.Threat[2] = 100-tankThreat, 100, 101
	check := func(want string) {
		t.Helper()
		before := *e
		v := f.focusReadout()
		if *e != before || v.AfterGuard != want || want == "" && v.GuardLeft != 0 || want != "" && (v.Pursued != "0" || v.GuardLeft != f.Shield) {
			t.Fatalf("expected %q after guard without changing threat, got %+v", want, v)
		}
	}
	check("")
	e.Threat[2] = 140
	check("2")
	f.Leader = 1
	check("2")
	e.Remaining = 1
	check("")
	e.Remaining, e.Stun = 0, 1
	check("")
	e.Stun = 0
	f.Members[2].X += pursuitRange + 1
	check("")
	f.Members[2] = e.point
	f.Progress.HP[2] = 0
	check("")
	e.Threat[1] = 130
	check("1")
	for f.Shield > 0 {
		f.Shield = max(0, f.Shield-combatStep)
		f.threatTarget(e, combatStep)
	}
	check("")
	if v := f.focusReadout(); v.Pursued != "1" {
		t.Fatal("forecast did not agree with new target", v)
	}
}

func TestFocusPursuit(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Members[1] = f.Members[0]
	e := &f.Foes[0]
	f.Target = e.ID
	check := func(want string) {
		t.Helper()
		before := *e
		got := f.focusReadout()
		if got == nil || got.Pursued != want || *e != before {
			t.Fatalf("wanted %q without mutation, got %+v", want, got)
		}
	}
	check("")
	e.Chasing = true
	e.Threat[1] = 90
	check("1")
	f.Shield = 1
	e.TauntUntil = f.Elapsed + f.Shield
	check("0")
	f.Shield = 0
	e.Remaining = 1
	check("")
	e.Remaining = 0
	e.Stun = 1
	check("")
	e.Stun = 0
	f.Progress.HP[1] = 0
	check("0")
	e.Returning = true
	if f.focusReadout() != nil {
		t.Fatal("disengaging foe still targeted")
	}
}

func TestFocusCrownFollowsSelection(t *testing.T) {
	f, e := profileParty(t)
	f.Target = e.ID
	if f.focusReadout().Elite {
		t.Fatal("ordinary foe is crowned")
	}
	boss := *e
	boss.ID = "other"
	f.Foes = append(f.Foes, boss)
	f.Hunting = map[string]int{boss.ID: 1}
	if !f.bossEngaged() || f.focusReadout().Elite {
		t.Fatal("an engaged elite crowned the wrong target")
	}
	f.Target = boss.ID
	if !f.focusReadout().Elite {
		t.Fatal("selected hunt target has no crown")
	}
	f.Foes[len(f.Foes)-1].Chasing = false
	if f.bossEngaged() || !f.focusReadout().Elite {
		t.Fatal("inspecting an elite must not engage it")
	}
}

func TestFrontlineFallback(t *testing.T) {
	f := mixedParty(t)
	if f.frontliner() != tank || f.attackReach(healer) != 7 || f.shotStyle(healer, "attack") != "leaf" || f.shotStyle(striker, "spark") != "arrow" {
		t.Fatal("full party did not protect ranged roles")
	}
	f.Progress.HP[tank] = 0
	f.Leader = striker
	if f.frontliner() != healer || f.attackReach(healer) > 3 || f.shotStyle(healer, "attack") != "" {
		t.Fatal("plate healer should cover a fallen tank")
	}
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.Members[striker] = point{X: 7}
	f.Members[healer] = point{X: 1}
	e := foeState{Chasing: true}
	if f.threatTarget(&e, 0) != healer {
		t.Fatal("ranged leader took point over a nearby plate healer")
	}
	f.posts = map[string]point{f.Lineup[healer]: f.Members[healer]}
	if f.threatTarget(&e, 0) != striker {
		t.Fatal("distant guard post pulled an untagged enemy")
	}
	f.posts = nil
	f.ClassChoices["alden"] = "spring"
	if f.frontliner() != -1 || f.attackReach(healer) != 7 {
		t.Fatal("pure healer should stay back")
	}
	if f.shotStyle(healer, "mend") != "" {
		t.Fatal("heal emitted a hostile projectile")
	}
}

func TestFocusDistantInspection(t *testing.T) {
	f := marchingTrio(t)
	f.Leader = striker
	f.mesh = makeMesh([]fieldRect{{W: 64, D: 64}}, nil)
	f.warp(point{})
	f.Foes = f.Foes[:1]
	e := &f.Foes[0]
	start := f.anchor()
	e.point, e.Pause = start.add(point{X: 22}), 10
	if v := pulse(f, fieldCommand{Target: "next"}); v.Target != "" {
		t.Fatal("Tab selected a distant enemy")
	}
	hp := e.HP
	for _, target := range []string{e.ID, ""} {
		v := pulse(f, fieldCommand{Target: target})
		if v.Target != e.ID || v.Focus == nil || v.Focus.Distance != 22 || v.Focus.Reach != 8 || v.Focus.Closing || len(v.Enemies) != 1 || v.Enemies[0].ID != e.ID {
			t.Fatal("missing distant inspection", v.Target, v.Focus)
		}
		if v.Combat || e.HP != hp || f.anchor() != start || len(f.path) != 0 {
			t.Fatal("inspection moved the party or opened combat")
		}
	}
	e.point = start.add(point{X: 26.1})
	if v := pulse(f, fieldCommand{}); v.Target != "" || v.Focus != nil {
		t.Fatal("retained a target outside engagement range")
	}
	if v := pulse(f, fieldCommand{Target: e.ID}); v.Target != "" {
		t.Fatal("selected a target outside engagement range")
	}
	e.point = start.add(point{X: 26})
	if v := pulse(f, fieldCommand{Target: e.ID}); v.Target != e.ID || v.Combat {
		t.Fatal("inspection failed at the engagement limit")
	}
	v := pulse(f, fieldCommand{Target: e.ID, Action: "engage:" + e.ID})
	if v.Focus == nil || !v.Focus.Closing || f.anchor() == start || v.Combat || e.HP != hp {
		t.Fatal("expected a deliberate approach without firing early", v.Focus)
	}
}

func TestFocusStoryGuardian(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.Chapters[d.ID] = sentinel
			guardian := &foeState{fieldEnemy: fieldEnemy{ID: d.stepID(sentinel), HP: 1}}
			if f.chapterEncounter(guardian) {
				t.Fatal("unavailable sentinel")
			}
			if credit := f.focusCredit(guardian); credit == nil || credit.Name != d.Chronicle.Title || credit.Goal != 1 {
				t.Fatal("missing guardian credit", credit)
			}
			f.questItem("approach:"+d.ID, offerAid)
			if f.focusCredit(guardian) != nil {
				t.Fatal("aid route suggested attacking the envoy")
			}
		})
	}
}

func TestFocusPatrolCredit(t *testing.T) {
	f := fresh(t)
	for _, q := range f.questBook {
		if q.ID != "levy" {
			continue
		}
		f.Target = q.Patrols[0]
		if f.focusReadout().Quest != nil {
			t.Fatal("unaccepted patrol")
		}
		f.questItem("done:"+q.After, 1)
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("accept patrol")
		}
		for i, id := range q.Patrols {
			f.Target = id
			e := f.foe(id)
			other := *e
			other.ID = "elsewhere"
			if f.focusCredit(&other) != nil {
				t.Fatal("wrong patrol")
			}
			f.HideObjective = true
			if f.focusReadout().Quest != nil {
				t.Fatal("hidden quest")
			}
			f.HideObjective = false
			goal := (q.Goal + 1 - i) / 2
			for n := range goal {
				got := f.focusReadout().Quest
				if got == nil || *got != (focusQuest{q.Name, n, goal}) {
					t.Fatal(id, n, got)
				}
				f.questKill(e)
			}
			if f.focusReadout().Quest != nil {
				t.Fatal("full patrol", id)
			}
		}
		return
	}
	t.Fatal("missing patrol")
}

func TestQuarryPreview(t *testing.T) {
	f := fresh(t)
	f.questItem("done:watch", 1)
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:mine") {
		t.Fatal("missing quarry offer")
	}
	f.warp(point{24, -36})
	a, b := f.foe("slate"), f.foe("mine")
	a.point, b.point = point{23.25, -36}, point{28.5, -35}
	f.Target = a.ID
	check := func(name string, count int) {
		t.Helper()
		v := f.frame(false)
		if v.Focus == nil || v.Focus.Quest == nil || *v.Focus.Quest != (focusQuest{name, count, 2}) {
			t.Fatalf("expected quarry credit %s %d, got %+v", name, count, v.Focus)
		}
	}
	check("Both in one fight", 0)
	b.X = 34
	check("The missing shift", 0)
	b.X = 28.5
	f.HideObjective = true
	if f.frame(false).Focus.Quest != nil {
		t.Fatal("hidden objective shown")
	}
	f.HideObjective = false
	a.Chasing, b.Chasing = true, true
	f.Target = b.ID
	check("Both in one fight", 0)
	f.hit(a, 0, a.HP+100, "attack")
	check("Both in one fight", 1)
	b.disengage()
	b.Returning = false
	check("The missing shift", 0)
}
