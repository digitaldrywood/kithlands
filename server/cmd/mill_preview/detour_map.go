package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

type detourStop struct {
	point
	Name, Model, Line string
}
type detourPlan struct {
	Hollow                                                            hollowPlan
	Host, Name, District, Role, Mode, Item, Hook, Help, Carry, Finish string
	Gold                                                              int
	Sequence                                                          []int
	Stops                                                             []detourStop
	Paths                                                             [][][2]float64
}

func readDetours(dir string) (map[string]*detourPlan, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "field_detours.json"))
	if err != nil {
		return nil, err
	}
	var plans map[string]*detourPlan
	if err = json.Unmarshal(raw, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

func detourID(id string) string          { return "detour_" + id }
func stopID(id string, index int) string { return detourID(id) + "_" + strconv.Itoa(index) }

// Extend each existing land beyond its first row of villages. Preserve all
// original floors, including rooms in which a previous save can resume.
// A chain of overlapping strips traces an angled path without changing the
// rectangular navigation contract used by walls, casting and party members.
func (d storyDef) expandMap(center point, areas, sites *[]json.RawMessage) (json.RawMessage, error) {
	p := d.Detour
	if p == nil || p.Host == "" || p.Name == "" || len(p.Stops) != 4 || len(p.Paths) == 0 || p.Gold < 0 || p.Hook == "" || p.Finish == "" || p.Help == "" || p.Item == "" || !slices.Contains([]string{"gather", "links", "order", "survey", "ferry"}, p.Mode) {
		return nil, fmt.Errorf("invalid extension for %s", d.ID)
	}
	if p.Mode == "order" && (len(p.Sequence) < 3 || slices.ContainsFunc(p.Sequence, func(n int) bool { return n < 1 || n > 3 })) {
		return nil, fmt.Errorf("invalid sequence for %s", d.ID)
	}
	add := func(key, name string, q point, w, h float64) {
		r, _ := json.Marshal(map[string]any{"id": d.ID + "_" + key, "name": name, "story": d.ID, "x": center.X + q.X, "z": q.Z, "w": w, "d": h})
		*areas = append(*areas, r)
	}
	for n, stop := range p.Stops {
		if math.Abs(stop.X) > 35 || math.Abs(stop.Z) > 68 || math.Abs(stop.Z) < 37 || stop.Model == "" || stop.Name == "" || stop.Line == "" {
			return nil, fmt.Errorf("invalid stop %d for %s", n, d.ID)
		}
		width, depth := 12., 10.
		if n == 0 {
			width, depth = 15., 13.
		}
		add("terrace_"+strconv.Itoa(n), stop.Name, stop.point, width, depth)
		prop := "trail"
		if n == 0 {
			prop = "npc"
		}
		s, _ := json.Marshal(map[string]any{"id": stopID(d.ID, n), "name": stop.Name, "story": d.ID, "kind": "detour", "prop": prop, "fixture": stop.Model, "model": p.Role, "index": n, "x": center.X + stop.X, "z": stop.Z})
		*sites = append(*sites, s)
	}
	occupied := map[point]bool{}
	for _, path := range p.Paths {
		if len(path) < 2 {
			return nil, fmt.Errorf("empty trail for %s", d.ID)
		}
		for j, v := range path {
			if math.Abs(v[0]) > 40 || math.Abs(v[1]) > 69 {
				return nil, fmt.Errorf("trail beyond %s", d.ID)
			}
			if j == 0 {
				continue
			}
			a, b := point{path[j-1][0], path[j-1][1]}, point{v[0], v[1]}
			steps := int(math.Ceil(max(math.Abs(a.X-b.X), math.Abs(a.Z-b.Z)) / 3.5))
			for k := 0; k < steps; k++ {
				q := a.add(b.sub(a).mul(float64(k) / float64(steps)))
				q = point{math.Round(q.X), math.Round(q.Z)}
				if occupied[q] {
					continue
				}
				occupied[q] = true
				add("trail_"+strconv.Itoa(len(occupied)), p.District, q, 6, 6)
			}
		}
	}
	return json.Marshal(map[string]any{"id": d.ID, "story": d.ID, "name": d.Name, "x": center.X, "z": 0, "w": 88, "d": 152})
}
