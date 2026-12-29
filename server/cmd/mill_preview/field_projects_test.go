package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func workProject(t *testing.T, f *fieldSession, r fieldRecipe, n int) fieldSite {
	t.Helper()
	for _, site := range f.world.Sites {
		if site.Kind != r.Station {
			continue
		}
		f.warp(site.point)
		f.Trades[r.Profession] = max(f.Trades[r.Profession], (r.Level-1)*5)
		for id, count := range r.Needs {
			f.give(id, n*count)
		}
		return site
	}
	t.Fatal(r.ID, "no station")
	return fieldSite{}
}

func TestCraftedGearTiers(t *testing.T) {
	f := fresh(t)
	for _, r := range f.economy.Recipes {
		if r.ID != "bind_shard" {
			continue
		}
		for quality := range 7 {
			r.Quality = quality
			if got := f.projectQuality(r); got != "uncommon or rare" {
				t.Fatal(quality, got)
			}
			counts := map[string]int{}
			for seed := range 1000 {
				f.Seed = int64(seed)
				f.Serial = 0
				f.Equipment = nil
				f.keepBatch(r)
				counts[f.Equipment[0].Rarity]++
			}
			if len(counts) != 2 || counts["uncommon"] == 0 || counts["rare"] < 280 || counts["rare"] > 390 {
				t.Fatal(quality, counts)
			}
		}
		return
	}
	t.Fatal("missing Smoldering eye recipe")
}

func TestGuildProjects(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 5000
	for _, name := range f.economy.Professions {
		p := f.economy.Projects[name]
		r := p.Recipe
		site := workProject(t, f, r, 1)
		if f.recipeCost(r) > 0 {
			t.Fatal(name, "fully buyable project")
		}
		f.take(p.Catalyst, f.count(p.Catalyst))
		if f.finishQuote(p, site) != nil {
			t.Fatal(name, "missing catalyst accepted")
		}
		preview := f.projectQuality(r)
		f.commerce("make:" + r.ID)
		if !f.completedProject(p) {
			t.Fatal(name, "project failed", f.Progress.Message)
		}
		g := f.Equipment[len(f.Equipment)-1]
		if g.Affix == "" || g.Name != r.Name+" of the "+g.Affix || g.TemplateID != r.Output || !slices.Contains(strings.Split(preview, " or "), g.Rarity) || !slices.Contains([]string{"uncommon", "rare"}, g.Rarity) || g.Design != "" {
			t.Fatal(name, "poor project")
		}
		if p.Trigger == "" {
			before := f.count(p.Grant)
			s := f.economy.Specialties[name]
			for _, id := range s.Sources[:f.discoveryGoal(name)] {
				f.discover(name, id)
			}
			if f.count(p.Grant) != before+1 {
				t.Fatal(name, "missing gathering perk")
			}
		} else {
			for _, q := range f.economy.Recipes {
				if q.ID == p.Trigger {
					workProject(t, f, q, 1)
					before := f.count(p.Grant)
					f.commerce("make:" + q.ID)
					if f.count(p.Grant) != before+1 {
						t.Fatal(name, "missing workshop perk", f.Progress.Message)
					}
				}
			}
		}
	}
	file := filepath.Join(t.TempDir(), "projects.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	f = g
	f.Foes = nil
	for _, name := range f.economy.Professions {
		p := f.economy.Projects[name]
		r := p.Recipe
		s := workProject(t, f, r, 2)
		f.give(p.Catalyst, 2)
		card := f.finishQuote(p, s)
		if card == nil || !strings.Contains(card.Detail, r.Ingredients) || !f.completedProject(p) {
			t.Fatal(name, "no joint recipe")
		}
		cost := fmt.Sprintf("%d gold · %d left · 1 %s\n%s", p.Fee, f.Gold-p.Fee, f.material(p.Catalyst).Name, r.Ingredients)
		if !strings.HasPrefix(card.Detail, cost) || card.Confirm != fmt.Sprintf("Craft · %dg", p.Fee) {
			t.Fatal(name, "missing joint craft costs", card)
		}
		before := len(f.Equipment)
		gold, stock, xp := f.Gold, f.count(p.Catalyst), f.Trades[p.Partner]
		f.warp(f.place("market").point)
		f.commerce(card.Command)
		f.warp(s.point)
		f.Gold--
		f.commerce(card.Command)
		if len(f.Equipment) != before || f.count(p.Catalyst) != stock {
			t.Fatal("stale quote or wrong location accepted")
		}
		f.Gold++
		f.commerce(card.Command)
		f.commerce(card.Command)
		if len(f.Equipment) != before+1 || f.count(p.Catalyst) != stock-1 || f.Gold != gold-p.Fee || f.Trades[p.Partner] <= xp {
			t.Fatal("wrong charges", name, f.Progress.Message)
		}
		item := f.Equipment[before]
		if item.Name != r.Name+" of the "+item.Affix || item.Design != name || item.Rarity != "rare" || !strings.Contains(f.modifiers(item), p.Boost.label()) {
			t.Fatal("wrong boost", item)
		}
	}
}

func jointCraftFixture(t *testing.T) (*fieldSession, *guildLot) {
	t.Helper()
	f := fresh(t)
	f.Gold = 500
	f.Chapters = map[string]int{"mira": len(f.story("mira").Steps)}
	f.Lineup[0] = "mira"
	p := f.economy.Projects["Cooking"]
	f.Marks = map[string]int{"craft:" + f.economy.Projects[p.Partner].Recipe.ID: 1}
	site := workProject(t, f, p.Recipe, 1)
	f.give(p.Catalyst, 1)
	f.setCount("honey", 3)
	before := f.finishQuote(p, site)
	if before == nil {
		t.Fatal("missing joint craft")
	}
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:" + memoryID("mira", 0)) {
		t.Fatal("missing honey quest")
	}
	f.warp(site.point)
	return f, before
}

func TestJointCraftSupplies(t *testing.T) {
	f, before := jointCraftFixture(t)
	p := f.economy.Projects["Cooking"]
	var quoted *guildLot
	book := f.openBook()
	for _, recipe := range f.frame(false).Recipes {
		if recipe.ID == p.Recipe.ID {
			quoted = recipe.Lot
		}
	}
	if quoted == nil || quoted.Command == before.Command || !strings.Contains(quoted.Detail, f.material("honey").Name+" · 3 to 2") || !strings.Contains(quoted.Detail, book[len(book)-1].Name) {
		t.Fatal("missing honey warning", quoted)
	}
	items, gold := len(f.Equipment), f.Gold
	f.commerce(before.Command)
	if len(f.Equipment) != items || f.Gold != gold || f.count("honey") != 3 || f.count(p.Catalyst) != 1 {
		t.Fatal("accepted the quote from before the quest")
	}
	f.commerce(quoted.Command)
	if len(f.Equipment) != items+1 || f.Gold != gold-p.Fee || f.count("honey") != 2 || f.count(p.Catalyst) != 0 {
		t.Fatal("reviewed craft failed", f.Progress.Message)
	}
}

func TestGuildProjectPrices(t *testing.T) {
	f := fresh(t)
	x := f.economy.Exchange
	for _, r := range f.economy.Recipes {
		p := f.economy.Projects[r.Profession]
		cost := f.recipeCost(r)
		if cost <= 0 || r.ID != p.Trigger {
			continue
		}
		price := func(id string) int {
			best := 0
			for _, m := range x.Markets {
				best = max(best, m.bid(f.material(id)))
			}
			for _, y := range x.Works.Yards {
				if y.Demand == id {
					best = max(best, y.Bid)
				}
			}
			return best
		}
		total := price(r.Output) + price(p.Grant)
		t.Log(r.ID, cost, total)
		if total >= cost {
			t.Fatal(r.ID, "vendor loop")
		}
	}
}

func TestProjectFitBeforeCraft(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	p := f.economy.Projects["Leatherworking"]
	workProject(t, f, p.Recipe, 1)
	preview := func() string {
		for _, r := range f.frame(false).Recipes {
			if r.ID == p.Recipe.ID && r.CanMake {
				return r.Description
			}
		}
		t.Fatal("missing project")
		return ""
	}
	if got := preview(); !strings.Contains(got, "Requires Leather") {
		t.Fatal(got)
	}
	f.unlock("kest")
	if got := preview(); !strings.Contains(got, "Fits "+f.hero("kest").Name+" in reserve") {
		t.Fatal(got)
	}
	f.commerce("make:" + p.Recipe.ID)
	if !f.completedProject(p) {
		t.Fatal("warning blocked craft")
	}
}

func TestProjectNamesAcrossSaves(t *testing.T) {
	f := fresh(t)
	f.unlock("kest")
	f.unlock("mira")
	f.Foes = nil
	f.Seed = 167
	f.BagTiers = map[string]int{companyBag: len(f.economy.Storage.Tiers)}
	for _, name := range f.economy.Professions {
		project := f.economy.Projects[name]
		r := project.Recipe
		site := workProject(t, f, r, 2)
		f.projectView(&r, site)
		for _, legacy := range []bool{true, false} {
			if legacy {
				f.keepBatch(project.Recipe)
			} else {
				f.commerce("make:" + r.ID)
			}
			g := f.Equipment[len(f.Equipment)-1]
			name := r.Name
			if legacy {
				name = project.piece.Name
			}
			if g.Name != name+" of the "+g.Affix || g.TemplateID != r.Output || g.Affix == "" {
				t.Fatal("wrong project identity", r.Name, g.Name)
			}
			shown := reviewedGear(t, f, g.ID)
			if !legacy && !strings.Contains(r.Description, strings.TrimSuffix(shown.Name, " of the "+shown.Affix)) {
				t.Fatal("preview", r.Description, shown.Name)
			}
			f.commerce("equip:" + g.ID)
			if !f.Equipment[len(f.Equipment)-1].Equipped {
				t.Fatal("cannot wear", g.Name, f.Progress.Message)
			}
			f.commerce("equip:" + g.ID)
			if f.Equipment[len(f.Equipment)-1] != g {
				t.Fatal("changed item", g.Name)
			}
		}
	}
	loaded := reloadOrders(t, f)
	if !slices.Equal(f.Equipment, loaded.Equipment) {
		t.Fatal("renamed or rerolled gear on reload")
	}
	loaded.Foes = nil
	loaded.warp(loaded.place("smith").point)
	for _, g := range f.Equipment {
		n, reason := loaded.salvage(g, false)
		mat := loaded.economy.Artifice.Salvage
		prior := loaded.count(mat)
		loaded.commerce("salvage:" + g.ID)
		if reason != "" || n <= 0 || loaded.count(mat) != prior+n {
			t.Fatal("wrong salvage", g.Name, reason, loaded.Progress.Message)
		}
	}
}
