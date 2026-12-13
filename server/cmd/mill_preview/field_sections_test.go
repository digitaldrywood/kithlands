package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http/httptest"
	"reflect"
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
	return reply, "1/" + strings.Join(tags, "/")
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
	for _, header := range []string{"", "2", "1/short", tag[0:3] + "!" + tag[4:], tag + "unused"} {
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
