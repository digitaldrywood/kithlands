package main

import (
	"net/http/httptest"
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
	post(`{"Music":50,"motion":1}`, 200)
	for _, bad := range []string{`{"Music":30,"xp":1}`, `{"Effects":-1}`, `{"motion":null}`, `{"resolution":3}`, `null`, `{}{}`} {
		post(bad, 400)
	}
	h = preferences(path)
	if got := post("{}", 200); got != `{"Music":50,"motion":1}` {
		t.Fatal(got)
	}
}
