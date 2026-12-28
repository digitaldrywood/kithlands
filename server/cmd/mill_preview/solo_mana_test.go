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
