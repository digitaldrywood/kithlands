package main

import (
	"path/filepath"
	"testing"
)

func TestGardenCampPrompt(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	prompt := func(want string) {
		t.Helper()
		options := f.frame(false).Nearby
		if len(options) < 2 || options[0].ID != want || (want == "plot" && options[1].ID != "camp") {
			t.Fatalf("expected %s first, got %v", want, options)
		}
	}
	prompt("camp")
	pulse(f, fieldCommand{Action: "seed:flax"})
	prompt("plot")
	pulse(f, fieldCommand{Action: f.tendCommand("plot")})
	prompt("camp")
	f.Elapsed = f.Beds["plot"].Due
	prompt("plot")
	pulse(f, fieldCommand{Action: f.tendCommand("plot")})
	prompt("camp")
	if f.count("flax") != 1 {
		t.Fatal("expected a single flax")
	}
}

func TestFieldGarden(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for plot, id := range f.economy.Plots {
		f.warp(f.place(plot).point)
		use(t, f, plot)
		if f.Beds[plot].ID != id {
			t.Fatal("default crop", plot)
		}
	}
	if len(f.frame(false).Crops) != len(f.economy.Plots) {
		t.Fatal("shared garden state")
	}
	f.warp(f.place("farm").point)
	first := f.Beds["farm"].Due
	use(t, f, "farm")
	watered := f.Beds["farm"].Due
	if watered >= first || !f.Beds["farm"].Watered {
		t.Fatal("no watering bonus")
	}
	use(t, f, "farm")
	if f.Beds["farm"].Due != watered {
		t.Fatal("repeat watering")
	}
	f.Elapsed = watered
	use(t, f, "farm")
	if f.count("flax") != 1 || f.Beds["farm"].ID != "" || f.Beds["plot"].ID != "flax" || f.Progress.Growth == 0 {
		t.Fatal("harvest must preserve other crops")
	}
	pulse(f, fieldCommand{Action: "seed:pumpkin"})
	if f.Beds["farm"].ID != "" {
		t.Fatal("planted without seeds")
	}
	f.give("pumpkin_seed", 1)
	pulse(f, fieldCommand{Action: "seed:pumpkin"})
	if f.Beds["farm"].ID != "pumpkin" || f.count("pumpkin_seed") != 0 {
		t.Fatal("failed to consume seed")
	}
	path := filepath.Join(t.TempDir(), "garden.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if b.Beds["farm"] != f.Beds["farm"] {
		t.Fatal("lost crop")
	}
	b.Foes = nil
	b.Elapsed += 80
	use(t, b, "farm")
	if b.count("pumpkin") != 3 {
		t.Fatal("wrong yield")
	}
}

func TestFieldStationNames(t *testing.T) {
	f := fresh(t)
	works := &f.secondToll.works
	local := map[string]string{works.still.Bench: "alchemy", works.bridle.Forge: "forge", works.rescue.Bench: "craft"}
	for id, kind := range local {
		s := f.place(id)
		f.warp(s.point)
		v := f.frame(true)
		if s.Name == "" || s.Kind != kind || v.Station != kind || v.StationName != s.Name {
			t.Fatalf("wrong local station at %s: %s / %s", id, v.Station, v.StationName)
		}
		matched := 0
		for _, r := range v.Recipes {
			if r.Station == kind {
				matched++
				if r.StationName != s.Name {
					t.Errorf("%s directs the player to %s at %s", r.ID, r.StationName, s.Name)
				}
			}
		}
		if matched == 0 {
			t.Errorf("no recipes for %s", id)
		}
	}
	for _, s := range f.world.Sites {
		name := f.economy.Stations[s.Kind]
		for _, region := range f.storyDefs {
			if s.ID == "bench_"+region.ID {
				if s.Kind != region.Workshop.Station || name == "" {
					t.Errorf("invalid service %q at %q", s.Kind, s.ID)
				}
				name = region.Workshop.Bench
				break
			}
		}
		if name != "" && local[s.ID] == "" && s.Name != name {
			t.Errorf("station names disagree: %q / %q", s.Name, name)
		}
	}
}

func TestGardenGestures(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("plot").point)
	f.sow("plot", "apple")
	check := func(want string) {
		t.Helper()
		var found []fieldEvent
		for _, e := range f.events {
			if e.Kind == "gather" {
				found = append(found, e)
			}
		}
		if len(found) != 1 || found[0].Label != want || found[0].Target != "plot" || found[0].Actor != "0" {
			t.Fatalf("want %s on leader at plot, got %+v", want, found)
		}
		f.events = nil
	}
	check("sow")
	f.tend("plot")
	check("water")
	f.tend("plot")
	check("check")
	f.Elapsed = f.Beds["plot"].Due
	f.tend("plot")
	check("harvest:apple")
	f.sow("plot", "invalid")
	if len(f.events) != 0 {
		t.Fatal("rejected seed animated", f.events)
	}
}
