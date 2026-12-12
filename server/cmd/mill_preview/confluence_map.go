package main

import (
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
	if err = f.mergeRealm("frontier", b); err != nil {
		return err
	}
	return f.initReckoning(dir)
}

func (f *fieldSession) mergeRealm(key string, b []byte) error {
	var err error
	var world, extra map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	if err = json.Unmarshal(b, &extra); err != nil {
		return err
	}
	if extra[key] == nil {
		return fmt.Errorf("missing %s bounds", key)
	}
	world[key] = extra[key]
	for _, key := range []string{"areas", "sites", "patrols", "blocks"} {
		var base, extension []json.RawMessage
		if err = json.Unmarshal(world[key], &base); err != nil {
			return err
		}
		if err = json.Unmarshal(extra[key], &extension); err != nil {
			return err
		}
		world[key], err = json.Marshal(append(base, extension...))
		if err != nil {
			return err
		}
	}
	f.raw, err = json.Marshal(world)
	if err != nil {
		return err
	}
	return json.Unmarshal(f.raw, &f.world)
}
