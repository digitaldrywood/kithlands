package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// Preferences are local to a server installation and shared by all nine saves.
// An empty object reads current choices. Updates merge only known controls.
func preferences(base string) http.Handler {
	limits := map[string]int{"Master": 100, "Music": 100, "Ambience": 100, "Effects": 100,
		"resolution": 2, "shadows": 1, "motion": 1, "movement": 2, "wheel": 1, "numbers": 1, "map_size": 2, "map_opacity": 4}
	var mu sync.Mutex
	path := base + ".preferences.json"
	current := map[string]int{}
	if base != "" {
		var disk map[string]int
		if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &disk) == nil {
			for k, v := range disk {
				if max, ok := limits[k]; ok && v >= 0 && v <= max {
					current[k] = v
				}
			}
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var patch map[string]int
		mu.Lock()
		defer mu.Unlock()
		next := make(map[string]int)
		for k, v := range current {
			next[k] = v
		}
		var raw map[string]json.RawMessage
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2048))
		if err != nil || json.Unmarshal(data, &raw) != nil || raw == nil || json.Unmarshal(data, &patch) != nil {
			http.Error(w, "invalid preferences", 400)
			return
		}
		for k, v := range patch {
			if max, ok := limits[k]; !ok || v < 0 || v > max || string(raw[k]) == "null" {
				http.Error(w, "invalid preference", 400)
				return
			}
			next[k] = v
		}
		buf, _ := json.Marshal(next)
		if len(patch) > 0 && base != "" {
			if err := storePreferences(path, buf); err != nil {
				http.Error(w, "could not save preferences", 500)
				return
			}
		}
		current = next
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(buf)
	})
}

func storePreferences(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".prefs-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
