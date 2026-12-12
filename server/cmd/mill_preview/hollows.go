package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type hollowPlan struct {
	Name, Cache, Source string
	Stop                int
	Path                [][2]float64
}

func hollowNode(id string) string  { return "upland_" + id }
func hollowChest(id string) string { return "relic_" + id }

// Keep the ordinary rectangular floors. Narrow, overlapping landings
// trace the bends on the opposite shore from each inhabited district.
func (f *fieldSession) hollowMap(d storyDef, center point, areas, sites *[]json.RawMessage) error {
	h := d.Detour.Hollow
	plant := f.place(h.Source)
	if h.Name == "" || h.Cache == "" || h.Stop <= 0 || h.Stop >= len(h.Path)-1 || (plant.Kind != "gather" && plant.Kind != "herbs") {
		return fmt.Errorf("invalid hollow in %s", d.ID)
	}
	n := 0
	floor := func(p point, w, depth float64) {
		a, _ := json.Marshal(map[string]any{"story": d.ID, "name": h.Name, "id": fmt.Sprintf("%s_trail_hollow_%d", d.ID, n), "x": p.X, "z": p.Z, "w": w, "d": depth})
		*areas = append(*areas, a)
		n++
	}
	var last point
	for i, v := range h.Path {
		if math.Abs(v[0]) > 38 || math.Abs(v[1]) > 68 || v[1]*d.Detour.Stops[0].Z > 0 {
			return fmt.Errorf("hollow trail leaves %s", d.ID)
		}
		p := center.add(point{v[0], v[1]})
		if i > 0 {
			delta := p.sub(last)
			steps := int(math.Ceil(max(math.Abs(delta.X), math.Abs(delta.Z)) / 3))
			for j := range steps {
				q := last.add(delta.mul(float64(j) / float64(steps)))
				floor(point{math.Round(q.X), math.Round(q.Z)}, 5, 5)
			}
		}
		if i == h.Stop || i == len(h.Path)-1 {
			id, name, kind, model := hollowNode(d.ID), plant.Name, plant.Kind, h.Source
			if i == h.Stop {
				floor(p, 8, 7)
			} else {
				id, name, kind, model = hollowChest(d.ID), h.Cache, "chest", "Cache"
				floor(p, 9, 6)
			}
			site, _ := json.Marshal(map[string]any{"story": d.ID, "id": id, "name": name, "kind": kind, "hollow": model, "x": p.X, "z": p.Z})
			*sites = append(*sites, site)
		}
		last = p
	}
	return nil
}

// Resolve aliases only after the base profession catalogue is loaded.
// Each outcrop has its own persistent refill timer, like Far Roads nodes.
func (f *fieldSession) checkHollows() error {
	for _, d := range f.storyDefs {
		node, ok := f.economy.Nodes[d.Detour.Hollow.Source]
		if !ok || (node.Profession != "Farming" && node.Profession != "Herbalism") {
			return fmt.Errorf("unknown hollow harvest for %s", d.ID)
		}
		f.economy.Nodes[hollowNode(d.ID)] = node
	}
	return nil
}
