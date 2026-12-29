package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func proposeTwenty(t *testing.T, f *fieldSession) talentBook {
	t.Helper()
	if len(f.rules.Levels) != 15 || f.level() != 15 || f.nextLevelXP() != 0 {
		t.Fatal("expected a capped production save")
	}
	return proposeTwentyFromSave(t, f)
}

func proposeTwentyFromSave(t *testing.T, f *fieldSession) talentBook {
	t.Helper()
	old := f.rules.Mastery.Trees
	f.rules.Levels = append(slices.Clone(f.rules.Levels), 6300, 7760, 9400, 11220, 13220)
	prototypeTalentLevels(t, f)
	f.rules.Levels = f.rules.Levels[:20:20]
	f.rules.Mastery.Trees.Steps = slices.Clone(f.rules.Levels[9:])
	f.economy.WearTiers = append(slices.Clone(f.economy.WearTiers),
		wearTier{Level: 18, Minimum: 17, Primary: 6, Secondary: true, Enhanced: []string{"main_hand"}},
		wearTier{Level: 20, Minimum: 20, Primary: 7, Secondary: true, Enhanced: []string{"main_hand"}})
	raw, err := os.ReadFile(filepath.Join(fieldShared, "field_combat.json"))
	if err != nil {
		t.Fatal(err)
	}
	var source fieldRules
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	f.rules.Apprentice = source.Apprentice
	if err := f.checkLevels(); err != nil {
		t.Fatal(err)
	}
	if err := f.checkWearTiers(); err != nil {
		t.Fatal(err)
	}
	if err := f.rules.Mastery.Trees.checkTechniques(f.heroes); err != nil {
		t.Fatal(err)
	}
	return old
}

func TestBandTwentyMatrix(t *testing.T) {
	origins := fresh(t).heroes
	classes := map[string]bool{}
	pairs := 0
	for _, h := range origins {
		for _, class := range h.Paths {
			pairs++
			classes[class] = true
			t.Run(h.ID+"/"+class, func(t *testing.T) {
				f := marchingTrio(t)
				for _, hero := range f.heroes {
					f.unlock(hero.ID)
				}
				f.changeClass(h.ID + ":" + class)
				f.swap(h.ID)
				member := slices.Index(f.Lineup[:f.Progress.Size], h.ID)
				if member < 0 || f.hero(h.ID).ClassID != class {
					t.Fatal("wrong lineup", f.Lineup)
				}
				f.awardXP(f.rules.Levels[14] - f.Progress.XP)
				for n := range 7 {
					takeJourneyPoint(t, f, h.ID, 0, n)
				}
				starter := f.hero(h.ID)
				for _, slot := range []string{"main_hand", "body"} {
					item := f.classPiece(starter, slot)
					f.storeGear(f.rollLimitedItem(item.ID, 0, 0, 15))
					f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
				}
				f = reloadOrders(t, f)
				if f.heroLevel(h.ID) != 15 || f.talentFrame(h.ID).Spent != 7 || len(f.Equipment) != 2 {
					t.Fatal("lost career on reload")
				}
				for _, g := range f.Equipment {
					if !g.Equipped || g.OwnerID != h.ID {
						t.Fatal("lost kit", g.ID, g.OwnerID)
					}
				}
				snapshot, err := json.Marshal(f.expedition)
				if err != nil {
					t.Fatal(err)
				}
				old := proposeTwenty(t, f)
				next := f.rules.Mastery.Trees
				for path := range 4 {
					var state expedition
					if err := json.Unmarshal(snapshot, &state); err != nil {
						t.Fatal(err)
					}
					f.expedition = state
					save := talentRehearsal{State: state}
					save.adopt(old)
					save.OpenThrough = 20
					slot := old.Classes[class].Slot
					f.rules.Mastery.Trees = save.bookFor(old, next, h.ID, slot)
					if v := f.talentFrame(h.ID); v.Spent != 7 || v.Available != 44 || v.TechniqueRank != 3 {
						t.Fatal("lost grandfathered rights", v.Spent, v.Available, v.TechniqueRank)
					}
					if !save.rebuild(f, h.ID, class, true) {
						t.Fatal("could not change builds at camp")
					}
					f.rules.Mastery.Trees = save.bookFor(old, next, h.ID, slot)
					hp := f.member(f.Progress, member).MaxHP
					equipment := slices.Clone(f.Equipment)
					for level := 15; level <= 20; level++ {
						if level > 15 {
							f.awardXP(f.rules.Levels[level-1] - f.Progress.XP - 1)
							if f.heroLevel(h.ID) != level-1 || f.talentFrame(h.ID).Available != 0 || f.nextLevelXP() != f.Progress.XP+1 {
								t.Fatal("early point", level)
							}
							f.awardXP(1)
						}
						unit := f.member(f.Progress, member)
						if f.level() != level || f.heroLevel(h.ID) != level || unit.MaxHP != hp+(level-15)*hpPerLevel {
							t.Fatal("incorrect stats", level, unit.MaxHP)
						}
						v := f.talentFrame(h.ID)
						if v.MaxPoints != 11 || v.Available+v.Spent != level-9 {
							t.Fatal("incorrect point budget", level)
						}
						for n := v.Spent; n < level-9; n++ {
							takeJourneyPoint(t, f, h.ID, path, n)
						}
						if _, rank := f.activeTechnique(member); rank != min(1, level-15) {
							t.Fatal("incorrect technique", rank, level)
						}
						if path == 0 {
							checkBandGear(t, f, starter, level)
						}
						if err := f.checkTraining(&f.expedition); err != nil {
							t.Fatal(err)
						}
					}
					save.roundTrip(t, f, old)
					if !slices.Equal(equipment, f.Equipment) || f.heroLevel(h.ID) != 20 || f.nextLevelXP() != 0 || f.talentFrame(h.ID).Spent != 11 {
						t.Fatal("lost veteran state")
					}
					if path == 0 {
						measureBandOutfit(t, f, starter)
						rawBefore := f.gearLoadout(h.ID).raw
						before := f.gearBonus(h.ID)
						for _, oldItem := range equipment {
							item := f.rollLimitedItem(oldItem.TemplateID, 0, 0, 20)
							f.storeGear(item)
							f.commerce("equip:" + item.ID)
						}
						after := f.gearBonus(h.ID)
						rawAfter := f.gearLoadout(h.ID).raw
						if rawAfter.Power+rawAfter.Armor-rawBefore.Power-rawBefore.Armor != 4 || after.Power+after.Armor <= before.Power+before.Armor {
							t.Fatal("weapon and armor gains", before, after)
						}
					}
				}
			})
		}
	}
	if len(classes) != 12 || len(origins) != 9 {
		t.Fatal("incomplete coverage")
	}
	t.Logf("%d legal pairings x 4 paths, six checkpoints, %d equipment slots", pairs, len(fresh(t).economy.GearSlots))
}

func checkBandGear(t *testing.T, f *fieldSession, hero fieldHero, level int) {
	t.Helper()
	for _, s := range f.economy.GearSlots {
		base := f.classPiece(hero, s.ID)
		prior := f.gearAtSerial(base.ID, 0, 0, 15, 112)
		for _, step := range []struct{ level, minimum, increase int }{{15, 14, 0}, {16, 14, 0}, {17, 14, 0}, {18, 17, 1}, {19, 17, 1}, {20, 20, 2}} {
			item := f.gearAtSerial(base.ID, 0, 0, step.level, 112)
			if item.Minimum != step.minimum || !f.validAttributes(item, base) || (f.proficiency(hero, item) == "") != (level >= step.minimum) || item.armorRating()+item.powerRating() != prior.armorRating()+prior.powerRating()+step.increase {
				t.Fatalf("%s level %d incorrect item %v", s.ID, level, item)
			}
		}
	}
}

func TestBandTwentyOverflow(t *testing.T) {
	for _, overflow := range []int{0, 1279, 1280, 2740, 8200, 15000} {
		f := marchingTrio(t)
		f.unlock("brin")
		f.awardXP(f.rules.Levels[14] + overflow - f.Progress.XP)
		track := f.Masteries["alden"]
		track.Rested = 23*restUnit + 93
		f.Masteries["alden"] = track
		f = reloadOrders(t, f)
		benchXP := min(overflow, f.rules.Levels[11])
		benchLevel := max(10, f.recruitLevel(benchXP))
		benchPoints := max(0, f.recruitLevel(benchXP)-9)
		if f.level() != 15 || f.heroLevel("brin") != benchLevel || f.Masteries["brin"].Training != benchXP {
			t.Fatal("live cap bypass")
		}
		before := maps.Clone(f.Masteries)
		old := proposeTwenty(t, f)
		next, levels := f.rules.Mastery.Trees, f.rules.Levels
		save := talentRehearsal{State: f.expedition}
		save.adopt(old)
		for capLevel := 15; capLevel <= 20; capLevel++ {
			save.OpenThrough = capLevel
			f.rules.Levels = levels[:capLevel]
			f.rules.Mastery.Trees = save.proposedBook(next, "alden")
			save.roundTrip(t, f, old)
			want := 15
			for want < capLevel && levels[want]-levels[14] <= overflow {
				want++
			}
			if !maps.Equal(before, f.Masteries) || f.heroLevel("alden") != want || f.talentFrame("alden").Available != want-9 || f.heroLevel("brin") != benchLevel || f.talentFrame("brin").Available != benchPoints {
				t.Fatalf("overflow=%d cap=%d projected level=%d reserve=%d", overflow, capLevel, f.heroLevel("alden"), f.heroLevel("brin"))
			}
			if v := f.talentFrame("alden"); v.TechniqueRank != min(1, want-15) || capLevel == 15 && (v.TechniqueNext != 0 || len(v.Techniques) > 0) {
				t.Fatalf("overflow=%d cap=%d level=%d technique rank=%d next=%d", overflow, capLevel, want, v.TechniqueRank, v.TechniqueNext)
			}
			for _, row := range f.abilityRoadmap("alden") {
				if row.Kind == "technique" && row.XP > levels[capLevel-1] {
					t.Fatal("future technique exposed", capLevel, row.XP)
				}
			}
			bonus, left := f.restAfterKill("alden", 20, 20)
			expect := max(0, min(20, levels[capLevel-1]-f.Progress.XP-20))
			if bonus != expect || left != track.Rested-int64(expect)*restUnit {
				t.Fatal("rested gain outside cap", overflow, capLevel, bonus, left)
			}
		}
		t.Logf("overflow=%d level=%d rested=%d reserve=%d points=%d", overflow, f.level(), f.restedView("alden").RestedXP, benchLevel, benchPoints)
	}
}

func measureBandOutfit(t *testing.T, f *fieldSession, hero fieldHero) {
	t.Helper()
	outfit := func(level int, upgrade string) gearStats {
		var kit gearLoadout
		for i, s := range f.economy.GearSlots {
			itemLevel := level
			if upgrade != "" && s.ID != upgrade {
				itemLevel = 15
			}
			kit.add(f.gearAtSerial(f.classPiece(hero, s.ID).ID, 0, 0, itemLevel, 112+i))
		}
		return f.loadoutBonus(kit)
	}
	before := outfit(15, "")
	for _, level := range []int{18, 20} {
		after := outfit(level, "")
		if after.Power < before.Power || after.Armor < before.Armor || after.Power+after.Armor <= before.Power+before.Armor {
			t.Fatal("stalled gear progression", level, before, after)
		}
		flat := 0
		for _, s := range f.economy.GearSlots {
			if part := outfit(level, s.ID); part.Power == before.Power && part.Armor == before.Armor {
				flat++
			}
		}
		t.Logf("KIT %s %d power %+d armor %+d flat %d", hero.ClassID, level, after.Power-before.Power, after.Armor-before.Armor, flat)
	}
}
