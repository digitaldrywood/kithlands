package main

import "testing"

func TestServiceRoutes(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{})
	merchant := v.Services["merchant"]
	if merchant.ID == "" || v.Vendor {
		t.Fatalf("opening services %v", v.Services)
	}
	for kind, s := range v.Services {
		if len(f.mesh.route(f.anchor(), s.point)) == 0 {
			t.Errorf("no route for %s: %s", kind, s.ID)
		}
	}
	use(t, f, merchant.ID)
	if !pulse(f, fieldCommand{}).Vendor {
		t.Fatal("shop did not open after walking")
	}
}

func TestServiceRoutesAcrossGap(t *testing.T) {
	f := fresh(t)
	f.mesh = makeMesh([]fieldRect{{point{0, 0}, 20, 10}, {point{0, 11}, 20, 10}}, nil)
	f.world.Sites = []fieldSite{
		{point: point{0, 7}, ID: "across", Name: "Across", Kind: "merchant"},
		{point: point{9, 0}, ID: "same", Name: "Same", Kind: "merchant"},
	}
	f.indexServices()
	f.Members[f.Leader] = point{0, 4}
	if got := f.serviceRoutes()["merchant"].ID; got != "same" {
		t.Fatal(got)
	}
	f.Members[f.Leader] = point{0, 9}
	if got := f.serviceRoutes()["merchant"].ID; got != "across" {
		t.Fatal(got)
	}
}
