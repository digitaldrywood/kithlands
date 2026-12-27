package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// A running preview serves a single export. The engine and its audio worklets
// change together. Updating game content alone must not invalidate WebAssembly.
func buildKey(dir string, suffixes []string) (string, error) {
	sum := sha256.New()
	for _, ext := range suffixes {
		f, err := os.Open(filepath.Join(dir, "index"+ext))
		if err != nil {
			return "", err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			return "", err
		}
		_, _ = fmt.Fprintf(sum, "%s %x\n", ext, h.Sum(nil))
	}
	return fmt.Sprintf("kith-%x", sum.Sum(nil)), nil
}

func mountBuild(mux *http.ServeMux, dir string, api http.Handler) {
	const tag = `<script src="index.js"></script>`
	const names = `const executable = 'index', mainPack = 'index.pck';`
	shell, err := os.ReadFile(filepath.Join(dir, "index.html"))
	page := string(shell)
	if err != nil || !strings.Contains(page, tag) || !strings.Contains(page, names) {
		return // Direct editor exports and the original mill use ordinary filenames.
	}
	files := []string{".js", ".wasm", ".audio.worklet.js", ".audio.position.worklet.js"}
	engine, err := buildKey(dir, files)
	if err != nil {
		return
	}
	data, err := buildKey(dir, []string{".pck"})
	if err != nil {
		return
	}
	for _, ext := range append(files, ".pck") {
		name, mime := engine, "text/javascript; charset=utf-8"
		switch ext {
		case ".pck":
			name, mime = data, "application/octet-stream"
		case ".wasm":
			mime = "application/wasm"
		}
		next := webAsset(filepath.Join(dir, "index"+ext), mime)
		mux.HandleFunc("GET /"+name+ext, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			next.ServeHTTP(w, r)
		})
	}
	page = strings.Replace(page, tag, `<script src="`+engine+`.js"></script>`, 1)
	page = strings.Replace(page, names, fmt.Sprintf("const executable = '%s', mainPack = '%s.pck';", engine, data), 1)
	field, _ := api.(*fieldAPI)
	returningPage := strings.Replace(page, "const returningPlayer = false;", "const returningPlayer = true;", 1)
	serve := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		body := page
		if field != nil {
			if origin, returning := field.arrival(); returning {
				body = returningPage
				if origin != "" {
					id, _ := json.Marshal(origin)
					body = strings.Replace(body, "const arrivalOrigin = '';", "const arrivalOrigin = "+string(id)+";", 1)
				}
			}
		}
		_, _ = io.WriteString(w, body)
	}
	mux.HandleFunc("GET /{$}", serve)
	mux.HandleFunc("GET /index.html", serve)
}
