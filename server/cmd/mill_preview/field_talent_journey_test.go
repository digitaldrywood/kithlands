package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

func prototypeTalentLevels(t *testing.T, f *fieldSession) {
	t.Helper()
	levels := slices.Clone(f.rules.Levels)
	for len(levels) < 60 {
		n := len(levels)
		levels = append(levels, levels[n-1]+levels[14]-levels[13])
	}
	b := &f.rules.Mastery.Trees
	old := *b
	b.Steps = slices.Clone(levels[9:])
	b.Techniques.Steps = slices.Clone(old.Techniques.Steps)
	for i, xp := range old.Techniques.Steps {
		b.Techniques.Steps[i] = b.Steps[old.points(xp)-1]
	}
	f.rules.Levels = levels
	if err := b.checkTechniques(f.heroes); err != nil {
		t.Fatal(err)
	}
}

func journeyTalentNode(path, spent int) int {
	tree, offset := path, spent
	switch {
	case path == 3:
		tree, offset = spent%3, spent/3
	case spent >= 31:
		tree, offset = (path+1)%3, spent-31
	}
	for local, ranks := range [...]int{5, 3, 2, 5, 3, 5, 2, 2, 2, 0, 1, 1} {
		if offset < ranks {
			return talentIndex(tree, local)
		}
		offset -= ranks
	}
	panic("unallocated talent")
}

func takeJourneyPoint(t *testing.T, f *fieldSession, id string, path, spent int) {
	t.Helper()
	before := f.talentFrame(id)
	index := journeyTalentNode(path, spent)
	choice := before.Choices[index]
	if before.Available < 1 || choice.Action == "" {
		t.Fatalf("%s path %d point %d cannot buy %s: %s", id, path, spent+1, choice.Name, choice.Reason)
	}
	f.chooseMastery(strings.TrimPrefix(choice.Action, "mastery:"))
	after := f.talentFrame(id)
	if after.Spent != spent+1 || after.Available != before.Available-1 || after.Choices[index].Rank != choice.Rank+1 {
		t.Fatalf("%s point %d wrong rank: %s", id, spent+1, f.Progress.Message)
	}
	if spent == 6 {
		pick := path % 2
		f.chooseMastery(strings.TrimPrefix(after.Techniques[pick].Action, "mastery:"))
		updated := f.talentFrame(id)
		if !updated.Techniques[pick].Learned || updated.Techniques[1-pick].Action != "" {
			t.Fatal("technique choice rejected or rival available")
		}
	}
}

func TestTalentJourneyToSixty(t *testing.T) {
	careers := trainingCareers(fresh(t))
	if len(careers) != 12 {
		t.Fatal("career coverage", len(careers))
	}
	for _, hero := range careers {
		for path := range 4 {
			t.Run(fmt.Sprintf("%s/%d", hero.ClassID, path), func(t *testing.T) {
				f := marchingTrio(t)
				for _, h := range f.heroes {
					f.unlock(h.ID)
				}
				f.changeClass(hero.ID + ":" + hero.ClassID)
				f.swap(hero.ID)
				member := f.roleIndex(f.roleOrder(hero.Role))
				if member < 0 || f.Lineup[member] != hero.ID || f.hero(hero.ID).ClassID != hero.ClassID {
					t.Fatal("wrong roster")
				}
				prototypeTalentLevels(t, f)
				book := f.rules.Mastery.Trees
				for index, xp := range f.rules.Levels {
					level := index + 1
					f.awardXP(xp - f.Progress.XP)
					if f.heroLevel(hero.ID) != level {
						t.Fatalf("wrong training level %d at %d", f.heroLevel(hero.ID), xp)
					}
					v := f.talentFrame(hero.ID)
					if v.Spent != max(0, level-10) || v.Available != min(1, max(0, level-9)) || v.MaxPoints != 51 {
						t.Fatalf("wrong budget at level %d: %d + %d", level, v.Spent, v.Available)
					}
					if level < 10 {
						if path == 0 {
							have := false
							ranked := false
							for _, m := range f.abilityRoadmap(hero.ID) {
								if m.Kind == "basic" && m.Learned {
									have = true
								}
								if m.Kind == "apprentice" && m.Learned {
									ranked = true
								}
								if m.Kind == "talent" && m.Learned {
									t.Fatal("early point")
								}
							}
							if !have || ranked != (level >= f.rules.ApprenticeLevel) {
								t.Fatal("no opening skill", level)
							}
						}
						continue
					}
					takeJourneyPoint(t, f, hero.ID, path, level-10)
					v = f.talentFrame(hero.ID)
					track := f.Masteries[hero.ID]
					if v.TechniqueRank != book.Techniques.rank(xp) {
						t.Fatal("incorrect technique rank", level)
					}
					if v.Available != 0 || !book.validBuild(&track, book.Classes[hero.ClassID].Slot) {
						t.Fatal("invalid build", path, level)
					}
					for tree := range 3 {
						if v.Choices[talentIndex(tree, finisherLocal)].Learned != (path == tree && level >= 40) {
							t.Fatal("wrong capstone", path, tree, level)
						}
					}
					if path < 3 && level >= 35 && !strings.HasPrefix(v.Choices[talentIndex(path, 15)].Reason, "Locked by ") {
						t.Fatal("opposite fork unlocked")
					}
					if level == 60 {
						want := [3]int{17, 17, 17}
						if path < 3 {
							want = [3]int{}
							want[path] = 31
							want[(path+1)%3] = 20
						}
						if v.TreeSpent != want || v.Next != 0 || v.TechniqueRank != 3 {
							t.Fatalf("rank totals %v technique %d", v.TreeSpent, v.TechniqueRank)
						}
					}
				}
				measureJourneyBuild(t, f, member, path)
			})
		}
	}
}

func measureJourneyBuild(t *testing.T, f *fieldSession, member, path int) {
	t.Helper()
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.Foes = f.Foes[:1]
	target := &f.Foes[0]
	target.point = point{X: 1}
	target.Level = f.level()
	target.HP, target.MaxHP, target.Chasing, target.Returning = 9000, 9000, true, false
	for i := range f.Progress.Size {
		f.Progress.HP[i] = f.member(f.Progress, i).MaxHP / 2
		f.Attack[i], f.Mana[i] = 1, 50
	}
	f.Cooldowns = map[string]float64{"guard": 3, "interrupt": 3}
	f.Shield = 0
	f.events = nil
	before := f.Progress.HP
	f.resolveCast([3]string{"slash", "spark", "mend"}[member], target)
	output := target.MaxHP - target.HP
	if member == healer {
		output = 0
		for i, hp := range before {
			output += f.Progress.HP[i] - hp
		}
	}
	activated := ""
	for _, ev := range f.events {
		if ev.Finisher != "" {
			activated = ev.Finisher
		}
	}
	expected := ""
	if path < 3 {
		expected = f.rules.Mastery.Trees.Finishers[f.hero(f.Lineup[member]).ClassID][path].Effect
	}
	if output <= 0 || activated != expected {
		t.Fatalf("path %d cast %d finisher %q want %q", path, output, activated, expected)
	}
	balance := f.talentBalance(member)
	t.Logf("BUILD %s %v output=%d heavy=%d speed=%.2f threat=%.1f finisher=%q", f.hero(f.Lineup[member]).ClassID, f.talentFrame(f.Lineup[member]).TreeSpent, output, f.mitigate(member, 1, 100, true, false, &balance), f.attackSpeed(member, 0, false), f.damageThreat(member, 100), activated)
}

func TestTalentLegacyProjection(t *testing.T) {
	for _, test := range []struct{ level, credit, overflow int }{
		{1, 0, 0}, {9, 0, 0}, {10, 0, 0}, {10, 4, 0}, {14, 0, 0}, {15, 0, 0}, {15, 0, 2301},
	} {
		t.Run(fmt.Sprintf("%d/credit%d/overflow%d", test.level, test.credit, test.overflow), func(t *testing.T) {
			level := test.level
			f := marchingTrio(t)
			f.unlock("brin")
			threshold := f.rules.Levels[level-1]
			f.XPCredit = test.credit
			xp := threshold - test.credit + test.overflow
			f.awardXP(xp)
			if f.level() != level {
				t.Fatal("wrong legacy level")
			}
			old := f.rules.Mastery.Trees
			points := old.points(xp)
			for i := range points {
				takeJourneyPoint(t, f, "alden", 0, i)
				if i%2 == 0 {
					takeJourneyPoint(t, f, "rook", 3, i/2)
				}
			}
			for i, id := range []string{"alden", "rook", "brin"} {
				track := f.Masteries[id]
				track.Trained = true
				track.Rested = int64(i+1)*restUnit + 317
				f.Masteries[id] = track
			}
			f.Gold = 17
			track := f.Masteries["alden"]
			track.ResetTier, track.ResetCount, track.ResetAt = 2, 3, 1234100
			if points > 0 {
				track.Fractions[old.Classes[f.hero("alden").ClassID].Slot][strikeDamage] = 1
			}
			f.Masteries["alden"] = track
			f.RestedAt = 1234567
			data, err := json.Marshal(f.expedition)
			if err != nil {
				t.Fatal(err)
			}
			var snapshot expedition
			if err = json.Unmarshal(data, &snapshot); err != nil {
				t.Fatal(err)
			}
			if err = f.checkTraining(&snapshot); err != nil {
				t.Fatal(err)
			}
			if err = f.checkRest(&snapshot); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(f.Masteries, snapshot.Masteries) || snapshot.Lineup != f.Lineup || snapshot.RestedAt != f.RestedAt || snapshot.Progress.XP != xp || snapshot.XPCredit != f.XPCredit {
				t.Fatal("legacy snapshot lost progress")
			}
			prototypeTalentLevels(t, f)
			next := f.rules.Mastery.Trees.points(xp)
			if err = f.checkTraining(&snapshot); (points > next) != (err != nil) {
				t.Fatalf("legacy overspend not detected: %d vs %d (%v)", points, next, err)
			}
			if f.level() < level || next != max(0, f.level()-9) && test.credit == 0 {
				t.Fatal("level or budget changed unexpectedly", level, f.level(), next)
			}
			t.Logf("LEGACY level=%d xp=%d credit=%d overflow=%d lead=%d alternate=%d reserveXP=%d futureBudget=%d projectedLevel=%d", level, xp, test.credit, test.overflow, points, (points+1)/2, snapshot.Masteries["brin"].Training, next, f.level())
			if !maps.Equal(f.Masteries, snapshot.Masteries) {
				t.Fatal("projection mutated snapshot")
			}
			rehearseTalentSwitch(t, f, old, snapshot, level)
		})
	}
}
