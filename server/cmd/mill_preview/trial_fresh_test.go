package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFreshTrialBrowser(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rules := trialBandDir(t)
	path, err := trialPreviewPath(root, "", "new")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	if filepath.Dir(dir) != filepath.Join(root, "level20") {
		t.Fatal("wrong trial directory")
	}
	g := trialGame20(t)
	h, err := g.fieldHandler(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	web := t.TempDir()
	browser := withWeb(h, web)
	step := func(slot, body string) fieldFrame {
		t.Helper()
		w := httptest.NewRecorder()
		browser.ServeHTTP(w, httptest.NewRequest("POST", "/step?slot="+slot, strings.NewReader(body)))
		var v fieldFrame
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil {
			t.Fatalf("step %d %.100s", w.Code, w.Body.String())
		}
		return v
	}
	if v := step("1", `{"init":true}`); !v.Creating || len(v.Party) != 0 || v.TrialXP != nil {
		t.Fatal("expected blank chooser")
	}
	if _, err = os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("empty slot saved")
	}
	if v := step("1", `{"action":"create:fenn:frost:Darby"}`); v.Creating || v.Level != 1 || v.XP != 0 || v.TrialXP != nil {
		t.Fatal("expected unassisted opening")
	}
	if v := step("2", `{"action":"create:kest:chain:Wren"}`); v.Creating || v.Level != 1 || v.TrialXP != nil {
		t.Fatal("missing independent slot")
	}
	if _, err := trialSource(path); err == nil {
		t.Fatal("fresh save offered for conversion")
	}
	if _, err := testGame(t).newField(fieldShared, path); err == nil {
		t.Fatal("trial loaded under public rules")
	}
	resume, err := trialPreviewPath(root, "", dir)
	if err != nil || resume != path {
		t.Fatal("resume", err)
	}
	h, err = trialGame20(t).fieldHandler(rules, resume)
	if err != nil {
		t.Fatal(err)
	}
	browser = withWeb(h, web)
	for slot, id := range map[string]string{"1": "fenn", "2": "kest"} {
		v := step(slot, `{"init":true}`)
		if v.Creating || v.Level != 1 || v.TrialXP != nil || len(v.Party) != 1 || v.Party[0].HeroID != id || !slices.ContainsFunc(v.Roster, func(hero fieldHero) bool {
			return hero.ID == id && hero.Talents != nil && hero.Talents.MaxPoints == 11 && hero.Talents.Conversion == nil
		}) {
			t.Fatalf("lost fresh founder %s", id)
		}
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	other, err := trialPreviewPath(root, "", "new")
	if err != nil || filepath.Dir(other) == dir {
		t.Fatal("reused trial", err)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
		t.Fatal("new trial changed previous save")
	}
}

func TestFreshTrialIsolation(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path, err := trialPreviewPath(root, "", "new")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	converted := filepath.Join(filepath.Dir(dir), "trial20-copy")
	if err := os.Mkdir(converted, 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := trialPreviewPath(root, converted, ""); err != nil || got != filepath.Join(converted, "trial.json") {
		t.Fatal("lost converted path")
	}
	for _, args := range [][2]string{{"", ""}, {converted, "new"}, {converted, dir}, {dir, ""}, {"", converted}, {"", root}} {
		if _, err := trialPreviewPath(root, args[0], args[1]); err == nil {
			t.Fatal("accepted conflicting trial", args)
		}
	}
	for _, bad := range []struct{ name, body string }{
		{"reserve.json", "{}"}, {"trial.json", "{}"}, {"fresh.json", `{"version":2}`},
		{"fresh.json.company-02.json", `{"version":2,"talent_plan":{"OpenThrough":15}}`},
		{"fresh.json.company-99.json", `{"version":2,"talent_plan":{"OpenThrough":20},"trial_reserve_id":"from-copy"}`},
	} {
		file := filepath.Join(dir, bad.name)
		if err := os.WriteFile(file, []byte(bad.body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := trialPreviewPath(root, "", dir); err == nil {
			t.Fatal("accepted incompatible trial", bad.name)
		}
		if got, err := os.ReadFile(file); err != nil || string(got) != bad.body {
			t.Fatal("rejected file changed")
		}
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(converted, "trial.json"), path); err != nil {
		t.Fatal(err)
	}
	if _, err := trialPreviewPath(root, "", dir); err == nil {
		t.Fatal("followed symlink")
	}
}
