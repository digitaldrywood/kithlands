package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func learnPatternForTest(f *fieldSession, r fieldRecipe) {
	if len(r.benchLessons) > 0 {
		f.questItem("done:"+r.benchLessons[0], 1)
		return
	}
	if r.bridle != 0 {
		f.questItem("done:"+bridleQuest, 1)
		f.Marks[bridleChoice] = r.bridle
		return
	}
	if r.glassMould != 0 {
		f.questItem("done:"+glassQuest, 1)
		f.Marks[glassChoice] = r.glassMould
		return
	}
	if r.teacher != nil {
		f.questItem("done:"+r.teacher.forHero(f.Lineup[f.Leader]).ID, 1)
		return
	}
	p := r.pattern
	if p == nil {
		return
	}
	if p.Lesson == f.kiln.Quest.ID {
		f.questItem("done:"+f.kiln.forHero(f.Lineup[f.Leader]).ID, 1)
		return
	}
	if p.Lesson == "cache" {
		f.Refill[hollowChest(p.Home)] = 1
		return
	}
	if f.Rounds == nil {
		f.Rounds = map[string]roundWork{}
	}
	j := f.Rounds[p.Home]
	j.Results[p.watch] = 1
	f.Rounds[p.Home] = j
}

// Compare against the same seed, item and affix to isolate the added stats.
func TestPatternCatalog(t *testing.T) {
	all := fresh(t)
	count, kiln := 0, 0
	for _, r := range all.economy.Recipes {
		if !r.Pattern {
			continue
		}
		if r.pattern.Lesson == all.kiln.Quest.ID {
			kiln++
		} else {
			count++
		}
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			f.openSchool()
			f.RecipePin = r.ID
			plan := f.frame(false).RecipePlan
			pattern := r.pattern
			source := f.almanac.rounds.Towns[pattern.Home].Guide
			location := f.almanac.Places[pattern.Home].Name
			origin := f.story(pattern.Home).Name
			if pattern.Lesson == f.kiln.Quest.ID {
				location = f.place(f.kiln.Quest.NPC).Name + " · " + pattern.Location
				origin = pattern.Location
				source = f.kiln.Quest.Name
			} else if pattern.Lesson == "cache" {
				source = f.story(pattern.Home).Detour.Hollow.Cache
			}
			if plan == nil || len(plan.Lines) > 3 || !slices.Contains(plan.Lines, location) || !strings.Contains(strings.Join(plan.Lines, " "), source) {
				t.Fatalf("missing discovery directions for %s: %+v", r.ID, plan)
			}
			hero := f.Lineup[f.Leader]
			xp := 5 * (r.Level - 1)
			study := heroStudy{Practice: map[string]int{r.Profession: xp}}
			f.Studies[hero] = study
			for _, s := range f.world.Sites {
				if s.Kind == r.Station {
					f.warp(s.point)
					break
				}
			}
			for k, n := range r.Needs {
				f.setCount(k, n)
			}
			card := hollowRecipe(t, f, r.ID)
			if card.Learned || card.CanMake || !card.Stocked || !strings.Contains(card.Source, origin) || !strings.Contains(card.Description, r.pattern.Bonus.label()) {
				t.Fatal("missing acquisition hint or locked preview", card)
			}
			study.Primaries = []string{r.Profession}
			f.Studies[hero] = study
			f.commerce("make:" + r.ID)
			if f.Progress.Message != r.Source || len(f.Equipment) != 0 || !f.stocked(r) || f.tradeXP(r.Profession) != xp {
				t.Fatal("forged craft", f.Progress.Message)
			}
			learnPatternForTest(f, r)
			study.Primaries = nil
			f.Studies[hero] = study
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != 0 || f.canMake(r, r.Station) || !f.stocked(r) {
				t.Fatal("pattern bypassed enrollment")
			}
			study.Primaries = []string{r.Profession}
			f.Studies[hero] = study
			if r.Level > 1 {
				study.Practice[r.Profession]--
				if f.canMake(r, r.Station) {
					t.Fatal("rank bypassed")
				}
				study.Practice[r.Profession]++
				rare := false
				for _, s := range f.economy.Specialties {
					if r.Needs[s.Rare] > 0 || r.Needs[s.Find] > 0 {
						rare = true
					}
				}
				if !rare {
					t.Fatal("missing field ingredient")
				}
			}
			card = hollowRecipe(t, f, r.ID)
			if !card.Learned || !card.CanMake || f.canMake(r, "") || card.Lot != nil {
				t.Fatal("workshop readiness", card)
			}
			control := fresh(t)
			control.Seed = f.Seed
			floor, ceiling := f.craftRange(r)
			normal := control.rollLimitedItem(r.Output, floor, ceiling, control.activeLevel())
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != 1 || f.tradeXP(r.Profession) <= xp {
				t.Fatal(f.Progress.Message)
			}
			g := f.Equipment[0]
			b := gearStats{Power: g.Power - normal.Power, Armor: g.Armor - normal.Armor, Mana: g.Mana - normal.Mana}
			if g.TemplateID != r.Output || g.SetName != normal.SetName || g.Affix != normal.Affix || g.ArmorType != normal.ArmorType || b != r.pattern.Bonus || !strings.HasPrefix(g.Name, r.Name) || g.Rarity != normal.Rarity || slices.Index(f.economy.Rarities, g.Rarity) < min(2, r.Quality) {
				t.Fatalf("wrong gear %+v, standard %+v", g, normal)
			}
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != 1 {
				t.Fatal("duplicate craft")
			}
			for id := range r.Needs {
				if f.count(id) != 0 {
					t.Fatal("unspent", id)
				}
			}
		})
	}
	if kiln != 1 || count != 2*len(all.storyDefs) {
		t.Fatal("expected one kiln pattern plus a cache and instructor per homeland", count)
	}
}

// Real rounds and treasure flags, including either choice of lesson reward.
func TestPatternFieldwork(t *testing.T) {
	for _, choice := range []string{"train", "supply"} {
		t.Run(choice, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:rook"})
			f.warp(f.almanac.Places["rook"].center)
			f.skyAction("day")
			v := f.skyReport().Instructor
			early := hollowRecipe(t, f, "pattern_kiln")
			late := hollowRecipe(t, f, "pattern_glass")
			if v == nil || !strings.Contains(v.Tip, early.Name) || !strings.Contains(early.Source, v.Name) {
				t.Fatal("missing instructor hint", v)
			}
			cmd := fmt.Sprintf("round:rook:%d:", v.Watch)
			f.skyAction(cmd + "join")
			if f.knowsPattern(early) {
				t.Fatal("learned before completing round")
			}
			f.Elapsed += 50
			walkToLesson(t, f)
			f.skyAction(cmd + choice)
			if !f.knowsPattern(early) || f.knowsPattern(late) || !strings.Contains(f.Progress.Message, early.Name) {
				t.Fatal("lesson", f.Progress.Message)
			}
			at := func(id string) { t.Helper(); f.warp(f.place(id).point); use(t, f, id) }
			at(hollowChest("rook"))
			if !f.knowsPattern(late) || !strings.Contains(f.Progress.Message, late.Name) {
				t.Fatal("cache", f.Progress.Message)
			}
			path := filepath.Join(t.TempDir(), "camp.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			saved, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f = saved
			if !hollowRecipe(t, f, early.ID).Learned || !hollowRecipe(t, f, late.ID).Learned {
				t.Fatal("lesson lost on reload")
			}
		})
	}
}

// Exercise field gathering, preparation, practice and nested crafting without
// seeding any goods. Skip travel time and combat, keeping all resource gates.
func TestPatternKilnToCaldera(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{"Blacksmithing"}}
	f.Foes = nil
	early := hollowRecipe(t, f, "pattern_kiln")
	late := hollowRecipe(t, f, "pattern_glass")
	learnPatternForTest(f, early)
	learnPatternForTest(f, late)
	gather := func(id string) {
		t.Helper()
		f.Elapsed = max(f.Elapsed, f.Refill[id])
		f.warp(f.place(id).point)
		use(t, f, id)
	}
	craft := func(id string) {
		t.Helper()
		f.warp(f.place("smith").point)
		if r := hollowRecipe(t, f, id); !r.CanMake {
			t.Fatalf("blocked %s at %s, level %d, %v", r.Name, f.frame(false).Station, f.tradeLevel("Blacksmithing"), f.Goods)
		}
		pulse(f, fieldCommand{Action: "make:" + id})
	}
	gather("iron")
	gather("iron")
	gather("barrow")
	gather("apple")
	craft(early.ID)
	if len(f.Equipment) != 1 || !strings.HasPrefix(f.Equipment[0].Name, early.Name) {
		t.Fatal("first recipe", f.Progress.Message)
	}
	for range 4 {
		gather("iron")
		craft("field_wedge")
	}
	pulse(f, fieldCommand{Action: "prepare:Mining:pack"})
	gather("silver")
	gather("iron")
	gather("iron")
	if f.count("riftglass") == 0 || f.count("starslate") == 0 {
		t.Fatal("prepared and varied mining", f.Goods)
	}
	craft("guild_blackglass")
	craft(late.ID)
	if len(f.Equipment) != 2 || !strings.HasPrefix(f.Equipment[1].Name, late.Name) {
		t.Fatal("mid-level recipe", f.Progress.Message)
	}
	ring := f.Equipment[1]
	f.commerce("equip:" + ring.ID)
	if !f.Equipment[1].Equipped {
		t.Fatal(f.Progress.Message)
	}
	save := filepath.Join(t.TempDir(), "crafted.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	reloaded, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	g := reloaded.Equipment[1]
	if !g.Equipped || g.Armor != ring.Armor || g.Name != ring.Name || g.Affix != ring.Affix || g.Description != ring.Description {
		t.Fatal("pattern changed on reload", g)
	}
}
