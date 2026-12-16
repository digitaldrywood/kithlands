package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldCurveMigration(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	f.Gold = 144
	f.give("iron", 3)
	f.rollGear("stonecut", 2)
	p := filepath.Join(t.TempDir(), "old-preview.json")
	for _, xp := range []int{0, 12, 24, 32, 100, 211, 216, 456} {
		f.Progress.XP = xp
		f.fieldGrowth = fieldGrowth{}
		f.game.rest(&f.Progress)
		level := f.Progress.level()
		if err := f.save(p); err != nil {
			t.Fatal(err)
		}
		b, err := f.newField(fieldShared, p)
		if err != nil {
			t.Fatal(err)
		}
		if b.level() != level || b.Progress != f.Progress || b.Gold != 144 || b.count("iron") != 3 || len(b.Equipment) != 1 {
			t.Fatalf("lost progress, xp=%d", xp)
		}
		if err = b.save(p); err != nil {
			t.Fatal(err)
		}
		again, err := f.newField(fieldShared, p)
		if err != nil || again.level() != level || again.XPCredit != b.XPCredit {
			t.Fatal("migration repeated")
		}
		if level < 10 {
			delta := b.nextLevelXP() - xp
			if delta <= 0 {
				t.Fatal("invalid next level")
			}
			before := b.Progress.HP[0]
			b.awardXP(delta)
			if b.level() != level+1 || b.Progress.HP[0] != before+hpPerLevel {
				t.Fatal("migration blocked advancement")
			}
		}
	}
}

func TestFixedDifficultyExperience(t *testing.T) {
	for gap, want := range []int{100, 100, 100, 100, 100, 100, 80, 60, 40, 20, 10, 10} {
		if got := questRewardXP(2+gap, 2, 100); got != want {
			t.Fatalf("quest gap %d: got %d, want %d", gap, got, want)
		}
	}
	for _, c := range [][3]int{{1, 1, 100}, {1, 2, 105}, {1, 8, 120}, {5, 1, 20}, {6, 1, 0}, {8, 4, 33}, {9, 4, 0}, {10, 5, 28}, {10, 4, 0}, {12, 7, 37}, {15, 9, 0}, {15, 10, 37}} {
		if got := killXP(c[0], c[1], 100); got != c[2] {
			t.Fatalf("level %d vs %d: got %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestFixedWorldAcrossLevels(t *testing.T) {
	f := fresh(t)
	type difficulty struct{ level, health, power int }
	patrols := make(map[string]difficulty)
	quests := make(map[string]int)
	check := func() {
		t.Helper()
		for _, e := range f.Foes {
			d := difficulty{e.Level, e.MaxHP, f.combatSpec(e.fieldEnemy).Power}
			if previous, ok := patrols[e.ID]; d.level < 1 || ok && d != previous {
				t.Fatalf("hero %d, patrol %s: got %v, expected %v", f.activeLevel(), e.ID, d, patrols[e.ID])
			}
			patrols[e.ID] = d
		}
		for _, q := range f.frame(false).Quests {
			if level, ok := quests[q.ID]; q.Level < 1 || ok && level != q.Level {
				t.Fatalf("hero %d, quest %s: got level %d, expected %d", f.activeLevel(), q.ID, q.Level, level)
			}
			quests[q.ID] = q.Level
		}
	}
	for i, threshold := range f.rules.Levels {
		f.awardXP(threshold - f.Progress.XP)
		if f.activeLevel() != i+1 {
			t.Fatalf("expected level %d, got %d", i+1, f.activeLevel())
		}
		check()
	}
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	check()
	t.Logf("%d patrols and %d journal entries across %d levels", len(patrols), len(quests), len(f.rules.Levels))
}

func TestEveryJournalLevel(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Lock = &lockRun{Phase: "done", Leg: 3, Captains: f.Lineup}
	f.questItem("done:"+lockQuest, 1)
	f.questItem("bells", 2)
	f.questItem("kill:boss", 1)
	type reward struct{ level, xp int }
	crossing, delta := f.wild.Crossing, f.wild.Delta.Tale
	expected := map[string]reward{
		lockQuest:   {f.court.Dock.Level, f.court.Dock.XP},
		bellQuest:   {f.reprise.Level, f.reprise.XP},
		crossing.ID: {crossing.Level, crossing.XP},
		delta.ID:    {delta.Level, delta.XP},
	}
	for _, book := range [][]questDef{f.questBook, f.court.Dock.Homecoming, f.memories} {
		for _, q := range book {
			expected[q.ID] = reward{q.Level, q.XP}
			f.questItem("accepted:"+q.ID, 1)
			if q.Companion == "" && q.After != "" {
				f.questItem("done:"+q.After, 1)
			}
		}
	}
	for _, r := range f.wild.Regions {
		expected[r.ID] = reward{r.Level, r.XP}
		expected[r.Hunt.Host] = reward{r.Level, r.Hunt.XP}
		f.questItem(r.Hunt.Host, 1)
	}
	for _, d := range f.storyDefs {
		expected[detourID(d.ID)] = reward{d.Detour.Level, d.Detour.XP}
	}
	for i, threshold := range f.rules.Levels {
		f.awardXP(threshold - f.Progress.XP)
		if f.activeLevel() != i+1 {
			t.Fatalf("expected hero level %d", i+1)
		}
		view := fieldFrame{}
		checkReach := func(rows []journalEntry) {
			if i != 0 {
				return
			}
			for _, q := range rows {
				if id, ok := strings.CutPrefix(q.Action, "use:"); ok && !f.near(f.place(id)) && !f.remoteQuestAction(q.Action) {
					t.Fatalf("%s allowed travel to %s", q.ID, id)
				}
			}
		}
		f.questFrame(&view)
		f.wildFrame(&view)
		checkReach(view.Quests)
		leader := f.Lineup[0]
		for _, d := range f.storyDefs {
			f.detourFrame(d, &view)
			f.Lineup[0] = d.ID
			f.Marks["completed_origin:"+d.ID] = 1
			for branch := range 2 {
				f.Marks["done:"+memoryID(d.ID, branch)] = 1
				f.Marks["done:"+memoryID(d.ID, 2)] = 1
				start := len(view.Quests)
				f.questFrame(&view)
				checkReach(view.Quests[start:])
				delete(f.Marks, "done:"+memoryID(d.ID, branch))
				delete(f.Marks, "done:"+memoryID(d.ID, 2))
			}
			delete(f.Marks, "completed_origin:"+d.ID)
		}
		f.Lineup[0] = leader
		seen := make(map[string]bool)
		for _, q := range view.Quests {
			want := expected[q.ID]
			if q.Level < 1 || q.Level > len(f.rules.Levels) || q.Level != want.level {
				t.Fatalf("hero %d, %s level %d, expected %d", i+1, q.ID, q.Level, want.level)
			}
			xp := questRewardXP(i+1, want.level, want.xp)
			if !strings.HasPrefix(q.Reward, fmt.Sprintf("%d XP", xp)) {
				t.Fatalf("hero %d, %s expected %d XP, got %q", i+1, q.ID, xp, q.Reward)
			}
			seen[q.ID] = true
		}
		for id := range expected {
			if !seen[id] {
				t.Errorf("hero %d missing %s", i+1, id)
			}
		}
		if t.Failed() {
			return
		}
	}
	t.Logf("%d journal entries across %d levels", len(expected), len(f.rules.Levels))
}

func TestVeteranValeRewards(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	e := f.foe("mill_bat")
	f.warp(e.point)
	before := f.Progress.XP
	f.hit(e, 0, e.HP+100, "attack")
	if e.HP > 0 || f.Progress.XP != before || e.Level != 1 {
		t.Fatal("gray bat changed experience or level", e.Level, e.HP, f.Progress.XP-before)
	}
	w := f.place("warden")
	f.warp(w.point)
	f.questSite(w)
	for _, q := range f.frame(false).Quests {
		if q.Level <= 0 {
			t.Fatal("missing fixed level", q.ID)
		}
		if q.ID == "letter" && (q.Level != 1 || q.Reward != "1 XP · 8 gold") {
			t.Fatal("wrong preview", q)
		}
	}
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	if !f.questAction("quest:letter") || f.Progress.XP != before+1 {
		t.Fatal("wrong veteran quest reward", f.Progress.XP-before)
	}
}
