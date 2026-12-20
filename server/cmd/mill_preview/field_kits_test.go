package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldKitWorkshop(t *testing.T) {
	f := fresh(t)
	var guide struct {
		Notes map[string]materialNote `json:"material_notes"`
	}
	if err := json.Unmarshal(f.raw, &guide); err != nil {
		t.Fatal(err)
	}
	f.Foes = nil
	f.Gold = 2000
	stations := map[string]string{"craft": "bench", "forge": "smith", "cook": "hearth", "alchemy": "distillery"}
	index := 0
	for _, g := range f.economy.Workshops {
		for _, finish := range g.Finishes {
			for {
				p, step := f.kitNext(g, finish)
				if p.ID == "" {
					break
				}
				if index%2 == 1 && step != len(g.Parts) {
					t.Fatalf("shared chassis charged twice %s", p.ID)
				}
				f.warp(f.place(stations[p.Station]).point)
				f.Trades[p.Profession] = (p.Level - 1) * 5
				for id, n := range p.Needs {
					if note := guide.Notes[id]; note.Name == "" || (note.Hint == "" && note.Recipe == "") {
						t.Fatalf("missing kit ingredient source %s", id)
					}
					f.setCount(id, n)
				}
				card := f.frame(false).Kits[index]
				if card.Command == "" || card.Icon == "" || card.ID != finish.ID {
					t.Fatalf("bad offer %#v", card)
				}
				gold := f.Gold
				f.Gold = p.Gold - 1
				f.commerce(card.Command)
				if f.Portable.Made[p.ID] || f.Gold != p.Gold-1 {
					t.Fatal("overspend")
				}
				f.Gold = gold
				f.Trades[p.Profession]--
				f.commerce(card.Command)
				f.Trades[p.Profession]++
				if f.Portable.Made[p.ID] {
					t.Fatal("untrained build")
				}
				for id, n := range p.Needs {
					f.setCount(id, n-1)
					f.commerce(card.Command)
					if f.Portable.Made[p.ID] || f.count(id) != n-1 {
						t.Fatal("missing input")
					}
					f.setCount(id, n)
				}
				f.warp(f.place("market").point)
				f.commerce(card.Command)
				if f.Portable.Made[p.ID] {
					t.Fatal("built away from station")
				}
				f.warp(f.place(stations[p.Station]).point)
				f.commerce(card.Command)
				f.commerce(card.Command)
				if !f.Portable.Made[p.ID] || f.Gold != gold-p.Gold || !f.validKits(f.Portable) || f.Trades[p.Profession] < (p.Level-1)*5+3 {
					t.Fatalf("wrong debit or progress for %s %#v", p.ID, f.Portable)
				}
				for id := range p.Needs {
					if f.count(id) != 0 {
						t.Fatal("missing charge")
					}
				}
			}
			f.warp(f.place("camp").point)
			card := f.frame(false).Kits[index]
			before := f.Portable.Active
			f.warp(f.place("smith").point)
			f.commerce(card.Command)
			if f.Portable.Active != before {
				t.Fatal("travel swap")
			}
			f.warp(f.place("camp").point)
			f.commerce(card.Command)
			f.commerce(card.Command)
			if f.Portable.Active != finish.ID || f.kitBonus(finish.Effect) != finish.Power {
				t.Fatalf("failed pack %#v %#v", card, f.Portable)
			}
			f.Trades[finish.Profession] = (finish.Master - 1) * 5
			for _, other := range f.economy.Fittings {
				want := 0
				if other.ID == finish.ID {
					want = finish.Power + finish.Bonus
				}
				if f.kitBonus(other.Effect) != want {
					t.Fatalf("bad effect %s", other.ID)
				}
			}
			index++
		}
	}
	if index != 6 || len(f.Portable.Made) != 12 {
		t.Fatal("expected six finishes on three bases")
	}
	path := filepath.Join(t.TempDir(), "workshop.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Portable.Active != f.Portable.Active || restored.Portable.Revision != f.Portable.Revision || len(restored.Portable.Made) != 12 {
		t.Fatal("lost work on reload")
	}
	restored.warp(restored.place("camp").point)
	restored.commerce(restored.frame(false).Kits[index-1].Command)
	if restored.Portable.Active != "" {
		t.Fatal("could not stow")
	}
}

func TestFieldKitLedger(t *testing.T) {
	f := fresh(t)
	if !f.validKits(kitLedger{}) {
		t.Fatal("legacy ledger")
	}
	for _, s := range []kitLedger{
		{Active: "catcher"},
		{Revision: 1, Made: map[string]bool{"lining": true}},
		{Revision: 1, Made: map[string]bool{"catcher": true}},
		{Revision: 1, Made: map[string]bool{"unknown": true}},
		{Revision: 1, Made: map[string]bool{"frame": true}, Active: "frame"},
		{Made: map[string]bool{"frame": true}},
	} {
		if f.validKits(s) {
			t.Fatalf("corrupt ledger %#v", s)
		}
	}
}

func TestFieldKitBenefits(t *testing.T) {
	f := fresh(t)
	salvage := func() int { n, _ := f.salvage(fieldItem{Rarity: f.economy.Rarities[0]}, false); return n }
	quality := func() int { return f.craftQuality(fieldRecipe{Profession: "Tailoring", Quality: 1}) }
	duration := func() float64 { return f.boonDuration("Cooking", recipeEffect{Duration: 20}) }
	bath := func() int { return f.artisanCost(treatment{Gold: 20, Name: "Bath"}).Gold }
	crop := func() int {
		before := f.count("flax")
		f.Beds["plot"] = farmBed{ID: "flax"}
		f.tend("plot")
		return f.count("flax") - before
	}
	find := func() int {
		id := f.economy.Specialties["Mining"].Find
		before := f.count(id)
		f.findSpecimen("Mining", "iron")
		return f.count(id) - before
	}
	a, b, c, d, e, h := salvage(), quality(), duration(), bath(), crop(), find()
	f.Portable.Active = "catcher"
	if salvage() != a+1 || quality() != b {
		t.Fatal("salvage")
	}
	f.Portable.Active = "strops"
	if quality() != b+1 || salvage() != a {
		t.Fatal("quality")
	}
	f.Portable.Active = "cloche"
	if duration() != c+90 {
		t.Fatal("duration")
	}
	f.Portable.Active = "retort"
	if bath() != d-3 || f.artisanCost(treatment{Name: "Bath", Gold: 2}).Gold != 0 {
		t.Fatal("bath")
	}
	f.Portable.Active = "hamper"
	if crop() != e+1 || e == 0 {
		t.Fatal("harvest")
	}
	f.Portable.Active = "phials"
	if find() != h+1 || h == 0 {
		t.Fatal("specimens")
	}
}

func TestFieldKitQuestSupplies(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 22
	f.Trades["Blacksmithing"] = 5
	f.setCount("iron", 2)
	f.setCount("silver", 1)
	f.warp(f.place("smith").point)
	plain := f.frame(false).Kits[0]
	if plain.Command == "" || plain.Lot != nil {
		t.Fatal("expected ordinary build", plain)
	}
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:smith") {
		t.Fatal("could not accept A sharper edge")
	}
	f.warp(f.place("smith").point)
	checkUnbuilt := func(iron int) {
		t.Helper()
		if f.Portable.Made["frame"] || f.Gold != 22 || f.count("iron") != iron || f.count("silver") != 1 {
			t.Fatal("stale kit offer spent supplies")
		}
	}
	f.commerce(plain.Command)
	checkUnbuilt(2)
	review := f.frame(false).Kits[0]
	if review.Command != "" || review.Lot == nil || review.Lot.Label != plain.Action || !strings.Contains(review.Lot.Detail, "2 to 1. Need 2 for A sharper edge") {
		t.Fatal("missing kit warning", review.Lot)
	}
	f.setCount("iron", 3)
	if surplus := f.frame(false).Kits[0]; surplus.Lot != nil || surplus.Command != plain.Command {
		t.Fatal("unnecessary review", surplus)
	}
	f.commerce(review.Lot.Command)
	checkUnbuilt(3)
	f.setCount("iron", 1)
	f.commerce(review.Lot.Command)
	checkUnbuilt(1)
	updated := f.frame(false).Kits[0]
	if updated.Lot == nil || !strings.Contains(updated.Lot.Detail, "1 to 0") {
		t.Fatal("missing updated warning", updated.Lot)
	}
	f.commerce(updated.Lot.Command)
	f.commerce(updated.Lot.Command)
	if !f.Portable.Made["frame"] || f.Gold != 0 || f.count("iron") != 0 || f.count("silver") != 0 || f.Portable.Revision != 1 {
		t.Fatal("reviewed kit should build exactly once")
	}
}
