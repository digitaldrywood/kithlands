package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type frontierBand struct {
	name   string
	file   string
	levels []int
	jobs   []questDef
}

func frontierBands(t *testing.T) []frontierBand {
	t.Helper()
	bands := []frontierBand{
		{name: "wood", file: "field_walking_wood.json", levels: []int{20, 20, 20, 21, 21, 22, 22, 23, 20, 21, 22, 23, 24, 20, 21, 24, 25, 24, 25, 26, 28, 24, 25, 26, 27, 29}},
		{name: "shelf", file: "field_shelf.json", levels: []int{20, 20, 20, 21, 22, 23, 24, 25, 20, 21, 22, 23, 25, 21, 22, 24, 26, 26, 27, 28, 30, 26, 27, 28, 29, 30}},
	}
	for i := range bands {
		b := &bands[i]
		raw, err := os.ReadFile(filepath.Join(fieldShared, b.file))
		if err != nil {
			t.Fatal(err)
		}
		var data struct{ Jobs []struct{ Quest questDef } }
		if err = json.Unmarshal(raw, &data); err != nil {
			t.Fatal(err)
		}
		if len(data.Jobs) < 17 {
			t.Fatal("missing regional assignments", b.name)
		}
		prev := ""
		for k, row := range data.Jobs[:min(len(data.Jobs), len(b.levels))] {
			q := row.Quest
			if !strings.HasPrefix(q.ID, b.name+"_") || q.Level != 20 || q.XP < 1 || q.Gold < 1 {
				t.Fatal("review trial baseline", q.ID)
			}
			branch := k == 8 || k == 13 || k == 17 || k == 21
			if branch {
				prior := 2
				if b.name == "wood" {
					prior = 1
				}
				if k == 21 {
					prior = 7
				}
				prev = data.Jobs[prior].Quest.ID
			}
			q.After = prev
			if k > 0 && !branch && b.levels[k] < b.levels[k-1] {
				t.Fatal("inverted chain", q.ID)
			}
			prev = q.ID
			b.jobs = append(b.jobs, q)
		}
	}
	return bands
}

func frontierBandDir(t *testing.T) string {
	t.Helper()
	dir := trialBandDir(t)
	path := filepath.Join(dir, "field_combat.json")
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatal("expected a private copy of the trial rules")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var combat map[string]json.RawMessage
	if err = json.Unmarshal(raw, &combat); err != nil {
		t.Fatal(err)
	}
	var levels []int
	if err = json.Unmarshal(combat["levels"], &levels); err != nil || len(levels) != 20 {
		t.Fatal("missing trial thresholds", err)
	}
	delta := levels[19] - levels[18]
	change := delta - (levels[18] - levels[17])
	for len(levels) < 30 {
		delta += change
		levels = append(levels, levels[len(levels)-1]+delta)
	}
	if combat["levels"], err = json.Marshal(levels); err != nil {
		t.Fatal(err)
	}
	if raw, err = json.Marshal(combat); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func frontierRewards(bands []frontierBand, staggered, group bool) []questDef {
	var jobs []questDef
	for _, b := range bands {
		for k, q := range b.jobs {
			if !group && (k == 20 || q.ID == "wood_drawroot") {
				continue
			}
			if staggered {
				q.Level = b.levels[k]
			}
			jobs = append(jobs, q)
		}
	}
	slices.SortStableFunc(jobs, func(a, b questDef) int { return a.Level - b.Level })
	return jobs
}

func TestFrontierBandSupply(t *testing.T) {
	dir := frontierBandDir(t)
	bands := frontierBands(t)
	for _, b := range bands {
		xp, gold := 0, 0
		for _, q := range b.jobs {
			xp += q.XP
			gold += q.Gold
		}
		t.Logf("%s first %d authored assignments %d XP %d gold", b.name, len(b.jobs), xp, gold)
	}
	for _, run := range []struct {
		name             string
		selected         []frontierBand
		staggered, group bool
	}{
		{"flat", bands, false, true}, {"wood", bands[:1], true, false}, {"shelf", bands[1:], true, false}, {"solo", bands, true, false}, {"trio", bands, true, true},
	} {
		t.Run(run.name, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if run.group {
				f.unlock("rook")
				f.unlock("mira")
			}
			levels := f.rules.Levels
			if len(levels) != 30 || levels[19] != 13220 || levels[29] != 43120 {
				t.Fatal("unexpected forecast", levels)
			}
			f.awardXP(levels[19] - f.Progress.XP)
			if f.activeLevel() != 20 {
				t.Fatal("starting level")
			}
			jobs := frontierRewards(run.selected, run.staggered, run.group)
			claimed := map[string]bool{}
			supply := [31]int{}
			count := [31]int{}
			start := f.Progress.XP
			for _, q := range jobs {
				count[q.Level]++
				supply[q.Level] += q.XP
				if q.Level > f.activeLevel() {
					continue
				}
				if q.After != "" && !claimed[q.After] || claimed[q.ID] {
					t.Fatal("unfulfilled chain", q.ID, q.After)
				}
				credit, _ := f.awardQuestXP(q.Level, q.XP)
				if credit > q.XP || credit <= 0 {
					t.Fatal("invalid payment", q.ID)
				}
				claimed[q.ID] = true
			}
			for _, id := range f.Lineup[:f.Progress.Size] {
				if f.heroLevel(id) != f.activeLevel() {
					t.Fatalf("training gap for %s at %d", id, f.activeLevel())
				}
			}
			if run.name == "trio" {
				carry := 0
				for lv := 20; lv < 30; lv++ {
					cost := levels[lv] - levels[lv-1]
					available := supply[lv] + carry
					gap := max(0, cost-available)
					carry = max(0, available-cost)
					t.Logf("L%d jobs %d supply %d need %d carry %d unmet %d", lv, count[lv], supply[lv], cost, carry, gap)
				}
			}
			total := 0
			for _, n := range supply {
				total += n
			}
			cost := levels[29] - start
			t.Logf("%s spent %d/%d jobs, earned %d XP, reached L%d next short %d, supply before 30 %d/%d, unmet %d, terminal rewards %d", run.name, len(claimed), len(jobs), f.Progress.XP-start, f.activeLevel(), max(0, f.nextLevelXP()-f.Progress.XP), total-supply[30], cost, max(0, cost-total+supply[30]), supply[30])
			if len(claimed) == 0 || !run.staggered && len(claimed) != len(jobs) {
				t.Fatal("inconsistent regional eligibility")
			}
			path := filepath.Join(t.TempDir(), "frontier.json")
			if err = f.save(path); err != nil {
				t.Fatal(err)
			}
			reload, err := testGame(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if reload.Progress.XP != f.Progress.XP || reload.activeLevel() != f.activeLevel() {
				t.Fatal("lost projection after save")
			}
		})
	}
	if f := fresh(t); len(f.rules.Levels) != 15 {
		t.Fatal("unexpected live cap")
	}
}

func TestFrontierBandKit(t *testing.T) {
	dir := frontierBandDir(t)
	prior := fresh(t)
	proposeTwentyFromSave(t, prior)
	raw, err := os.ReadFile(filepath.Join(dir, "field_combat.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rules fieldRules
	if err = json.Unmarshal(raw, &rules); err != nil {
		t.Fatal(err)
	}
	book := prior.rules.Mastery.Trees
	book.Steps = slices.Clone(rules.Levels[9:])
	g := testGame(t)
	g.talentBand = &book
	g.chooseFounder = true
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave"})
	if f.creating || f.TalentPlan == nil || f.TalentPlan.OpenThrough != 30 {
		t.Fatal("no private talent schedule")
	}
	path := filepath.Join(t.TempDir(), "frontier-kit.json")
	comparisons, flat := 0, 0
	for lv := 20; lv <= 30; lv++ {
		f.awardXP(rules.Levels[lv-1] - f.Progress.XP)
		if f.heroLevel("alden") != lv || f.talentFrame("alden").Available != lv-9 {
			t.Fatal("talents stalled", lv)
		}
		if lv == 20 {
			continue
		}
		for _, hero := range f.heroes {
			for _, id := range hero.Paths {
				h := f.specialize(hero, id)
				for _, s := range f.economy.GearSlots {
					base := f.classPiece(h, s.ID)
					item := f.gearAtSerial(base.ID, 0, 0, lv, 112)
					start := f.gearAtSerial(base.ID, 0, 0, 20, 112)
					if !f.validAttributes(item, base) || item.Minimum > lv || item.Minimum < start.Minimum || item.armorRating()+item.powerRating() < start.armorRating()+start.powerRating() {
						t.Fatalf("invalid L%d %s %s %s", lv, h.ID, id, s.ID)
					}
					if item.itemAttributes == start.itemAttributes {
						flat++
					}
					comparisons++
				}
			}
		}
	}
	t.Logf("private levels 20–30 grant 11–21 points, %d/%d fixed-roll slot comparisons unchanged from 20, highest wear tier %d", flat, comparisons, f.wearTier(30).Level)
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.talentFrame("alden").Available != 21 || f.level() != 30 {
		t.Fatal("lost trial build")
	}
	if _, err = g.newField(fieldShared, path); err == nil {
		t.Fatal("private save accepted by live cap")
	}
}
