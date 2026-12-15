package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// A permutation of nine distinct keys from the action bar palette.
// Missing assignments in older files retain the original number row.
func validActionKeys(values map[string]int) bool {
	var seen [18]bool
	for i := range 9 {
		key, ok := values["action_"+strconv.Itoa(i)]
		if !ok {
			key = i
		}
		if key < 0 || key >= len(seen) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

// Preferences are local to a server installation and shared by all nine saves.
// An empty object reads current choices. Updates merge only known controls.
func preferences(base string) http.Handler {
	limits := map[string]int{"Master": 100, "Music": 100, "Ambience": 100, "Effects": 100,
		"graphics": 2, "resolution": 2, "shadows": 1, "motion": 1, "movement": 3, "wheel": 1, "numbers": 1, "danger": 2, "contrast": 1, "map_size": 2, "map_zoom": 2, "map_opacity": 4,
		"map_party": 1, "map_objective": 1, "map_tracks": 1}
	for i := range 9 {
		limits["action_"+strconv.Itoa(i)] = 17
	}
	var mu sync.Mutex
	path := base + ".preferences.json"
	var current map[string]int
	// Retry failed reads on the next request. Only a missing file means
	// first launch. A temporary disk error must never authorize a reset.
	load := func() (map[string]int, error) {
		values := map[string]int{}
		if base == "" {
			return values, nil
		}
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			return values, nil
		}
		if err != nil {
			return nil, err
		}
		var disk map[string]*int
		if err := json.Unmarshal(data, &disk); err != nil {
			return nil, err
		}
		if disk == nil {
			return nil, errors.New("empty preferences")
		}
		for k, v := range disk {
			if v == nil {
				return nil, errors.New("null preference")
			}
			if max, ok := limits[k]; ok && *v >= 0 && *v <= max {
				values[k] = *v
			}
		}
		if !validActionKeys(values) {
			for i := range 9 {
				delete(values, "action_"+strconv.Itoa(i))
			}
		}
		return values, nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var patch map[string]int
		mu.Lock()
		defer mu.Unlock()
		if current == nil {
			var err error
			current, err = load()
			if err != nil {
				http.Error(w, "could not read preferences", http.StatusServiceUnavailable)
				return
			}
		}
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
		if !validActionKeys(next) {
			http.Error(w, "duplicate assignment", 400)
			return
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
