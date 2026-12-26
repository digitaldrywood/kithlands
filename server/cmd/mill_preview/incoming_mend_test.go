package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// Check the wire representation as well as the typed view. A zero must clear
// the bar from the previous snapshot, not reserve space for an empty heal.
func mendSnapshot(t *testing.T, f *fieldSession) (amounts [enemyID]int) {
	t.Helper()
	hp, mana, shield, attack, events := f.Progress.HP, f.Mana, f.Shield, f.Attack, len(f.events)
	for i, m := range f.frame(false).Party {
		body, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var wire struct {
			Heal *int `json:"incoming_heal"`
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			t.Fatal(err)
		}
		if wire.Heal != nil {
			if *wire.Heal <= 0 || *wire.Heal > m.MaxHP-m.HP || m.HP <= 0 {
				t.Fatalf("invalid forecast %d for member %d at %d/%d", *wire.Heal, i, m.HP, m.MaxHP)
			}
			amounts[i] = *wire.Heal
		}
	}
	if hp != f.Progress.HP || mana != f.Mana || shield != f.Shield || attack != f.Attack || events != len(f.events) {
		t.Fatal("snapshot applied combat effects")
	}
	return
}

func TestLeaderHealReserve(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		combat, lethal, heal bool
	}{
		{"scratch", true, false, false},
		{"last point saves", true, true, true},
		{"resting", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := profileParty(t)
			f.transferLeadership(healer)
			f.Attack[healer], f.Mana[healer] = 0, 23
			for _, i := range []int{tank, striker} {
				_, plan := f.plan(i)
				for _, move := range plan.Moves {
					f.Cooldowns[move.Skill] = 20
				}
			}
			if !tc.combat {
				f.Foes, f.Target = nil, ""
			}
			maxHP := f.member(f.Progress, tank).MaxHP
			missing := 1
			if tc.lethal {
				f.markCast(e, "Strike", .6, 1, f.Members[tank])
				for e.Level = 3; e.Level <= 60; e.Level++ {
					damage := f.incomingDamage(e, tank, f.announcedPower(e), true, false)
					missing = maxHP - damage
					if missing <= 2 {
						break
					}
				}
				if missing < 1 || missing > 2 {
					t.Fatal("missing lethal fixture", missing)
				}
			}
			f.Progress.HP[tank] = maxHP - missing
			if tc.combat {
				member := f.frame(false).Party[tank]
				view := f.focusReadout()
				action := "shot"
				if tc.heal {
					action = "heal"
				}
				if member.ImpactLethal != tc.lethal || (member.AutoHealIn != nil) != tc.heal || view == nil || view.AutoAction != action {
					t.Errorf("lethal %t heal %v focus %+v", member.ImpactLethal, member.AutoHealIn, view)
				}
			}
			f.fight(combatStep)
			if (f.Progress.HP[tank] == maxHP) != tc.heal || (f.Mana[healer] < 23) != tc.heal || !tc.heal && f.Attack[healer] != healerAttackInterval {
				t.Fatalf("health %d/%d mana %.1f recovery %.1f", f.Progress.HP[tank], maxHP, f.Mana[healer], f.Attack[healer])
			}
		})
	}
}

func TestLeaderHealThreshold(t *testing.T) {
	for _, level := range []int{5, 50} {
		f := marchingTrio(t)
		trainToVeteranLevel(f, level)
		if f.heroLevel(f.Lineup[healer]) != level {
			t.Fatal("unexpected healer level", level)
		}
		f.rest(&f.Progress)
		e := &f.Foes[0]
		f.warp(e.point)
		e.Chasing = true
		p := f.profilePair(healer).Normal
		p.Heal = 100
		setProfile(t, f, healer, "normal", p)
		full := f.member(f.Progress, tank).MaxHP
		f.Progress.HP[tank] = full - 1
		if f.automaticPatient(healer, e, p.Heal) != tank {
			t.Fatal("ignored explicit companion threshold", level)
		}
		f.transferLeadership(healer)
		half := (f.healingAmount(healer, tank, basicHealAmount(level)) + 1) / 2
		for _, missing := range []int{half - 1, half} {
			f.Progress.HP[tank] = full - missing
			if (f.automaticPatient(healer, e, 100) == tank) != (missing == half) {
				t.Fatalf("level %d missing %d threshold %d", level, missing, half)
			}
		}
	}
}

func TestBasicHealReadiness(t *testing.T) {
	f, e := profileParty(t)
	f.Attack[healer] = 1.8
	check := func(slot int) float64 {
		t.Helper()
		hp, attack, mana := f.Progress.HP, f.Attack, f.Mana
		frame := f.frame(false)
		var delay float64
		for i, member := range frame.Party {
			if (member.AutoHealIn != nil) != (slot == i) || member.IncomingHeal != 0 {
				t.Fatalf("expected only basic heal on %d, got %+v", slot, member)
			}
			if i == slot {
				delay = *member.AutoHealIn
			}
		}
		if hp != f.Progress.HP || attack != f.Attack || mana != f.Mana {
			t.Fatal("preview changed combat state")
		}
		return delay
	}
	check(-1)
	f.Progress.HP[tank] /= 2
	normal := check(tank)
	f.Haste = .5
	if boosted := check(tank); boosted <= 0 || boosted >= normal {
		t.Fatal("unexpected timer", boosted, normal)
	}
	f.Mana[healer] = 6
	check(-1)
	f.Mana[healer] = 100
	f.Support[healer].Remaining = .4
	check(-1)
	f.Support[healer].Remaining = 0
	p := f.profilePair(healer).Normal
	p.Heal = 35
	setProfile(t, f, healer, "normal", p)
	check(-1)
	f.transferLeadership(healer)
	if check(tank) != f.focusReadout().AutoIn {
		t.Fatal("target and patient timers disagree")
	}
	f.Progress.HP[striker] = 1
	f.Progress.HP[tank] = f.member(f.Progress, tank).MaxHP
	f.Attack[healer] = 0
	if check(striker) != 0 {
		t.Fatal("ready basic heal should have no delay")
	}
	f.fight(combatStep)
	if f.Progress.HP[striker] <= 1 {
		t.Fatal("predicted recipient did not receive the basic heal")
	}
	e.Chasing = false
	check(-1)
}

func checkMendLanding(t *testing.T, f *fieldSession, resolve func()) {
	t.Helper()
	before := f.Progress.HP
	want := mendSnapshot(t, f)
	if want == [enemyID]int{} {
		t.Fatal("no predicted healing")
	}
	resolve()
	for i := range f.Progress.Size {
		if got := f.Progress.HP[i] - before[i]; got != want[i] {
			t.Fatalf("member %d healed %d, predicted %d", i, got, want[i])
		}
	}
	if got := mendSnapshot(t, f); got != [enemyID]int{} {
		t.Fatal("stale forecast after resolution", got)
	}
}

func TestDirectedMend(t *testing.T) {
	f := marchingTrio(t)
	f.rest(&f.Progress)
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] -= 5
	f.Target = f.Foes[0].ID
	target := f.Target
	before := f.Progress.HP
	mana := f.Mana
	for _, id := range []string{"mira", "brin", ""} {
		f.step(fieldCommand{Action: "mend:" + id}, f.last)
		if f.Progress.HP != before || f.Mana != mana || f.Cooldowns["mend"] > 0 {
			t.Fatal("invalid request spent resources", id, before, f.Progress.HP, mana, f.Mana, f.Cooldowns, f.Progress.Message)
		}
	}
	f.Target = target
	f.step(fieldCommand{Action: "mend:rook"}, f.last)
	if f.Progress.HP[striker] != before[striker]+5 || f.Progress.HP[tank] != before[tank] || f.Mana[healer] >= mana[healer] || f.Leader != tank || f.Target != target {
		t.Fatal("wrong patient", f.Progress.HP, f.Progress.Message)
	}
}

func TestDirectedMendHandoff(t *testing.T) {
	for _, full := range []bool{false, true} {
		f := marchingTrio(t)
		f.rest(&f.Progress)
		s := f.rules.BasicSkills["mend"]
		s.Duration = 1
		f.rules.BasicSkills["mend"] = s
		f.Progress.HP[tank] = 1
		f.Progress.HP[striker] -= 5
		f.castFor("mend", "rook")
		if got := mendSnapshot(t, f); got[striker] != 5 || got[tank] != 0 {
			t.Fatal("wrong initial projection", got)
		}
		f.handoff(striker)
		if full {
			f.Progress.HP[striker] += 5
		}
		if got := mendSnapshot(t, f); (got[tank] > 0) != full || (got[striker] > 0) == full {
			t.Fatal("wrong handoff projection", got)
		}
		checkMendLanding(t, f, func() { f.assist(1, nil) })
	}
}

func TestDirectedMendWall(t *testing.T) {
	f := aidBehindWall(t)
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] = 1
	mana := f.Mana
	f.castFor("mend", f.Lineup[tank])
	if f.Mana != mana || f.Casting.Remaining > 0 || f.Cooldowns["mend"] > 0 {
		t.Fatal("cast through wall")
	}
	f.castFor("mend", f.Lineup[striker])
	if got := mendSnapshot(t, f); got[striker] <= 0 || got[tank] > 0 {
		t.Fatal("bad group projection", got)
	}
	checkMendLanding(t, f, f.finishCast)
}

func TestIncomingMendBasic(t *testing.T) {
	f := marchingTrio(t)
	f.rest(&f.Progress)
	// Basic Mend normally resolves instantly. Give it a cast window in the
	// fixture only, so both triage decisions are observable before impact.
	s := f.rules.BasicSkills["mend"]
	s.Duration = 1
	f.rules.BasicSkills["mend"] = s
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] -= 5
	f.cast("mend")
	if got := mendSnapshot(t, f); got[tank] <= 0 || got[striker] != 0 {
		t.Fatal("basic triage", got)
	}
	f.Progress.HP[tank] = f.member(f.Progress, tank).MaxHP
	if got := mendSnapshot(t, f); got != [enemyID]int{0, 5, 0} {
		t.Fatal("did not retarget and cap at missing HP", got)
	}
	checkMendLanding(t, f, f.finishCast)
}

func TestIncomingMendRescue(t *testing.T) {
	f := marchingTrio(t)
	f.assignPlan(healer, 1)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	s := f.rules.BasicSkills["mend"]
	s.Duration = 1
	f.rules.BasicSkills["mend"] = s
	f.Progress.HP[tank] = 16
	f.Progress.HP[striker] = 11
	f.assist(.1, e)
	if got := mendSnapshot(t, f); got[tank] != 0 || got[striker] <= 0 {
		t.Fatal("expected Rescue on the ally below 45 percent", got)
	}
	checkMendLanding(t, f, func() { f.assist(1, e) })
}

func TestIncomingMendExpiry(t *testing.T) {
	for _, mode := range []string{"manual", "handoff", "auto"} {
		t.Run(mode, func(t *testing.T) {
			f, foe := profileParty(t)
			f.Progress.HP[striker] = 1
			wound := "wound:" + f.Lineup[striker]
			deep := "deep:" + f.Lineup[striker]
			full := f.projectMend(healer, false, "")[striker]
			f.Cooldowns[wound] = .2
			frame := f.frame(false)
			s := f.readiness(f.ability(f.tacticSkill("mend")))
			if got := f.mendForecast(s, frame.Party); got != recoveryForecast(frame.Party[striker], full) {
				t.Errorf("ready forecast %q, expected %d healing", got, full)
			}
			if mode == "auto" {
				setProfile(t, f, healer, "normal", f.profilePair(healer).Normal)
				f.assist(combatStep, foe)
			} else {
				f.cast("mend")
				if mode == "handoff" {
					f.handoff(striker)
				}
			}
			if gain := mendSnapshot(t, f)[striker]; gain != full || f.Cooldowns[wound] != .2 {
				t.Errorf("short wound forecast %d, expected %d with timers untouched", gain, full)
			}
			for range 10 {
				f.fight(combatStep)
			}
			f.Cooldowns[wound] = 1
			f.Cooldowns[deep] = .15
			normal := mendSnapshot(t, f)[striker]
			if normal <= 0 || normal >= full || f.Cooldowns[deep] != .15 {
				t.Fatalf("normal %d, full %d", normal, full)
			}
			checkMendLanding(t, f, func() {
				for range 17 {
					f.fight(combatStep)
				}
			})
		})
	}
}

func TestDirectedMendExpiry(t *testing.T) {
	f := marchingTrio(t)
	f.rest(&f.Progress)
	f.Attack[healer] = 1
	s := f.rules.BasicSkills["mend"]
	s.Duration = .4
	f.rules.BasicSkills["mend"] = s
	f.Progress.HP[striker] = 1
	full := f.frame(false).Party[striker].MendGain
	key := "wound:" + f.Lineup[striker]
	f.Cooldowns[key] = combatStep
	if got := f.frame(false).Party[striker].MendGain; got != full || full <= 0 {
		t.Fatalf("directed forecast %d, expected %d", got, full)
	}
	f.castFor("mend", f.Lineup[striker])
	f.Casting.Remaining = combatStep
	if got := mendSnapshot(t, f)[striker]; got != full {
		t.Fatalf("wound ending on impact reduced %d to %d", full, got)
	}
	f.Cooldowns[key] = 2 * combatStep
	if got := mendSnapshot(t, f)[striker]; got <= 0 || got >= full {
		t.Fatalf("wound outlasting impact did not reduce %d, got %d", full, got)
	}
	checkMendLanding(t, f, func() { f.fight(combatStep) })
}

func TestIncomingMendGroup(t *testing.T) {
	f := aidBehindWall(t)
	f.Progress.HP[striker] = 1
	f.Progress.HP[healer] -= 2
	f.cast("mend")
	full := mendSnapshot(t, f)
	if full[tank] != 0 || full[striker] <= 2 || full[healer] != 2 {
		t.Fatal("unexpected visible recipients", full)
	}
	f.Cooldowns["wound:"+f.Lineup[striker]] = 3
	if got := mendSnapshot(t, f); got[striker] <= 0 || got[striker] >= full[striker] {
		t.Fatal("wound did not reduce forecast", got)
	}
	checkMendLanding(t, f, f.finishCast)
}

func TestIncomingMendHandoff(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			f := aidBehindWall(t)
			f.Progress.HP[striker] = 8
			if mode == "manual" {
				f.cast("mend")
			} else {
				setProfile(t, f, healer, "normal", f.profilePair(healer).Normal)
				f.assist(.1, &f.Foes[0])
			}
			before := mendSnapshot(t, f)
			f.handoff(striker)
			f.handoff(healer)
			if got := mendSnapshot(t, f); got != before || got[striker] <= 0 || f.Support[healer].ID != "mend" {
				t.Fatalf("handoff changed forecast %v to %v", before, got)
			}
			f.Members[tank], f.Members[striker] = f.Members[striker], f.Members[tank]
			if got := mendSnapshot(t, f); got[striker] != 0 || got[tank] == 0 {
				t.Fatal("did not update line of sight", got)
			}
			checkMendLanding(t, f, func() { f.assist(f.Support[healer].Remaining, &f.Foes[0]) })
		})
	}
}

func TestIncomingMendStale(t *testing.T) {
	f, _ := profileParty(t)
	f.Progress.HP[tank] = 1
	f.cast("mend")
	if mendSnapshot(t, f)[tank] <= 0 {
		t.Fatal("missing manual forecast")
	}
	check := func() {
		t.Helper()
		if got := mendSnapshot(t, f); got != [enemyID]int{} {
			t.Fatal("stale forecast", got)
		}
	}
	f.Casting.Remaining = 0
	check()
	f.Casting.Remaining = 1
	f.CastID = "spark"
	check()
	f.CastID = "mend"
	f.handoff(striker)
	cast := &f.Support[healer]
	cast.Owner = f.Lineup[tank]
	check()
	cast.Owner = f.Lineup[healer]
	cast.Remaining = 0
	check()
	cast.Remaining = 1
	f.Progress.HP[tank] = 0
	check()
	f.Progress.HP[tank], f.Progress.HP[healer] = 1, 0
	check()
}

func nectarParty(t *testing.T) (*fieldSession, *foeState) {
	t.Helper()
	f := marchingTrio(t)
	f.unlock("oren")
	f.swap("oren")
	f.awardXP(3000)
	trainCore(t, f, "oren")
	for choice, path := range f.rules.Mastery.Trees.Techniques.Paths["bloom"] {
		if path.Effect == "nectar" {
			pulse(f, fieldCommand{Action: f.talentFrame("oren").Techniques[choice].Action})
		}
	}
	f.rest(&f.Progress)
	f.Progress.HP[tank] = 1
	f.Cooldowns["wound:"+f.Lineup[tank]] = 3
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing, e.HP, e.MaxHP = true, 1000, 1000
	f.Target = e.ID
	return f, e
}

func TestIncomingMendNectarThreat(t *testing.T) {
	f, e := nectarParty(t)
	f.clearWound(f.Lineup[tank])
	p := f.profilePair(healer).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 70
	setProfile(t, f, healer, "normal", p)
	delay := f.readiness(f.ability(f.tacticSkill("mend"))).Duration
	e.Threat[tank] = 31
	if !f.safeBloom(healer, p) || f.safeBloomAfter(healer, p, delay) {
		t.Fatal("expected the tank to lose its threat margin before impact")
	}
	f.Support[healer] = supportCast{Owner: f.Lineup[healer], ID: "mend", fieldCast: fieldCast{Remaining: delay}}
	f.decisions[healer] = "Healing"
	enemy := *e
	auto := f.incomingMend()
	manual := f.projectMendAfter(healer, false, "", delay)
	if manual[tank] <= auto[tank] || *e != enemy || f.decisions[healer] != "Healing" {
		t.Fatalf("manual %v, automatic %v, decision %q", manual, auto, f.decisions[healer])
	}
	checkMendLanding(t, f, func() {
		for left := delay; left > impactTolerance; left -= combatStep {
			e.decayThreat(combatStep)
			f.advanceSupport(healer, combatStep)
		}
	})
	if e.HP != enemy.HP {
		t.Fatal("automatic Bloom exceeded its threat limit")
	}
}

func TestIncomingMendNectar(t *testing.T) {
	f, e := nectarParty(t)
	f.cast("mend")
	if f.incomingNectar(healer, false, f.Casting.Remaining) <= 0 {
		t.Fatal("expected Nectar on an engaged target")
	}
	enemy := *e
	wound := "wound:" + f.Lineup[tank]
	delete(f.Cooldowns, wound)
	full := mendSnapshot(t, f)
	f.Cooldowns[wound] = combatStep
	if got := mendSnapshot(t, f); got != full || f.Cooldowns[wound] != combatStep {
		t.Fatalf("Nectar before wound expiry %v, expected %v at impact", got, full)
	}
	f.Cooldowns[wound] = 3
	checkMendLanding(t, f, func() {
		if *e != enemy {
			t.Fatal("preview applied offensive effects")
		}
		f.finishCast()
	})
}

func TestPotionIgnoresHealingBonuses(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(5020)
	trainNode(t, f, "mira", 0)
	weapon := f.rewardItem("linden", 2, 6)
	weapon.Equipped, weapon.OwnerID = true, "mira"
	f.Equipment = append(f.Equipment, weapon)
	f.rest(&f.Progress)
	f.Progress.Potions = 2
	potency := f.data.ConsumableByID(f.Potion).Value
	f.Progress.HP[healer] = 1
	if f.healingAmount(healer, healer, potency) <= potency || f.member(f.Progress, healer).MaxHP <= potency+1 {
		t.Fatal("expected a boosted healer with room for the whole potion")
	}
	before := partyFractions(f)
	for _, wounded := range []bool{false, true} {
		want := potency
		if wounded {
			f.Cooldowns["wound:mira"] = 15
			want -= (want*f.woundPercent("mira") + 50) / 100
		}
		delete(f.Cooldowns, "potion")
		f.Progress.HP[healer] = 1
		frame := f.frame(false)
		forecast := ""
		for _, skill := range frame.Skills {
			if skill.ID == "potion" {
				forecast = skill.Forecast
			}
		}
		f.cast("potion")
		if forecast != recoveryForecast(frame.Party[healer], want) || f.Progress.HP[healer] != 1+want || partyFractions(f) != before {
			t.Fatalf("wounded %t: forecast %q, healed %d, expected %d without spending healing fractions", wounded, forecast, f.Progress.HP[healer]-1, want)
		}
	}
}

func TestPotionForecast(t *testing.T) {
	f, _ := profileParty(t)
	f.Progress.Potions = 2
	forecast := func() string {
		t.Helper()
		hp, stock := f.Progress.HP, f.Progress.Potions
		frame := f.frame(false)
		if hp != f.Progress.HP || stock != f.Progress.Potions {
			t.Fatal("preview spent a potion or changed health")
		}
		for _, s := range frame.Skills {
			if s.ID != "potion" {
				if s.Potion != nil {
					t.Fatal("potion attached to", s.ID)
				}
				continue
			}
			want := -1
			if stock > 0 && s.Remaining == 0 {
				want = f.injured(f.Progress)
			}
			if s.Potion == nil || s.Potion.Count != stock || s.Potion.Recipient != want {
				t.Fatalf("potion preview %+v, want %d left and slot %d", s.Potion, stock, want)
			}
			return s.Forecast
		}
		t.Fatal("missing potion")
		return ""
	}
	if got := forecast(); got != "Living allies at full health" {
		t.Fatalf("healthy party: %q", got)
	}
	f.Progress.HP[1]--
	f.Progress.HP[healer] -= 2
	if got := forecast(); got != recoveryForecast(f.frame(false).Party[healer], 2) {
		t.Fatalf("overheal: %q", got)
	}
	f.Progress.HP[1] = 0
	f.Progress.HP[healer] = 1
	before := f.frame(false).Party[healer]
	got := forecast()
	f.cast("potion")
	gain := f.Progress.HP[healer] - before.HP
	if gain <= 0 || got != recoveryForecast(before, gain) || f.Progress.Potions != 1 || f.Progress.HP[1] != 0 {
		t.Fatalf("preview %q, restored %d", got, gain)
	}
	if want := fmt.Sprintf("%s +%d HP • 1 left", f.impactName(healer), gain); f.Progress.Message != want {
		t.Fatalf("potion result %q, want %q", f.Progress.Message, want)
	}
	if got := forecast(); got != "" {
		t.Fatal("recipient visible during cooldown", got)
	}
	delete(f.Cooldowns, "potion")
	f.Progress.Potions = 0
	if got := forecast(); got != "" {
		t.Fatalf("empty stock: %q", got)
	}
}

func TestMendForecast(t *testing.T) {
	f := aidBehindWall(t)
	f.rest(&f.Progress)
	forecast := func() string {
		t.Helper()
		hp, mana, events := f.Progress.HP, f.Mana, len(f.events)
		frame := f.frame(false)
		if hp != f.Progress.HP || mana != f.Mana || events != len(f.events) {
			t.Fatal("forecast changed combat")
		}
		for _, s := range frame.Skills {
			if s.ID == "mend" {
				return s.Forecast
			}
		}
		t.Fatal("missing mend")
		return ""
	}
	if got := forecast(); got != "Living allies at full health" {
		t.Fatalf("full health %q", got)
	}
	f.Progress.HP[tank] = 1
	if got := forecast(); got != "" {
		t.Fatalf("blocked %q", got)
	}
	f.Progress.HP[striker] -= 3
	m := f.member(f.Progress, striker)
	if got, want := forecast(), fmt.Sprintf("%s   +3 HP   ·   %d → %d / %d", m.Name, m.MaxHP-3, m.MaxHP, m.MaxHP); got != want {
		t.Fatalf("cap %q want %q", got, want)
	}
	f.Progress.HP[healer] -= 5
	if got := forecast(); got != "2 allies   ·   +8 HP total" {
		t.Fatalf("group %q", got)
	}
	f.Progress.HP[striker] = 1
	f.Cooldowns["wound:"+f.Lineup[striker]] = 3
	before := forecast()
	f.cast("mend")
	if got := forecast(); got != "" {
		t.Fatalf("pending cast %q", got)
	}
	hp := f.Progress.HP
	f.finishCast()
	gain := f.Progress.HP[striker] - hp[striker] + f.Progress.HP[healer] - hp[healer]
	if want := fmt.Sprintf("2 allies   ·   +%d HP total", gain); before != want {
		t.Fatalf("wound %q want %q", before, want)
	}
}

func TestDirectedMendFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_MEND_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_MEND_FIXTURE")
	}
	f := marchingTrio(t)
	f.rest(&f.Progress)
	f.handoff(healer)
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] -= 5
	f.FirstSteps = false
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
}

func TestDirectedMendPreview(t *testing.T) {
	duo := fresh(t)
	duo.unlock("rook")
	duo.Progress.HP[tank] = 1
	if got := duo.frame(false).Party[tank].MendPreview; got != "" {
		t.Fatal("missing healer advertised a mend", got)
	}
	f := marchingTrio(t)
	f.rest(&f.Progress)
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] -= 5
	hp, mana := f.Progress.HP, f.Mana
	party := f.frame(false).Party
	m := party[striker]
	want := fmt.Sprintf("Mend · +5 HP · %d → %d / %d", m.MaxHP-5, m.MaxHP, m.MaxHP)
	if m.MendGain != 5 || party[tank].MendGain <= 0 || party[healer].MendGain != 0 {
		t.Fatal("wrong party healing amounts", party)
	}
	if m.MendPreview != want || party[tank].MendPreview == "" || party[healer].MendPreview != "" || f.Progress.HP != hp || f.Mana != mana {
		t.Fatal("wrong directed preview", m.MendPreview, party[tank].MendPreview, party[healer].MendPreview)
	}
	f.castFor("mend", f.Lineup[striker])
	if f.Progress.HP[striker] != m.MaxHP || f.Progress.HP[tank] != 1 {
		t.Fatal("forecast disagrees with cast")
	}
	if got := f.frame(false).Party[tank]; got.MendPreview != "Mend is recharging." || got.MendGain != 0 {
		t.Fatal("expected cooldown", got)
	}
	blocked := aidBehindWall(t)
	if got := blocked.frame(false).Party[tank].MendPreview; got != "" {
		t.Fatal("group heal advertised individual targeting", got)
	}
	f = marchingTrio(t)
	f.rest(&f.Progress)
	f.mesh, f.Members = blocked.mesh, blocked.Members
	f.Progress.HP[tank] = 1
	f.Progress.HP[striker] -= 3
	blockedPatient := f.frame(false).Party[tank]
	if blockedPatient.MendGain != 0 {
		t.Fatal("offered healing through a wall")
	}
	hint := blockedPatient.MendPreview
	f.castFor("mend", f.Lineup[tank])
	if hint != "Mend · Mira needs a clear line to Alden." || hint != "Mend · "+f.Progress.Message {
		t.Fatal("blocked preview", hint, f.Progress.Message)
	}
}

func TestOrderedMendDeadline(t *testing.T) {
	for _, mode := range []string{"direct", "handoff", "parallel", "late", "automatic"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			f.Progress.HP[tank] = 1
			f.markCast(e, "Sweep", combatStep, 1, f.Members[tank])
			if mode == "parallel" {
				f.cast("spark")
			}
			f.castFor("mend", f.Lineup[tank])
			if mode == "handoff" || mode == "late" || mode == "automatic" {
				f.handoff(striker)
			}
			if mode == "direct" {
				f.Casting.Remaining = combatStep
			} else {
				if f.Support[healer].ID != "mend" || !f.Support[healer].Manual {
					t.Fatal("missing paid order", f.Support, f.Progress.Message)
				}
				f.Support[healer].Remaining = combatStep
				if mode == "late" {
					f.Support[healer].Remaining += .01
				}
				if mode == "automatic" {
					f.Support[healer].Manual = false
				}
			}
			gain := f.incomingMend()[tank]
			hit := f.impactLoss(tank, combatStep)
			if hit < 1 || gain < hit {
				t.Fatal("expected rescue opportunity", gain, hit)
			}
			want := 1 + gain - hit
			if mode == "late" || mode == "automatic" {
				want = 0
			}
			f.fight(combatStep)
			if got := f.Progress.HP[tank]; got != want {
				t.Fatalf("tank HP %d, want %d", got, want)
			}
		})
	}
}
