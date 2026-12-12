package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Preserve the renderer's dressing metadata alongside the authoritative geometry.
func (f *fieldSession) initFrontier(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_frontier.json"))
	if err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"frontier", b}); err != nil {
		return err
	}
	return f.initReckoning(dir)
}

type realmLayer struct {
	key  string
	data []byte
}

// Each file extends the same four ordered collections. Decode the large
// base and publish one resulting map, keeping all renderer-only properties.
func (f *fieldSession) mergeRealms(layers ...realmLayer) error {
	var world map[string]json.RawMessage
	if err := json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	keys := [...]string{"areas", "sites", "patrols", "blocks"}
	for _, layer := range layers {
		var extra map[string]json.RawMessage
		if err := json.Unmarshal(layer.data, &extra); err != nil {
			return err
		}
		if extra[layer.key] == nil {
			return fmt.Errorf("missing %s bounds", layer.key)
		}
		world[layer.key] = extra[layer.key]
		for _, k := range keys {
			// Both documents have already been validated above. Keep each array
			// in its original JSON representation until the final typed decode.
			base, added := bytes.TrimSpace(world[k]), bytes.TrimSpace(extra[k])
			if len(base) < 2 || len(added) < 2 || base[0] != '[' || added[0] != '[' {
				return fmt.Errorf("expected %s arrays in %s", k, layer.key)
			}
			if len(bytes.TrimSpace(added[1:len(added)-1])) == 0 {
				continue
			}
			if len(bytes.TrimSpace(base[1:len(base)-1])) == 0 {
				world[k] = added
				continue
			}
			base[len(base)-1] = ','
			world[k] = append(base, added[1:]...)
		}
	}
	data, err := json.Marshal(world)
	if err != nil {
		return err
	}
	f.raw = data
	return json.Unmarshal(data, &f.world)
}
