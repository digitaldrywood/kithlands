package main

import (
	"path/filepath"
	"testing"
)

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
	for _, s := range f.world.Sites {
		if name := f.economy.Stations[s.Kind]; name != "" && s.Name != name {
			t.Errorf("station names disagree: %q / %q", s.Name, name)
		}
	}
}
