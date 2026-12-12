package main

import (
	"strings"
	"testing"
)

func TestFieldPreparation(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for name, site := range map[string]string{"Herbalism": "mint", "Fishing": "millrace", "Mining": "iron"} {
		s := f.economy.Specialties[name]
		f.warp(f.place(site).point)
		use(t, f, site)
		pack := "prepare:" + name + ":pack"
		pulse(f, fieldCommand{Action: pack})
		if f.Prepared[name] {
			t.Fatal("prepared without supply", name)
		}
		f.give(s.Preparation, 2)
		mark := f.Marks[s.Preparation]
		for _, cmd := range []string{pack, pack, "prepare:" + name + ":unpack", "prepare:" + name + ":unpack", pack} {
			pulse(f, fieldCommand{Action: cmd})
		}
		if !f.Prepared[name] || f.count(s.Preparation) != 1 || f.Marks[s.Preparation] != mark {
			t.Fatal("duplicate or refunded charge", name)
		}
		if f.count(s.Find) > 0 {
			t.Fatal("unearned bonus", name)
		}
		f.Elapsed = f.Refill[site] + f.Elapsed
		use(t, f, site)
		if f.Prepared[name] || f.count(s.Find) != 1 {
			t.Fatal("prepared harvest failed", name, f.Progress.Message)
		}
		f.Elapsed = f.Refill[site] + f.Elapsed
		use(t, f, site)
		if f.count(s.Find) != 1 || f.count(s.Preparation) != 1 {
			t.Fatal("repeat charge", name)
		}
	}
}

func TestFieldCompost(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.give("compost", 2)
	f.warp(f.place("farm").point)
	use(t, f, "farm")
	due := f.Beds["farm"].Due
	f.warp(f.place("market").point)
	pulse(f, fieldCommand{Action: "compost:farm"})
	if f.count("compost") != 2 {
		t.Fatal("remote treatment")
	}
	f.warp(f.place("farm").point)
	pulse(f, fieldCommand{Action: "compost:farm"})
	pulse(f, fieldCommand{Action: "compost:farm"})
	use(t, f, "farm")
	if f.count("compost") != 1 || !f.Beds["farm"].Fed || f.Beds["farm"].Due != due || f.Beds["farm"].Watered {
		t.Fatal("stacked treatment")
	}
	f.Elapsed = due
	use(t, f, "farm")
	if f.count("rootgold") != 1 || f.count("flax") != 3 {
		t.Fatal("wrong harvest")
	}
	use(t, f, "farm")
	use(t, f, "farm")
	pulse(f, fieldCommand{Action: "compost:farm"})
	if f.count("compost") != 1 || f.Beds["farm"].Fed {
		t.Fatal("fed a watered bed")
	}
}

func TestFieldRecipeOutputs(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for _, r := range f.economy.Recipes {
		if !strings.HasPrefix(r.ID, "field_") {
			continue
		}
		for _, s := range f.world.Sites {
			if s.Kind == r.Station {
				f.warp(s.point)
				break
			}
		}
		f.Trades[r.Profession] = 5 * (r.Level - 1)
		for id, count := range r.Needs {
			f.give(id, count)
		}
		before := f.Marks["craft:"+r.ID]
		pulse(f, fieldCommand{Action: "make:" + r.ID})
		if f.Marks["craft:"+r.ID] != before+1 {
			t.Fatal("could not make", r.ID, f.Progress.Message)
		}
		if r.Quality != 0 {
			gear := f.Equipment[len(f.Equipment)-1]
			if gear.TemplateID != r.Output {
				t.Fatal("wrong output", r.ID, gear)
			}
		}
	}
}

// This branch of TestPilgrimage starts at the real Vale checkpoint. Resources
// are bought with quest earnings or gathered using ordinary movement and time.
func (p *pilgrimage) fieldwork() {
	for _, need := range []struct {
		id string
		n  int
	}{
		{"mint", 5}, {"flax", 5}, {"iron", 4}, {"sage", 4}, {"apple", 1}, {"pumpkin_seed", 1},
	} {
		p.supply(need.id, need.n)
	}
	p.study("Blacksmithing", "Weaving")
	p.route("smith", "make:field_wedge", "bench", "make:field_compost", "make:field_fly", "make:field_blotter")
	p.study("Tailoring", "Enchanting")
	p.visit("bench")
	for range 3 {
		p.route("make:guild_flaxlinen", "make:guild_ironink")
	}
	p.route("prepare:Fishing:pack", "prepare:Herbalism:pack", "prepare:Mining:pack")
	if len(p.f.Prepared) != 3 {
		p.fail("missing preparation")
	}
	p.plantSquash()
	p.checkpoint("Reserved supplies and compost")
	p.route("mint", "millrace", "iron")
	if p.f.count("blueoil") < 1 || p.f.count("riftglass") < 1 || p.f.count("opalscale") < 1 {
		p.fail("missing specimens")
	}
	p.route("bench", "make:field_river_prism", "make:field_ashwing_cloak")
	if p.f.Marks["craft:field_ashwing_cloak"] != 1 {
		p.fail("failed cloak")
	}
	for p.f.Beds["farm"].Due > p.f.Elapsed {
		p.turn("")
	}
	p.visit("farm")
	if p.f.count("rootgold") < 1 || p.f.count("pumpkin_seed") != 1 || p.f.count("pumpkin") < 5 {
		p.fail("failed harvest")
	}
	p.visit("market")
	gold := p.f.count("rootgold")
	seals := p.f.Marks["seals"]
	p.turn("order:field_garden")
	if p.f.Marks["seals"] <= seals || p.f.count("rootgold") != gold-1 {
		p.fail("failed delivery")
	}
	p.checkpoint("Seed fund and Wind veil")
}

func TestFieldPreparedDiscovery(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Trades["Mining"] = 10
	f.warp(f.place("iron").point)
	use(t, f, "iron")
	f.give("wedge", 1)
	pulse(f, fieldCommand{Action: "prepare:Mining:pack"})
	f.warp(f.place("silver").point)
	use(t, f, "silver")
	if f.count("riftglass") != 2 || f.count("starslate") != 1 || len(f.Samples["Mining"]) != 0 {
		t.Fatal("lost prepared set bonus", f.Progress.Message)
	}
}

func (p *pilgrimage) plantSquash() { p.plantFed("farm", "pumpkin") }

func (p *pilgrimage) plantFed(plot, crop string) {
	site := p.f.place(plot)
	p.v = pulse(p.f, fieldCommand{Go: true, point: site.point})
	for range 100 {
		if p.f.near(site) {
			break
		}
		if p.v.Combat {
			p.fight()
			p.v = pulse(p.f, fieldCommand{Go: true, point: site.point})
		} else {
			p.turn("")
		}
	}
	p.route("seed:"+crop, "compost:"+plot)
	if !p.f.Beds[plot].Fed || p.f.Beds[plot].ID != crop {
		p.fail("unfed " + crop)
	}
}
