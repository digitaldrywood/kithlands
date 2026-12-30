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
		{name: "wood", file: "field_walking_wood.json", levels: []int{20, 20, 20, 21, 21, 22, 22, 23, 20, 21, 22, 23, 24, 20, 21, 24, 25, 24, 25, 26, 28, 24, 25, 26, 27, 29, 21, 22, 23, 23, 28, 26, 20, 21, 22}},
		{name: "shelf", file: "field_shelf.json", levels: []int{20, 20, 20, 21, 22, 23, 24, 25, 20, 21, 22, 23, 25, 21, 22, 24, 26, 26, 27, 28, 30, 26, 27, 28, 29, 30, 22, 22, 23, 23, 25, 23, 24}},
		{name: "basin", file: "field_basin.json", levels: []int{24, 24, 24, 25, 25, 26, 25, 25, 26, 27, 28, 29, 29, 26}},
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
		if len(data.Jobs) != len(b.levels) {
			t.Fatalf("%s has %d assignments and %d forecast levels", b.name, len(data.Jobs), len(b.levels))
		}
		prev := ""
		for k, row := range data.Jobs {
			q := row.Quest
			if !strings.HasPrefix(q.ID, b.name+"_") || q.Level != 20 || q.XP < 1 || q.Gold < 1 {
				t.Fatal("review trial baseline", q.ID)
			}
			branch := b.name != "basin" && (k == 8 || k == 13 || k == 17 || k == 21 || k == 26 || k == 29)
			if q.ID == "wood_tokens" {
				branch = true
				prev = "wood_sills"
			} else if q.ID == woodPullQuest {
				branch = true
				prev = "wood_pip"
			} else if q.ID == shelfKnock {
				branch = true
				prev = shelfWatch
			} else if q.ID == shelfPost {
				branch = true
				prev = shelfBell
			} else if q.ID == woodDewQuest {
				branch = true
				prev = "wood_graft"
			} else if q.ID == "basin_wrap" || q.ID == sieveQuest {
				branch = true
				prev = "basin_tide"
			} else if branch {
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
	projectFrontierGear(t, dir)
	return dir
}

func frontierRewards(bands []frontierBand, staggered, group bool) []questDef {
	var jobs []questDef
	for _, b := range bands {
		for k, q := range b.jobs {
			if !group && (k == 20 || q.ID == "wood_drawroot" || q.ID == "basin_jaw") {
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
		{"flat", bands, false, true}, {"wood", bands[:1], true, false}, {"shelf", bands[1:2], true, false}, {"solo", bands, true, false}, {"trio", bands, true, true},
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
				if q.ID == "basin_fry" && !claimed["wood_sills"] && !claimed[shelfWatch] {
					t.Fatal("missing passage to the Basin")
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

func frontierDependencies(t *testing.T, f *fieldSession, bands []frontierBand) {
	t.Helper()
	runtime := map[string]string{}
	for _, jobs := range [][]coalJob{f.secondToll.wood.Jobs, f.secondToll.shelf.Jobs, f.secondToll.basin.Jobs} {
		for _, j := range jobs {
			runtime[j.Quest.ID] = j.Quest.After
		}
	}
	for _, b := range bands {
		for _, q := range b.jobs {
			after, exists := runtime[q.ID]
			expected := q.After
			if q.ID == "shelf_parallax" {
				expected = diveFinal
			}
			if !exists || after != expected {
				t.Fatalf("%s forecast requires %q, live trial requires %q", q.ID, expected, after)
			}
		}
	}
}

func TestFrontierPassageWithoutRepeats(t *testing.T) {
	dir := frontierBandDir(t)
	bands := frontierBands(t)
	for _, party := range []bool{false, true} {
		for _, iron := range []bool{false, true} {
			for _, rescue := range []string{"", "shelf_gust", "shelf_squall"} {
				paths := [][]string{{shelfKnock, shelfDecoy}}
				if !iron && rescue == "" {
					paths = append(paths, nil, []string{"wood_plumb", "wood_scions", "wood_head"}, []string{woodWhale, shelfWhale})
				}
				for _, skip := range paths {
					f, err := testGame(t).newField(dir, "")
					if err != nil {
						t.Fatal(err)
					}
					frontierDependencies(t, f, bands)
					if party {
						f.unlock("rook")
						f.unlock("mira")
					}
					f.awardXP(f.rules.Levels[19] - f.Progress.XP)
					f.rest(&f.Progress)
					start := f.Progress.XP
					claimed := map[string]bool{}
					fought := map[string]bool{}
					fight := func(id string) int {
						e := f.foe(id)
						if id == "" || fought[id] || e == nil {
							t.Fatal("inaccessible or repeated fight", id)
						}
						fought[id] = true
						before := f.Progress.XP
						gray := e.Level <= grayThrough(f.activeLevel())
						f.hit(e, 0, 1<<18, "attack")
						if e.HP != 0 || gray && f.Progress.XP != before || !gray && f.Progress.XP <= before {
							t.Fatal("unexpected first kill credit", id, gray, f.Progress.XP-before)
						}
						return f.Progress.XP - before
					}
					required, optional, quests := 0, 0, 0
					guards := map[string][]string{}
					f.questItem(tallowNets, 2)
					for i, j := range f.secondToll.shelf.Jobs {
						if i >= mereRace {
							break
						}
						for n := range j.Steps {
							site := f.shelfStep(i, n).Site
							if enemy := f.secondToll.shelf.Bell.Guards[site]; enemy != "" {
								guards[j.Quest.ID] = append(guards[j.Quest.ID], enemy)
							}
						}
					}
					guards["wood_thimble"] = []string{spoolThief}
					check := func(level int) {
						margin := f.Progress.XP - f.rules.Levels[level-1]
						t.Logf("skip=%v L%d party=%d iron=%t rescue=%q quests=%d XP=%d required=%d optional=%d margin=%d", skip, level, f.Progress.Size, iron, rescue, len(claimed), quests, required, optional, margin)
						if margin < 0 || f.Progress.XP-start != quests+required+optional {
							t.Fatalf("level %d requires extra credit", level)
						}
					}
					passed := 20
					for _, q := range frontierRewards(bands, true, party) {
						if q.Level > passed && q.Level <= 26 {
							check(q.Level)
							passed = q.Level
						}
						if q.Level > 26 {
							break
						}
						if slices.Contains(skip, q.ID) {
							continue
						}
						if f.activeLevel() < q.Level || claimed[q.ID] || q.After != "" && !claimed[q.After] {
							t.Fatal("unavailable or repeated quest", q.ID)
						}
						if q.ID == "basin_fry" && !claimed["wood_sills"] && !claimed[shelfWatch] {
							t.Fatal("no route to White Reed Basin")
						}
						switch q.ID {
						case "wood_sills":
							f.questItem(yokeGuard, 2)
							f.revivePatrol(yokeBat)
							required += fight(yokeBat)
						case "wood_hoop":
							if iron {
								optional += fight(yardWolf)
							}
						case "shelf_sling":
							if rescue != "" {
								optional += fight(rescue)
							}
						case shelfDecoy:
							f.callLaunch(3)
							for _, id := range launchFoes {
								required += fight(id)
							}
						case "basin_jaw":
							f.questItem(basinTrap, 1)
							f.revivePatrol(basinWeirjaw)
							required += fight(basinWeirjaw)
						}
						for _, enemy := range guards[q.ID] {
							required += fight(enemy)
						}
						credit, _ := f.awardQuestXP(q.Level, q.XP)
						quests += credit
						claimed[q.ID] = true
					}
					for _, id := range []string{"shelf_beak", "shelf_warden", "shelf_hound", "shelf_press", "shelf_soot", "shelf_brine", spoolThief} {
						if !fought[id] {
							t.Fatal("missing gate", id)
						}
					}
					if passed != 26 || fought["shelf_pitch"] || fought[basinWeirjaw] != party {
						t.Fatal("unexpected frontier route", fought)
					}
					for _, id := range skip {
						if claimed[id] {
							t.Fatal("skipped work credited", id)
						}
					}
					if claimed[shelfDecoy] != (fought[launchFoes[0]] && fought[launchFoes[1]]) {
						t.Fatal("missing slip guards")
					}
					check(27)
				}
			}
		}
	}
}

func frontierGame(t *testing.T, dir string) (*game, fieldRules) {
	t.Helper()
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
	return g, rules
}

func TestFrontierBandKit(t *testing.T) {
	dir := frontierBandDir(t)
	g, rules := frontierGame(t, dir)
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
					if item.Minimum != f.wearTier(lv).Level || (item.Might+item.Fortitude == start.Might+start.Fortitude) != (lv == 21) {
						t.Fatal("unexpected tier", lv, item)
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
