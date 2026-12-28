package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func checkFounderInventory(t *testing.T, v fieldFrame) {
	t.Helper()
	want := map[string]int{"ration": 3, "water": 2}
	for _, item := range v.Inventory {
		if qty, ok := want[item.ID]; !ok || item.Quantity != qty {
			t.Fatalf("unexpected starting stack %s x%d, remaining expected %v", item.ID, item.Quantity, want)
		}
		delete(want, item.ID)
	}
	if len(want) > 0 {
		t.Fatalf("missing starting supplies %v", want)
	}
}

func TestFounderHTTP(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "field.json")
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	post := func(cmd string) fieldFrame {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/step", strings.NewReader(cmd)))
		var v fieldFrame
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if !v.Creating && strings.Contains(w.Body.String(), `"lineage_preview"`) {
			t.Fatal("creation skill previews leaked into a field frame")
		}
		return v
	}
	v := post(`{"init":true}`)
	if len(v.Headwear) == 0 {
		t.Fatal("no headwear options")
	}
	choice := v.Headwear[0].ID
	if len(v.World) == 0 || len(v.Roster) != 9 || v.CanSwap || v.Level != 1 || v.CanTrackEnemies || v.Trackable == nil || v.Party == nil || v.Skills == nil {
		t.Fatal("incomplete creation frame")
	}
	guides := make(map[string]ClassGuide)
	ancestry := fresh(t).rules.Ancestry
	for _, h := range v.Roster {
		want := ancestry[h.ID]
		if h.LineagePreview == nil || *h.LineagePreview != want.fieldSkill || h.LineageID != want.ID || h.LineageLevel != want.Unlock || h.LineageSkill != want.Name {
			t.Fatalf("wrong ancestry preview for %s: %+v", h.ID, h.LineagePreview)
		}
		guides[h.Trait] = h.ClassGuide
	}
	for _, h := range v.Roster {
		for _, c := range h.Classes {
			guide, known := guides[c.ID]
			if c.Difficulty == "" || c.Playstyle == "" || known && c.ClassGuide != guide {
				t.Fatalf("wrong guidance for %s / %s: %+v", h.ID, c.ID, c.ClassGuide)
			}
			guides[c.ID] = c.ClassGuide
		}
		if h.Active || h.Available || len(h.Classes) == 0 {
			t.Fatal(h.ID)
		}
	}
	for _, a := range []string{"", "use:mint", "story:alden", "class:alden:chain", "create:kest:chain::unknown", "create:kest:chain::laurel:extra", "create:nobody:chain", "create:alden:flame", "create:alden:chain:X", "create:alden:chain:--", "create:alden:chain:Test123", "create:alden:chain:LongLongLongName"} {
		v = post(`{"action":"` + a + `"}`)
		if !v.Creating || v.Level != 1 || len(v.Party) != 0 || len(v.Skills) != 0 || v.Gold != 0 || v.XP != 0 || len(v.Inventory) != 0 {
			t.Fatal("bypassed creation", a)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unexpected save", err)
		}
	}
	v = post(`{"action":"create:kest:chain:Wren-Ash:` + choice + `:123253"}`)
	if len(v.World) == 0 || v.Creating || v.Story.ID != "kest" || v.Story.Description == "" || v.Level != 1 || len(v.Party) != 1 || v.Party[0].Name != "Wren-Ash" || !v.CanTrackEnemies || v.Party[0].Appearance != "123253" || v.Party[0].Headwear != choice {
		t.Fatal("missing origin", v.Message, v.Party)
	}
	checkFounderInventory(t, v)
	h, err = g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = post(`{"action":"create:alden:cleave"}`)
	if v.Story.ID != "kest" || len(v.Party) != 1 || v.Party[0].Name != "Wren-Ash" || v.Roster[0].Available || v.Party[0].Appearance != "123253" || v.Party[0].Headwear != choice {
		t.Fatal("recreated existing save")
	}
	checkFounderInventory(t, v)
}

func TestFounderLoadouts(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	creator, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range creator.creationFrame(true, "").Roster {
		for _, class := range h.Classes {
			t.Run(h.ID+"_"+class.ID, func(t *testing.T) {
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				v := pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + class.ID})
				if v.Creating || len(v.Party) != 1 {
					t.Fatal("could not create founder")
				}
				m, preview := v.Party[0], class.Lesson
				if floor := f.rules.StarterDefense[class.StarterArmor]; floor <= 0 || m.Armor < floor {
					t.Fatal("missing armor protection", class.StarterArmor, floor, m.Armor)
				}
				if preview == nil || preview.Weapon == "" || preview.Weapon != m.StarterWeapon || preview.MaxHP != m.MaxHP || preview.Power != m.Power || preview.Armor != m.Armor || preview.Reach != f.attackReach(0) {
					t.Fatalf("preview %+v, started with %s, HP %d, power %d, armor %d, reach %g", preview, m.StarterWeapon, m.MaxHP, m.Power, m.Armor, f.attackReach(0))
				}
			})
		}
	}
}

func TestStarterDefense(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.Progress.Weave = 1
	f = reloadOrders(t, f)
	preview := f.previewSwap(f.hero("brin"))
	f.swap("brin")
	if preview == nil || f.Lineup[tank] != "brin" {
		t.Fatal("missing tank swap")
	}
	m := f.frame(false).Party[tank]
	plate := f.rules.StarterDefense["Plate"]
	if m.Armor != plate+1 || m.Armor != preview.Armor {
		t.Fatal("plate and weave", plate, m.Armor, preview.Armor)
	}
	e := f.foe("ravens")
	if hit := f.incomingDamage(e, tank, 12, false, false); hit != 12-m.Armor/3 {
		t.Fatal("armor did not absorb damage", hit, m.Armor)
	}
	f = reloadOrders(t, f)
	if restored := f.frame(false).Party[tank].Armor; restored != m.Armor {
		t.Fatal("armor changed on reload", restored, m.Armor)
	}
}

func TestFounderOrigins(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			t.Run(h.ID+"_"+path, func(t *testing.T) {
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				v := pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + path})
				if v.Creating || v.Level != 1 || f.Progress.Potions != 0 || len(f.Unlocked) != 1 || !f.unlocked(h.ID) || f.hero(h.ID).ClassID != path || v.Story.ID != h.ID || v.CanTrackEnemies != (path == "chain") {
					t.Fatal("wrong start", v.Message, f.Unlocked)
				}
				d := f.story(h.ID)
				for i := range d.Steps {
					playChapter(t, f, d, i)
				}
				if f.Home != nil || f.Lineup != [3]string{h.ID} || len(f.Unlocked) != 1 || f.Progress.Size != 1 {
					t.Fatal("extra hero", f.Lineup, f.Unlocked)
				}
				if h.ID == "kest" && path == "chain" {
					if !f.storyAction("story:alden") {
						t.Fatal("Alden unavailable")
					}
					d = f.story("alden")
					for i := range d.Steps {
						playChapter(t, f, d, i)
					}
					if f.Lineup != [3]string{"alden", "kest"} || f.Leader != 1 || !f.unlocked("alden") {
						t.Fatal("Alden not recruited", f.Lineup)
					}
				}
			})
		}
	}
}

func TestFounderTradeTracking(t *testing.T) {
	f := fresh(t)
	view := func() fieldFrame { return f.frame(false) }
	if view().CanTrackEnemies || !slices.Contains(view().Trackable, "apple") || slices.Contains(view().Trackable, "mint") {
		t.Fatal(view().Trackable)
	}
	use(t, f, "mint")
	if !slices.Contains(view().Trackable, "well") || slices.Contains(view().Trackable, "mint") || slices.Contains(view().Trackable, "iron") {
		t.Fatal(view().Trackable)
	}
	f.warp(f.rules.Spawn)
	f.unlock("kest")
	if view().CanTrackEnemies || slices.Contains(view().Trackable, "jetty") {
		t.Fatal("a companion granted tracking to the controlled hero")
	}
	hunter := slices.Index(f.Lineup[:f.Progress.Size], "kest")
	pulse(f, fieldCommand{Leader: &hunter})
	if len(view().AnimalTracks) == 0 {
		t.Fatal("hunter lost animal tracks")
	}
	if !view().CanTrackEnemies || !slices.Contains(view().Trackable, "jetty") {
		t.Fatal("missing tracker")
	}
	f.Refill["jetty"] = f.Elapsed + 1
	if slices.Contains(view().Trackable, "jetty") {
		t.Fatal("depleted node tracked")
	}
	f.Elapsed += 2
	if !slices.Contains(view().Trackable, "jetty") {
		t.Fatal("regrown node missing")
	}
	leader := 0
	pulse(f, fieldCommand{Leader: &leader})
	if len(view().AnimalTracks) != 0 {
		t.Fatal("animal tracks remained after handing control back")
	}
	f.unlock("rook")
	f.swap("rook")
	if view().CanTrackEnemies || slices.Contains(view().Trackable, "jetty") {
		t.Fatal("reserve tracking")
	}
	f.changeClass("alden:chain")
	if !view().CanTrackEnemies {
		t.Fatal("class specialization did not grant tracking")
	}
}

func TestAllClassLessons(t *testing.T) {
	f := fresh(t)
	seen := map[string]bool{}
	for _, hero := range f.creationFrame(true, "").Roster {
		for _, c := range hero.Classes {
			g := fresh(t)
			g.creating = true
			v := g.creationStep(fieldCommand{Action: "create:" + hero.ID + ":" + c.ID})
			if v.Creating || v.Level != 1 || c.Lesson == nil {
				t.Fatalf("%s %s: invalid new game %s", hero.ID, c.ID, v.Message)
			}
			checkFounderInventory(t, v)
			count := 0
			for _, s := range v.Skills {
				if !s.Basic || !s.Learned {
					continue
				}
				count++
				if s.Name != c.Lesson.Name || s.Description != c.Lesson.Description || s.UpgradeName != c.Signature || s.UpgradeParty != c.Lesson.Party || s.UpgradeLevel != c.Lesson.Level || s.AOE || s.Cooldown <= 0 || s.Cost <= 0 {
					t.Fatalf("%s %s: lesson %#v does not match %#v", hero.ID, c.ID, c.Lesson, s)
				}
				if s.Range != c.Lesson.SkillRange || s.Duration != c.Lesson.Duration || g.attackReach(s.Owner) != c.Lesson.Reach {
					t.Fatalf("%s %s: spell range %.2f cast %.2f attack reach %.2f disagree with preview %+v", hero.ID, c.ID, s.Range, s.Duration, g.attackReach(s.Owner), c.Lesson)
				}
				if c.Lesson.SignatureDescription != s.UpgradeDescription || s.UpgradeDescription == "" {
					t.Fatalf("%s %s: wrong signature effect %q, want %q", hero.ID, c.ID, c.Lesson.SignatureDescription, s.UpgradeDescription)
				}
				for _, group := range g.rules.Skills {
					if group.ID == s.ID && (c.Lesson.SignatureCost != group.Cost || c.Lesson.SignatureCooldown != group.Cooldown || c.Lesson.SignatureDuration != group.Duration) {
						t.Fatalf("%s %s: wrong party skill cost, cooldown or cast time", hero.ID, c.ID)
					}
				}
				next := fmt.Sprintf("Lv %d · %s — %s", c.Lesson.RankLevel, c.Lesson.RankName, c.Lesson.RankDescription)
				if s.Cost != c.Lesson.Cost || s.Cooldown != c.Lesson.Cooldown || s.NextRank != next {
					t.Fatalf("%s %s: preview %d/%.2f/%q, action bar %d/%.2f/%q", hero.ID, c.ID, c.Lesson.Cost, c.Lesson.Cooldown, next, s.Cost, s.Cooldown, s.NextRank)
				}
				seen[s.Name] = true
			}
			if count != 1 {
				t.Fatalf("%s %s: got %d starting abilities", hero.ID, c.ID, count)
			}
		}
	}
	if len(seen) != len(f.heroes) {
		t.Fatal("shared lessons", seen)
	}
}
