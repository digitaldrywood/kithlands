package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHuntFromBoss(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	f.Trades["Alchemy"] = 5
	f.warp(f.place("distillery").point)
	f.give("sage", 2)
	f.commerce("make:call_mine")
	if f.Hunting["mine"] > 0 || f.count("sage") != 2 {
		t.Fatal("free call")
	}
	for _, id := range []string{"vault_belfry", "vault_hound"} {
		e := f.foe(id)
		f.warp(e.point)
		f.hit(e, tank, e.HP, "link")
		f.hit(e, tank, e.MaxHP, "link")
	}
	if f.count("bell_ash") != 2 {
		t.Fatal("guardian trophy award")
	}
	f.warp(f.place("distillery").point)
	v := f.frame(false)
	if v.Recipes[0].ID != "call_mine" || !v.Recipes[0].CanMake {
		t.Fatal("call not surfaced at distillery")
	}
	f.commerce("make:call_mine")
	f.commerce("make:call_mine")
	if f.Hunting["mine"] == 0 || f.count("bell_ash") != 1 || f.count("sage") != 1 || f.frame(false).Recipes[0].CanMake {
		t.Fatal("duplicate call")
	}
	e := f.foe("mine")
	f.hit(e, tank, 16, "link")
	path := filepath.Join(t.TempDir(), "hunt.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	rare := g.foe("mine")
	if g.Hunting["mine"] == 0 || rare.HP != e.HP || rare.MaxHP != 470 || rare.Livery != e.Livery || rare.Name != e.Name {
		t.Fatal("quarry lost", rare)
	}
	g.warp(rare.point)
	g.hit(rare, tank, rare.MaxHP, "link")
	if g.count("suncoin") != 1 || g.Hunting["mine"] > 0 || rare.Livery != "" || rare.Name != g.rules.Foes[rare.Kind].Name {
		t.Fatal("trophy or ordinary spawn not restored")
	}
	g.warp(g.place("distillery").point)
	g.commerce("make:call_mine")
	if g.Hunting["mine"] == 0 || rare.HP != 470 {
		t.Fatal("could not repeat hunt", g.Progress.Message)
	}
}

func TestHuntCatalogue(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	f.Trades["Alchemy"] = 5
	for _, h := range f.economy.Hunts.Targets {
		f.warp(f.place("distillery").point)
		f.give("bell_ash", 1)
		f.give("sage", 1)
		f.commerce("make:call_" + h.ID)
		e := f.foe(h.ID)
		if e == nil || f.Hunting[h.ID] == 0 || e.Name != h.Name || e.MaxHP != h.Health || e.Livery != h.Livery {
			t.Fatal("quarry missing", h.ID)
		}
		f.warp(e.point)
		f.hit(e, tank, e.HP, "link")
		if f.count(h.Trophy.ID) != 1 {
			t.Fatal(h.ID, "no trophy")
		}
	}
	for _, r := range f.economy.Hunts.Relics {
		recipe := r.Recipe
		f.Trades[recipe.Profession] = 25
		f.warp(f.place(map[string]string{"craft": "bench", "forge": "smith"}[recipe.Station]).point)
		for m, n := range recipe.Needs {
			f.setCount(m, n)
		}
		f.commerce("make:" + recipe.ID)
		g := f.Equipment[len(f.Equipment)-1]
		if g.Relic != recipe.ID || !g.Locked || !strings.Contains(g.Description, r.perk()) || g.Slot != "charm" || g.TemplateID != recipe.Output {
			t.Fatalf("bad relic %s %#v", recipe.ID, g)
		}
		f.commerce("lock:" + g.ID + ":0")
		if !f.Equipment[len(f.Equipment)-1].protected() || slices.Contains(f.surplus(), g.ID) {
			t.Fatal("relic included in bulk sale")
		}
		f.commerce("equip:" + g.ID)
		actor := f.roleOrder(g.Role)
		foe := f.foe("vault_belfry")
		foe.HP = foe.MaxHP / 2
		foe.Remaining = 0
		if f.huntImpact(foe, actor) != 0 {
			t.Fatal("unconditional bonus", r)
		}
		switch r.Effect {
		case "cast":
			foe.Remaining = 1
		case "opening":
			foe.HP = foe.MaxHP
		case "finish":
			foe.HP = foe.MaxHP / 4
		}
		if f.huntImpact(foe, actor) != r.Power {
			t.Fatal("missing bonus", recipe.ID, g.Role, f.Progress.Message)
		}
		f.commerce("equip:" + g.ID)
		if f.huntImpact(foe, actor) != 0 {
			t.Fatal("unworn bonus")
		}
	}
	path := filepath.Join(t.TempDir(), "charms.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil || g.Marks["relics"] != 6 {
		t.Fatal("reload", err)
	}
	g.Hunting = map[string]int{"unknown": 4}
	if err := g.checkExpedition(&g.expedition); err == nil {
		t.Fatal("unknown quarry accepted")
	}
}

func TestHuntContractChampion(t *testing.T) {
	f := contractParty(t, "alden")
	f.AutoLoot = true
	f.contractAction("alden")
	for i, stage := range f.contract("alden").Stages {
		if stage.Elite == "" {
			continue
		}
		f.Contract.Index = i
		f.spawnWave()
		for _, foe := range f.contractEnemies() {
			if foe != nil && foe.HP > 0 {
				f.warp(foe.point)
				f.hit(foe, tank, foe.HP, "link")
			}
		}
		if f.count("bell_ash") != 1 {
			t.Fatal("missing champion reward")
		}
		return
	}
	t.Fatal("no champion")
}

func TestHuntFixedLevelAndTiming(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	// Train the active heroes as well as the company so the crafted
	// charm is wearable at the level used for the quarry check.
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	f.Trades["Alchemy"] = 5
	f.warp(f.place("distillery").point)
	f.give("sage", 1)
	f.give("bell_ash", 1)
	f.commerce("make:call_mine")
	e := f.foe("mine")
	if e.Level != 4 || e.HP != 470 {
		t.Fatal("quarry scaled to veteran", e)
	}
	f.warp(e.point)
	f.hit(e, tank, e.HP, "link")
	if e.Level != 4 || e.MaxHP != 122 {
		t.Fatal("original patrol not restored")
	}
	f.Trades["Enchanting"] = 10
	f.warp(f.place("bench").point)
	f.give("ironink", 1)
	f.commerce("make:mint_bell")
	g := f.Equipment[len(f.Equipment)-1]
	f.commerce("equip:" + g.ID)
	if g.Relic != "mint_bell" || !f.Equipment[len(f.Equipment)-1].Equipped {
		t.Fatal("expected equipped charm:", f.Progress.Message)
	}
	boss := f.foe("vault_belfry")
	ordinary := boss.HP
	f.hit(boss, tank, 10, "slash")
	base := ordinary - boss.HP
	boss.Remaining = 1.5
	f.events = nil
	hp := boss.HP
	f.hit(boss, tank, 10, "slash")
	if hp-boss.HP != base+6 || len(f.events) < 2 || f.events[0].Label != "The Counterweight" {
		t.Fatal("missing timely hit bonus", base, f.events)
	}
	hp = boss.HP
	f.hit(boss, tank, 10, "link")
	if hp-boss.HP != 10 {
		t.Fatal("bonus repeated on relayed hit")
	}
}

func TestOldHuntLevel(t *testing.T) {
	f := marchingTrio(t)
	f.callQuarry("mine")
	path := filepath.Join(t.TempDir(), "hunt.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["hunting"] = json.RawMessage(`{"mine":true}`)
	data, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	for range 2 {
		state, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if state.Hunting["mine"] != 4 || state.foe("mine").MaxHP != 470 {
			t.Fatal("early hunt rescaled")
		}
		if err = state.save(path); err != nil {
			t.Fatal(err)
		}
	}
}
