package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func sectionsReply(t *testing.T, frame fieldFrame, validator string, compressed bool) (map[string]json.RawMessage, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/step", nil)
	req.Header.Set(sectionHeader, validator)
	if compressed {
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("X-Field-Compression", "gzip")
	}
	w := httptest.NewRecorder()
	if err := writeField(w, req, frame); err != nil {
		t.Fatal(err)
	}
	var body io.Reader = w.Body
	if compressed {
		z, err := gzip.NewReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		body = z
	}
	var reply map[string]json.RawMessage
	if err := json.NewDecoder(body).Decode(&reply); err != nil {
		t.Fatal(err)
	}
	var tags []string
	if encoded, ok := reply["section_tags"]; ok {
		if err := json.Unmarshal(encoded, &tags); err != nil {
			t.Fatal(err)
		}
		delete(reply, "section_tags")
	}
	version, _, _ := strings.Cut(validator, "/")
	return reply, version + "/" + strings.Join(tags, "/")
}

func TestFrameBookScratch(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("warden").point)
	before := f.frame(false)
	first, tags := sectionsReply(t, before, "5", false)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	after := f.frame(false)
	if !slices.ContainsFunc(after.Quests, func(q journalEntry) bool { return q.ID == "letter" && q.Ready }) {
		t.Fatal("stale letter")
	}
	next, _ := sectionsReply(t, after, tags, false)
	if next["quests"] == nil {
		t.Fatal("quest delta missing")
	}
	kept, _ := sectionsReply(t, before, "5", false)
	if !reflect.DeepEqual(first["quests"], kept["quests"]) {
		t.Fatal("prior journal changed")
	}
	if f.frameBook != nil || f.siteScan != nil || len(f.bookScratch) != 0 || cap(f.bookScratch) == 0 {
		t.Fatal("working book still active")
	}
	for _, q := range f.bookScratch[:cap(f.bookScratch)] {
		if !reflect.ValueOf(q).IsZero() {
			t.Fatal("stale quest scratch")
		}
	}
}

func TestJournalSectionInvalidation(t *testing.T) {
	t.Parallel()
	frame := fieldFrame{Enemies: []fieldEnemy{{HP: 10}}}
	frame.Quests = []journalEntry{{FormationHint: "follow"}}
	frame.Professions = []profession{{Path: "ore"}}
	frame.Contracts = []contractCard{{ID: "crew"}}
	full, tag := sectionsReply(t, frame, "3", false)
	if strings.Count(tag, "/") != 7 {
		t.Fatal("missing journal validators")
	}
	for _, key := range []string{"", "quests", "professions", "contracts", "loot", "quests"} {
		frame.Enemies[0].HP--
		switch key {
		case "quests":
			if frame.Quests == nil {
				frame.Quests = []journalEntry{{FormationHint: "return"}}
			} else {
				frame.Quests = nil
			}
		case "professions":
			frame.Professions[0].Path = "smith"
		case "contracts":
			frame.Contracts = []contractCard{}
		case "loot":
			frame.Loot = append(frame.Loot, lootView{})
		}
		delta, next := sectionsReply(t, frame, tag, true)
		for _, name := range []string{"inventory", "recipes", "roster", "loot", "quests", "professions", "contracts"} {
			if _, ok := delta[name]; ok != (key == name) {
				t.Fatalf("changed %s, received %s = %t", key, name, ok)
			} else if !ok {
				delta[name] = full[name]
			}
		}
		plain, _ := sectionsReply(t, frame, "", false)
		if !reflect.DeepEqual(delta, plain) {
			t.Fatal("journal delta lost a change", key)
		}
		full, tag = delta, next
	}
	for _, bad := range []string{tag[:len(tag)-1], tag + "/extra", strings.Replace(tag, "/", "/x", 1)} {
		recovered, _ := sectionsReply(t, frame, bad, false)
		if !reflect.DeepEqual(recovered, full) {
			t.Fatal("invalid tags must resend the full journal")
		}
	}
}

func TestLootSectionInvalidation(t *testing.T) {
	t.Parallel()
	f := fresh(t)
	for i := range lootCacheThreshold {
		f.drop(lootPile{point: f.anchor(), Name: "Cache", Gold: i + 1, Items: []fieldItem{{ID: "mint", Name: "Mint", Quantity: 1}}})
	}
	frame := f.frame(false)
	frame.World = nil
	legacy, _ := sectionsReply(t, frame, "", false)
	v1, old := sectionsReply(t, frame, "1", false)
	unchanged, _ := sectionsReply(t, frame, old, false)
	if !reflect.DeepEqual(legacy, v1) || !reflect.DeepEqual(unchanged["loot"], legacy["loot"]) {
		t.Fatal("older clients need complete loot")
	}
	full, tag := sectionsReply(t, frame, "2", true)
	if !reflect.DeepEqual(legacy, full) || len(strings.Split(tag, "/")) != 5 {
		t.Fatal("missing initial loot or validator")
	}
	check := func(omit bool) {
		t.Helper()
		got, next := sectionsReply(t, frame, tag, true)
		_, sent := got["loot"]
		if sent == omit {
			t.Fatalf("unexpected loot transfer with %d piles, sent %v", len(frame.Loot), sent)
		}
		for _, key := range []string{"inventory", "recipes", "roster", "loot"} {
			if _, ok := got[key]; !ok {
				got[key] = full[key]
			}
		}
		want, _ := sectionsReply(t, frame, "", false)
		if !reflect.DeepEqual(got, want) {
			t.Fatal("reconstructed frame differs from full response")
		}
		full, tag = got, next
	}
	check(true)
	frame.Gold++
	check(true)
	frame.Loot[0].Near = false
	check(false)
	frame.Loot[1].QuestItems = map[string]string{"mint": "Lantern"}
	check(false)
	frame.Loot[1].Items[0].Quantity++
	check(false)
	frame.Loot[2].Items[0].GearDetails = &GearDetails{LootWearer: "Mira"}
	check(false)
	check(true)
	tag = tag[:len(tag)-1] + "!"
	check(false)
	frame.World = json.RawMessage(`{}`)
	check(false)
	frame.World = nil
	before := frame.Loot
	frame.Loot = before[1:]
	check(false)
	check(false)
	frame.Loot = before
	check(false)
	check(true)
	frame.Loot = []lootView{}
	check(false)
}

func TestFieldSectionInvalidation(t *testing.T) {
	t.Parallel()
	frame := fieldFrame{Roster: []fieldHero{{ID: "mira", Paths: []string{"bloom"}}}, Enemies: []fieldEnemy{{HP: 10}}}
	frame.Inventory = []fieldItem{{OwnerID: "rook"}}
	frame.Recipes = []fieldRecipe{{Needs: map[string]int{"seed": 3}}}
	full, tag := sectionsReply(t, frame, "1", false)
	legacy, _ := sectionsReply(t, frame, "", false)
	if !reflect.DeepEqual(full, legacy) || len(tag) != 100 {
		t.Fatal("initial response is not a full frame")
	}
	for _, header := range []string{"", "3", "1/short", tag[0:3] + "!" + tag[4:], tag + "unused"} {
		got, _ := sectionsReply(t, frame, header, false)
		if !reflect.DeepEqual(got, legacy) {
			t.Fatalf("partial reply to invalid tag %q", header)
		}
	}
	check := func(changed string) {
		t.Helper()
		got, next := sectionsReply(t, frame, tag, true)
		for _, key := range []string{"inventory", "recipes", "roster"} {
			if _, ok := got[key]; ok != (key == changed) {
				t.Fatalf("bad invalidation: changed %s, received %s = %t", changed, key, ok)
			}
			if key != changed {
				got[key] = full[key]
			}
		}
		want, _ := sectionsReply(t, frame, "", false)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("reconstructed packet differs after change to %s", changed)
		}
		full, tag = got, next
	}
	frame.Enemies[0].HP--
	check("")
	frame.Inventory[0].OwnerID = "mira"
	check("inventory")
	if strings.Contains(string(full["recipes"]), `"lesson_source"`) {
		t.Fatal("undiscovered lesson source must be omitted")
	}
	frame.Recipes[0].LessonSource = "Survey chest"
	check("recipes")
	if !strings.Contains(string(full["recipes"]), `"lesson_source":"Survey chest"`) {
		t.Fatal("missing lesson source in recipe update")
	}
	check("")
	frame.Recipes[0].Needs["seed"]++
	check("recipes")
	frame.Roster[0].Paths[0] = "flame"
	check("roster")
	frame.Inventory = nil
	check("inventory")
	frame.Inventory = []fieldItem{}
	check("inventory")
	check("")
	frame.World = json.RawMessage(`{}`)
	fresh, _ := sectionsReply(t, frame, tag, false)
	if _, ok := fresh["roster"]; !ok {
		t.Fatal("world reset reused old session")
	}
	frame.Creating = true
	fresh, _ = sectionsReply(t, frame, "", false)
	got, unknown := sectionsReply(t, frame, tag, false)
	if !reflect.DeepEqual(got, fresh) || unknown != "1/" {
		t.Fatal("creation should receive ordinary full frame")
	}
}

func TestCraftedGearEvent(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.RouteLoot = true
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:smith") {
		t.Fatal("missing smith order")
	}
	f.warp(f.place("smith").point)
	f.give("iron", 6)
	_, tag := sectionsReply(t, f.frame(false), "2", true)
	step := func(action string, crafted bool) string {
		t.Helper()
		reply, next := sectionsReply(t, pulse(f, fieldCommand{Action: action}), tag, true)
		tag = next
		var events []struct {
			Kind, Label string
			GearID      *string `json:"gear_id"`
		}
		if err := json.Unmarshal(reply["events"], &events); err != nil {
			t.Fatal(err)
		}
		seen := false
		var id string
		for _, event := range events {
			if event.Kind != "craft" {
				continue
			}
			if seen || event.Label != "Blacksmithing" {
				t.Fatal("unexpected craft event", action, event)
			}
			seen = true
			if event.GearID != nil {
				id = *event.GearID
				var inventory []fieldItem
				if err := json.Unmarshal(reply["inventory"], &inventory); err != nil {
					t.Fatal(err)
				}
				if id == "" || !slices.ContainsFunc(inventory, func(g fieldItem) bool { return g.ID == id }) {
					t.Fatal("crafted item missing from inventory refresh", id)
				}
			}
		}
		if seen != crafted {
			t.Fatalf("action %q craft event %t, want %t", action, seen, crafted)
		}
		return id
	}
	if id := step("make:oreblade", true); id != "" || len(f.Equipment) != 0 {
		t.Fatal("reserved blade went to the bags", id)
	}
	for i, pack := range []string{"alden", ""} {
		id := step("make:oreblade", true)
		if id == "" || len(f.Equipment) != i+1 || f.Equipment[i].ID != id || f.Equipment[i].PackID != pack {
			t.Fatalf("craft %d returned %q for gear %+v", i, id, f.Equipment)
		}
		step("", false)
	}
	step("make:oreblade", false)
}

func TestPatrolSections(t *testing.T) {
	t.Parallel()
	frame := fieldFrame{Enemies: []fieldEnemy{
		{ID: "watch", HP: 45, point: point{X: 8.5, Z: -21}},
		{ID: "wolf", HP: 34, point: point{X: -5, Z: 23}},
	}}
	plain, _ := sectionsReply(t, frame, "", false)
	first, tag := sectionsReply(t, frame, "4", true)
	if !reflect.DeepEqual(first, plain) || len(strings.Split(tag, "/")) != 9 {
		t.Fatal("initial frame must contain all enemies")
	}
	frame.Enemies[0].X = 8.23456789123456
	frame.Enemies[1].Z = 0
	before := slices.Clone(frame.Enemies)
	step, unchanged := sectionsReply(t, frame, tag, true)
	var positions []float64
	if err := json.Unmarshal(step["enemy_positions"], &positions); err != nil {
		t.Fatal(err)
	}
	if unchanged != tag || step["enemies"] != nil || !slices.Equal(positions, []float64{8.23456789123456, -21, -5, 0}) || !reflect.DeepEqual(frame.Enemies, before) {
		t.Fatal("position update changed order, precision or source")
	}
	full := func(header string) string {
		t.Helper()
		want, _ := sectionsReply(t, frame, "", false)
		got, next := sectionsReply(t, frame, header, true)
		if !reflect.DeepEqual(got["enemies"], want["enemies"]) || got["enemy_positions"] != nil {
			t.Fatal("expected all enemy fields", header)
		}
		return next
	}
	full(tag[:len(tag)-1])
	full("3")
	frame.World = json.RawMessage(`{}`)
	full(tag)
	frame.World = nil
	frame.Enemies[1].HP--
	full(tag)
	next := full(tag)
	if next == tag {
		t.Fatal("HP failed to invalidate dropped response")
	}
	slices.Reverse(frame.Enemies)
	next = full(next)
	frame.Enemies[0].Cast = "rush"
	next = full(next)
	frame.Enemies[0].Phase++
	next = full(next)
	frame.Enemies[1].Variant = "road"
	next = full(next)
	frame.Combat = true
	next = full(next)
	if len(strings.Split(next, "/")) != 8 {
		t.Fatal("combat must bypass position cache")
	}
	next = full(next)
	frame.Combat = false
	next = full(next)
	frame.Enemies = frame.Enemies[1:]
	next = full(next)
	frame.Enemies = nil
	full(next)
}

func TestCombatSections(t *testing.T) {
	t.Parallel()
	f := fieldFrame{Combat: true, Enemies: []fieldEnemy{
		{ID: "guard", Status: "Patrol", HP: 24},
		{ID: "wolf", Status: "Attack", HP: 11, point: point{X: 2, Z: 3}},
		{ID: "watch", Status: "Returning", HP: 5},
	}}
	full := func(header string) string {
		t.Helper()
		plain, _ := sectionsReply(t, f, "", false)
		reply, tag := sectionsReply(t, f, header, true)
		if !reflect.DeepEqual(reply["enemies"], plain["enemies"]) || reply["enemy_updates"] != nil || reply["enemy_positions"] != nil {
			t.Fatal("expected complete enemy roster")
		}
		return tag
	}
	for _, old := range []string{"1", "2", "3", "4"} {
		tag := full(old)
		full(tag)
	}
	first, tag := sectionsReply(t, f, "5", false)
	if string(first["enemy_slots"]) != "[1,2]" || first["enemies"] == nil {
		t.Fatal("combat slot order", string(first["enemy_slots"]))
	}
	slow := tag
	delta := func(header string, compressed bool) {
		t.Helper()
		before := slices.Clone(f.Enemies)
		reply, next := sectionsReply(t, f, header, compressed)
		var rows []fieldEnemy
		var positions []float64
		if next != header || reply["enemies"] != nil || reply["enemy_slots"] != nil || !reflect.DeepEqual(f.Enemies, before) {
			t.Fatal("combat changed roster or mutated source")
		}
		if err := json.Unmarshal(reply["enemy_updates"], &rows); err != nil || !reflect.DeepEqual(rows, before[1:]) {
			t.Fatal("incomplete enemy updates", err)
		}
		if err := json.Unmarshal(reply["enemy_positions"], &positions); err != nil || len(positions) != 2*len(before) {
			t.Fatal("incomplete enemy positions", err)
		}
		for i, e := range before {
			if positions[2*i] != e.X || positions[2*i+1] != e.Z {
				t.Fatal("positions diverged")
			}
		}
	}
	f.Enemies[0].X = 1.75
	f.Enemies[1].HP = 4
	f.Enemies[1].Cast = "howl"
	f.Enemies[2].Z = -7.5
	delta(tag, true)
	f.Enemies[1].HP = 0
	f.Enemies[1].Status = "Defeated"
	f.Enemies[1].Cast = ""
	f.Enemies[1].LootID = "corpse"
	delta(tag, false)
	f.Enemies[1].LootID = ""
	f.Enemies[1].Respawn = 5
	delta(slow, true)
	f.World = json.RawMessage(`{}`)
	full(tag)
	f.World = nil
	full(tag[:len(tag)-1])
	f.Enemies[0].HP--
	tag = full(tag)
	f.Enemies[1].Status = "Patrol"
	f.Enemies[1].HP = 11
	tag = full(tag)
	full(slow)
	slices.Reverse(f.Enemies)
	tag = full(tag)
	f.Combat = false
	tag = full(tag)
	f.Combat = true
	full(tag)
}

func TestFieldOutputLifetime(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	var out fieldOutput
	for range 48 {
		f.rollGear("", 2)
	}
	before := f.frame(false)
	large := f.frameInto(false, &out)
	if !reflect.DeepEqual(large.Enemies, before.Enemies) || !reflect.DeepEqual(large.Inventory, before.Inventory) || !reflect.DeepEqual(large.Available, before.Available) || !reflect.DeepEqual(large.Recipes, before.Recipes) {
		t.Fatal("response diverged")
	}
	old := cap(out.inventory)
	stored, validator := sectionsReply(t, large, "5", true)
	out.release()
	for _, list := range []any{out.inventory, out.recipes, out.enemies, out.available} {
		v := reflect.ValueOf(list)
		for i := range v.Len() {
			if !v.Index(i).IsZero() {
				t.Fatal("response retained a reference", v.Type(), i)
			}
		}
	}
	other := fresh(t)
	small := other.frameInto(false, &out)
	if cap(out.inventory) >= old {
		t.Fatal("held oversized party gear", old, cap(out.inventory))
	}
	changed, _ := sectionsReply(t, small, validator, false)
	if changed["inventory"] == nil {
		t.Fatal("smaller inventory not sent")
	}
	out.release()
	retained, _ := sectionsReply(t, before, "5", false)
	for _, section := range []string{"inventory", "recipes", "enemies", "available"} {
		if !reflect.DeepEqual(stored[section], retained[section]) {
			t.Fatal("prior snapshot changed", section)
		}
	}

	if allocated := testing.AllocsPerRun(20, func() {
		frameList(&out.enemies, len(out.enemies))
		frameList(&out.recipes, len(out.recipes))
		frameList(&out.inventory, len(out.inventory))
		frameList(&out.available, len(out.available))
		out.release()
	}); allocated != 0 {
		t.Fatal("fresh backing arrays after warmup", allocated)
	}
}
