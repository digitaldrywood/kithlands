package main

import (
	"slices"
	"strings"
)

// One retail visit, two gathering routes and two workshop passes. The
// shopping list is a target inventory, not grants. Harvested goods offset
// purchases and every missing station, supply or skill stops the test.
func (p *pilgrimage) tradeJourney() {
	p.prepared = true
	p.reachCourt()
	p.route("amber_exit", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	start := p.f.Gold
	var crafted []string
	fees, inputs := 0, 0
	makePiece := func(name string, joint bool) {
		p.t.Helper()
		project := p.f.economy.Projects[name]
		if joint {
			fees += project.Fee
			inputs += p.f.material(project.Catalyst).Value
		}
		for id, n := range project.Recipe.Needs {
			inputs += p.f.material(id).Value * n
		}
		crafted = append(crafted, p.project(name, joint))
	}
	p.route("redcap", "blossom", "marsh", "jetty", "barrow", "moss", "apple", "apiary", "farm", "orchard", "herbbed", "well", "fern", "crossing", "silver", "iron", "crystal", "mint", "millrace")
	p.checkpoint("Vale survey")
	f := p.f
	bill := 0
	supply := func(id string, count int) {
		before := p.f.Gold
		p.supply(id, count)
		bill += before - p.f.Gold
	}
	for _, s := range []struct {
		id string
		n  int
	}{{"mint", 7}, {"flax", 5}, {"iron", 5}, {"trout", 4}, {"sage", 7}, {"brook", 1}} {
		supply(s.id, s.n)
	}
	p.route("hearth", "make:broth", "make:fish", "distillery")
	makePiece("Herbalism", false)
	p.study("Leatherworking", "Tailoring")
	p.visit("bench")
	for range 3 {
		p.route("make:guild_riverhide", "make:guild_flaxlinen")
	}
	makePiece("Tailoring", false)
	makePiece("Leatherworking", false)
	p.study("Weaving", "Enchanting")
	p.visit("bench")
	for range 3 {
		p.turn("make:guild_ironink")
	}
	p.route("make:field_blotter", "make:field_blotter", "make:field_compost")
	makePiece("Weaving", false)
	p.plantFed("plot", "flax")
	p.visit("millrace")
	// Release the second bite rather than selling it. This earns the opal
	// scale used by the Fishing project.
	w := f.economy.Husbandry.Waters["millrace"]
	for range len(w.Pulls) + 1 {
		for _, c := range p.v.Angling {
			if c.ID == "millrace" {
				p.turn(c.Command + lineChoice(f.Lines[c.ID], w))
				break
			}
		}
	}
	if f.count("opalscale") == 0 {
		p.fail("release failed")
	}
	p.study("Blacksmithing", "Alchemy")
	p.route("smith", "make:guild_blackglass")
	makePiece("Mining", true)
	p.checkpoint("Guild tools")
	p.route("crossing", "iron", "silver", "jetty", "moss", "plot", "bench")
	makePiece("Farming", true)
	if p.f.tradeLevel("Alchemy") < 2 {
		supply("mint", 2)
		supply("sage", 2)
	}
	p.visit("distillery")
	for i := 0; i < 2 && p.f.tradeLevel("Alchemy") < 2; i++ {
		p.turn("make:brew")
	}
	makePiece("Alchemy", false)
	p.visit("hearth")
	makePiece("Cooking", false)
	p.visit("smith")
	makePiece("Blacksmithing", true)
	// Enchanting and Fishing each require a pearl. Harvest a third circuit
	// if the previous circuits supplied only one complete sample set.
	if p.f.count("riverpearl") < 2 {
		p.route("millrace", "crossing", "jetty")
	}
	p.study("Enchanting", "Leatherworking")
	supply("fern", 1)
	p.visit("bench")
	makePiece("Enchanting", false)
	makePiece("Fishing", true)
	p.turn("make:split_plank")
	makePiece("Logging", false)
	p.checkpoint("All 12 projects")
	for _, name := range p.f.economy.Professions {
		if !p.f.completedProject(p.f.economy.Projects[name]) {
			p.fail("missing project " + name)
		}
	}
	// Compare against all loot earned on the route, not just empty slots.
	// Keep all non-compromising upgrades and sell only unused project pieces.
	p.refit()
	p.visit("market")
	proceeds, incompatible, worn, tradeoffs, book := 0, 0, 0, 0, 0
	for _, id := range crafted {
		piece := slices.IndexFunc(p.v.Inventory, func(g fieldItem) bool { return g.ID == id })
		if piece < 0 {
			p.fail("missing project after reload: " + id)
		}
		g := p.v.Inventory[piece]
		book += g.Value
		if g.Equipped {
			worn++
			continue
		}
		if g.Lot == nil {
			p.fail("no sale offered: " + id)
		}
		if g.Requirement != "" {
			incompatible++
		}
		if d := g.Change; d != nil && max(d.Power, d.Armor, d.Mana) > 0 {
			tradeoffs++
		}
		before := p.f.Gold
		p.turn(g.Lot.Command)
		if p.f.Gold != before+g.Value {
			p.fail("sale price changed: " + id)
		}
		proceeds += g.Value
	}
	p.t.Logf("project basket • supplies %dg • joint fees %dg • inputs at base value %dg • gear at merchant %dg • worn %d/%d • incompatible %d • tradeoffs %d • proceeds %dg • net %+dg", bill, fees, inputs, book, worn, len(crafted), incompatible, tradeoffs, proceeds, p.f.Gold-start)
	p.checkpoint("Project sales")
}
func (p *pilgrimage) project(name string, joint bool) string {
	p.t.Helper()
	project := p.f.economy.Projects[name]
	r := project.Recipe
	before := len(p.f.Equipment)
	if joint {
		for _, q := range p.v.Recipes {
			if q.ID == r.ID && q.Lot != nil && strings.HasPrefix(q.Lot.Command, "finish:") {
				p.turn(q.Lot.Command)
				break
			}
		}
	} else {
		p.turn("make:" + r.ID)
	}
	if len(p.f.Equipment) != before+1 || p.f.Equipment[before].TemplateID != r.Output || (p.f.Equipment[before].Design != "") != joint {
		p.t.Log(p.f.Gold, p.f.Goods, p.f.Trades)
		p.fail("project " + name)
	}
	return p.f.Equipment[before].ID
}
