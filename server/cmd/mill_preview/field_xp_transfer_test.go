package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type bandReserve struct {
	Version int
	Ceiling int
	Company int
	Heroes  map[string]int
}

func separateReserve(t *testing.T, f *fieldSession) (*fieldSession, bandReserve) {
	t.Helper()
	if len(f.rules.Levels) != 15 || f.CurveVersion != 1 {
		t.Fatal("reserve requires validated live progression")
	}
	projected := *f
	projected.Masteries = maps.Clone(f.Masteries)
	ceiling := f.rules.Levels[14] - f.XPCredit
	r := bandReserve{1, ceiling, max(0, f.Progress.XP-ceiling), map[string]int{}}
	projected.Progress.XP -= r.Company
	for id, track := range projected.Masteries {
		hold := max(0, track.Training-ceiling)
		if hold > 0 {
			r.Heroes[id] = hold
			track.Training -= hold
			projected.Masteries[id] = track
		}
		if projected.heroLevel(id) != f.heroLevel(id) {
			t.Fatalf("reserve changed %s before extension", id)
		}
	}
	return &projected, r
}

func TestReserveProjection(t *testing.T) {
	dir := trialBandDir(t)
	for _, xp := range []int{0, 1017, 1190, 4652, 5020, 7857, 8605, 20134} {
		t.Run(fmt.Sprint(xp), func(t *testing.T) {
			g := testGame(t)
			f := marchingTrio(t)
			f.unlock("brin")
			f.awardXP(xp - f.Progress.XP)
			hero := f.Masteries["alden"]
			hero.Rested = 23*restUnit + 93
			f.Masteries["alden"] = hero
			if xp >= 5020 {
				for n := range 7 {
					takeJourneyPoint(t, f, "alden", 0, n)
				}
			}
			root := t.TempDir()
			source := filepath.Join(root, "original.json")
			check := filepath.Join(root, "candidate.json")
			if err := f.save(source); err != nil {
				t.Fatal(err)
			}
			original, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(fieldShared, source)
			if err != nil {
				t.Fatal(err)
			}
			candidate, reserve := separateReserve(t, f)
			raw, err := json.Marshal(reserve)
			if err != nil {
				t.Fatal(err)
			}
			var r bandReserve
			if err = json.Unmarshal(raw, &r); err != nil {
				t.Fatal(err)
			}
			if err = candidate.save(check); err != nil {
				t.Fatal(err)
			}
			a, err := g.newField(dir, check)
			if err != nil {
				t.Fatal(err)
			}
			if a.level() != f.level() || a.Progress.XP+r.Company != f.Progress.XP || a.Lineup != f.Lineup || a.Gold != f.Gold || !maps.Equal(a.Marks, f.Marks) || !slices.Equal(a.Equipment, f.Equipment) {
				t.Fatal("changed expedition")
			}
			for id, old := range f.Masteries {
				track := a.Masteries[id]
				track.Training += r.Heroes[id]
				if track != old || a.heroLevel(id) != f.heroLevel(id) {
					t.Fatalf("changed hero %s", id)
				}
			}
			gain := a.nextLevelXP() - a.Progress.XP
			if gain < 1 {
				t.Fatal("migration skipped next level")
			}
			a.awardXP(gain - 1)
			if a.level() != f.level() {
				t.Fatal("promoted before earning the level")
			}
			if err = a.save(check); err != nil {
				t.Fatal(err)
			}
			a, err = g.newField(dir, check)
			if err != nil {
				t.Fatal(err)
			}
			a.awardXP(1)
			if a.level() != f.level()+1 || a.Progress.XP+r.Company != xp+gain {
				t.Fatal("post-reload XP mismatch")
			}
			after, err := os.ReadFile(source)
			if err != nil || !bytes.Equal(original, after) {
				t.Fatal("source changed")
			}
			t.Logf("lifetime %d next %d company reserve %d personal %v", xp, gain, r.Company, r.Heroes)
		})
	}
}
