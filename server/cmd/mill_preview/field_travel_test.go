package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Move a complete party over the actual map, checking the approach to each
// landmark as well as formation recovery after passing the last obstacle.
func TestValeApproaches(t *testing.T) {
	data, err := os.ReadFile("../../../shared/field_world.json")
	if err != nil {
		t.Fatal(err)
	}
	var vale fieldWorld
	if err = json.Unmarshal(data, &vale); err != nil {
		t.Fatal(err)
	}
	f := marchingTrio(t)
	f.Foes = nil
	start := f.place("camp").point
	for _, shape := range []string{"column", "wedge", "spread"} {
		f.Formation = shape
		for _, site := range vale.Sites {
			route := f.mesh.route(start, site.point)
			if len(route) == 0 {
				t.Fatalf("no route to %s", site.ID)
			}
			f.warp(start)
			f.Facing = point{X: 1}
			f.path = route
			for n := 0; len(f.path) > 0; n++ {
				if n > 1200 {
					t.Fatalf("unreachable %s", site.ID)
				}
				prev := f.Members
				f.move(.075)
				for i, m := range f.Members {
					if m.dist(prev[i]) > .424 || !f.mesh.clear(prev[i], m) {
						t.Fatalf("%s %s %d got %v -> %v", shape, site.ID, i, prev, m)
					}
				}
			}
			for range 40 {
				f.move(.075)
			}
			last := f.Members
			for range 5 {
				f.move(.075)
			}
			if last != f.Members || f.anchor().dist(site.point) > .001 {
				t.Fatalf("%s at %s did not settle: %v -> %v", shape, site.ID, last, f.Members)
			}
			for i, member := range f.Members {
				if member.dist(f.anchor()) > 4 {
					t.Fatalf("%s at %s stranded %d: %v", shape, site.ID, i, f.Members)
				}
				for _, other := range f.Members[:i] {
					if member.dist(other) < .48 {
						t.Fatalf("%s at %s overlapping: %v", shape, site.ID, f.Members)
					}
				}
			}
		}
	}
}
