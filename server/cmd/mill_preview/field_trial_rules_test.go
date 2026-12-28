package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func trialBandDir(t *testing.T) string {
	t.Helper()
	f := fresh(t)
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	proposeTwenty(t, f)
	root, err := filepath.Abs(fieldShared)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		src, dst := filepath.Join(root, entry.Name()), filepath.Join(dir, entry.Name())
		var key string
		var value any
		switch entry.Name() {
		case "field_combat.json":
			key, value = "levels", f.rules.Levels
		case "field_economy.json":
			key, value = "wear_tiers", f.economy.WearTiers
		default:
			if err := os.Symlink(src, dst); err != nil {
				t.Fatal(err)
			}
			continue
		}
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		var data map[string]json.RawMessage
		if err = json.Unmarshal(raw, &data); err != nil {
			t.Fatal(err)
		}
		if data[key], err = json.Marshal(value); err != nil {
			t.Fatal(err)
		}
		if raw, err = json.Marshal(data); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(dst, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestTrialBandBoundary(t *testing.T) {
	live := fresh(t)
	live.awardXP(live.rules.Levels[14] - live.Progress.XP)
	path := filepath.Join(t.TempDir(), "trial.json")
	if err := live.save(path); err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	g := testGame(t)
	g.chooseFounder = true
	newly, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if newly.level() != 1 || f.level() != 15 || !slices.Equal(f.rules.Levels[15:], []int{6300, 7760, 9400, 11220, 13220}) {
		t.Fatal("wrong trial band")
	}
	for level := 16; level <= 20; level++ {
		f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
		if err = f.save(path); err != nil {
			t.Fatal(err)
		}
		f, err = g.newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		if f.level() != level || f.heroLevel(f.Lineup[f.Leader]) != level {
			t.Fatalf("lost level %d", level)
		}
	}
	if len(live.rules.Levels) != 15 || live.level() != 15 {
		t.Fatal("production curve changed")
	}
}
