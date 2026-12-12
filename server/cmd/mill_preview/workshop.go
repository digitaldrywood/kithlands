package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type workshopDef struct {
	point
	Name, Merchant, Bench, Station string
}

// Walking into a shop uses the same navigation mesh as the square outside.
// The counter and workbench use the usual proximity and line-of-sight rules.
func workshop(d storyDef, plaza point) ([]json.RawMessage, []json.RawMessage, error) {
	w := d.Workshop
	n := w.point
	aligned := (math.Abs(n.X) == 1 && n.Z == 0) || (math.Abs(n.Z) == 1 && n.X == 0)
	if !aligned || n == d.Hall.point || w.Name == "" || w.Merchant == "" || w.Bench == "" || w.Station == "" {
		return nil, nil, fmt.Errorf("invalid workshop in %s", d.ID)
	}
	across := point{-n.Z, n.X}
	center := plaza.add(n.mul(11.5))
	record := func(id, kind, label string, p point, width, depth float64) json.RawMessage {
		m := map[string]any{"id": id, "story": d.ID, "name": label, "x": p.X, "z": p.Z}
		if kind == "" {
			if n.X != 0 {
				width, depth = depth, width
			}
			m["w"], m["d"] = width, depth
		} else {
			m["kind"] = kind
			m["workshop"] = true
		}
		b, _ := json.Marshal(m)
		return b
	}
	rooms := []json.RawMessage{
		record(d.ID+"_porch", "", w.Name, plaza.add(n.mul(8)), 2, 2),
		record(d.ID+"_shop", "", w.Name, center, 6, 5),
	}
	sites := []json.RawMessage{
		record("shop_"+d.ID, "merchant", w.Merchant, center.add(across.mul(-2.06)).add(n.mul(.41)), 0, 0),
		record("cot_"+d.ID, "rest", w.Name, center.add(across.mul(-1.46)).add(n.mul(2.4)), 0, 0),
		record("bench_"+d.ID, w.Station, w.Bench, center.add(across.mul(2.83)).add(n.mul(.27)), 0, 0),
	}
	return rooms, sites, nil
}
