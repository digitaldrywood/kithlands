package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompanionPlanting(t *testing.T) {
	f := fresh(t)
	for _, p := range f.economy.Nursery.Beds {
		t.Run(p.Seed, func(t *testing.T) {
			f := fresh(t)
			reload := func() {
				t.Helper()
				file := filepath.Join(t.TempDir(), "nursery.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				next, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f = next
			}
			seed := f.seed(p.Seed)
			f.discover("Herbalism", p.Sources[0])
			f.discover("Herbalism", p.Sources[1])
			reload()
			if f.Cuttings[p.Seed] != p.Sources[0] {
				t.Fatal("lost first cutting")
			}
			f.warp(f.place("farm").point)
			if seed.Stock != "" {
				f.give(seed.Stock, 1)
			}
			f.Trades["Farming"] = 5*(p.Level-1) - 1
			quote := func() string {
				for _, s := range f.frame(false).Seeds {
					if s.ID == p.Seed {
						return s.Pair.Command
					}
				}
				return ""
			}
			if quote() != "" {
				t.Fatal("below farming requirement")
			}
			f.Trades["Farming"]++
			cmd := quote()
			if cmd == "" {
				t.Fatal("missing offer")
			}
			f.warp(f.place("plot").point)
			f.commerce(cmd)
			if len(f.Beds) != 0 || f.Cuttings[p.Seed] == "" {
				t.Fatal("stale plot command")
			}
			f.warp(f.place("farm").point)
			f.commerce(cmd)
			f.commerce(cmd)
			if f.Beds["farm"].Companion != p.Sources[0] || f.Cuttings[p.Seed] != "" || seed.Stock != "" && f.count(seed.Stock) != 0 {
				t.Fatal("invalid pairing")
			}
			f.give("compost", 1)
			f.commerce("compost:farm")
			reload()
			b := f.Beds["farm"]
			if !b.Fed || b.Companion != p.Sources[0] {
				t.Fatal("missing compost or cutting")
			}
			qty := f.cropYield(seed, b)
			if qty != f.cropYield(seed, farmBed{Fed: true})-1 || !strings.Contains(f.frame(false).Crops[0].Forecast, fmt.Sprintf("%d %s + 1 %s", qty, seed.Name, p.Harvest.Name)) {
				t.Fatal("forecast", qty)
			}
			before := f.count(seed.ID)
			f.Elapsed = b.Due
			f.tend("farm")
			if f.count(seed.ID)-before != qty || f.count(p.Harvest.ID) != 1 || seed.Stock != "" && f.count(seed.Stock) != 1 {
				t.Fatal("bad harvest", f.Progress.Message)
			}
			f.discover("Herbalism", p.Sources[0])
			f.commerce(cmd)
			if len(f.Beds) != 0 {
				t.Fatal("replayed quote")
			}
			for i, r := range p.Recipes {
				if i > 0 {
					f.give(p.Harvest.ID, 1)
				}
				for id, n := range r.Needs {
					if id != p.Harvest.ID {
						f.give(id, n)
					}
				}
				for _, site := range f.world.Sites {
					if site.Kind == r.Station {
						f.warp(site.point)
						break
					}
				}
				f.Trades[r.Profession] = 5 * (r.Level - 1)
				old := f.count(r.Output)
				f.commerce("make:" + r.ID)
				if f.count(r.Output) != old+1 || f.count(p.Harvest.ID) != 0 {
					t.Fatal("processing", r.ID, f.Progress.Message)
				}
			}
		})
	}
}
func TestCuttingsAndForecast(t *testing.T) {
	f := fresh(t)
	f.Gold = 100
	f.warp(f.place("market").point)
	f.commerce("buy:mint")
	if len(f.Cuttings) != 0 {
		t.Fatal("retail herb granted a cutting")
	}
	f.warp(f.place("mint").point)
	use(t, f, "mint")
	if f.Cuttings["apple"] != "mint" {
		t.Fatal("wild harvest missed")
	}
	f.warp(f.place("plot").point)
	f.Trades["Farming"] = 9
	f.Samples = map[string][]string{"Farming": {"sage"}}
	f.commerce("seed:apple")
	if f.Cuttings["apple"] != "mint" {
		t.Fatal("normal planting lost cutting")
	}
	f.give("compost", 1)
	f.commerce("compost:plot")
	c := f.frame(false).Crops[0]
	if !strings.Contains(c.Forecast, "Sunfibre") || !strings.Contains(c.Forecast, "2 Root gold") {
		t.Fatal("missed new specialty", c)
	}
	f.Elapsed = f.Beds["plot"].Due
	f.tend("plot")
	if f.count("sunfibre") != 1 || f.count("rootgold") != 2 {
		t.Fatal("forecast mismatch")
	}
	f.Cuttings["apple"] = "fern"
	if err := f.checkCuttings(f.fieldBank); err == nil {
		t.Fatal("invalid cutting accepted")
	}
}
