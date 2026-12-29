package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFounderStanceMatrix(t *testing.T) {
	if os.Getenv("KITHLANDS_STANCE_MATRIX") != "1" {
		t.Skip("KITHLANDS_STANCE_MATRIX=1 compares three paths and a hybrid in the private level 20 band")
	}
	source := fresh(t)
	proposeTwentyFromSave(t, source)
	book := source.rules.Mastery.Trees
	dir := trialBandDir(t)
	pilots := map[string]func(*campaign){
		"cleave": pilotGangplank, "ward": pilotTwins, "leech": pilotDusk, "anchor": pilotBreakout,
		"flame": pilotAsh, "chain": pilotScouts, "frost": pilotSkate, "song": pilotSong,
		"spring": pilotDivers, "barrier": pilotAxle, "bloom": pilotSled, "oath": pilotWitness,
	}
	auto := os.Getenv("KITHLANDS_STANCE_AUTO") == "1"
	pairs := 0
	for _, h := range source.heroes {
		for _, class := range h.Paths {
			pairs++
			t.Run(h.ID+"/"+class, func(t *testing.T) {
				id := h.ID
				p := lessonFounder(t, id, class)
				p.visit("camp")
				file := filepath.Join(t.TempDir(), "founder.json")
				if err := p.f.save(file); err != nil {
					t.Fatal(err)
				}
				t.Logf("ORIGIN %s %s level=%d xp=%d elapsed=%.1f combat=%.1f low=%d", id, class, p.f.heroLevel(id), p.f.Progress.XP, p.f.Elapsed, float64(p.combat)/10, p.low)
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(dir, file)
				if err != nil {
					t.Fatal(err)
				}
				f.talentBand = &book
				f.TalentPlan = &talentPlan{}
				f.TalentPlan.adopt(f.expedition, f.rules.Mastery.Trees)
				f.TalentPlan.OpenThrough = 20
				if f.hero(id).ClassID != class || !f.canSwap() {
					t.Fatal("wrong hero")
				}
				for path := range 4 {
					fork := copyCareer(t, f)
					for level := 9; level <= 20; level++ {
						fork.awardXP(f.rules.Levels[level-1] - fork.Progress.XP)
						if fork.heroLevel(id) != level {
							t.Fatal("wrong founder level", fork.heroLevel(id), level)
						}
						if level == 9 {
							if fork.talentFrame(id).Available != 0 {
								t.Fatal("early point")
							}
							continue
						}
						spendCareer(t, fork, id, path, level-10)
					}
					talents := fork.talentFrame(id)
					if path == 3 && talents.TreeSpent != [3]int{4, 4, 3} {
						t.Fatal("wrong hybrid spread", talents.TreeSpent)
					}
					name := "hybrid"
					if path < 3 {
						name = talents.Trees[path]
					}
					t.Logf("PATH %s %s %d %s", id, class, path, name)
				}
				f.awardXP(f.rules.Levels[19] - f.Progress.XP)
				for _, slot := range []string{"body", "main_hand", "off_hand", "feet"} {
					piece := f.classPiece(f.hero(id), slot)
					if piece.ID == "" {
						continue
					}
					gear := f.rollLimitedItem(piece.ID, 0, 0, 15)
					f.storeGear(gear)
					f.commerce("equip:" + gear.ID)
				}
				f.rest(&f.Progress)
				c := &campaign{f: f, t: t, v: f.frame(false), walkQuests: true, dodgeWarnings: true, low: 100}
				pilots[class](c)
				if v := f.learnedDrill(id); v == nil || !v.Chosen {
					t.Fatal("missing earned stance")
				}
				if err = f.save(file); err != nil {
					t.Fatal(err)
				}
				g.talentBand = &book
				f, err = g.newField(dir, file)
				if err != nil {
					t.Fatal(err)
				}
				for _, other := range []string{"alden", "brin", "rook", "kest", "mira", "fenn"} {
					if other == id {
						continue
					}
					f.unlock(other)
				}
				f.openSchool()
				f.resetActions()
				if auto {
					f.command(fieldOrder{Mode: "party_profiles", Hero: id, Switch: "auto"})
				}
				if f.allAutomatic() != auto {
					t.Fatal("unexpected companion policy")
				}
				t.Logf("ORDERS auto=%t leader=%s party=%v", auto, id, f.Lineup)
				if f.Progress.Size != 3 || f.Lineup[f.Leader] != id {
					t.Fatal("bad party", f.Lineup, f.Leader)
				}
				f.awardXP(f.rules.Levels[19])
				f.Seed = 2048
				f.Equipment = nil
				for _, hero := range f.Lineup {
					if f.heroLevel(hero) != 20 {
						t.Fatal("underlevel", hero, f.heroLevel(hero))
					}
					for _, slot := range f.economy.GearSlots {
						base := f.classPiece(f.hero(hero), slot.ID)
						if base.ID == "" {
							continue
						}
						piece := f.rollLimitedItem(base.ID, 0, 0, 20)
						f.storeGear(piece)
						f.commerce("equip:" + piece.ID)
						if f.Equipment[len(f.Equipment)-1].OwnerID != hero {
							t.Fatal("cannot equip", hero, slot.ID, f.Progress.Message)
						}
					}
				}
				for path := range 4 {
					for _, chosen := range []bool{false, true} {
						t.Run(fmt.Sprintf("tree%d/stance%t", path, chosen), func(t *testing.T) {
							battle := copyCareer(t, f)
							for _, hero := range battle.Lineup {
								branch := 0
								if id == hero {
									branch = path
								}
								for n := range 11 {
									spendCareer(t, battle, hero, branch, n)
								}
							}
							v := battle.learnedDrill(id)
							if v == nil || !v.Chosen || v.Switch == "" {
								t.Fatal("lost stance")
							}
							if !chosen {
								battle.chooseMastery(strings.TrimPrefix(v.Switch, "mastery:"))
							}
							if (battle.stance(battle.Leader, battle.drills[class].Skill) != nil) != chosen {
								t.Fatal("wrong stance")
							}
							if err := battle.TalentPlan.validateConversion(battle, battle.rules.Mastery.Trees, book); err != nil {
								t.Fatal(err)
							}
							battle.rescue.Return.Tiers = append(battle.rescue.Return.Tiers[:0:0], battle.rescue.Return.Tiers...)
							tier := &battle.rescue.Return.Tiers[2]
							tier.Level, tier.Health, tier.Power = 20, 1.975, 3
							runBandEncounter(t, *battle, bandFight{focusSkill: battle.drills[class].Skill, leaderOnly: auto, level: 20, gear: 20, pack: true, pursuit: true, surge: true})
						})
					}
				}
			})
		}
	}
	if pairs != 38 {
		t.Fatal("pair count", pairs)
	}
}

func copyCareer(t *testing.T, f *fieldSession) *fieldSession {
	t.Helper()
	clone := *f
	local := *f.game
	local.Company = slices.Clone(f.Company)
	clone.game = &local
	raw, err := json.Marshal(f.expedition)
	if err != nil {
		t.Fatal(err)
	}
	clone.expedition = expedition{}
	if err = json.Unmarshal(raw, &clone.expedition); err != nil {
		t.Fatal(err)
	}
	return &clone
}

func spendCareer(t *testing.T, f *fieldSession, id string, path, n int) {
	t.Helper()
	v := f.masteryView(id).Talents
	if v.Available < 1 || v.Spent != n {
		t.Fatal("no point", id, n, v.Available, v.Spent)
	}
	choice := v.Choices[journeyTalentNode(path, n)]
	spread := v.TreeSpent
	spread[choice.Tree]++
	f.chooseMastery(strings.TrimPrefix(choice.Action, "mastery:"))
	v = f.masteryView(id).Talents
	if v.Spent != n+1 || v.TreeSpent != spread {
		t.Fatal("point rejected", id, n, choice.Name, choice.Reason, f.Progress.Message)
	}
	if n == 6 {
		f.chooseMastery(strings.TrimPrefix(v.Techniques[0].Action, "mastery:"))
		if !f.masteryView(id).Talents.Techniques[0].Learned {
			t.Fatal("technique rejected", id)
		}
	}
}

func (c *campaign) orderFounderSkill(id string) bool {
	if c.v.Remaining > 0 {
		return false
	}
	for _, s := range c.v.Skills {
		if s.ID == id && s.Owner == c.f.Leader && !s.Locked && s.Reason == "" {
			c.turn(id)
			return true
		}
	}
	return false
}
