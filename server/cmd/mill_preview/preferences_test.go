package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPresentationPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "subdir", "game")
	h := withWeb(preferences(path), t.TempDir())
	post := func(data string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/preferences", strings.NewReader(data)))
		if w.Code != status {
			t.Fatalf("%s got %d", data, w.Code)
		}
		return w.Body.String()
	}
	post(`{"Music":50,"motion":1,"contrast":1,"danger":2}`, 200)
	post(`{"movement":3}`, 200)
	post(`{"movement":4}`, 400)
	post(`{"graphics":0}`, 200)
	post(`{"graphics":1}`, 200)
	post(`{"graphics":2}`, 200)
	post(`{"graphics":3}`, 400)
	post(`{"graphics":-1}`, 400)
	post(`{"danger":3}`, 400)
	post(`{"contrast":2}`, 400)
	post(`{"action_0":1}`, 400)
	post(`{"action_0":1,"action_1":0}`, 200)
	post(`{"action_2":18}`, 400)
	post(`{"action_2":17}`, 200)
	for _, bad := range []string{`{"Music":30,"xp":1}`, `{"Effects":-1}`, `{"motion":null}`, `{"resolution":3}`, `null`, `{}{}`} {
		post(bad, 400)
	}
	post(`{"map_party":0,"map_objective":0,"map_tracks":1,"map_opacity":0}`, 200)
	post(`{"map_tracks":2}`, 400)
	post(`{"map_zoom":2}`, 200)
	post(`{"map_zoom":3}`, 400)
	h = preferences(path)
	if got := post("{}", 200); got != `{"Music":50,"action_0":1,"action_1":0,"action_2":17,"contrast":1,"danger":2,"graphics":2,"map_objective":0,"map_opacity":0,"map_party":0,"map_tracks":1,"map_zoom":2,"motion":1,"movement":3}` {
		t.Fatal(got)
	}
}

func TestPreferencesRetryAfterUnreadableFile(t *testing.T) {
	base := filepath.Join(t.TempDir(), "company")
	file := base + ".preferences.json"
	h := preferences(base)
	post := func(body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/preferences", strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("expected %d, got %d", want, w.Code)
		}
		return w.Body.String()
	}
	for _, broken := range []string{`{"Music":`, "null", `{"Music":null}`} {
		if err := os.WriteFile(file, []byte(broken), 0600); err != nil {
			t.Fatal(err)
		}
		post("{}", 503)
		post(`{"map_zoom":2}`, 503)
		if data, err := os.ReadFile(file); err != nil || string(data) != broken {
			t.Fatalf("replaced damaged settings %q: %v", data, err)
		}
	}
	if err := os.WriteFile(file, []byte(`{"Music":37}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := post(`{"map_zoom":2}`, 200); got != `{"Music":37,"map_zoom":2}` {
		t.Fatal(got)
	}
}
