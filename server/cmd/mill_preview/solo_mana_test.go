package main

import (
	"math"
	"path/filepath"
	"testing"
)

func soloManaFight(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.changeClass("alden:spring")
	startProfileFight(t, f)
	return f
}

func TestSoloHealingPause(t *testing.T) {
	f := soloManaFight(t)
	f.Progress.HP[0] /= 2
	f.cast("mend")
	seconds := f.rules.ManaRecovery.Seconds
	if f.healingPause() != seconds {
		t.Fatal("completed heal did not pause mana", f.healingPause())
	}
	f.tickCooldowns(1.25)
	f = reloadOrders(t, f)
	if !f.inBattle() || f.healingPause() != seconds-1.25 {
		t.Fatal("lost healing pause on reload", f.Cooldowns)
	}
	f.Attack[0] = 30
	f.Mana[0] = 0
	f.fight(.25)
	if f.Mana[0] != 0 {
		t.Fatal("recovered during healing pause", f.Mana)
	}
	f.tickCooldowns(f.healingPause() - .025)
	f.spendMana(0, 1)
	skill := f.ability(f.tacticSkill("mend"))
	f.Mana[0] = float64(skill.Cost) - 2
	_, _, bonus := f.bonus(0)
	rate := f.rules.ManaRecovery.Casting + float64(bonus)
	if eta := f.readiness(skill).ManaIn; math.Abs(eta-(.025+2/rate)) > .00001 {
		t.Fatal("wrong cooldown forecast", eta)
	}
	before := f.Mana[0]
	f.fight(.05)
	if math.Abs(f.Mana[0]-before-.025*rate) > .00001 {
		t.Fatal("partial frame credited wrong rate", f.Mana[0]-before)
	}
	f.Progress.HP[0] = 1
	f.Attack[0] = 0
	f.fight(combatStep)
	if f.Progress.HP[0] <= 1 || f.healingPause() != seconds {
		t.Fatal("automatic heal did not renew pause", f.Mana, f.Cooldowns)
	}
	f.recall()
	if f.healingPause() != 0 || f.inBattle() || f.Mana[0] != fieldMaxMana {
		t.Fatal("recall retained restrictions", f.Cooldowns)
	}
}

func TestSoloHealingPauseSources(t *testing.T) {
	f := soloManaFight(t)
	f.directHeal(0, 0, 10)
	if f.healingPause() != 0 {
		t.Fatal("overheal triggered pause")
	}
	f.Progress.HP[0] = 1
	f.restoreHealth(0, 0, 1, true, "drain")
	f.restoreHealth(0, 0, 1, true, "")
	f.heal(0, 0, 1)
	f.Progress.Potions = 1
	f.cast("potion")
	if f.Progress.Potions != 0 || f.healingPause() != 0 {
		t.Fatal("indirect recovery or item triggered pause", f.Progress.Message)
	}
	f.Progress.HP[0] = 1
	f.directHeal(0, 0, 1)
	f.Foes[0].Chasing = false
	f.warp(f.rules.Spawn)
	f.Mana[0] = 0
	_, _, bonus := f.bonus(0)
	full := f.rules.ManaRecovery.Full + float64(bonus)
	if f.healingPause() == 0 || f.manaDelay(0, full, bonus) != 1 {
		t.Fatal("combat pause affected out-of-combat forecast")
	}
	f.fight(.1)
	if math.Abs(f.Mana[0]-.1*full) > .00001 {
		t.Fatal("combat pause affected rest", f.Mana)
	}
	party, _ := profileParty(t)
	party.Progress.HP[0] = 1
	party.castMend(3, false)
	if party.Progress.HP[0] <= 1 || party.Cooldowns[soloHealingPause] != 0 {
		t.Fatal("party heal changed solo timer")
	}
}

func TestSoloHealingPauseTide(t *testing.T) {
	f := fresh(t)
	if !f.beginSolo("fenn") {
		t.Fatal("could not enter Tideglass")
	}
	startProfileFight(t, f)
	f.awardXP(f.rules.Levels[5])
	f.Progress.HP[0] = 1
	f.Tide = &tidePulse{Hero: "fenn", Owner: 0, Ticks: 1, Next: 1}
	f.directHeal(0, 0, 1)
	hp := f.Progress.HP[0]
	f.tickCooldowns(1)
	remaining := f.healingPause()
	f.tideTick(1)
	if f.Progress.HP[0] <= hp || f.healingPause() != remaining {
		t.Fatal("tide pulse renewed pause")
	}
}

func TestSoloHealingPauseSave(t *testing.T) {
	f := fresh(t)
	path := filepath.Join(t.TempDir(), "mana.json")
	for _, bad := range []float64{-1, f.rules.ManaRecovery.Seconds + 1} {
		f.Cooldowns[soloHealingPause] = bad
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		if _, err := testGame(t).newField(fieldShared, path); err == nil || err.Error() != "invalid solo healing pause" {
			t.Fatalf("malformed pause %v: %v", bad, err)
		}
	}
}

func TestPartyHealingRelay(t *testing.T) {
	f, _ := profileParty(t)
	f.Progress.HP[tank] /= 2
	f.castMend(3, false)
	seconds := f.rules.ManaRecovery.Seconds
	if f.partyHealingPause(healer) != seconds || f.partyHealingPause(tank) != 0 || f.partyHealingPause(striker) != 0 {
		t.Fatal("wrong mana timer owner", f.Cooldowns)
	}
	f.tickCooldowns(1.25)
	profile := f.profilePair(healer).Normal
	profile.Damage = !profile.Damage
	setProfile(t, f, healer, "normal", profile)
	f.transferLeadership(healer)
	f = reloadOrders(t, f)
	if f.Leader != healer || f.partyHealingPause(healer) != seconds-1.25 || f.profilePair(healer).Normal.Damage != profile.Damage {
		t.Fatal("lost healer state on reload", f.Leader, f.Cooldowns)
	}
	f.transferLeadership(tank)
	f.Foes = nil
	f.Target = ""
	f.Attack = [3]float64{30, 30, 30}
	f.Mana = [3]float64{}
	f.fight(.25)
	if f.Mana[healer] != 0 || f.Mana[tank] == 0 || f.Mana[striker] == 0 || f.partyHealingPause(healer) != seconds-1.5 {
		t.Fatal("recovery leaked across handoff", f.Mana)
	}
	f.recall()
	if f.partyHealingPause(healer) != 0 {
		t.Fatal("recall retained heal timer")
	}
}

func TestPartyHealingForecast(t *testing.T) {
	for _, inCombat := range []bool{false, true} {
		f, _ := profileParty(t)
		if !inCombat {
			f.Foes = nil
			f.Target = ""
		}
		f.Equipment = append(f.Equipment, fieldItem{ID: "moon", Slot: "neck", Mana: 2, OwnerID: f.Lineup[healer], Equipped: true})
		_, _, bonus := f.bonus(healer)
		if bonus != 2 {
			t.Fatal("missing recovery gear", bonus)
		}
		f.Progress.HP[tank]--
		f.directHeal(healer, tank, 2)
		hold := f.rules.ManaRecovery.Seconds
		f.tickCooldowns(hold - .025)
		f.spendMana(healer, 1)
		s := f.ability(f.tacticSkill("mend"))
		f.Mana[healer] = float64(s.Cost) - .03
		if eta := f.readiness(s).ManaIn; math.Abs(eta-.015) > 1e-7 {
			t.Fatal("missed bonus during pause", eta)
		}
		base := f.rules.ManaRecovery.Full
		if inCombat {
			base = f.rules.ManaRecovery.Casting
		}
		rate := float64(bonus) + base
		f.Mana[healer] = float64(s.Cost) - .05 - rate*.025
		if eta := f.readiness(s).ManaIn; math.Abs(eta-.05) > 1e-7 {
			t.Fatal("incorrect partial tick forecast", inCombat, eta)
		}
		f.fight(.05)
		if math.Abs(f.Mana[healer]-float64(s.Cost)) > 1e-7 {
			t.Fatal("forecast mismatched recovery", inCombat, f.Mana[healer], s.Cost)
		}
	}
}

func TestPartyHealingSources(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.rest(&f.Progress)
	f.directHeal(healer, tank, 4)
	f.Progress.HP[tank] = 1
	f.directHeal(striker, tank, 2)
	f.restoreHealth(healer, tank, 1, true, "")
	f.heal(healer, tank, 1)
	if f.partyHealingPause(healer) > 0 || f.partyHealingPause(striker) > 0 {
		t.Fatal("full, indirect or non-healer recovery started a timer")
	}
	before := f.Progress.HP[tank]
	f.Mana[healer] = 50
	f.fight(combatStep)
	if f.Progress.HP[tank] <= before || f.partyHealingPause(healer) != f.rules.ManaRecovery.Seconds {
		t.Fatal("missing automatic recovery delay", f.Progress.HP, f.Cooldowns)
	}
	f.tickCooldowns(.75)
	f.directHeal(healer, tank, 2)
	if f.partyHealingPause(healer) != f.rules.ManaRecovery.Seconds {
		t.Fatal("second heal did not renew timer")
	}
	path := filepath.Join(t.TempDir(), "party.json")
	for _, bad := range []float64{-1, f.rules.ManaRecovery.Seconds + 1} {
		f.Cooldowns[partyHealingKey+f.Lineup[healer]] = bad
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		if _, err := testGame(t).newField(fieldShared, path); err == nil || err.Error() != "invalid party healing pause" {
			t.Fatalf("malformed pause %v: %v", bad, err)
		}
	}
}
