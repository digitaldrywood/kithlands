package main

import (
	"fmt"
	"testing"
)

func TestFrontierRoute(t *testing.T) {
	f := fresh(t)
	previous := f.place("cf00")
	for i := 1; i <= 18; i++ {
		site := f.place(fmt.Sprintf("cf%02d", i))
		route := f.mesh.route(previous.point, site.point)
		if site.Kind != "frontier" || len(route) == 0 || route[len(route)-1] != site.point {
			t.Fatalf("unreachable stop %d from %s: %v", i, previous.ID, route)
		}
		previous = site
	}
	if len(f.mesh.route(previous.point, f.place("camp").point)) != 0 {
		t.Fatal("walkable leak to mainland")
	}
	for _, p := range f.world.Patrols {
		if p.X > 400 && !f.mesh.clear(p.point, point{p.ToX, p.ToZ}) {
			t.Errorf("patrol hits block: %s", p.ID)
		}
	}
}
