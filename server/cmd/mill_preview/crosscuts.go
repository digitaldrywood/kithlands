package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// A crosscut connects existing story chambers, with its own signed rest point.
// The old road rectangles remain valid, including saved companions in transit.
type crosscut struct {
	Name                     string
	From, To, Width, Landing int
	Via                      [][2]int
}

func readCrosscuts(dir string) (map[string][]crosscut, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "field_crosscuts.json"))
	if err != nil {
		return nil, err
	}
	var cuts map[string][]crosscut
	if err = json.Unmarshal(raw, &cuts); err != nil {
		return nil, err
	}
	return cuts, nil
}

func (d storyDef) crosscuts(center point, cuts []crosscut) ([]json.RawMessage, error) {
	if len(cuts) == 0 || len(cuts) > 3 {
		return nil, fmt.Errorf("missing or excessive crosscuts for %s", d.ID)
	}
	var result []json.RawMessage
	names := map[string]bool{}
	for i, c := range cuts {
		if c.From < 0 || c.From >= len(d.Points) || c.To < 0 || c.To >= len(d.Points) || c.From == c.To || c.Name == "" || names[c.Name] || c.Width < 5 || c.Width > 6 || c.Landing < 0 || c.Landing >= len(c.Via) {
			return nil, fmt.Errorf("invalid crosscut %s/%d", d.ID, i)
		}
		names[c.Name] = true
		path := []point{d.Points[c.From]}
		for _, v := range c.Via {
			p := point{float64(v[0]), float64(v[1])}
			if math.Abs(p.X) > 36 || math.Abs(p.Z) > 36 {
				return nil, fmt.Errorf("crosscut beyond %s", d.ID)
			}
			path = append(path, p)
		}
		path = append(path, d.Points[c.To])
		add := func(key string, p point, width float64) {
			r, _ := json.Marshal(map[string]any{"id": d.ID + "_" + key, "story": d.ID, "name": c.Name, "x": center.X + p.X, "z": center.Z + p.Z, "w": width, "d": width})
			result = append(result, r)
		}
		add(fmt.Sprintf("landing_%d", i), path[c.Landing+1], float64(c.Width+2))
		// Relative integer metres avoid thin slivers in the navigation mesh.
		// Advance by at most three in either axis so the strips overlap even
		// at a diagonal turn. Both endpoints are inside 14 m chambers.
		n := 0
		for j, a := range path[:len(path)-1] {
			delta := path[j+1].sub(a)
			count := int(math.Ceil(max(math.Abs(delta.X), math.Abs(delta.Z)) / 3))
			if count == 0 {
				return nil, fmt.Errorf("duplicate waypoint %s/%d", d.ID, i)
			}
			for k := 0; k < count; k++ {
				p := a.add(delta.mul(float64(k) / float64(count)))
				p = point{math.Round(p.X), math.Round(p.Z)}
				if p.dist(path[0]) < 5 || p.dist(path[len(path)-1]) < 5 {
					continue
				}
				add(fmt.Sprintf("cut_%d_%d", i, n), p, float64(c.Width))
				n++
			}
		}
		if n < 2 {
			return nil, fmt.Errorf("short crosscut %s/%d", d.ID, i)
		}
	}
	return result, nil
}
