package main

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func reloadOrders(t *testing.T, f *fieldSession) *fieldSession {
	t.Helper()
	path := filepath.Join(t.TempDir(), "career.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestProfileCareerRoundTrip(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.assignPlan(tank, 0)
	normal := f.profilePair(tank).Normal
	normal.Moves = []string{}
	normal.Target = "wounded"
	normal.Evade, normal.Damage, normal.Mana = false, false, 99
	setProfile(t, f, tank, "normal", normal)
	boss := f.profilePair(tank).Boss
	boss.Target = "caster"
	boss.Moves = f.moveOptions(f.Company[tank].Role)
	slices.Reverse(boss.Moves)
	boss.Threat, boss.Heal, boss.Cooldowns = 88, 37, "boss"
	setProfile(t, f, tank, "boss", boss)
	f.command(fieldOrder{Hero: "alden", Mode: "switch", Switch: "boss"})
	original := f.Profiles["alden"]
	f.changeClass("alden:spring")
	if f.Lineup[healer] != "alden" || f.tacticCard(healer).Active != "preset" {
		t.Fatal("old career leaked into healer")
	}
	restored := reloadOrders(t, f)
	if !samePartyOrders(f, restored) {
		t.Fatal("career orders changed on reload")
	}
	delete(restored.CareerOrders, "alden")
	if samePartyOrders(f, restored) {
		t.Fatal("missing tank archive went undetected")
	}
	f.assignPlan(healer, 1)
	newPlan := f.profilePair(healer).Normal
	newPlan.Target = "nearest"
	newPlan.Mana, newPlan.Heal, newPlan.Threat, newPlan.Cooldowns = 48, 81, 52, "ready"
	setProfile(t, f, healer, "normal", newPlan)
	asHealer := f.Profiles["alden"]
	f = reloadOrders(t, f)
	f.changeClass("alden:cleave")
	if mode, exists := f.Doctrine["alden"]; !exists || mode != 0 {
		t.Fatal("explicit Manual preset lost")
	}
	if f.Lineup[tank] != "alden" || !reflect.DeepEqual(original, f.Profiles["alden"]) || f.tacticCard(tank).Active != "boss" {
		t.Fatal("lost tank priorities", f.Profiles)
	}
	f.command(fieldOrder{Hero: "alden", Mode: "switch", Switch: "normal"})
	if p, ok := f.activeProfile(tank); !ok || p.Moves == nil || len(p.Moves) != 0 {
		t.Fatal("empty move list changed", p)
	}
	f = reloadOrders(t, f)
	f.changeClass("alden:spring")
	if f.Doctrine["alden"] != 1 || !reflect.DeepEqual(f.Profiles["alden"], asHealer) {
		t.Fatal("lost healer settings")
	}
	f.changeClass("alden:chain")
	if _, ok := f.Doctrine["alden"]; ok {
		t.Fatal("new career inherited preset")
	}
	if _, ok := f.Profiles["alden"]; ok {
		t.Fatal("new career inherited moves")
	}
}

func TestProfileLegacyCareer(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	pair := f.profilePair(tank)
	pair.Switch = "normal"
	pair.Normal.Moves = []string{}
	pair.Normal.Mana = 91
	pair.Boss.Moves = f.moveOptions(f.Company[tank].Role)
	f.changeClass("alden:spring")
	// Old saves sometimes retained a tank profile on a retrained healer.
	f.Profiles = map[string]profilePair{"alden": pair}
	f = reloadOrders(t, f)
	if _, active := f.activeProfile(healer); active || f.tacticCard(healer).Switch != "preset" {
		t.Fatal("hidden tank automation active on healer")
	}
	// Editing this job before changing back must not erase the earlier pair.
	edit := f.profilePair(healer).Normal
	edit.Mana = 62
	setProfile(t, f, healer, "normal", edit)
	f = reloadOrders(t, f)
	f.changeClass("alden:cleave")
	if !reflect.DeepEqual(pair, f.Profiles["alden"]) {
		t.Fatal("returning career lost old settings")
	}
	f = reloadOrders(t, f)
	if p, active := f.activeProfile(tank); !active || p.Mana != 91 {
		t.Fatal("lost legacy orders")
	}
}

func TestProfileReserveCareer(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	p := f.profilePair(tank).Boss
	p.Threat, p.Heal, p.Mana = 71, 64, 65
	setProfile(t, f, tank, "boss", p)
	f.swap("brin")
	f.changeClass("alden:spring")
	if f.Lineup[tank] != "brin" || f.hero("alden").ClassID != "spring" {
		t.Fatal("expected a reserve career change")
	}
	f = reloadOrders(t, f)
	f.changeClass("alden:cleave")
	f.swap("alden")
	if f.Lineup[tank] != "alden" || !reflect.DeepEqual(f.tacticCard(tank).Boss, p) {
		t.Fatal("reserve lost custom boss orders")
	}
	if _, ok := f.Profiles["brin"]; ok {
		t.Fatal("reserve orders transferred to replacement")
	}
}
