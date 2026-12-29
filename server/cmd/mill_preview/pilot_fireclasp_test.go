package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPilotFireclasp(t *testing.T) {
	source := os.Getenv("KITHLANDS_CLASP_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_CLASP_REPLAY to a post-Mint solo camp save with unselected trades")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		p.checkpoint(label)
		if dir := os.Getenv("KITHLANDS_CLASP_PROOF"); dir != "" {
			if err := p.f.save(filepath.Join(dir, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	start, gold := p.f.Elapsed, p.f.Gold
	p.visit("camp")
	pilotSmith(c)
	if p.f.tradeLevel("Blacksmithing") < 2 {
		p.route("market", "buy:iron", "smith", "make:field_wedge")
	}
	p.turn("recipe-pin:pattern_cora")
	if plan := p.v.RecipePlan; plan == nil || !strings.Contains(strings.Join(plan.Lines, " "), p.f.kiln.Quest.Name) {
		p.fail("missing kiln lead")
	}
	proof("lesson")
	pilotKiln(c)
	proof("repaired")
	leader := p.f.Lineup[p.f.Leader]
	if !p.f.done(p.f.kiln.forHero(leader).ID) {
		p.fail("kiln still broken")
	}
	mining := p.f.Elapsed
	for range 2 {
		for _, site := range []string{"ridge_iron", "barrow", "silver", "crystal", "iron", "mill_iron"} {
			if p.f.count("starslate") >= 2 && p.f.count("iron") >= 2 {
				break
			}
			if p.f.Refill[site] > p.f.Elapsed {
				continue
			}
			p.visit(site)
			for range 60 {
				if p.f.gathering == "" {
					break
				}
				p.tick("")
			}
		}
	}
	t.Logf("Fireclasp mining %.1fs slate %d iron %d", p.f.Elapsed-mining, p.f.count("starslate"), p.f.count("iron"))
	p.visit("smith")
	makeItem := func(id string) {
		for _, r := range p.v.Recipes {
			if r.ID != id {
				continue
			}
			if !r.CanMake {
				p.fail("cannot make " + id + " " + r.Ingredients)
			}
			action := "make:" + id
			if r.BatchReview != nil {
				action = r.BatchReview.Command
			}
			p.turn(action)
			return
		}
		p.fail("missing pattern " + id)
	}
	ore := p.f.count("iron")
	makeItem("guild_blackglass")
	if p.f.count("iron") != ore-1 {
		p.fail("tongs failed")
	}
	proof("forge")
	old := len(p.f.Equipment)
	makeItem("pattern_cora")
	if len(p.f.Equipment) != old+1 {
		p.fail("no fireclasp")
	}
	item := p.f.Equipment[old]
	if p.f.count("starslate") != 0 || p.f.count("blackglass") != 0 {
		p.fail("unspent metal")
	}
	before := p.f.gearBonus(leader)
	if err := p.f.save(path); err != nil {
		t.Fatal(err)
	}
	compare := func(label string) {
		run := restReplay(t, path)
		travel := &pilgrimage{campaign: run}
		travel.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
		pierChoice(run, mintLift, ":descend")
		run.visit("mint_camp")
		hp, mana, start := run.f.Progress.HP[0], run.f.Mana[0], run.f.Elapsed
		restPull(run, "mint_gilt")
		t.Logf("Fireclasp %s against Gilt sludge %.1fs HP %d→%d mana %.1f→%.1f", label, run.f.Elapsed-start, hp, run.f.Progress.HP[0], mana, run.f.Mana[0])
	}
	compare("carried")
	p.turn("equip:" + item.ID)
	proof("worn")
	compare("worn")
	after := p.f.gearBonus(leader)
	if p.f.Equipment[old].OwnerID != leader || item.Slot != "waist" || after.Armor <= before.Armor || p.downs != 0 {
		p.fail("missing wearable upgrade")
	}
	t.Logf("Fireclasp %s L%d %s %.1fs %d→%d gold %v→%v stats", item.Name, item.Level, item.Rarity, p.f.Elapsed-start, gold, p.f.Gold, before, after)
}

func TestFireclaspFits(t *testing.T) {
	f := kilnSmith(t)
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == "pattern_cora" })
	if i < 0 {
		t.Fatal("missing pattern")
	}
	r := f.economy.Recipes[i]
	f.gainTrade(r.Profession, 5)
	f.warp(f.place(f.kiln.Quest.To).point)
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	f.commerce("make:" + r.ID)
	if len(f.Equipment) > 0 || !f.stocked(r) || f.Progress.Message != r.Source {
		t.Fatal("bypassed repair", f.Progress.Message)
	}
	h := f.Lineup[f.Leader]
	f.questItem("done:"+f.kiln.forHero(h).ID, 1)
	if !f.canMake(r, r.Station) {
		t.Fatal("smith cannot craft")
	}
	f.unlock("rook")
	f.Leader = 1
	if f.knowsPattern(r) {
		t.Fatal("shared personal knowledge")
	}
	f.Leader = 0
	f.commerce("make:" + r.ID)
	if len(f.Equipment) != 1 || !strings.HasPrefix(f.Equipment[0].Name, r.Name) {
		t.Fatal("wrong equipment", f.Progress.Message)
	}
	for _, hero := range f.heroes {
		for _, job := range hero.Paths {
			f.Lineup[0] = hero.ID
			f.ClassChoices = map[string]string{hero.ID: job}
			fitted := r
			f.smithFit(&fitted)
			h := f.hero(hero.ID)
			if fitted.Output == "" || fitted.Output != fitted.fittedOutput.ID || f.proficiency(h, *fitted.fittedOutput) != "" || !strings.Contains(fitted.Description, h.Title) {
				t.Fatal("unusable class fitting", hero.ID, job, fitted.Output)
			}
		}
	}
}
