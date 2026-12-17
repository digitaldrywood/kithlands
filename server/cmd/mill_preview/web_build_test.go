package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func webBuildFixture(t *testing.T) (string, func(string, string)) {
	dir := t.TempDir()
	put := func(ext, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "index"+ext), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(".html", `<script src="index.js"></script>
const executable = 'index', mainPack = 'index.pck';
const returningPlayer = false;`)
	for _, ext := range []string{".wasm", ".js", ".audio.worklet.js", ".audio.position.worklet.js", ".pck"} {
		put(ext, "payload"+ext)
	}
	return dir, put
}

func TestWebBuild(t *testing.T) {
	dir, put := webBuildFixture(t)
	fetch := func(h http.Handler, path string) *httptest.ResponseRecorder {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
		return r
	}
	launch := func() (string, string) {
		t.Helper()
		h := withWeb(http.NotFoundHandler(), dir)
		r := fetch(h, "/")
		if !strings.Contains(r.Body.String(), "const returningPlayer = false;") {
			t.Fatal("generic web build requested field assets")
		}
		parts := strings.Split(r.Body.String(), "'")
		if r.Header().Get("Cache-Control") != "no-store" || len(parts) != 5 || !strings.HasPrefix(parts[1], "kith-") || !strings.Contains(parts[0], parts[1]+".js") {
			t.Fatal(r.Body.String())
		}
		if fetch(h, "/index.html").Body.String() != r.Body.String() {
			t.Fatal("shell mismatch")
		}
		for _, ext := range []string{".wasm", ".js", ".audio.worklet.js", ".audio.position.worklet.js", ".pck"} {
			name := parts[1] + ext
			if ext == ".pck" {
				name = parts[3]
			}
			got := fetch(h, "/"+name)
			if got.Code != 200 || !strings.Contains(got.Header().Get("Cache-Control"), "immutable") || got.Body.String() != fetch(h, "/index"+ext).Body.String() {
				t.Fatal(name, got.Code)
			}
		}
		return parts[1], parts[3]
	}
	first, pack := launch()
	put(".pck", "new pack")
	second, next := launch()
	if first != second || pack == next {
		t.Fatal("content invalidated engine or failed to update pack")
	}
	put(".audio.worklet.js", "new mixer")
	third, last := launch()
	if third == second || last != next {
		t.Fatal("worklet did not invalidate engine independently")
	}
}

func TestWebBuildReturningPlayer(t *testing.T) {
	dir, _ := webBuildFixture(t)
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "hero.json")
	start := func() http.Handler {
		t.Helper()
		api, err := g.fieldHandler(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		return withWeb(api, dir)
	}
	h := start()
	check := func(want string) {
		t.Helper()
		for _, url := range []string{"/", "/index.html"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
			if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), "const returningPlayer = "+want+";") {
				t.Fatalf("%s expected returningPlayer %s, got %s", url, want, w.Body.String())
			}
		}
	}
	check("false")
	for _, slot := range []string{"2", "1"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/step?slot="+slot, strings.NewReader(`{"action":"create:alden:cleave:Rowan"}`)))
		if w.Code != http.StatusOK {
			t.Fatal(w.Code)
		}
		if slot == "2" {
			check("false")
		}
	}
	check("true")
	h = start()
	check("true")
}
