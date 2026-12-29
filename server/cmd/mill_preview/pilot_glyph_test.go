package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGlyphPassage(t *testing.T) {
	source := os.Getenv("KITHLANDS_GLYPH_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_GLYPH_REPLAY to an earned trio at level 15 after the Mint")
	}
	dir := trialBandDir(t)
	p, hold := reservePilot(t, source, dir)
	c := p.campaign
	if p.v.Level != 15 || c.f.Progress.Size != 3 || c.f.Leader != tank || !c.f.done("salt_wages") {
		t.Fatal("expected post-Mint trio")
	}
	c.collectNearby = true
	p.prepared = true
	proof := func(label string) {
		t.Helper()
		trialCheckpoint(p, dir)
		if root := os.Getenv("KITHLANDS_GLYPH_PROOF"); root != "" {
			if err := c.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	lead := func(slot int) {
		t.Helper()
		p.visit("camp")
		p.input(fieldCommand{Leader: &slot})
		if c.f.Leader != slot {
			c.fail("artisan handoff")
		}
	}
	start, gold := c.f.Elapsed, c.f.Gold
	p.visit("camp")
	pilotSmith(c)
	if c.f.tradeLevel("Blacksmithing") < 2 {
		p.route("market", "buy:iron", "buy:iron", "smith", "make:oreblade")
	}
	p.route("iron", "crystal", "silver")
	lead(healer)
	p.route("trade:learn:Leatherworking", "bench", "make:guild_riverhide")
	lead(tank)
	p.route("market", "buy:iron", "buy:iron", "smith", "make:guild_blackglass")
	proof("smith")
	crest := p.project("Blacksmithing", false)
	equip := func(id string, slot int) {
		t.Helper()
		p.turn("equip:" + id)
		if w := c.wear.items[id]; w == nil || w.wearer != c.f.Lineup[slot] || w.worn <= 0 {
			t.Fatal("wrong wearer", id, w)
		}
	}
	equip(crest, tank)
	lead(striker)
	pilotEnchant(c, 1)
	p.route("market", "buy:iron", "buy:sage", "bench", "make:guild_ironink")
	p.route("jetty", "millrace", "crossing")
	lead(tank)
	p.route("fern", "iron", "crystal", "silver")
	p.route("market", "buy:iron", "buy:iron", "smith", "make:guild_blackglass")
	p.turn("recipe-pin:" + c.f.economy.Projects["Enchanting"].Recipe.ID)
	if plan := c.v.RecipePlan; plan == nil || len(plan.Lines) != 2 || plan.Lines[0] != "Lead with "+c.f.Company[striker].Name {
		t.Fatal("missing enchanter handoff", plan)
	}
	proof("handoff")
	lead(striker)
	p.visit("bench")
	proof("glyph")
	glyph := p.project("Enchanting", true)
	equip(glyph, striker)
	lead(healer)
	pilotLogging(c)
	for _, id := range []string{"moss_east", "apple", "redcap", "moss"} {
		if c.f.Refill[id] <= c.f.Elapsed {
			p.visit(id)
		}
	}
	p.route("bench", "make:split_plank")
	proof("crook")
	crook := p.project("Logging", false)
	equip(crook, healer)
	lead(tank)
	proof("company")
	departure := c.f.Elapsed
	reserveGear(p, hold)
	t.Logf("Crest, glyph and crook %.1fs gold %+d XP %d", c.f.Elapsed-start, c.f.Gold-gold, c.f.Progress.XP)
	pilotShoals(p, dir, 1)
	pilotLightship(p, dir, 1)
	proof("return")
	reserveGear(p, hold)
	for _, id := range []string{crest, glyph, crook} {
		w := c.wear.items[id]
		if w == nil || w.worn < c.f.Elapsed-departure || w.wearer == "" {
			t.Fatal("project did not survive passage", id, w)
		}
		t.Logf("%s equipped %.1fs%s", w.name, w.worn, w.replacement)
	}
	if p.v.Level != 20 || c.wipes != 0 {
		c.fail("missing level 20")
	}
}
