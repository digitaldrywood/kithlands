package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoadRecovery(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, false)
	f := p.f
	if f.onUpperRoad() {
		t.Fatal("reduced recovery at Tamsin")
	}
	f.warpInFormation(f.place("coal_camp").point)
	if !f.onUpperRoad() {
		t.Fatal("missing Orchard rule")
	}
	r := f.rules.RoadRecovery
	full := f.member(f.Progress, 0).MaxHP
	ceiling := full * r.Health / 100
	f.Progress.HP[0] = ceiling - 1
	f.recoverBetweenFights()
	f.recoverBetweenFights()
	if f.Progress.HP[0] != ceiling {
		t.Fatal("wrong health ceiling", f.Progress.HP[0])
	}
	f.Mana[0] = float64(r.Reserve) - .25
	_, _, regen, _, _ := f.memberBonuses(0)
	gain := (f.rules.ManaRecovery.Full + float64(regen)) * .25
	expected := .25 + (gain-.25)*float64(r.Rate)/100
	if delay := f.manaDelay(0, expected, regen); math.Abs(delay-.25) > 1e-6 {
		t.Fatal("wrong mana forecast through reserve", delay)
	}
	before := f.Mana[0]
	f.fight(.25)
	if math.Abs(f.Mana[0]-before-expected) > 1e-6 {
		t.Fatal("wrong mana recovery through reserve", f.Mana[0], before, expected)
	}
	f.give("watch_pie", 1)
	f.give("water", 1)
	f.startSupply("watch_pie")
	f.advanceSupply(f.supply.Duration)
	if f.Progress.HP[0] != full || f.MealPulses == 0 {
		t.Fatal("food failed to restore health or grant pulses")
	}
	f.Progress.HP[0] = ceiling
	pulses := f.MealPulses
	f.recoverBetweenFights()
	if f.Progress.HP[0] <= ceiling || f.MealPulses != pulses-1 {
		t.Fatal("lost food bonus above ceiling")
	}
	f.startSupply("water")
	f.advanceSupply(f.supply.Duration)
	if f.Mana[0] != fieldMaxMana {
		t.Fatal("drinking stopped at reserve", f.Mana[0])
	}
	trialCheckpoint(p, dir)
	f = p.f
	if !f.onUpperRoad() || f.Progress.HP[0] <= ceiling || f.Mana[0] != fieldMaxMana {
		t.Fatal("supplies lost on reload")
	}
	f.warpInFormation(f.place("shoal_pilot").point)
	if !f.onUpperRoad() {
		t.Fatal("missing Islands rule")
	}
	f.give("water", 1)
	for _, item := range f.frame(false).Inventory {
		if item.ID == "water" && strings.Contains(item.Description, fmt.Sprintf(r.Drink, r.Reserve)) {
			return
		}
	}
	t.Fatal("missing water guidance")
}

func TestRoadRecoveryLimits(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.warpInFormation(f.place("coal_camp").point)
	if f.onUpperRoad() {
		t.Fatal("affected public travel")
	}
	p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "travel.json")}
	trialCheckpoint(p, trialBandDir(t))
	if p.f.onUpperRoad() {
		t.Fatal("affected first visit at level 14")
	}
	f.awardXP(f.nextLevelXP() - f.Progress.XP)
	if f.onUpperRoad() {
		t.Fatal("affected public cap")
	}
}
