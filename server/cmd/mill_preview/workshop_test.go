package main

import "testing"

func TestWorkshopServices(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			if station, vendor := f.facilities(); station.ID != "" || vendor != "" {
				t.Fatal("services reachable from start")
			}
			n := d.Workshop.point
			for _, id := range []string{"shop_" + d.ID, "bench_" + d.ID} {
				service := f.place(id)
				porch := service.sub(n.mul(6.))
				if f.mesh.clear(service.point, porch) || len(f.mesh.route(porch, service.point)) < 2 {
					t.Fatal(id, "must route around the front wall")
				}
				opened := false
				cmd := fieldCommand{Action: "use:" + id}
				for i := 0; i < 150 && !opened; i++ {
					v := pulse(f, cmd)
					cmd = fieldCommand{}
					for _, evt := range v.Events {
						if evt.Kind == "open" && evt.Target == id {
							opened = true
						}
					}
				}
				if !opened {
					t.Fatalf("did not reach %s: %v %s", id, f.anchor(), f.Progress.Message)
				}
				station, vendor := f.facilities()
				if service.Kind == "merchant" {
					if vendor != id {
						t.Fatal("wrong merchant", id, vendor)
					}
				} else if station.Kind != d.Workshop.Station {
					t.Fatal("wrong bench", id, station)
				}
			}
			f.Progress.HP[0] = 1
			f.Mana[0] = 1
			use(t, f, "cot_"+d.ID)
			if f.Progress.HP[0] <= 1 || f.Mana[0] != 100 || f.canSwap() {
				t.Fatal("cot should restore health and mana without changing the story party", f.Progress.Message)
			}
			use(t, f, d.stepID(-2))
			if station, vendor := f.facilities(); station.ID != "" || vendor != "" {
				t.Fatal("still in shop after entering hall")
			}
			if f.Chapters[d.ID] != 0 {
				t.Fatal("workshop visit advanced story")
			}
		})
	}
}
