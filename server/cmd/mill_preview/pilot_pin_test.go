package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGlasswingExpedition(t *testing.T) {
	source := os.Getenv("KITHLANDS_PIN_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_PIN_REPLAY to the trio at Linn before the Bow Tax")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "pin.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	load := func(t *testing.T) *pilgrimage {
		t.Helper()
		g := testGame(t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, collectNearby: true}
		return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "play.json"), prepared: true}
	}
	p := load(t)
	p.previous = p.f.Elapsed
	proof := func(label string) {
		t.Helper()
		if dest := os.Getenv("KITHLANDS_PIN_PROOF"); dest != "" {
			if err := p.f.save(filepath.Join(dest, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Log("Start", p.f.Progress.XP, p.f.level(), p.f.Elapsed, p.f.Members)
	p.route("salt_back", "sun_back", "camp")
	start, gold := p.f.Elapsed, p.f.Gold
	lead := healer
	p.input(fieldCommand{Leader: &lead})
	p.turn("trade:learn:Alchemy")
	pin := p.f.economy.Projects["Alchemy"].Recipe
	p.turn("recipe-pin:" + pin.ID)
	if p.v.RecipePlan == nil || p.v.RecipePlan.ID != pin.ID {
		p.fail("cannot track Glasswing pin")
	}
	t.Log("planning", p.v.RecipePlan.Lines)
	proof("planning")
	p.visit("apiary")
	if p.v.RecipePlan == nil || !strings.Contains(strings.Join(p.v.RecipePlan.Lines, " "), p.f.material("moss").Name) || !strings.Contains(strings.Join(p.v.RecipePlan.Lines, " "), "Try ") {
		p.fail("no route to a new herbal sample")
	}
	proof("harvest")
	p.visit("moss")
	pilotAlchemy(p.campaign)
	proof("sample")
	p.route("fern", "marsh", "mint")
	if p.f.count("mint") == 0 {
		p.route("market", "buy:mint")
	}
	p.visit("distillery")
	if p.f.tradeLevel("Alchemy") < 2 {
		p.turn("make:guild_mireoil")
	}
	t.Logf("Pin request L%d %+d gold Alchemy XP %d stock %v", p.f.level(), p.f.Gold-gold, p.f.tradeXP("Alchemy"), p.f.Goods)
	proof("ingredients")
	id := p.project("Alchemy", false)
	p.checkpoint("Glasswing pin")
	proof("crafted")
	if p.f.count("reed") == 0 {
		p.visit("marsh")
	}
	if p.f.count("mint") == 0 {
		p.route("market", "buy:mint")
	}
	p.visit("distillery")
	paper := p.f.count("blotter")
	p.turn("make:guild_mireoil")
	if p.f.count("blotter") != paper+1 {
		p.fail("no project bonus")
	}
	lead = tank
	p.input(fieldCommand{Leader: &lead})
	t.Logf("Alchemy and oil %.1fs %+d gold stock %v", p.f.Elapsed-start, p.f.Gold-gold, p.f.Goods)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	proof("hunt")
	if err := p.f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"salvage", "pin"} {
		t.Run(mode, func(t *testing.T) {
			r := load(t)
			if mode == "pin" {
				r.turn("equip:" + id)
			} else {
				r.turn("salvage:" + id)
				if slices.ContainsFunc(r.f.Equipment, func(item fieldItem) bool { return item.ID == id }) {
					t.Fatal("control could still equip the pin")
				}
			}
			r.pressure = &partyPressure{}
			worn := r.f.rewardLoadout(r.f.hero("mira")).worn["charm"].ID
			t.Logf("Mira %s L%d %v worn %v", mode, r.f.heroLevel("mira"), r.f.gearBonus("mira"), worn)
			if (worn == id) != (mode == "pin") {
				t.Fatal("wrong pin loadout")
			}
			r.previous = r.f.Elapsed
			pilotSaltSound(r, true, 2, 4)
			t.Logf("Bow Tax %s hits %d damage %d heals %d cast %d low %d mana %.1f", mode, r.pressure.hits, r.pressure.damage, r.pressure.heal, r.pressure.casts, r.pressure.low, r.pressure.mana)
			pilotMint(r, 1, true)
			if (r.f.rewardLoadout(r.f.hero("mira")).worn["charm"].ID == id) != (mode == "pin") {
				t.Fatal("Mint loadout crossed over")
			}
			t.Logf("Mint %s L%d hits %d damage %d heals %d casts %d low %d mana %.1f", mode, r.f.level(), r.pressure.hits, r.pressure.damage, r.pressure.heal, r.pressure.casts, r.pressure.low, r.pressure.mana)
		})
	}
}
