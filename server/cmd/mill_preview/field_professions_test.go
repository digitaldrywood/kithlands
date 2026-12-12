package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldRareHarvest(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	f.Gold = 100
	f.commerce("buy:trout")
	if f.count("trout") != 1 || len(f.Samples["Fishing"]) != 0 {
		t.Fatal("purchase counted as fishing")
	}
	for _, id := range []string{"millrace", "millrace", "crossing"} {
		f.warp(f.place(id).point)
		f.Elapsed = max(f.Elapsed, f.Refill[id])
		use(t, f, id)
	}
	if f.count("riverpearl") != 0 || len(f.Samples["Fishing"]) != 2 {
		t.Fatalf("duplicate samples counted %v", f.Samples)
	}
	path := filepath.Join(t.TempDir(), "trade.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.Foes = nil
	if !strings.Contains(g.tradeSummary("Fishing"), "2 / 3") {
		t.Fatal("lost samples", g.Samples)
	}
	g.warp(g.place("jetty").point)
	use(t, g, "jetty")
	if g.count("riverpearl") != 1 || len(g.Samples["Fishing"]) != 0 {
		t.Fatal("no pearl", g.Samples)
	}
	g.Trades["Mining"] = 10
	for _, id := range []string{"iron", "silver"} {
		g.warp(g.place(id).point)
		use(t, g, id)
	}
	if g.count("starslate") != 1 || !strings.Contains(g.tradeSummary("Mining"), "Active") {
		t.Fatal("missing specialist bonus", g.Samples)
	}
}

func TestFieldArtisanBench(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("bench").point)
	f.give("trout", 1)
	f.give("sage", 1)
	f.give("reed", 1)
	f.commerce("make:guild_riverhide")
	f.commerce("make:guild_riverhide")
	if f.count("riverhide") != 1 || f.count("trout") != 0 || f.count("sage") != 0 || len(f.events) != 1 || f.events[0].Kind != "craft" || f.events[0].Label != "Leatherworking" {
		t.Fatal("failed to process once", f.events)
	}
	f.commerce("make:guild_pineguard")
	if len(f.Equipment) != 1 || f.Equipment[0].TemplateID != "pineguard" || f.count("riverhide") != 0 || f.Trades["Leatherworking"] < 4 {
		t.Fatal("recipe chain failed", f.Progress.Message)
	}
	f.give("riverhide", 2)
	f.give("blackglass", 1)
	f.give("mooncord", 1)
	f.commerce("make:guild_pinewatch_head")
	if len(f.Equipment) != 1 || f.count("mooncord") != 1 || len(f.events) != 2 {
		t.Fatal("ignored level requirement")
	}
	f.Trades["Leatherworking"] = 15
	f.commerce("make:guild_pinewatch_head")
	if len(f.Equipment) != 2 || f.Equipment[1].Rarity != "artifact" || f.count("mooncord") != 0 {
		t.Fatal("quality floor or specialty missing", f.Progress.Message)
	}
	f.Trades["Enchanting"] = 10
	f.give("amber", 1)
	f.give("filings", 1)
	f.Gold = 4
	f.commerce("socket:" + f.Equipment[1].ID)
	if f.Trades["Enchanting"] < 12 || f.Equipment[1].Gem == "" || f.Gold != 0 || len(f.events) != 4 {
		t.Fatal("specialist socket discount", f.Progress.Message)
	}
}

func TestFieldGuildCatalog(t *testing.T) {
	f := fresh(t)
	if len(f.economy.Specialties) != 12 {
		t.Fatal("missing specialty")
	}
	for _, r := range f.economy.Recipes {
		if !strings.HasPrefix(r.ID, "guild_") {
			continue
		}
		for key, amount := range r.Needs {
			f.give(key, amount)
		}
		f.Trades[r.Profession] = 15
		f.makeRecipe(r)
		if effect, ok := f.economy.Effects[r.Output]; ok {
			if f.Buffs[r.Output]-f.Elapsed <= effect.Duration {
				t.Fatal("no bonus boon time", r.ID)
			}
		} else if f.material(r.Output).ID != "" {
			if f.count(r.Output) < 1 {
				t.Fatal("no material output", r.ID)
			}
		} else if len(f.Equipment) == 0 || f.Equipment[len(f.Equipment)-1].TemplateID != r.Output {
			t.Fatal("wrong gear output", r.ID)
		}
	}
}
