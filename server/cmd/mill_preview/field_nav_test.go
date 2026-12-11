package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestFieldRoutes(t *testing.T) {
	b, err := os.ReadFile("../../../shared/field_world.json")
	if err != nil {
		t.Fatal(err)
	}
	var w fieldWorld
	if err = json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	mesh := makeMesh(w.Areas, w.Blocks)
	spawn := point{-5, 0}
	check := func(id string, a, b point) {
		if q, _ := mesh.project(b); q.dist(b) > .001 {
			t.Errorf("%s placed outside navigation at %v, nearest %v", id, b, q)
		}
		path := mesh.route(a, b)
		if len(path) == 0 {
			t.Errorf("%s unreachable at %v", id, b)
		}
		for _, p := range path {
			if !mesh.clear(a, p) {
				t.Errorf("%s obstructed segment %v -> %v", id, a, p)
			}
			a = p
		}
	}
	for _, s := range w.Sites {
		check(s.ID, spawn, s.point)
	}
	for _, p := range w.Patrols {
		check(p.ID, spawn, p.point)
		check(p.ID, p.point, point{p.ToX, p.ToZ})
	}
}

func TestFieldCollision(t *testing.T) {
	mesh := makeMesh([]fieldRect{{point{0, 0}, 10, 10}}, []fieldRect{{point{0, 0}, .01, 3}})
	a, b := point{-4, 0}, point{4, 0}
	if mesh.clear(a, b) {
		t.Fatal("thin obstacle is not solid")
	}
	path := mesh.route(a, b)
	if len(path) < 2 || path[len(path)-1] != b {
		t.Fatal(path)
	}
	for _, p := range path {
		if !mesh.clear(a, p) {
			t.Fatal("route crosses solid", a, p)
		}
		a = p
	}
	if len(makeMesh([]fieldRect{{point{-1, -1}, 2, 2}, {point{1, 1}, 2, 2}}, nil).route(point{-1, -1}, point{1, 1})) > 0 {
		t.Fatal("squeezed through touching corners")
	}
}
