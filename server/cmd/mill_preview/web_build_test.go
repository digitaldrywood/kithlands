package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebBuild(t *testing.T) {
	dir := t.TempDir()
	put := func(ext, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "index"+ext), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(".html", `<script src="index.js"></script>
const executable = 'index', mainPack = 'index.pck';`)
	for _, ext := range []string{".wasm", ".js", ".audio.worklet.js", ".audio.position.worklet.js", ".pck"} {
		put(ext, "payload"+ext)
	}
	fetch := func(h http.Handler, path string) *httptest.ResponseRecorder {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
		return r
	}
	launch := func() (string, string) {
		t.Helper()
		h := withWeb(http.NotFoundHandler(), dir)
		r := fetch(h, "/")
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
