package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomelandHollows(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := campaign{t: t, f: fresh(t), low: 100}
			c.tick("story:" + d.ID)
			key, box := hollowNode(d.ID), hollowChest(d.ID)
			chest := c.f.place(box)
			plant := c.f.place(key)
			for _, route := range [][2]point{{d.Start, plant.point}, {plant.point, chest.point}, {chest.point, d.Start}} {
				start, end := route[0], route[1]
				for _, step := range c.f.mesh.route(start, end) {
					if !c.f.mesh.clear(start, step) {
						t.Fatal("blocked", start, step)
					}
					start = step
				}
				if start.dist(end) > .01 {
					t.Fatal("cannot reach", end)
				}
			}
			c.visit(key)
			if c.f.Refill[key] <= c.f.Elapsed || c.f.Refill[d.Detour.Hollow.Source] != 0 {
				c.fail("harvest or cooldown")
			}
			lesson := d.Detour.Hollow.Lesson
			recipe := hollowRecipe(t, c.f, lesson.Recipe)
			if recipe.LessonSource != "" || strings.Contains(recipe.Description, lesson.Note) {
				c.fail("revealed undiscovered lesson")
			}
			before := map[string]int{}
			for id := range recipe.Needs {
				before[id] = c.f.count(id)
			}
			gear, gold := len(c.f.Equipment), c.f.Gold
			if c.f.lessonGear(box) {
				gear++
			}
			c.visit(box)
			if got := hollowRecipe(t, c.f, lesson.Recipe).LessonSource; got != d.Detour.Hollow.Cache {
				t.Fatalf("opened lesson source %q, want %q", got, d.Detour.Hollow.Cache)
			}
			if !strings.Contains(c.v.Message, lesson.Label) || c.f.Gold != gold+18 || len(c.f.Equipment) != gear {
				c.fail("reward receipt")
			}
			for id, n := range recipe.Needs {
				if c.f.count(id) != before[id]+n {
					c.fail("incorrect bundle for " + id)
				}
			}
			if c.f.Refill[box] != 1 || c.f.Chapters[d.ID] != 0 {
				c.fail("missing treasure or story changed")
			}
			save := filepath.Join(t.TempDir(), "hollow.json")
			if err := c.f.save(save); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := f.siteAction(chest); ok || f.anchor().dist(chest.point) > 2.3 || f.Refill[key] != c.f.Refill[key] {
				t.Fatal("hollow progress lost")
			}
			if f.useFacility(chest, "") || f.Gold != gold+18 || len(f.Equipment) != gear {
				t.Fatal("duplicate treasure")
			}
			c.f = f
			c.visit("bench_" + d.ID)
			r := hollowRecipe(t, f, lesson.Recipe)
			if !r.CanMake || r.LessonSource != d.Detour.Hollow.Cache || !strings.Contains(r.Description, lesson.Note) {
				c.fail("lesson unavailable after reload")
			}
			xp := f.Trades[r.Profession]
			gain := f.practiceXP(r.Profession, 2) + 1
			c.tick("make:" + r.ID)
			if f.Trades[r.Profession] != xp+gain || !strings.Contains(c.v.Message, d.Detour.Hollow.Cache) {
				c.fail("missing lesson bonus")
			}
			for id, n := range before {
				if f.count(id) != n {
					c.fail("wrong cost for " + id)
				}
			}
			t.Logf("%s walked %.1fm • %s", d.Detour.Hollow.Name, c.walked, c.v.Message)
		})
	}
}

func hollowRecipe(t *testing.T, f *fieldSession, id string) fieldRecipe {
	t.Helper()
	for _, r := range f.frame(false).Recipes {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("missing recipe %s", id)
	return fieldRecipe{}
}

func TestHollowLessonRetroactive(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:" + f.storyDefs[0].ID})
	d := f.storyDefs[0]
	h := d.Detour.Hollow
	f.Refill[hollowChest(d.ID)] = 1 // Only the pre-lesson opened flag exists.
	save := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	r := hollowRecipe(t, g, h.Lesson.Recipe)
	if r.LessonSource != h.Cache || !strings.Contains(r.Description, h.Lesson.Note) || g.Gold != f.Gold || len(g.Equipment) != len(f.Equipment) {
		t.Fatal("legacy unlock or duplicate reward")
	}
	for id := range r.Needs {
		if f.count(id) != g.count(id) {
			t.Fatal("replayed supplies")
		}
	}
	for _, other := range g.storyDefs[1:] {
		old := other.Detour.Hollow.Lesson
		if hidden := hollowRecipe(t, g, old.Recipe); hidden.LessonSource != "" || strings.Contains(hidden.Description, old.Note) {
			t.Fatal("leaked other lesson")
		}
	}
}

func TestHollowLessonValidation(t *testing.T) {
	f := fresh(t)
	d := &f.storyDefs[0]
	lesson := d.Detour.Hollow.Lesson
	if f.bindLesson(d, &lesson) == nil {
		t.Fatal("duplicate recipe")
	}
	lesson.Recipe = "missing"
	if f.bindLesson(d, &lesson) == nil {
		t.Fatal("unknown recipe")
	}
	for i := range f.economy.Recipes {
		r := &f.economy.Recipes[i]
		if r.lesson != nil || r.Station == d.Workshop.Station || r.Level != 1 {
			continue
		}
		lesson.Recipe = r.ID
		if f.bindLesson(d, &lesson) == nil {
			t.Fatal("wrong workshop")
		}
		return
	}
	t.Fatal("needs nonlocal recipe")
}

func TestHollowBranches(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := campaign{t: t, f: fresh(t), low: 100}
			c.tick("story:" + d.ID)
			f := c.f
			h := d.Detour.Hollow
			b := h.Branch
			id := branchNode(d.ID)
			center := d.Start.sub(d.Points[0]).add(point{1, 0})
			last := center.add(d.Points[b.Start])
			for _, v := range append(slices.Clone(b.Via), h.Path[b.End]) {
				end := center.add(point{v[0], v[1]})
				if !f.mesh.clear(last, end) {
					t.Fatalf("broken branch at %v to %v", last, end)
				}
				last = end
			}
			c.visit(id)
			if f.Refill[id] <= f.Elapsed || f.Refill[b.Source] != 0 || f.Refill[hollowNode(d.ID)] != 0 || f.Refill[hollowChest(d.ID)] != 0 {
				c.fail("unexpected branch harvest or shared cooldown")
			}
			save := filepath.Join(t.TempDir(), "branch.json")
			if err := f.save(save); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			if resumed.Refill[id] != f.Refill[id] || resumed.Refill[b.Source] != 0 {
				t.Fatal("lost branch harvest on reload")
			}
			t.Logf("%s %s via %.1fm", b.Name, f.place(id).Name, c.walked)
		})
	}
}

func checkChestEvent(t *testing.T, frame fieldFrame, site fieldSite, actor string) {
	t.Helper()
	var count int
	for _, e := range frame.Events {
		if e.Kind != "unseal" {
			continue
		}
		if e.Target != site.ID || e.Actor != actor || e.X != site.X || e.Z != site.Z {
			t.Fatalf("unexpected chest event %+v", e)
		}
		count++
	}
	if (actor == "" && count != 0) || (actor != "" && count != 1) {
		t.Fatalf("got %d chest events for %s, actor %q", count, site.ID, actor)
	}
}

func TestKeepsakeReturn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			action := "reply:detour:" + d.ID + ":return"
			k := d.Detour.Hollow.Keepsake
			f.warp(host.point)
			f.visitDetour(host)
			gold := f.Gold
			f.reply(action)
			if f.Gold != gold || f.hasKeepsake(d.ID) {
				t.Fatal("accepted missing keepsake")
			}
			f.Refill[hollowChest(d.ID)] = 1
			f.reply(action)
			if f.Gold != gold || f.hasKeepsake(d.ID) {
				t.Fatal("skipped local errand")
			}
			key := "keepsake_" + d.ID
			f.journalAction("pin:" + key)
			if f.journalView().Pinned == key {
				t.Fatal("tracked before the local errand was complete")
			}
			f.questItem("done:"+detourID(d.ID), 1)
			f.journalAction("pin:" + key)
			f = reloadOrders(t, f)
			v := f.frame(false)
			if v.Pinned != key || v.guidance() != key || len(f.path) != 0 {
				t.Fatalf("lost return pin %q, guidance %q", v.Pinned, v.guidance())
			}
			if !slices.ContainsFunc(v.Quests, func(q journalEntry) bool {
				return q.ID == key && q.Ready && !q.Done && q.Name == k.Title && q.TurnIn == d.Detour.Host && q.TurnInPlace == d.Detour.Stops[0].Name && q.Action == "use:"+host.ID && strings.Contains(q.Description, k.Item) && q.Reward == fmt.Sprintf("%d gold", k.Gold)
			}) || !slices.ContainsFunc(v.Quests, func(q journalEntry) bool { return q.ID == detourID(d.ID) && q.Done }) {
				t.Fatal("missing return directions, reward or original history")
			}
			f.journalAction("pin:auto")
			if f.journalView().Pinned == key {
				t.Fatal("could not stop tracking return")
			}
			f.journalAction("pin:" + key)
			if path := os.Getenv("KITHLANDS_RETURN_KEEPSAKE"); path != "" && d.ID == "alden" {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
			}
			host = f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			if v.Detour.Status != "ready" {
				t.Fatal("missing return marker")
			}
			if c := f.conversation(); c == nil || c.Quest != k.Title || c.Solved || c.Errand.Gold != k.Gold {
				t.Fatalf("missing offer %+v", c)
			}
			f.reply(action)
			f.reply(action)
			f.journalAction("pin:" + key)
			if f.journalView().Pinned == key || f.Marks["track:"+detourID(d.ID)] > 0 {
				t.Fatal("kept tracking after the return")
			}
			if c := f.conversation(); c == nil || !c.Solved || c.Clue != k.Finish || c.Question == "" || f.frame(false).Detour.Status != "done" || f.Gold != gold+k.Gold {
				t.Fatalf("wrong return %+v", c)
			}
			f = reloadOrders(t, f)
			f.warp(host.point)
			f.visitDetour(host)
			f.reply(action)
			if f.hasKeepsake(d.ID) || f.Gold != gold+k.Gold || f.conversation().Clue != k.Finish {
				t.Fatal("lost keepsake outcome")
			}
			checkHistory := func() {
				t.Helper()
				frame := f.frame(false)
				found := 0
				for _, q := range frame.Quests {
					if q.ID != key {
						continue
					}
					found++
					if !q.Done || q.Ready || q.Action != "" || q.Previous != detourID(d.ID) || q.Name != k.Title || !strings.Contains(q.Description, k.Finish) || q.Reward != (questPayout{Gold: k.Gold}).summary() {
						t.Fatalf("incorrect keepsake history %+v", q)
					}
				}
				if found != 1 || frame.Guidance == key {
					t.Fatalf("found %d completed returns, guidance %q", found, frame.Guidance)
				}
			}
			checkHistory()
			delete(f.PaidQuests, key)
			f.restorePayouts()
			checkHistory()
			for range 8 {
				f.receipt("Other reward", 0, 1, "", "")
			}
			if !f.storyAction("story:leave") {
				t.Fatal("could not leave after returning the keepsake")
			}
			f = reloadOrders(t, f)
			checkHistory()
		})
	}
}

func TestLessonGearDistribution(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		id := hollowChest(d.ID)
		gear, rare := 0, 0
		for f.Seed = 1; f.Seed <= 10000; f.Seed++ {
			if f.lessonGear(id) {
				gear++
				if f.cacheQuality(id) == 2 {
					rare++
				}
			}
		}
		t.Logf("%s gear %d/10000 including %d rare", id, gear, rare)
		if gear < 880 || gear > 1120 || rare < 55 || rare > 145 {
			t.Fatal("unexpected lesson gear distribution", id, gear, rare)
		}
	}
}

func TestChestPickupReceipt(t *testing.T) {
	for _, trial := range []struct{ automatic, equipment bool }{{false, false}, {false, true}, {true, false}, {true, true}} {
		for _, d := range fresh(t).storyDefs {
			t.Run(fmt.Sprintf("%s/auto=%t/gear=%t", d.ID, trial.automatic, trial.equipment), func(t *testing.T) {
				f := fresh(t)
				pulse(f, fieldCommand{Action: "story:" + d.ID})
				f.AutoLoot = trial.automatic
				id := hollowChest(d.ID)
				for f.Seed = 1; f.Seed < 1000 && f.lessonGear(id) != trial.equipment; f.Seed++ {
				}
				if f.Seed >= 1000 {
					t.Fatal("missing lesson cache outcome")
				}
				f.warp(f.place(id).point)
				lesson := d.Detour.Hollow.Lesson
				r := hollowRecipe(t, f, lesson.Recipe)
				gold, gear := f.Gold, len(f.Equipment)
				serial, opening := f.Serial, f.OpeningRolls
				v := pulse(f, fieldCommand{Action: "use:" + id})
				if trial.equipment {
					gear++
				}
				if f.Gold != gold+18 || len(f.Equipment) != gear {
					t.Fatal(v.Message)
				}
				want := []string{"+18 gold"}
				if trial.equipment {
					item := f.Equipment[gear-1]
					if v.LastLootGear != item.ID || item.Rarity != f.economy.Rarities[f.cacheQuality(id)] {
						t.Fatal("wrong lesson gear", item, v.LastLootGear)
					}
					want = append(want, f.fitted(item).Name)
				} else if f.Serial != serial || f.OpeningRolls != opening || v.LastLootGear != "" {
					t.Fatal("supplies consumed an equipment roll or retained a gear link")
				}
				var names []string
				for key, n := range r.Needs {
					name := f.material(key).Name
					if n > 1 {
						name += fmt.Sprintf(" ×%d", n)
					}
					names = append(names, name)
				}
				slices.Sort(names)
				want = append(want, d.Detour.Hollow.Keepsake.Item+" · Show "+d.Detour.Host+" after “"+d.Detour.Name+"”")
				if !slices.ContainsFunc(v.Quests, func(q journalEntry) bool {
					return q.ID == detourID(d.ID) && strings.Contains(q.Description, d.Detour.Hollow.Keepsake.Item) && !q.Done
				}) {
					t.Fatal("missing keepsake prerequisite in the journal")
				}
				want = append(want, names...)
				if pattern := f.foundPattern(id); pattern != "" {
					want = append(want, strings.TrimSuffix(pattern, " • "))
				}
				want = append(want, lesson.Label+" supplies · +1 XP per craft")
				checkChestEvent(t, v, f.place(id), "0")
				if !slices.Equal(v.LootReceipt, want) || !strings.Contains(v.Message, want[1]) {
					t.Fatalf("%q want %q", v.LootReceipt, want)
				}
				for _, action := range []string{"", "use:" + id} {
					next := pulse(f, fieldCommand{Action: action})
					checkChestEvent(t, next, f.place(id), "")
					if len(next.LootReceipt) != 0 || len(f.Equipment) != gear || f.Gold != gold+18 {
						t.Fatal("repeated chest reward", next.LootReceipt)
					}
				}
			})
		}
	}
	f := fresh(t)
	selectEquipmentSeed(t, f, "abbey")
	f.warp(f.place("abbey").point)
	v := f.step(fieldCommand{Action: "use:abbey"}, f.last)
	checkChestEvent(t, v, f.place("abbey"), "0")
	if len(f.Equipment) != 1 || v.LastLootGear != f.Equipment[0].ID || !slices.Equal(v.LootReceipt, []string{"+18 gold", f.fitted(f.Equipment[0]).Name}) {
		t.Fatal("ordinary chest", v.LootReceipt, v.Message)
	}
	save := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	resumed, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if init := resumed.frame(true); init.LastLootGear != v.LastLootGear || !slices.Equal(init.LastLoot, v.LootReceipt) || len(init.LootReceipt) != 0 {
		t.Fatal("expected saved chest contents without a new pickup", init.LastLoot, init.LootReceipt)
	}
}
