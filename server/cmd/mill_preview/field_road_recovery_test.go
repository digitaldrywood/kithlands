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

func TestRoadRecoveryQuay(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	landing, pilot := f.place("salt_out"), f.place(lightFerry)
	f.warpInFormation(landing.point)
	if f.onUpperRoad() {
		t.Fatal("unaffiliated visit")
	}
	f.questItem("done:shoal_post", 1)
	f.Leader = healer
	f.rest(&f.Progress)
	f.Mana[healer] = 60
	trialCheckpoint(p, dir)
	f = p.f
	if !f.onUpperRoad() || f.Mana[healer] >= 61 {
		t.Fatal("missed old licence on restart", f.Mana[healer])
	}
	for _, pt := range []point{landing.point, landing.point.add(pilot.point).mul(.5), pilot.point} {
		f.warpInFormation(pt)
		before := f.Mana[healer]
		_, _, regen, _, _ := f.memberBonuses(healer)
		f.fight(.25)
		want := f.rules.RoadRecovery.manaGain(before, (f.rules.ManaRecovery.Full+float64(regen))*.25)
		if !f.onUpperRoad() || math.Abs(f.Mana[healer]-before-want) > 1e-6 {
			t.Fatal("regeneration on transfer", pt, f.Mana[healer]-before, want)
		}
	}
	pierChoice(p.campaign, lightFerry, ":cross")
	p.visit("shoal_bunk")
	if f.Mana[healer] != 100 {
		t.Fatal("real bunk refused")
	}
	f.Mana[healer] = 60
	pierChoice(p.campaign, lightReturn, ":cross")
	if !f.onUpperRoad() || f.Mana[healer] >= 70 {
		t.Fatal("returning to quay", f.Mana[healer])
	}
	f.warpInFormation(f.place("salt_back").point)
	if f.onUpperRoad() {
		t.Fatal("affected Saltglass")
	}
	f.warpInFormation(landing.point)
	f.questItem("done:shoal_light", 1)
	if f.onUpperRoad() {
		t.Fatal("held past final return")
	}
}
