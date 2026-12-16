package main

import (
	"encoding/json"
	"testing"
)

func TestRecipeGuide(t *testing.T) {
	f := fresh(t)
	var w struct {
		Specimens map[string]string       `json:"specimens"`
		Notes     map[string]materialNote `json:"material_notes"`
	}
	if err := json.Unmarshal(f.raw, &w); err != nil {
		t.Fatal(err)
	}
	expected := len(f.wild.Resources) + 2*len(f.storyDefs)
	for _, d := range f.storyDefs {
		for n, stop := range d.Detour.Stops {
			if stop.Herb != "" {
				expected++
				if w.Specimens[springNode(d.ID, n)] != stop.Herb {
					t.Errorf("missing %s spring specimen", stop.Name)
				}
			}
		}
	}
	if len(w.Specimens) == 0 || len(w.Specimens) != expected {
		t.Fatal("missing wilderness harvest art")
	}
	farmSeeds := make(map[string]string)
	for _, d := range f.storyDefs {
		site, _, seed := d.croft()
		farmSeeds[site] = seed
		if w.Specimens[branchNode(d.ID)] != d.Detour.Hollow.Branch.Source {
			t.Errorf("missing %s branch specimen", d.ID)
		}
		id, source := hollowNode(d.ID), d.Detour.Hollow.Source
		note := w.Notes[f.economy.Nodes[id].Item]
		if w.Specimens[id] != source || note.Plate != source {
			t.Errorf("%s must share the %s field illustration, got %+v", id, source, note)
		}
		if _, leaked := f.wild.Resources[id]; leaked {
			t.Errorf("guide added %s to wilderness spawns", id)
		}
	}
	for id, src := range w.Specimens {
		// Remote sites share the source harvest. Only the regional farm adds a packet.
		want := f.economy.Nodes[src]
		want.Seed = farmSeeds[id]
		if want.Item == "" || f.economy.Nodes[id] != want {
			t.Errorf("wrong specimen %s for %s", src, id)
		}
	}
	for site, node := range f.economy.Nodes {
		note := w.Notes[node.Item]
		if _, remote := w.Specimens[site]; !remote && (note.Plate != site || note.Trade != node.Profession) {
			t.Errorf("missing %s field plate for %s", node.Profession, node.Item)
		}
	}
	for _, r := range f.economy.Recipes {
		for id := range r.Needs {
			note := w.Notes[id]
			if note.Name != f.material(id).Name || (note.Hint == "" && note.Recipe == "") {
				t.Errorf("%s missing source for %s", r.Name, id)
			}
		}
	}
	if w.Notes["flaxlinen"].Recipe != "guild_flaxlinen" || w.Notes["mooncord"].Recipe != "guild_mooncord" || w.Notes["opalscale"].Hint == "" {
		t.Fatal(w.Notes)
	}
}

func TestRecipeStockTracksConsumption(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("bench").point)
	f.Trades["Tailoring"] = 5
	f.give("flax", 2)
	f.give("mint", 2)
	f.give("reed", 2)
	check := func(id string, want bool) {
		t.Helper()
		for _, r := range f.frame(true).Recipes {
			if r.ID == id {
				if r.Stocked != want || r.CanMake != want {
					t.Fatalf("%s stocked=%v canMake=%v want=%v", id, r.Stocked, r.CanMake, want)
				}
				return
			}
		}
		t.Fatalf("missing %s", id)
	}
	check("guild_night", false)
	check("guild_flaxlinen", true)
	f.commerce("make:guild_flaxlinen")
	check("guild_night", false)
	f.commerce("make:guild_flaxlinen")
	check("guild_flaxlinen", false)
	check("guild_night", true)
	f.commerce("make:guild_night")
	check("guild_night", false)
}

func TestRecipeGearPreview(t *testing.T) {
	f := fresh(t)
	var catalog struct {
		Gear map[string]recipeGear `json:"recipe_gear"`
	}
	if err := json.Unmarshal(f.raw, &catalog); err != nil {
		t.Fatal(err)
	}
	for _, r := range f.economy.Recipes {
		g, ok := catalog.Gear[r.Output]
		if ok != (r.fittedOutput != nil) {
			t.Fatal("wrong recipe type", r.ID)
		}
		if ok && (g.Slot != r.fittedOutput.Slot || g.Role != r.fittedOutput.Role || g.Fit != r.fittedOutput.craftFitKey()) {
			t.Fatal("wrong gear preview", r.ID, g)
		}
	}
	wrist := catalog.Gear["riverwrap"]
	if wrist.Slot != "wrists" || wrist.ArmorType != "Cloth" || wrist.Base != "+1 power, +1 armor" {
		t.Fatal(wrist)
	}
	if f.frame(false).CraftWearers[wrist.Fit] != "" {
		t.Fatal("absent wearer")
	}
	f.unlock("mira")
	v := f.frame(false)
	if v.CraftWearers[wrist.Fit] != f.hero("mira").Name || len(v.World) != 0 {
		t.Fatal("missing active wearer or repeated catalogue", v.CraftWearers)
	}
}
