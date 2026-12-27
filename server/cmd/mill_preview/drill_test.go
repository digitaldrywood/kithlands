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
	"time"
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
				if strings.Contains(body, `"init":true`) {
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

func TestDrillCounter(t *testing.T) {
	for _, tc := range []struct {
		id   string
		left float64
		want string
	}{
		{"interrupt", .1, "late"},
		{"interrupt", .101, "stopped"},
		{"interrupt", 0, "hit"},
		{"guard", .1, "late"},
		{"guard", .101, "covered"},
		{"guard", 6, "early"},
		{"guard", 0, "shield"},
		{"guard", 1, "unavailable"},
	} {
		t.Run(tc.want+"-"+tc.id, func(t *testing.T) {
			f, e := profileParty(t)
			f.drillSeed = []byte("practice")
			f.last = time.Now()
			if tc.left > 0 {
				f.markCast(e, "Sweep", tc.left, 2, f.Members[tank])
			}
			if tc.want == "unavailable" {
				f.Cooldowns[tc.id] = 2
			}
			v := pulse(f, fieldCommand{Action: tc.id})
			got := v.DrillCounter
			if got == nil || got.Result != tc.want || got.Target != e.ID || (tc.left > 0 && got.Cast != "Sweep") {
				t.Fatalf("wanted %s, got %+v, %s, %+v", tc.want, got, v.Message, v.Events)
			}
			if pulse(f, fieldCommand{}).DrillCounter != nil {
				t.Fatal("drill repeated a counter on a later frame")
			}
		})
	}
	f, e := profileParty(t)
	f.markCast(e, "Sweep", .4, 2, f.Members[tank])
	if pulse(f, fieldCommand{Action: "interrupt"}).DrillCounter != nil {
		t.Fatal("adventure exposed practice feedback")
	}
}
