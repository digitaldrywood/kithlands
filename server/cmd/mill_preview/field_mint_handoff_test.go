package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWeaponStorageHandoff(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.awardXP(8605 - f.Progress.XP)
	for n := range 7 {
		takeJourneyPoint(t, f, "alden", 0, n)
	}
	f.storeGear(f.rollLimitedItem("stonecut", 1, 1, 15))
	f.commerce("equip:" + f.Equipment[0].ID)
	root := t.TempDir()
	source := filepath.Join(root, "public.json")
	if err := f.save(source); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	folder, report, err := convertTrial20(t, source, root, dir)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "trial.json")
	ledger := filepath.Join(folder, "reserve.json")
	held, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	g := trialGame20(t)
	trial, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if trial.level() != 15 || trial.talentFrame("alden").Spent != 7 || !slices.Equal(f.Equipment, trial.Equipment) || report.Company.Held != 8605-f.rules.Levels[14] {
		t.Fatal("public to trial", report)
	}
	trial.awardXP(trial.rules.Levels[19] - trial.Progress.XP)
	trial.warpInFormation(trial.place("inn").point)
	for level := 18; level <= 20; level++ {
		item := trial.rollLimitedItem("stonecut", 1, 1, level)
		item.Haste /= 2
		item.Ward /= 2
		trial.storeGear(item)
	}
	trial.commerce("equip:" + trial.Equipment[1].ID)
	trial.commerce("vault:deposit:" + trial.Equipment[2].ID)
	trial.swap("brin")
	trial.warpInFormation(trial.place("market").point)
	trial.commerce("outfit:alden:mail:" + trial.Equipment[2].ID)
	if len(trial.Equipment) != 3 || len(trial.Vault) != 1 || trial.Equipment[0].OwnerID != "" || trial.Equipment[1].OwnerID != "alden" || trial.Equipment[1].Equipped || trial.Equipment[2].PackID != "alden" {
		t.Fatal("required company, bench, mail and vault", trial.Lineup, trial.Progress.Message, trial.Equipment)
	}
	if err = trial.save(path); err != nil {
		t.Fatal(err)
	}
	check := func(state *fieldSession, level int) {
		t.Helper()
		if state.level() != level || !slices.Equal(state.Equipment, trial.Equipment) || !slices.Equal(state.Vault, trial.Vault) || state.TrialReserveID != trial.TrialReserveID || state.talentFrame("alden").Spent != 7 {
			t.Fatal("lost storage or training", level, state.level(), state.Equipment, state.Vault)
		}
	}
	loaded, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	check(loaded, 20)
	balance, err := loaded.trialXPBalance(held)
	if err != nil || balance.Company.Held != report.Company.Held || balance.Company.Earned != loaded.Progress.XP+report.Company.Held {
		t.Fatal("lost held experience", balance, err)
	}
	forecast := frontierBandDir(t)
	data, err := os.ReadFile(filepath.Join(forecast, "field_combat.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rules fieldRules
	if err = json.Unmarshal(data, &rules); err != nil {
		t.Fatal(err)
	}
	g.talentBand.Steps = slices.Clone(rules.Levels[9:])
	next, err := g.newField(forecast, path)
	if err != nil {
		t.Fatal(err)
	}
	check(next, 20)
	next.awardXP(rules.Levels[20] - next.Progress.XP)
	probe := filepath.Join(root, "forecast.json")
	if err = next.save(probe); err != nil {
		t.Fatal(err)
	}
	next, err = g.newField(forecast, probe)
	if err != nil {
		t.Fatal(err)
	}
	check(next, 21)
	for file, original := range map[string][]byte{source: raw, ledger: held} {
		if after, err := os.ReadFile(file); err != nil || !bytes.Equal(original, after) {
			t.Fatal("modified source or reserve", file, err)
		}
	}
	for level := 21; level <= 24; level++ {
		weapon := next.rollLimitedItem("stonecut", 1, 1, level)
		weapon.Haste /= 2
		weapon.Ward /= 2
		err := next.restoreItems([]fieldItem{weapon})
		if (err == nil) != (level < 24) {
			t.Errorf("prior forecast secondary L%d: %v", level, err)
		}
	}
}
