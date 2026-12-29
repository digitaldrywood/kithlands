package main

import (
	"reflect"
	"testing"
)

func TestProtectPartyHandoff(t *testing.T) {
	f, focus := profileParty(t)
	focus.Threat[tank] = 100
	f.handoff(healer)
	id := f.Lineup[tank]
	if f.targetPriority(tank) != "protect" {
		t.Fatal("missing normal tank protection", f.profilePair(tank))
	}
	f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 40, D: 40}}, nil)
	a, b := &f.Foes[1], &f.Foes[2]
	for _, extra := range []*foeState{a, b} {
		extra.point, extra.HP, extra.MaxHP, extra.Chasing = focus.point, 900, 900, true
	}
	a.Threat[striker] = 25
	b.Threat[healer] = 25
	b.X += 1.5
	f.Shield = 2
	b.TauntUntil = f.Elapsed + f.Shield
	if f.threatTarget(b, 0) != tank || f.priorityTarget(tank, focus) != b || f.priorityInReach(tank, focus, true) != b || f.Target != focus.ID {
		t.Fatal("shield masked exposed healer or changed focus")
	}
	b.Chasing = false
	if f.priorityTarget(tank, focus) != a {
		t.Fatal("targeted idle enemy")
	}
	b.Chasing = true
	b.X += 3
	if f.priorityTarget(tank, focus) != a || f.priorityInReach(tank, focus, true) != b {
		t.Fatal("ignored reach or failed to approach")
	}
	b.X -= 3
	f.command(fieldOrder{Hero: id, Mode: "focus"})
	if f.priorityTarget(tank, focus) != focus {
		t.Fatal("ignored explicit focus")
	}
	f.command(fieldOrder{Hero: id, Mode: "use_profile"})
	f.command(fieldOrder{Hero: id, Mode: "switch", Switch: "boss"})
	if f.priorityTarget(tank, focus) != focus {
		t.Fatal("normal leaked into boss")
	}
	f.command(fieldOrder{Hero: id, Mode: "protect"})
	if f.priorityTarget(tank, focus) != b {
		t.Fatal("ignored protect override")
	}
	f.handoff(tank)
	if f.priorityTarget(tank, focus) != focus {
		t.Fatal("overrode direct control")
	}
	f.handoff(healer)
	f.Shield = 0
	p := f.profilePair(tank).Boss
	if target := f.basicTarget(tank, focus, p, true); target != b {
		t.Fatal("did not attack healer's pursuer")
	}
	f.hit(b, tank, f.power(), "attack")
	if f.threatTarget(b, 0) != tank || f.priorityTarget(tank, focus) != a {
		t.Fatal("did not move on after recovering threat", b.Threat)
	}
	a.Threat[tank] = 100
	if f.priorityTarget(tank, focus) != focus || f.Target != focus.ID {
		t.Fatal("did not return to focus")
	}
}

func TestProtectAcrossFormation(t *testing.T) {
	f, focus := profileParty(t)
	f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 40, D: 40}}, nil)
	f.Foes = f.Foes[:3]
	focus.Threat[tank] = 100
	f.Members[tank] = focus.add(point{X: 1})
	f.Members[healer] = focus.add(point{X: 6.5})
	f.Members[striker] = focus.add(point{X: 5, Z: 2})
	f.handoff(healer)
	near, rear := &f.Foes[1], &f.Foes[2]
	near.point, near.Chasing, near.HP = focus.add(point{X: 1, Z: .8}), true, 100
	near.Threat[striker] = 45
	rear.point, rear.Chasing, rear.HP = focus.add(point{X: 10}), true, 100
	rear.Threat[healer] = 45
	if f.priorityTarget(tank, focus) != near {
		t.Fatal("out-of-range target displaced a legal attack")
	}
	if f.priorityInReach(tank, focus, true) != rear || f.tacticCard(tank).OrderTarget != rear.ID {
		t.Fatal("tank ignored an attacker behind the healer")
	}
	rear.Chasing = false
	if f.priorityInReach(tank, focus, true) != near {
		t.Fatal("tank approached an idle group")
	}
	rear.Chasing = true
	rear.X += 3
	if f.priorityInReach(tank, focus, true) != near {
		t.Fatal("tank ran past the pursuit limit")
	}
	rear.X -= 3
	start := f.anchor()
	for range 40 {
		if rear.dist(f.Members[tank]) < f.attackReach(tank) {
			break
		}
		f.move(.05)
	}
	if rear.dist(f.Members[tank]) >= f.attackReach(tank) || f.anchor() != start || f.Target != focus.ID {
		t.Fatal("failed to intercept without changing the player's target", f.Members)
	}
	rear.HP, rear.MaxHP = 900, 900
	for range 4 {
		if f.threatTarget(rear, 0) == tank {
			break
		}
		if f.basicTarget(tank, focus, f.profilePair(tank).Normal, true) != rear {
			t.Fatal("tank did not commit to the healer's attacker")
		}
		f.hit(rear, tank, f.power(), "attack")
	}
	if f.threatTarget(rear, 0) != tank || f.priorityInReach(tank, focus, true) != near {
		t.Fatal("failed to secure healer and move on to the other attacker", rear.Threat)
	}
}

func TestProtectPartyMarker(t *testing.T) {
	f, focus := profileParty(t)
	focus.Threat[tank] = 80
	f.handoff(healer)
	other := &f.Foes[1]
	other.point, other.HP, other.Chasing = focus.add(point{X: 4}), 100, true
	other.Threat[healer] = 60
	f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 30, D: 30}}, nil)
	check := func(want string) {
		t.Helper()
		before := other.Threat
		c := f.tacticCard(tank)
		if c.OrderTarget != want || (want != "" && c.OrderName != other.Name) || f.Target != focus.ID || before != other.Threat {
			t.Fatal("incorrect companion target", c.OrderTarget, c.OrderName, want, f.Target)
		}
	}
	check(other.ID)
	f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "hold"})
	check("")
	f.command(fieldOrder{Hero: f.Lineup[tank], Mode: "follow"})
	other.Returning = true
	check("")
	other.Returning = false
	f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 30, D: 30}}, []fieldRect{{point: focus.add(point{X: 2}), W: .8, D: 10}})
	check("")
	f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 30, D: 30}}, nil)
	f.Support[tank] = supportCast{fieldCast: fieldCast{"Guard", 1, 1}, Owner: f.Lineup[tank], ID: "guard"}
	check("")
	f.Support[tank] = supportCast{}
	check(other.ID)
	other.Threat[tank] = 100
	check("")
	other.Threat[tank] = 0
	f.Progress.HP[tank] = 0
	check("")
}

func TestProtectPartySave(t *testing.T) {
	f := marchingTrio(t)
	id := f.Lineup[tank]
	p := f.profilePair(tank).Boss
	p.Target = "protect"
	setProfile(t, f, tank, "boss", p)
	f.command(fieldOrder{Hero: id, Mode: "focus"})
	f = reloadOrders(t, f)
	f.handoff(healer)
	if f.targetPriority(tank) != "focus" || f.profilePair(tank).Boss.Target != "protect" {
		t.Fatal("lost saved order or profile")
	}
	f.command(fieldOrder{Hero: id, Mode: "use_profile"})
	f.command(fieldOrder{Hero: id, Mode: "switch", Switch: "boss"})
	if f.targetPriority(tank) != "protect" {
		t.Fatal("failed to resume boss protection")
	}
}

func TestProfileTargetSwitch(t *testing.T) {
	f, focus := profileParty(t)
	other := &f.Foes[1]
	other.point, other.HP, other.MaxHP, other.Chasing = focus.point, 40, 900, true
	id := f.Lineup[striker]
	pair := f.profilePair(striker)
	pair.Normal.Target, pair.Boss.Target = "wounded", "caster"
	setProfile(t, f, striker, "normal", pair.Normal)
	setProfile(t, f, striker, "boss", pair.Boss)
	check := func(want *foeState, mode, override string) {
		t.Helper()
		v := f.frame(false).Party[striker]
		if f.priorityTarget(striker, focus) != want || f.priorityInReach(striker, focus, true) != want || v.Priority != mode || v.Tactic.TargetOverride != override || f.Target != focus.ID {
			t.Fatalf("target mismatch mode=%s override=%s frame=%+v", mode, override, v)
		}
	}
	check(other, "wounded", "")
	other.Returning = true
	check(focus, "wounded", "")
	other.Returning = false
	other.Chasing = false
	check(focus, "wounded", "")
	other.Chasing = true
	f.Hunting = map[string]int{focus.ID: 1}
	check(focus, "caster", "")
	other.Remaining = .5
	check(other, "caster", "")
	f.command(fieldOrder{Mode: "focus", Hero: id})
	check(focus, "focus", "focus")
	f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "normal"})
	check(focus, "focus", "focus")
	f.command(fieldOrder{Mode: "use_profile", Hero: id})
	check(other, "wounded", "")
	f.command(fieldOrder{Mode: "caster", Hero: id})
	f.handoff(striker)
	check(focus, "focus", "caster")
	f.handoff(tank)
	check(other, "caster", "caster")
	f.command(fieldOrder{Mode: "use_profile", Hero: id})
	check(other, "wounded", "")
}

func TestProfileTargetPreservesCast(t *testing.T) {
	f, focus := profileParty(t)
	other := &f.Foes[1]
	other.point, other.HP, other.MaxHP, other.Chasing = focus.point, 400, 900, true
	p := f.profilePair(striker).Normal
	p.Target, p.Moves, p.Cooldowns, p.Damage, p.Avoid = "wounded", []string{"spark"}, "ready", true, false
	setProfile(t, f, striker, "normal", p)
	f.assist(.1, focus)
	queued := f.Support[striker]
	if queued.Remaining <= 0 || queued.Target != other.ID {
		t.Fatal("failed to start on wounded enemy", queued)
	}
	mana := f.Mana[striker]
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		if v.Target != focus.ID || v.Party[striker].Tactic.CastTarget != want {
			t.Fatal("wrong automated cast target", v.Target, v.Party[striker].Tactic.CastTarget, want)
		}
	}
	check(other.ID)
	f.command(fieldOrder{Mode: "focus", Hero: f.Lineup[striker]})
	f.handoff(striker)
	check(other.ID)
	f.assist(queued.Remaining+.01, focus)
	check("")
	if f.Mana[striker] != mana || f.Support[striker].Remaining > 0 || other.HP >= 400 || f.Target != focus.ID {
		t.Fatal("order redirected or repaid a channel", other.HP, focus.HP, f.Mana[striker])
	}
}

func TestProfileCastTarget(t *testing.T) {
	f, enemy := profileParty(t)
	enemy.Chasing = false
	f.cast("spark")
	f.selectTarget("clear")
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		if v.Target != "" || v.Party[striker].Tactic.CastTarget != want || v.Party[tank].Tactic.CastTarget != "" || v.Party[healer].Tactic.CastTarget != "" {
			t.Fatal("wrong manual cast target", v.Target, v.Party[striker].Tactic.CastTarget, want)
		}
	}
	check(enemy.ID)
	f.handoff(healer)
	if !f.Support[striker].Manual || f.Casting.Remaining > 0 {
		t.Fatal("manual cast did not transfer")
	}
	check(enemy.ID)
	enemy.Returning = true
	check("")
	enemy.Returning = false
	enemy.HP = 0
	check("")
	enemy.HP = 900
	f.Support[striker].Remaining = 0
	check("")
}

func TestProfileCastTargetVisibility(t *testing.T) {
	f, enemy := profileParty(t)
	cast := supportCast{fieldCast: fieldCast{"Casting", 1, 1}, Owner: f.Lineup[striker], ID: "spark", Target: enemy.ID}
	f.Support[striker] = cast
	f.Support[healer] = supportCast{fieldCast: cast.fieldCast, Owner: f.Lineup[healer], ID: "mend", Target: enemy.ID}
	f.Support[tank] = supportCast{fieldCast: cast.fieldCast, Owner: f.Lineup[tank], ID: "guard", Target: enemy.ID}
	if f.tacticCard(striker).CastTarget != enemy.ID || f.tacticCard(healer).CastTarget != "" || f.tacticCard(tank).CastTarget != "" {
		t.Fatal("expected only the hostile cast to show a target")
	}
	enemy.Chasing = false
	if f.tacticCard(striker).CastTarget != "" {
		t.Fatal("automated cast retained disengaged enemy")
	}
	enemy.Chasing = true
	at := enemy.point
	f.mesh = makeMesh([]fieldRect{{at, 12, 12}}, []fieldRect{{at.add(point{2, 0}), 1, 4}})
	f.Members[striker] = at.add(point{4, 0})
	if f.tacticCard(striker).CastTarget != "" {
		t.Fatal("cast revealed an enemy behind a wall")
	}
	f.Members[striker] = at
	f.Progress.HP[striker] = 0
	if f.tacticCard(striker).CastTarget != "" {
		t.Fatal("fallen companion kept a cast target")
	}
}

func TestProfileSafeStrike(t *testing.T) {
	for _, tc := range []string{"unclaimed", "over-cap", "wounded", "caster", "focus", "no-safe", "unsafe-bounce", "reserve", "unrestricted"} {
		t.Run(tc, func(t *testing.T) {
			f := marchingTrio(t)
			if tc == "unsafe-bounce" {
				f.unlock("kest")
				f.swap("kest")
			}
			f, focus := startProfileFight(t, f)
			other := &f.Foes[1]
			other.point, other.HP, other.MaxHP, other.Chasing = focus.point, 100, 900, true
			focus.Threat[tank] = 500
			p := f.profilePair(striker).Normal
			p.Target, p.Moves, p.Cooldowns = "wounded", []string{"spark"}, "ready"
			p.Damage, p.Avoid, p.Threat, p.Mana = true, true, 80, 0
			want := focus
			switch tc {
			case "over-cap":
				other.Threat[tank], other.Threat[striker] = 100, 100
			case "wounded":
				third := &f.Foes[2]
				third.point, third.HP, third.MaxHP, third.Chasing = focus.point, 400, 900, true
				third.Threat[tank] = 500
				want = third
			case "caster":
				p.Target = "caster"
				f.markCast(other, "Bell", 1, 2, focus.point)
			case "focus":
				f.command(fieldOrder{Mode: "focus", Hero: f.Lineup[striker]})
				focus.Threat[tank], other.Threat[tank] = 0, 500
				want = nil
			case "unsafe-bounce":
				bounce, _ := f.chainTarget(focus, striker, 0, nil, f.talentBalance(striker), 0)
				if f.hero(f.Lineup[striker]).ClassID != "chain" || !f.signatures() || bounce != other {
					t.Fatal("expected active focus with unsafe secondary")
				}
				want = nil
			case "no-safe":
				focus.Threat[tank] = 0
				want = nil
			case "reserve":
				p.Mana = 99
				want = nil
			case "unrestricted":
				p.Avoid = false
				want = other
			}
			setProfile(t, f, striker, "normal", p)
			mana := f.Mana[striker]
			skill := f.readinessAt(f.ability(f.tacticSkill("spark")), focus, true)
			f.assist(.1, focus)
			cast := f.Support[striker]
			if f.Target != focus.ID {
				t.Fatal("changed player focus", f.Target)
			}
			if want == nil {
				if cast.Remaining > 0 || f.Mana[striker] != mana || f.Cooldowns["spark"] > 0 {
					t.Fatal("spent an unsafe strike", cast, f.Mana[striker])
				}
				return
			}
			if cast.Remaining <= 0 || cast.Target != want.ID || f.Mana[striker] != mana-float64(skill.Cost) {
				t.Fatal("wrong strike", cast, want.ID, f.Mana[striker])
			}
			before := want.HP
			f.handoff(striker)
			f.assist(cast.Remaining+.01, focus)
			if want.HP >= before || f.Target != focus.ID || f.Mana[striker] != mana-float64(skill.Cost) || f.Support[striker].Remaining > 0 {
				t.Fatal("lost or repeated strike on handoff", want.HP, f.Target, f.Mana[striker])
			}
		})
	}
}

func TestProfileTargetSave(t *testing.T) {
	f := marchingTrio(t)
	id := f.Lineup[healer]
	f.command(fieldOrder{Mode: "caster", Hero: id})
	f = reloadOrders(t, f)
	if f.targetPriority(healer) != "caster" {
		t.Fatal("lost legacy preference")
	}
	pair := f.profilePair(healer)
	pair.Normal.Target, pair.Boss.Target = "nearest", "wounded"
	setProfile(t, f, healer, "normal", pair.Normal)
	setProfile(t, f, healer, "boss", pair.Boss)
	before := f.Profiles[id]
	bad := pair.Normal
	bad.Target = "idle"
	f.command(fieldOrder{Mode: "profile", Hero: id, Profile: &bad, Slot: "normal", Switch: "boss"})
	if !reflect.DeepEqual(before, f.Profiles[id]) {
		t.Fatal("partial invalid target edit")
	}
	f = reloadOrders(t, f)
	if !reflect.DeepEqual(before, f.Profiles[id]) || f.targetPriority(healer) != "caster" {
		t.Fatal("lost override on save")
	}
	f.command(fieldOrder{Mode: "use_profile", Hero: id})
	f = reloadOrders(t, f)
	if f.targetPriority(healer) != "nearest" || f.tacticCard(healer).TargetOverride != "" {
		t.Fatal("profile did not resume")
	}
	f.command(fieldOrder{Mode: "switch", Hero: id, Switch: "boss"})
	if f.targetPriority(healer) != "wounded" {
		t.Fatal("lost boss setting")
	}
}

// Taking the controls suspends both the companion's standing order and its
// automated move policy without altering either saved setting.
func TestProfileTargetLeaderAttack(t *testing.T) {
	f, focus := profileParty(t)
	other := &f.Foes[1]
	other.point, other.HP, other.MaxHP, other.Chasing, other.Timer = focus.point, 400, 900, true, 20
	f.command(fieldOrder{Mode: "wounded", Hero: f.Lineup[tank]})
	f.Attack[tank] = 0
	f.fight(.01)
	if focus.HP >= 900 || other.HP != 400 || f.Target != focus.ID {
		t.Fatal("standing order hijacked direct attack", focus.HP, other.HP)
	}
	f.handoff(healer)
	if f.priorityTarget(tank, focus) != other {
		t.Fatal("companion failed to resume")
	}
}

func TestProfileTargetEmergency(t *testing.T) {
	f, j := veteranGuardian(t)
	caster, focus := &f.Foes[j], &f.Foes[0]
	focus.point, focus.Chasing, focus.HP = caster.point, true, 1
	f.Target = focus.ID
	p := f.profilePair(tank).Boss
	p.Target, p.Moves = "wounded", []string{"interrupt", "guard"}
	setProfile(t, f, tank, "boss", p)
	f.handoff(healer)
	f.markCast(caster, "Bell", 1, 2, f.anchor())
	if f.priorityTarget(tank, focus) != focus {
		t.Fatal("expected selected low-health enemy")
	}
	f.assist(.1, focus)
	if caster.Remaining != 0 || f.Shield > 0 || f.Target != focus.ID {
		t.Fatal("lost urgent interrupt")
	}
}

// Exercise the attack loop, including the saved profile and its threat preview.
func TestCompanionSafeBasic(t *testing.T) {
	for _, tc := range []string{"unclaimed", "over-cap", "focus", "no-safe", "reserve", "support", "unrestricted", "nearest", "caster", "healer", "triage"} {
		t.Run(tc, func(t *testing.T) {
			f, focus := profileParty(t)
			i := striker
			if tc == "healer" || tc == "triage" {
				i = healer
			}
			p := f.profilePair(i).Normal
			p.Target, p.Damage, p.Avoid, p.Threat, p.Moves, p.Mana = "wounded", true, true, 80, []string{}, 0
			other := &f.Foes[1]
			other.point, other.HP, other.MaxHP, other.Chasing, other.Timer = focus.point, 100, 900, true, 20
			f.Members[i] = focus.point
			focus.Threat[tank] = 300
			want := focus
			switch tc {
			case "over-cap":
				other.Threat[tank], other.Threat[i] = 100, 100
			case "focus":
				p.Target = "focus"
				focus.Threat[tank], other.Threat[tank] = 0, 300
				want = nil
			case "no-safe":
				focus.Threat[tank] = 0
				want = nil
			case "reserve":
				p.Mana = 99
				want = nil
			case "support":
				p.Damage = false
				want = nil
			case "unrestricted":
				p.Avoid = false
				want = other
			case "nearest":
				p.Target = "nearest"
				focus.X += .4
			case "triage":
				p.Heal = 80
				f.Progress.HP[tank] = 5
			case "caster":
				focus.X += .4
				p.Target = "caster"
				f.markCast(other, "Bell", 1, 2, focus.point)
				f.markCast(focus, "Bell", 1, 2, focus.point)
			}
			setProfile(t, f, i, "normal", p)
			f.Attack[i] = 0
			f.fight(.01)
			if tc == "triage" {
				if f.Progress.HP[tank] <= 5 || f.decisions[healer] != "Healing" || focus.HP != 900 || other.HP != 100 {
					t.Fatal("missed basic heal", f.Progress.HP, f.decisions, focus.HP, other.HP)
				}
				return
			}
			if (focus.HP < 900) != (want == focus) || (other.HP < 100) != (want == other) || f.Target != focus.ID || (f.Attack[i] > 0) != (want != nil) {
				t.Fatalf("focus %d other %d decision %q timer %g", focus.HP, other.HP, f.decisions[i], f.Attack[i])
			}
		})
	}
}

func TestBasicRangeDoesNotLimitSkill(t *testing.T) {
	for _, i := range []int{tank, striker, healer} {
		f, focus := profileParty(t)
		if i == tank {
			f.handoff(healer)
		}
		f.command(fieldOrder{Mode: "wounded", Hero: f.Lineup[i]})
		f.Members[i] = focus.point
		other := &f.Foes[1]
		other.HP, other.MaxHP, other.Chasing = 100, 900, true
		reach := f.attackReach(i)
		for _, dir := range []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			other.point = focus.add(point{dir.X * reach, dir.Z * reach})
			if f.mesh.clear(focus.point, other.point) && other.dist(focus.point) >= reach && other.dist(focus.point) <= 8 {
				break
			}
		}
		if f.priorityTarget(i, focus) != other {
			t.Fatalf("slot %d lost preferred skill target at %g", i, other.dist(focus.point))
		}
		if f.basicTarget(i, focus, tacticProfile{}, false) != focus {
			t.Fatalf("slot %d ignored reachable enemy", i)
		}
		other.point = focus.point
		if f.basicTarget(i, focus, tacticProfile{}, false) != other {
			t.Fatalf("slot %d failed to resume wounded priority", i)
		}
	}
}

func TestProfileSpellReach(t *testing.T) {
	for _, mode := range []string{"caster", "wounded", "fallback", "focus", "outside", "idle"} {
		t.Run(mode, func(t *testing.T) {
			f, focus := profileParty(t)
			f.mesh = makeMesh([]fieldRect{{point: focus.point, W: 40, D: 40}}, nil)
			other := &f.Foes[1]
			other.point = f.Members[striker]
			reach := f.ability(f.tacticSkill("spark")).Range
			other.X += reach - .1
			other.HP, other.MaxHP, other.Chasing, other.Remaining = 50, 900, mode != "idle", 2
			other.Threat[tank], focus.Threat[tank] = 500, 500
			p := f.profilePair(striker).Normal
			p.Target, p.Moves, p.Cooldowns, p.Damage, p.Avoid = "wounded", []string{"spark"}, "ready", true, false
			want := other
			switch mode {
			case "caster":
				p.Target = "caster"
			case "fallback":
				p.Avoid = true
				focus.HP, focus.Threat[tank] = 25, 0
			case "focus":
				p.Target, want = "focus", focus
			case "outside":
				other.X += .2
				want = focus
			case "idle":
				want = focus
			}
			setProfile(t, f, striker, "normal", p)
			if f.basicTarget(striker, focus, p, false) != focus {
				t.Fatal("basic attack used spell range")
			}
			f.assist(combatStep, focus)
			cast := f.Support[striker]
			if cast.ID != "spark" || cast.Target != want.ID || f.Target != focus.ID {
				t.Fatalf("expected %s without retargeting leader, got %+v", want.ID, cast)
			}
			before := want.HP
			f.advanceSupport(striker, cast.Remaining)
			if want.HP >= before {
				t.Fatal("chosen spell failed to hit")
			}
		})
	}
}
