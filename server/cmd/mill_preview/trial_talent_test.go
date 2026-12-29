package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestEarnedTrialTalents(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the earned post-Mint trio183.json directory")
	}
	p, _ := earnedDrillFrom(t, fieldShared, filepath.Join(root, "trio183.json"), "legacy")
	p.visit("camp")
	for n := range 7 {
		takeJourneyPoint(t, p.f, "alden", 0, n)
	}
	original := p.f.Masteries["alden"]
	gold := p.f.Gold
	if err := p.f.save(p.path); err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	folder, expected, err := convertTrial20(t, p.path, t.TempDir(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if expected.Company.Held == 0 || expected.Heroes["alden"].Held == 0 {
		t.Fatal("expected earned overflow")
	}
	path := filepath.Join(folder, "trial.json")
	ledger := filepath.Join(folder, "reserve.json")
	raw, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	restart := func() http.Handler {
		t.Helper()
		g := trialGame20(t)
		g.trialReport = func(f *fieldSession) *trialXPReport {
			report, err := f.trialXPBalance(raw)
			if err != nil {
				t.Fatal(err)
			}
			return &report
		}
		h, err := g.fieldHandler(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	h := restart()
	step := func(slot, action string) fieldFrame {
		t.Helper()
		body, err := json.Marshal(fieldCommand{Init: action == "", Action: action})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/step?slot="+slot, bytes.NewReader(body)))
		var v fieldFrame
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		if err = json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	view := func(action string) *talentView {
		t.Helper()
		v := step("1", action)
		if !reflect.DeepEqual(v.TrialXP, &expected) || v.Gold != gold || v.Level != 15 {
			t.Fatal("XP, gold or level changed", v.TrialXP, v.Gold, v.Level)
		}
		for _, hero := range v.Roster {
			if hero.ID == "alden" && hero.Talents != nil {
				return hero.Talents
			}
		}
		t.Fatal("missing founder talents")
		return nil
	}
	preview := func(v *talentView, mode string) *talentCampView {
		t.Helper()
		if v.Conversion == nil || v.Conversion.Mode != mode || v.Conversion.Open == "" {
			t.Fatal("missing camp offer", mode)
		}
		panel := view(v.Conversion.Open).Conversion
		if panel == nil || panel.Before == nil || panel.After == nil || panel.Confirm == "" || panel.Cancel == "" {
			t.Fatal("missing confirmation", mode)
		}
		return panel
	}
	legacy := func(v *talentView) {
		t.Helper()
		if v.Spent != 7 || v.MaxPoints != 51 || len(v.Techniques) == 0 || !v.Techniques[0].Learned {
			t.Fatal("lost original ranks")
		}
	}
	v := view("")
	legacy(v)
	offer := preview(v, "rebuild")
	if offer.Before.Spent != 7 || offer.After.Available != 6 || offer.After.MaxPoints != 11 {
		t.Fatal("incorrect comparison")
	}
	legacy(view(offer.Cancel))
	legacy(view(offer.Confirm))
	offer = preview(view(""), "rebuild")
	v = view(offer.Confirm)
	if v.Spent != 0 || v.Available != 6 || v.TechniqueRank != 0 {
		t.Fatal("free rebuild failed")
	}
	if len(v.Choices) == 0 || v.Choices[0].Action == "" {
		t.Fatal("no opening talent")
	}
	v = view(v.Choices[0].Action)
	if v.Spent != 1 || v.Available != 5 {
		t.Fatal("trial purchase failed")
	}
	if v := step("2", "create:kest:chain:Wren:laurel:123255"); v.Creating || v.Level != 1 || v.TrialXP != nil {
		t.Fatal("failed to create independent company")
	}
	h = restart()
	v = view("")
	if v.Spent != 1 || v.MaxPoints != 11 {
		t.Fatal("trial rank lost on restart")
	}
	legacy(view(preview(v, "restore").Confirm))
	h = restart()
	v = view("")
	legacy(v)
	v = view(preview(v, "resume").Confirm)
	if v.Spent != 1 || v.Conversion != nil {
		t.Fatal("trial not resumed")
	}
	h = restart()
	if v = view(""); v.Spent != 1 || v.MaxPoints != 11 || v.Conversion != nil || v.Available != 5 {
		t.Fatal("resumed build lost on restart")
	}
	second := step("2", "")
	if second.TrialXP != nil || second.Level != 1 || second.Creating {
		t.Fatal("second company did not reload independently")
	}
	if !slices.ContainsFunc(second.Roster, func(hero fieldHero) bool {
		return hero.ID == "kest" && hero.Talents != nil && hero.Talents.MaxPoints == 11 && hero.Talents.Available == 0 && hero.Talents.Conversion == nil
	}) {
		t.Fatal("fresh founder did not get new schedule")
	}
	if after, err := os.ReadFile(ledger); err != nil || !bytes.Equal(after, raw) {
		t.Fatal("reserve changed", err)
	}
	old, err := testGame(t).newField(fieldShared, p.path)
	if err != nil || !reflect.DeepEqual(old.Masteries["alden"], original) || old.TalentPlan != nil {
		t.Fatal("changed original save", err)
	}
}
