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
	Credit  int
	Heroes  map[string]int
}

func separateReserve(t *testing.T, f *fieldSession) (*fieldSession, bandReserve) {
	t.Helper()
	if len(f.rules.Levels) != 15 || f.CurveVersion != 1 {
		t.Fatal("reserve requires validated live progression")
	}
	projected := *f
	projected.Masteries = maps.Clone(f.Masteries)
	ceiling := f.rules.Levels[14]
	credit := min(f.XPCredit, max(0, ceiling-f.Progress.XP))
	r := bandReserve{Version: 1, Ceiling: ceiling, Company: max(0, f.Progress.XP-ceiling), Credit: f.XPCredit - credit, Heroes: map[string]int{}}
	projected.XPCredit = credit
	if f.TalentPlan != nil {
		plan := *f.TalentPlan
		plan.Credit = maps.Clone(plan.Credit)
		for id, prior := range plan.Credit {
			if prior != f.XPCredit {
				t.Fatalf("unexpected conversion credit for %s", id)
			}
			plan.Credit[id] = credit
		}
		projected.TalentPlan = &plan
	}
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
	for _, fixture := range []struct {
		xp     int
		legacy bool
	}{{0, false}, {1017, false}, {1190, false}, {4652, false}, {5020, false}, {7857, false}, {8605, false}, {20134, false}, {216, true}, {4652, true}, {5020, true}, {8605, true}} {
		xp := fixture.xp
		t.Run(fmt.Sprintf("%d/legacy=%t", xp, fixture.legacy), func(t *testing.T) {
			g := testGame(t)
			f := marchingTrio(t)
			f.unlock("brin")
			if fixture.legacy {
				f.Progress.XP = 216
				f.fieldGrowth = fieldGrowth{}
				if err := f.migrateLevels(&f.expedition); err != nil || f.XPCredit <= 0 {
					t.Fatal("missing legacy level credit", err)
				}
				for _, id := range f.Lineup {
					track := f.Masteries[id]
					track.Training = 216
					f.Masteries[id] = track
				}
			}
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
			if a.level() != f.level() || a.Progress.XP+r.Company != f.Progress.XP || a.XPCredit+r.Credit != f.XPCredit || a.Lineup != f.Lineup || a.Gold != f.Gold || !maps.Equal(a.Marks, f.Marks) || !slices.Equal(a.Equipment, f.Equipment) {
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
			if a.level() != f.level()+1 || a.Progress.XP+r.Company != xp+gain || a.XPCredit+r.Credit != f.XPCredit {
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

func TestReserveTalentCredit(t *testing.T) {
	dir := trialBandDir(t)
	source := fresh(t)
	proposeTwentyFromSave(t, source)
	book := source.rules.Mastery.Trees
	g := testGame(t)
	g.talentBand = &book
	for _, xp := range []int{216, 4652, 5020, 8605} {
		t.Run(fmt.Sprint(xp), func(t *testing.T) {
			f := fresh(t)
			f.Progress.XP = 216
			f.fieldGrowth = fieldGrowth{}
			if err := f.migrateLevels(&f.expedition); err != nil || f.XPCredit <= 0 {
				t.Fatal("missing legacy conversion", err)
			}
			track := f.Masteries["alden"]
			track.Training = 216
			f.Masteries["alden"] = track
			f.awardXP(xp - 216)
			p := filepath.Join(t.TempDir(), "saved.json")
			if err := f.save(p); err != nil {
				t.Fatal(err)
			}
			base, err := g.newField(fieldShared, p)
			if err != nil {
				t.Fatal(err)
			}
			before := base.talentFrame("alden")
			credit := base.TalentPlan.Credit["alden"]
			if credit != f.XPCredit {
				t.Fatal("starting credit lost")
			}
			candidate, reserve := separateReserve(t, base)
			if base.TalentPlan.Credit["alden"] != credit {
				t.Fatal("source plan changed")
			}
			if err = candidate.save(p); err != nil {
				t.Fatal(err)
			}
			next, err := g.newField(dir, p)
			if err != nil {
				t.Fatal(err)
			}
			after := next.talentFrame("alden")
			if after.Spent != before.Spent || after.Available != before.Available || next.TalentPlan.Credit["alden"]+reserve.Credit != credit || next.level() != base.level() {
				t.Fatal("talent or company progression changed")
			}
		})
	}
}
