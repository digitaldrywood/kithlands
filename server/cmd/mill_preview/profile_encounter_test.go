package main

import (
	"math"
	"path/filepath"
	"testing"
	"time"
)

func TestIcebreakerThreat(t *testing.T) {
	for _, signature := range []bool{false, true} {
		f := fresh(t)
		f.unlock("vara")
		if signature {
			f.unlock("mira")
		}
		f.awardXP(300)
		track := f.Masteries["vara"]
		track.Lessons[f.rules.Mastery.Trees.Classes["frost"].Slot] = 2
		f.Masteries["vara"] = track
		f, e := startProfileFight(t, f)
		level := f.heroLevel("vara")
		if f.signatures() != signature || level < f.rules.ApprenticeLevel || f.talent(striker, "control") != .06 {
			t.Fatal("missing Frostblade training", level, signature)
		}
		p := f.profilePair(striker).Normal
		p.Avoid, p.Threat = true, 99
		_, plain := f.projectAttack(striker, e, f.sparkPower(striker, level), "spark")
		e.Threat[tank] = 20
		e.Threat[striker] = tankThreat + e.Threat[tank] - plain - 1
		before := e.Threat
		if f.safeStrikeTarget(striker, p, fieldSkill{ID: "spark"}, e, e) != nil {
			t.Errorf("ignored Icebreaker threat with signature=%t", signature)
		}
		if e.Stun != 0 || e.Bind != 0 || e.Threat != before || e.HP != e.MaxHP {
			t.Fatal("preview changed the target")
		}
		e.Threat[tank] += 5
		if f.safeStrikeTarget(striker, p, fieldSkill{ID: "spark"}, e, e) != e {
			t.Fatal("held fire after the tank regained a safe lead")
		}
		e.Threat = before
		f.castSpark(e, level, false)
		if f.threatTarget(e, 0) != striker {
			t.Fatal("expected the same manual strike to pull aggro", e.Threat)
		}
	}
}

func TestRangedDefenseThreat(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.awardXP(f.rules.Levels[3])
	f.rest(&f.Progress)
	e := f.foe("slate")
	f.warp(e.add(point{X: -4.8}))
	p := f.profilePair(striker).Normal
	p.Avoid, p.Damage, p.Threat, p.Cooldowns = true, true, 85, "boss"
	setProfile(t, f, striker, "normal", p)
	start := f.anchor()
	hp, enemyHP := f.Progress.HP[tank], e.HP
	e.Chasing = true
	e.Timer = 0.5
	if f.allowBasic(striker, e, p) || e.Threat[tank] != 0 {
		t.Fatal("fired before the tank was hit")
	}
	for range 25 {
		pulse(f, fieldCommand{})
		if f.Progress.HP[tank] < hp {
			break
		}
	}
	if f.Progress.HP[tank] >= hp || e.Threat[tank] != 0 || e.HP != enemyHP {
		t.Fatal("the opening area attack should damage the tank without authorizing a reply")
	}
	hp = f.Progress.HP[tank]
	for range 40 {
		pulse(f, fieldCommand{})
		if e.HP < enemyHP {
			break
		}
	}
	if f.Progress.HP[tank] >= hp || e.HP >= enemyHP || e.Threat[striker] <= 0 || f.anchor() != start {
		t.Fatal("expected a ranged reply without pursuit", e.HP, e.Threat, f.decisions, f.anchor())
	}
	if f.threatTarget(e, 0) != tank || f.threatPercent(striker, e, 0) > p.Threat {
		t.Fatal("companion exceeded the threat limit", e.Threat)
	}
	add := f.foe("mine")
	if add.Chasing || add.Threat[tank] != 0 || f.allowBasic(striker, add, p) {
		t.Fatal("defending against one thief pulled another")
	}
	p.Threat = 1
	if f.allowBasic(striker, e, p) {
		t.Fatal("ignored stricter threat limit")
	}
}

func TestDefensiveThreatBoundaries(t *testing.T) {
	for _, scenario := range []string{"close", "area", "down", "other", "idle"} {
		t.Run(scenario, func(t *testing.T) {
			f := marchingTrio(t)
			e := f.foe("slate")
			f.warp(e.add(point{X: 5}))
			e.Chasing = scenario != "idle"
			victim := tank
			switch scenario {
			case "close":
				f.warp(e.point)
			case "down":
				f.Progress.HP[tank] = 1
			case "other":
				victim = striker
			}
			f.hurt(e, victim, 8, scenario == "area")
			if e.Threat[victim] != 0 {
				t.Fatal("unexpected defensive threat", e.Threat)
			}
		})
	}
}

func TestGuardBackLineAfterHandoff(t *testing.T) {
	for _, mode := range []string{"normal", "boss", "dps", "healthy", "far", "idle", "stunned", "dead", "hold", "spent", "empty", "disabled", "manual", "shielded", "taunted", "stranded"} {
		t.Run(mode, func(t *testing.T) {
			f, focus := profileParty(t)
			f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 40, D: 40}}, nil)
			focus.Threat[tank] = 100
			f.Foes = f.Foes[:2]
			add := &f.Foes[1]
			add.point, add.Chasing, add.Timer = focus.add(point{X: 5}), true, .5
			add.HP, add.MaxHP = 900, 900
			victim := healer
			if mode == "dps" {
				victim = striker
			}
			add.Threat[victim] = 120
			f.Members[victim] = add.add(point{X: 1})
			f.Progress.HP[victim] = f.member(f.Progress, victim).MaxHP / 2
			p := f.profilePair(tank).Normal
			switch mode {
			case "healthy":
				f.Progress.HP[victim]++
			case "far":
				add.X += 4
			case "idle":
				add.Chasing = false
			case "stunned":
				add.Stun = 2
			case "dead":
				add.HP = 0
			case "hold":
				p.Cooldowns = "hold"
			case "spent":
				f.Cooldowns["guard"] = 4
			case "empty":
				f.Mana[tank] = 0
			case "disabled":
				p.Moves = []string{"interrupt", "slash"}
			case "shielded":
				f.Shield = 1
			case "taunted":
				f.Shield = 1
				add.TauntUntil = f.Elapsed + f.Shield
			case "stranded":
				f.Members[tank] = focus.add(point{X: -10})
			}
			setProfile(t, f, tank, "normal", p)
			if mode == "boss" {
				f.command(fieldOrder{Mode: "switch", Hero: f.Lineup[tank], Switch: "boss"})
			}
			if mode != "manual" {
				f.handoff(healer)
			}
			before := f.Shield
			f.assist(.1, focus)
			want := mode == "normal" || mode == "boss" || mode == "dps" || mode == "shielded"
			if (f.Shield > before) != want || f.Target != focus.ID {
				t.Fatal("unexpected guard or changed focus", mode, f.Shield, f.Target, f.decisions, f.Members)
			}
			if want && (f.leadingThreat(add, false) != tank || f.Cooldowns["guard"] == 0) {
				t.Fatal("failed to regain lasting threat", add.Threat)
			}
		})
	}
}

func TestRescueDuringContractPatrol(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.questItem("contract:"+d.ID, 1)
			f.Progress.XP = f.rules.Levels[contractLevel(2)-1]
			f.rest(&f.Progress)
			f.contractAction(d.ID)
			for f.Contract.Index < len(d.Stages) && f.contractStage().Partner == "" {
				f.Contract.Index++
			}
			start := f.Contract.Index
			if start >= len(d.Stages) {
				t.Fatal("missing paired encounter")
			}
			f.warp(f.contractGoal().point)
			f.spawnWave()
			for _, e := range f.contractEnemies() {
				e.Threat[healer] = 130
			}
			f.Progress.HP[healer] = 11
			f.defaultAuto(tank)
			f.defaultAuto(striker)
			lead, focus := healer, f.Target
			v := pulse(f, fieldCommand{Leader: &lead})
			if f.Target != focus || f.Leader != healer || f.Shield <= 0 || f.Cooldowns["guard"] <= 0 {
				t.Fatal("unprotected handoff", f.Target, f.Leader, f.Shield)
			}
			for tick := 1; tick < 1200 && f.Contract != nil && f.Contract.Index == start && !f.departed(); tick++ {
				var cmd fieldCommand
				if tick >= 15 && tick%10 == 5 && f.Cooldowns["mend"] <= 0 && v.Remaining <= 0 {
					cmd.Action = "mend"
				}
				v = pulse(f, cmd)
				if f.Progress.HP[healer] <= 0 || f.Leader != healer {
					t.Fatal("lost healer during recovery", tick, f.Progress.HP)
				}
			}
			if f.Contract == nil || f.Contract.Index <= start {
				t.Fatal("did not clear patrol", f.Progress.Message)
			}
		})
	}
}

func TestGuardianProfilePriority(t *testing.T) {
	for _, mode := range []string{"interrupt", "guard", "far", "empty", "spent"} {
		t.Run(mode, func(t *testing.T) {
			f, j := veteranGuardian(t)
			caster, focus := &f.Foes[j], &f.Foes[0]
			focus.point, focus.Chasing = caster.point, true
			f.Target = focus.ID
			p := f.profilePair(tank).Boss
			p.Moves = []string{"interrupt", "guard"}
			if mode == "guard" {
				p.Moves = []string{"guard", "interrupt"}
			}
			if mode == "spent" {
				f.Cooldowns["interrupt"] = 1
			}
			setProfile(t, f, tank, "boss", p)
			f.handoff(healer)
			f.markCast(caster, "Bell", 1, 2, f.anchor())
			if mode == "far" {
				caster.X += 6
			}
			if mode == "empty" {
				caster.AOEX += 8
				focus.Chasing = false
				focus = caster
				f.Target = caster.ID
			}
			f.assist(.1, focus)
			guard := mode == "guard" || mode == "far" || mode == "spent"
			if (f.Shield > 0) != guard || (caster.Remaining == 0) != (mode == "interrupt") || f.Target != focus.ID {
				t.Fatal("wrong defense", f.Shield, caster.Remaining, f.Cooldowns)
			}
		})
	}
}

func TestGuardFirstHandoff(t *testing.T) {
	f, caster := profileParty(t)
	p := f.profilePair(tank).Normal
	p.Moves = []string{"guard", "interrupt"}
	setProfile(t, f, tank, "normal", p)
	f.Members[healer] = f.anchor()
	f.Progress.HP[healer] = 1
	f.markCast(caster, "Strike", .09, 2, f.anchor())
	f.last = time.Unix(100, 0)
	next := healer
	f.step(fieldCommand{Leader: &next}, f.last.Add(100*time.Millisecond))
	if f.Leader != healer || f.Progress.HP[healer] != 1 || caster.Stun <= 0 || f.Cooldowns["interrupt"] <= 0 || f.Shield > 0 {
		t.Fatal("handoff lost the last available counter", f.Leader, f.Progress.HP, caster.Stun, f.Cooldowns)
	}
}

func TestGuardFirstDeadline(t *testing.T) {
	for _, mode := range []string{"urgent", "other caster", "time to spare", "safe", "guard only", "spent", "far", "hold"} {
		t.Run(mode, func(t *testing.T) {
			f, caster := profileParty(t)
			p := f.profilePair(tank).Normal
			p.Moves = []string{"guard", "interrupt"}
			if mode == "guard only" {
				p.Moves = p.Moves[:1]
			}
			if mode == "hold" {
				p.Cooldowns = "hold"
			}
			setProfile(t, f, tank, "normal", p)
			f.handoff(healer)
			f.Members[tank] = f.anchor()
			f.Members[striker] = f.anchor().add(point{X: 5})
			caster.point = f.anchor()
			if mode != "safe" {
				f.Progress.HP[healer] = 1
			}
			delay := .04
			switch mode {
			case "time to spare":
				delay = 1
			case "spent":
				f.Cooldowns["interrupt"] = 2
			case "far":
				caster.X += 20
			}
			f.markCast(caster, "Strike", delay, 2, f.anchor())
			focus := caster
			if mode == "other caster" {
				focus = &f.Foes[1]
				focus.point, focus.Chasing = caster.point, true
				f.Target = focus.ID
				f.markCast(focus, "Burst", .03, 1, f.Members[striker])
			}
			f.assist(combatStep, focus)
			if mode == "urgent" || mode == "other caster" {
				if f.Target != focus.ID || focus != caster && !liveBlast(focus) {
					t.Fatal("changed the selected target or stopped the harmless cast")
				}
				if liveBlast(caster) || caster.Stun <= 0 || f.Shield > 0 || f.Cooldowns["interrupt"] <= 0 {
					t.Fatal("guard would leave the healer dead on the next step", f.Shield, caster.Remaining)
				}
				f.fight(combatStep)
				if f.Progress.HP[healer] <= 0 || f.Leader != healer {
					t.Fatal("lost healer after the handoff")
				}
			} else if !liveBlast(caster) || (f.Shield > 0) != (mode != "hold") {
				t.Fatal("overrode guard priority or profile policy", f.Shield, caster.Remaining)
			}
		})
	}
}

func TestGuardFirstFollowUp(t *testing.T) {
	for _, mode := range []string{"covered", "lethal", "expiring", "personal", "manual", "second cast"} {
		t.Run(mode, func(t *testing.T) {
			f, caster := profileParty(t)
			if mode == "personal" {
				f.Progress.XP = f.rules.Levels[2]
				f.rest(&f.Progress)
			}
			p := f.profilePair(tank).Normal
			p.Moves = []string{"guard", "interrupt"}
			setProfile(t, f, tank, "normal", p)
			f.handoff(healer)
			f.markCast(caster, "Strike", 1, 2, f.anchor())
			f.assist(.05, caster)
			if f.Shield <= 0 || !liveBlast(caster) {
				t.Fatal("did not start with guard")
			}
			mana := f.Mana[tank]
			switch mode {
			case "lethal":
				f.Progress.HP[healer] = 1
			case "expiring":
				f.Shield = .5
			case "manual":
				f.handoff(tank)
				f.cast("interrupt")
			}
			f.assist(.05, caster)
			if mode == "covered" || mode == "second cast" {
				if f.Mana[tank] != mana || f.Cooldowns["interrupt"] != 0 || !liveBlast(caster) {
					t.Fatal("spent a second defense on a covered strike")
				}
				if mode == "second cast" {
					other := &f.Foes[1]
					other.point, other.Chasing = caster.point, true
					f.markCast(other, "Burst", f.Shield+1, 2, f.anchor())
					f.assist(.05, caster)
					if other.Stun <= 0 || !liveBlast(caster) || f.Target != caster.ID {
						t.Fatal("missed the uncovered follow-up")
					}
				}
			} else if caster.Stun <= 0 || f.Cooldowns["interrupt"] <= 0 {
				t.Fatal("suppressed a necessary counter")
			}
		})
	}
}

func TestGuardianFullHealth(t *testing.T) {
	f, j := veteranGuardian(t)
	p := f.profilePair(healer).Boss
	p.Heal = 100
	setProfile(t, f, healer, "boss", p)
	f.assist(.1, &f.Foes[j])
	if f.Support[healer].Remaining > 0 || f.Cooldowns["mend"] > 0 {
		t.Fatal("healed a full party")
	}
}

func TestGuardianRelicThreat(t *testing.T) {
	f, j := veteranGuardian(t)
	e := &f.Foes[j]
	f.questItem("relics", 1)
	f.Equipment = append(f.Equipment, fieldItem{Slot: "charm", OwnerID: f.Lineup[healer], Equipped: true, Relic: "silent_bell"})
	p := f.profilePair(healer).Boss
	p.Avoid, p.Damage, p.Threat = true, true, 99
	e.Threat[tank] = 100
	probe := *e
	power, _, _ := f.bonus(healer)
	f.attackImpact(&probe, healer, f.healerStrike(healer)+power, "attack")
	e.Threat[healer] = math.Floor(.99*(100+tankThreat)) - probe.Threat[healer]
	before := len(f.events)
	if f.allowBasic(healer, e, p) || len(f.events) != before {
		t.Fatal("ignored relic threat or emitted speculative effect")
	}
	f.Equipment = f.Equipment[:len(f.Equipment)-1]
	if !f.allowBasic(healer, e, p) {
		t.Fatal("held safe attack")
	}
}

func TestGuardianCrossCast(t *testing.T) {
	f, j := veteranGuardian(t)
	e := &f.Foes[j]
	f.Target = e.ID
	f.cast("spark")
	if f.CastID != "spark" {
		t.Fatal("no paid spark", f.Progress.Message)
	}
	paid := f.Mana[striker]
	f.Progress.HP[tank]--
	f.handoff(healer)
	f.cast("mend")
	if f.CastID != "mend" || f.Support[striker].ID != "spark" || f.Mana[striker] != paid {
		t.Fatal("third hero blocked on takeover", f.Progress.Message)
	}
	f.hurt(e, healer, 10000, false)
	if f.Casting.Remaining > 0 || f.CastID != "" || f.Leader == healer || f.Support[striker].ID != "spark" {
		t.Fatal("fallen caster retained a cast or cancelled a living ally")
	}
}

// Fight the third contract guardian at level ten. Change both the leader and
// party profiles while spells are in flight. Use the same step as the client.
func TestGuardianSwaps(t *testing.T) {
	f, j := veteranGuardian(t)
	e := &f.Foes[j]
	modes := []string{"auto", "normal", "boss", "auto"}
	changes, swaps, casts, paid := 0, 0, 0, 0
	cooldown := map[string]float64{}
	for tick := 0; tick < 800 && f.Contract != nil && e.HP > 0; tick++ {
		next := f.Leader
		cmd := fieldCommand{Formation: "spread"}
		if tick%6 == 0 {
			for n := 1; n < 3; n++ {
				if i := (f.Leader + n) % 3; f.Progress.HP[i] > 0 {
					next = i
					break
				}
			}
			if next != f.Leader {
				swaps++
				if f.Casting.Remaining > 0 || f.Support[next].Remaining > 0 {
					paid++
				}
				cmd.Leader = &next
			}
		}
		if tick%11 == 0 {
			mode := modes[changes%len(modes)]
			changes++
			cmd.Order = &fieldOrder{Hero: f.Lineup[next], Mode: "party_profiles", Switch: mode}
		}
		if tick%4 == 0 {
			switch next {
			case tank:
				if e.Remaining > 0 {
					cmd.Action = "interrupt"
				} else {
					cmd.Action = "slash"
				}
			case striker:
				cmd.Action = "spark"
			case healer:
				if f.injured(f.Progress) >= 0 {
					cmd.Action = "mend"
				}
			}
		}
		before := f.Elapsed
		v := pulse(f, cmd)
		if math.Abs(f.Elapsed-before-.1) > 1e-6 {
			t.Fatal("handoff paused combat")
		}
		if f.Progress.HP[next] > 0 && v.Leader != next {
			t.Fatal("leader handoff delayed", v.Leader, next)
		}
		for i, m := range v.Party {
			if cmd.Order != nil && m.Tactic.Switch != cmd.Order.Switch {
				t.Fatal("stale profile", i, m.Tactic)
			}
			if m.Mana < 0 || m.Mana > 100 {
				t.Fatal("mana out of range", m)
			}
			if f.Casting.Remaining > 0 && f.ability(f.tacticSkill(f.CastID)).Owner == i && f.Support[i].Remaining > 0 {
				t.Fatal("two active casts on one hero")
			}
		}
		for _, id := range []string{"spark", "mend", "guard", "interrupt", "slash"} {
			remaining := f.Cooldowns[id]
			if remaining > cooldown[id] {
				if cooldown[id] > .101 {
					t.Fatal("recast during cooldown", id, cooldown[id], remaining)
				}
				casts++
			}
			cooldown[id] = remaining
		}
	}
	claimGuardianVictory(t, f)
	t.Logf("changes=%d handoffs=%d midcast=%d uses=%d elapsed=%.1f hp=%v clears=%d", changes, swaps, paid, casts, f.Elapsed, f.Progress.HP, f.Marks["contract:alden"])
	if changes < 5 || swaps < 8 || paid < 1 || casts < 5 || f.Marks["contract:alden"] < 3 {
		t.Fatal("incomplete guardian fight", f.Progress.Message)
	}
}

// Resolve a single basic-attack opportunity against the same guardian.
// The tank and striker have just swung, so the only damage can come from
// the healer. Compare threat selection as well as the displayed decision.
func TestGuardianHealerWindow(t *testing.T) {
	for _, mode := range []string{"safe", "reserve", "danger", "long_warning", "escaped", "injured", "near_limit", "ignore_limit"} {
		t.Run(mode, func(t *testing.T) {
			f, j := veteranGuardian(t)
			e := &f.Foes[j]
			e.Timer = 3
			f.Attack = [3]float64{1, 1, 0}
			e.Threat[tank] = 100
			p := f.profilePair(healer).Boss
			p.Avoid = mode != "ignore_limit"
			setProfile(t, f, healer, "boss", p)
			switch mode {
			case "reserve":
				f.Mana[healer] = float64(p.Mana - 1)
			case "injured":
				f.Mana[healer] = float64(p.Mana - 1)
				f.Progress.HP[striker] /= 3
			case "long_warning":
				f.markCast(e, "Storm", 1.8, 2, f.anchor())
			case "danger", "escaped":
				f.markCast(e, "Storm", 1.1, 2, f.anchor())
				if mode == "escaped" {
					e.AOEX += 4
				}
			case "near_limit", "ignore_limit":
				e.Threat[healer] = 114
			}
			hp := e.HP
			f.fight(.05)
			damage := hp - e.HP
			hit := mode == "safe" || mode == "long_warning" || mode == "escaped" || mode == "ignore_limit"
			victim := f.threatTarget(e, 0)
			if (damage > 0) != hit || (victim == healer) != (mode == "ignore_limit") || (f.Support[healer].Remaining > 0) != (mode == "injured") {
				t.Fatal("wrong healer behavior", damage, victim, f.Support, f.tacticCard(healer))
			}
			t.Logf("damage=%d target=%s mana=%.1f reason=%s", damage, f.Lineup[victim], f.Mana[healer], f.decision(healer))
		})
	}
}

func TestProfileOpeningCast(t *testing.T) {
	f, e := profileParty(t)
	e.Chasing = false
	f.cast("spark")
	f.handoff(healer)
	file := filepath.Join(t.TempDir(), "opener.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if g.Support != f.Support || g.Mana != f.Mana {
		t.Fatal("lost pending cast")
	}
	e = &g.Foes[0]
	before := e.HP
	g.assist(2, nil)
	g.assist(2, nil)
	hits := 0
	for _, event := range g.events {
		if event.Kind == "spark" && event.Target == e.ID {
			hits++
		}
	}
	if e.HP >= before || hits != 1 || (e.HP > 0 && !e.Chasing) {
		t.Fatal("lost manual opening cast on takeover", before, e.HP, e.Chasing, g.events)
	}
}

func TestInterruptRelicProjection(t *testing.T) {
	for _, tc := range []struct {
		actor        int
		skill, relic string
	}{{tank, "interrupt", "mint_bell"}, {striker, "spark", "frostglass"}} {
		f := fresh(t)
		f.unlock("vara")
		f.unlock("mira")
		_, e := startProfileFight(t, f)
		f.questItem("relics", 1)
		f.Equipment = append(f.Equipment, fieldItem{Slot: "charm", OwnerID: f.Lineup[tc.actor], Equipped: true, Relic: tc.relic})
		e.Remaining = 1
		level := f.heroLevel(f.Lineup[tc.actor])
		base := 4 + level
		if tc.actor == striker {
			base = f.sparkPower(striker, level)
		}
		for hit := range 2 {
			if (f.activeHuntRelic(e, tc.actor) != nil) != (hit == 0) {
				t.Fatalf("%s incorrect activation at hit %d", tc.relic, hit)
			}
			damage, threat := f.projectAttack(tc.actor, e, base, tc.skill)
			hp, prior := e.HP, e.Threat[tc.actor]
			f.resolveCast(tc.skill, e)
			if e.Remaining != 0 || hp-e.HP != damage || math.Abs(e.Threat[tc.actor]-prior-threat) > 1e-8 {
				t.Errorf("%s hit %d dealt %d with %.2f threat, expected %d and %.2f", tc.relic, hit, hp-e.HP, e.Threat[tc.actor]-prior, damage, threat)
			}
		}
	}
}
