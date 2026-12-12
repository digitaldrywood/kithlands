package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

type cutArea struct {
	fieldRect
	ID, Story string
}

func (r cutArea) overlaps(s cutArea) bool {
	return math.Abs(r.X-s.X) < (r.W+s.W)/2 && math.Abs(r.Z-s.Z) < (r.D+s.D)/2
}

func cutLength(t *testing.T, m navMesh, a, b point) float64 {
	t.Helper()
	var length float64
	for _, next := range m.route(a, b) {
		if !m.clear(a, next) {
			t.Fatalf("route crosses a gap %v -> %v", a, next)
		}
		length += a.dist(next)
		a = next
	}
	if a.dist(b) > .001 {
		t.Fatalf("route ended at %v instead of %v", a, b)
	}
	return length
}

func TestCrosscutRoutes(t *testing.T) {
	f := fresh(t)
	var world struct {
		Areas []cutArea
		Sites []struct {
			point
			Story string
		}
	}
	if err := json.Unmarshal(f.raw, &world); err != nil {
		t.Fatal(err)
	}
	cuts, err := readCrosscuts(fieldShared)
	if err != nil {
		t.Fatal(err)
	}
	var original []fieldRect
	var rooms, added []cutArea
	for _, r := range world.Areas {
		key := strings.TrimPrefix(r.ID, r.Story+"_")
		if r.Story != "" && (strings.HasPrefix(key, "cut_") || strings.HasPrefix(key, "landing_")) {
			added = append(added, r)
			continue
		}
		original = append(original, r.fieldRect)
		switch key {
		case "hall", "shop", "gallery", "porch", "steps", "door":
			rooms = append(rooms, r)
		}
	}
	old := makeMesh(original, f.world.Blocks)
	for _, r := range added {
		for _, s := range rooms {
			if r.overlaps(s) {
				t.Errorf("%s bypasses %s", r.ID, s.ID)
			}
		}
	}
	for i, d := range f.storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			center := point{-300 - float64(i)*100, 0}
			for _, s := range world.Sites {
				if s.Story == d.ID {
					cutLength(t, f.mesh, d.Start, s.point)
					cutLength(t, f.mesh, s.point, d.Start)
				}
			}
			for _, c := range cuts[d.ID] {
				a, b := center.add(d.Points[c.From]), center.add(d.Points[c.To])
				oldLen := cutLength(t, old, a, b)
				newLen := cutLength(t, f.mesh, a, b)
				t.Logf("%s %.2f -> %.2f", c.Name, oldLen, newLen)
				if oldLen-newLen < .5 {
					t.Errorf("%s not selected as a shortcut", c.Name)
				}
			}
			var saved float64
			trip := func(i, j int) {
				a, b := f.place(d.stepID(i)), f.place(d.stepID(j))
				saved += max(0., cutLength(t, old, a.point, b.point)-cutLength(t, f.mesh, a.point, b.point))
			}
			for step := 1; step < len(d.Steps); step++ {
				trip(step-1, step)
			}
			for _, v := range d.Chronicle.Vows {
				prev := sentinel
				for _, stop := range v.Stops {
					trip(prev, stop.Site)
					prev = stop.Site
				}
				trip(prev, v.Repair.Site)
				trip(v.Repair.Site, councilVisit)
			}
			if saved < 3. {
				t.Errorf("only %.1fm saved on actual story or pledge journeys", saved)
			}
		})
	}
}
