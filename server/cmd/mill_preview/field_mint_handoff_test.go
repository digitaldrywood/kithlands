package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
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

func TestLegacyMintDeparture(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] + 597 - f.Progress.XP)
	for _, id := range []string{diveFinal, f.secondToll.mint.Jobs[0].Quest.After, mintStart, "salt_payroll", "salt_wages"} {
		f.questItem("done:"+id, 1)
	}
	f.questItem(mintWages, 1)
	f.warpInFormation(f.place(mintReturn).point)
	source := filepath.Join(t.TempDir(), "public.json")
	if err := f.save(source); err != nil {
		t.Fatal(err)
	}
	playConvertedMint(t, source, false)
}

func TestEarnedLegacyMintDeparture(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires the generated level 15 trio at camp")
	}
	playConvertedMint(t, filepath.Join(root, "trio183.json"), true)
}

func playConvertedMint(t *testing.T, source string, fromCamp bool) {
	t.Helper()
	original, err := trialSource(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, before, err := convertTrial20(t, source, root, dir)
	if err != nil {
		t.Fatal(err)
	}
	path, err := trialPreviewPath(root, folder, "")
	if err != nil {
		t.Fatal(err)
	}
	ledger := filepath.Join(folder, "reserve.json")
	reserve, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	g := trialGame20(t)
	convertedTrialReport(t, g, dir, path)
	open := func() trialXPReport {
		t.Helper()
		h, err := g.fieldHandler(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/step", bytes.NewBufferString(`{"init":true}`)))
		var v fieldFrame
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || w.Code != 200 || v.TrialXP == nil || v.Level != 15 || len(v.Party) != 3 {
			t.Fatalf("missing converted party and XP report on open, HTTP %d, %v", w.Code, err)
		}
		return *v.TrialXP
	}
	if loaded := open(); before.Company.Held == 0 || loaded.Company != before.Company || loaded.Credit != before.Credit {
		t.Fatal("lost original XP on opening", before, loaded)
	}
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.TalentPlan == nil || f.TalentPlan.OpenThrough != 20 || !f.done("salt_wages") || f.done("coal_wind") {
		t.Fatal("expected converted public Back pay save")
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, budget: &journeyBudget{}}
	p := &pilgrimage{campaign: c, path: path, trialDir: dir}
	if fromCamp {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
		pierChoice(c, mintLift, ":descend")
	}
	c.visit(mintReturn)
	for _, action := range []string{":compare", ":compare:ash", ":compare:track:ash"} {
		replyPier(c, mintReturn, action)
	}
	p.checkpoint("Legacy Mint choice")
	if p.v.Pinned != "coal_wind" || p.f.Marks["accepted:coal_wind"] != 0 {
		p.fail("lost the chosen route or accepted early")
	}
	mintGuide(p, "coal_wind", mintReturn, false)
	pierChoice(c, mintReturn, ":ascend")
	pilotCoal(p, false, 1, 1)
	after := open()
	gain := p.f.Progress.XP - before.Company.Active
	if gain <= 0 || !p.f.done("coal_wind") || after.Company.Active != p.f.Progress.XP || after.Company.Held != before.Company.Held || after.Company.Earned != before.Company.Earned+gain || after.Credit != before.Credit {
		t.Fatal("wrong balance after Orchard wages", before, after)
	}
	for id, hero := range before.Heroes {
		if got := after.Heroes[id]; got.Held != hero.Held || got.Earned != p.f.Masteries[id].Training+hero.Held {
			t.Fatal("lost training", id, hero, got)
		}
	}
	for file, data := range map[string][]byte{ledger: reserve, source: original} {
		if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, data) {
			t.Fatal("changed source or reserve", err)
		}
	}
	t.Logf("Converted company XP %d held %d active %d, earned %d after crossing, total %d", before.Company.Earned, before.Company.Held, before.Company.Active, gain, after.Company.Earned)
}
