package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDrillReplay(t *testing.T) {
	for _, practice := range []bool{false, true} {
		g := testGame(t)
		g.chooseFounder = true
		path := filepath.Join(t.TempDir(), "party.json")
		if err := fresh(t).save(path); err != nil {
			t.Fatal(err)
		}
		seed, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		attempt := 0
		if practice {
			g.drillSeed = seed
			attempt++
		}
		handler, err := g.fieldHandler(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		step := func(url, body string, code int) fieldFrame {
			t.Helper()
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(body)))
			if w.Code != code {
				t.Fatalf("%s: %d", url, w.Code)
			}
			var frame fieldFrame
			if code == 200 && !strings.Contains(url, "list") {
				if err := json.Unmarshal(w.Body.Bytes(), &frame); err != nil {
					t.Fatal(err)
				}
				limit := maxFieldStep
				if practice && strings.Contains(body, `"init":true`) {
					limit = 0
				}
				if frame.StepLimit != limit {
					t.Fatalf("step limit for %s = %v, want %v", body, frame.StepLimit, limit)
				}
				if frame.DrillAttempt != attempt {
					t.Fatalf("attempt %d, want %d", frame.DrillAttempt, attempt)
				}
			}
			return frame
		}
		opening := step("/step", `{"init":true}`, 200)
		if opening.AutoLoot {
			t.Fatal("unexpected starting state")
		}
		step("/step", `{"action":"loot-auto:on"}`, 200)
		step("/step?list", `{}`, 200)
		if practice {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", "/preferences", strings.NewReader(`{"motion":1}`)))
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"motion":1`) {
				t.Fatal("drill settings unavailable", w.Code, w.Body.String())
			}
			if _, err := os.Stat(path + ".preferences.json"); !os.IsNotExist(err) {
				t.Fatal("practice preferences escaped the session")
			}
			step("/step?slot=2", `{}`, 400)
			step("/step?list&copy=2", `{}`, 409)
		}
		for _, body := range []string{`{"init":true}`, `{"action":"retry-drill"}`} {
			if !step("/step", body, 200).AutoLoot {
				t.Fatal("ordinary reconnect or stray input reset game")
			}
		}
		for range 2 {
			if practice {
				attempt++
			}
			reset := step("/step", `{"action":"retry-drill","init":true}`, 200)
			if practice && (!bytes.Equal(opening.World, reset.World) || !reflect.DeepEqual(opening.Enemies, reset.Enemies)) {
				t.Fatal("practice retry changed the vault or enemy spawns")
			}
			if reset.AutoLoot == practice {
				t.Fatal("practice did not reset or normal adventure reset")
			}
		}
		got, err := os.ReadFile(path)
		if err != nil || bytes.Equal(got, seed) != practice {
			t.Fatal("incorrect save persistence", err)
		}
	}
}
