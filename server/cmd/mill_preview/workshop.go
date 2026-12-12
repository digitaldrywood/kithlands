package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type workshopDef struct {
	point
	Name, Merchant, Bench, Station string
	Layout                         shopLayout
}

// Coordinates in the room's own axes. Positive Z faces the porch.
// Each wall bay has space for one service. No site can block the door.
type shopLayout struct {
	Counter point `json:"counter"`
	Cot     point `json:"cot"`
	Bench   point `json:"bench"`
}

func (l shopLayout) valid() bool {
	used := map[int]bool{}
	for i, p := range []point{l.Counter, l.Cot, l.Bench} {
		wall := 0
		switch {
		case math.Abs(p.X) >= 2 && math.Abs(p.X) <= 3 && math.Abs(p.Z) <= 1.25:
			if i > 0 && math.Abs(p.X) < 2.7 {
				return false
			}
			wall = 1
			if p.X < 0 {
				wall = -1
			}
		case p.Z <= -1.6 && p.Z >= -2.5 && math.Abs(p.X) >= 1.45 && math.Abs(p.X) <= 1.85:
			if i > 0 && p.Z > -2.25 {
				return false
			}
		default:
			return false
		}
		if used[wall] {
			return false
		}
		used[wall] = true
	}
	return true
}

// Walking into a shop uses the same navigation mesh as the square outside.
// The counter and workbench use the usual proximity and line-of-sight rules.
func workshop(d storyDef, plaza point) ([]json.RawMessage, []json.RawMessage, error) {
	w := d.Workshop
	n := w.point
	aligned := (math.Abs(n.X) == 1 && n.Z == 0) || (math.Abs(n.Z) == 1 && n.X == 0)
	if !aligned || !w.Layout.valid() || n == d.Hall.point || w.Name == "" || w.Merchant == "" || w.Bench == "" || w.Station == "" {
		return nil, nil, fmt.Errorf("invalid workshop in %s", d.ID)
	}
	across := point{-n.Z, n.X}
	center := plaza.add(n.mul(11.5))
	local := func(p point) point { return center.add(across.mul(p.X)).sub(n.mul(p.Z)) }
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
			if id == "bench_"+d.ID {
				m["layout"] = w.Layout
			}
		}
		b, _ := json.Marshal(m)
		return b
	}
	rooms := []json.RawMessage{
		record(d.ID+"_porch", "", w.Name, plaza.add(n.mul(8)), 2, 2),
		record(d.ID+"_shop", "", w.Name, center, 6, 5),
	}
	sites := []json.RawMessage{
		record("shop_"+d.ID, "merchant", w.Merchant, local(w.Layout.Counter), 0, 0),
		record("cot_"+d.ID, "rest", w.Name, local(w.Layout.Cot), 0, 0),
		record("bench_"+d.ID, w.Station, w.Bench, local(w.Layout.Bench), 0, 0),
	}
	return rooms, sites, nil
}
