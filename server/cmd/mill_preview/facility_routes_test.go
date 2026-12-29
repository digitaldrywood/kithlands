package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestServiceRoutes(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{})
	merchant := v.Services["merchant"]
	if merchant.ID == "" || v.Vendor {
		t.Fatalf("opening services %v", v.Services)
	}
	for kind, s := range v.Services {
		if len(f.mesh.route(f.anchor(), s.point)) == 0 {
			t.Errorf("no route for %s: %s", kind, s.ID)
		}
	}
	use(t, f, merchant.ID)
	atShop := pulse(f, fieldCommand{})
	if !atShop.Vendor {
		t.Fatal("shop did not open after walking")
	}
	if len(v.Shop) != 0 || len(v.MerchantPrices) == 0 || len(v.MerchantPrices) != len(atShop.Shop) {
		t.Fatalf("remote quotes %v, remote stock %v, actual stock %v", v.MerchantPrices, v.Shop, atShop.Shop)
	}
	for _, item := range atShop.Shop {
		if v.MerchantPrices[item.ID] != item.Value {
			t.Errorf("%s quoted %d, shop asks %d", item.ID, v.MerchantPrices[item.ID], item.Value)
		}
	}
}

func TestServiceRoutesAcrossGap(t *testing.T) {
	f := fresh(t)
	f.mesh = makeMesh([]fieldRect{{point{0, 0}, 20, 10}, {point{0, 11}, 20, 10}}, nil)
	f.world.Sites = []fieldSite{
		{point: point{0, 7}, ID: "brine_trade", Name: "Across", Kind: "merchant"},
		{point: point{9, 0}, ID: "market", Name: "Same", Kind: "merchant"},
	}
	f.indexServices()
	f.Members[f.Leader] = point{0, 4}
	if got := f.serviceRoutes()["merchant"].ID; got != "market" {
		t.Fatal(got)
	}
	if prices := f.merchantPrices(f.serviceRoutes()); prices["flax"] != f.economy.Vendor["flax"] {
		t.Fatal("quoted the unreachable market", prices)
	}
	f.Members[f.Leader] = point{0, 9}
	if got := f.serviceRoutes()["merchant"].ID; got != "brine_trade" {
		t.Fatal(got)
	}
	if prices := f.merchantPrices(f.serviceRoutes()); prices["flax"] != f.economy.Exchange.Markets["brine_trade"].Ask["flax"] || prices["mint"] != f.economy.Vendor["mint"] {
		t.Fatal("missing regional or default price", prices)
	}
	f.world.Sites = f.world.Sites[1:]
	f.indexServices()
	if prices := f.merchantPrices(f.serviceRoutes()); prices != nil {
		t.Fatal("no merchant on this island", prices)
	}
}

func TestServiceRoutesStarterPrices(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{Action: "story:" + f.storyDefs[0].ID})
	if v.Workshop == nil || len(v.Workshop.Prices) == 0 || v.MerchantPrices != nil {
		t.Fatal("starter prices belong to the workshop", v.Workshop, v.MerchantPrices)
	}
}

func TestReserveBench(t *testing.T) {
	live := fresh(t)
	if s := live.place(yardPrefix + "bench"); s.ID == "" || live.workshopSite(s).Kind != "toll" {
		t.Fatal("early workshop", s)
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for id, after := range map[string]string{yardPrefix + "bench": "coal_catch", shoalPrefix + "nets": "shoal_rig"} {
		site := f.place(id)
		f.warpInFormation(site.point)
		if site.BenchAfter != after || f.serviceRoutes()["craft"].ID == id {
			t.Fatal("premature workshop", id)
		}
		if s, _ := f.facilities(); s.ID == id {
			t.Fatal("early access", id)
		}
		f.questItem("done:"+after, 1)
		if s, _ := f.facilities(); s.ID != id || s.Kind != "craft" || f.serviceRoutes()["craft"].ID != id {
			t.Fatal("missing workbench", id, s)
		}
		if a, ok := f.siteAction(site); !ok || a.ID != id {
			t.Fatal("missing interaction", id)
		}
	}
}

func TestEarnedReserveBench(t *testing.T) {
	root := os.Getenv("KITHLANDS_WEAPON_REPLAY")
	if root == "" {
		t.Skip("requires TestBandFittingRoutes checkpoints")
	}
	dir := trialBandDir(t)
	for _, job := range []struct{ route, start, site, hero, recipe string }{
		{"coal", "coal_catch", yardPrefix + "bench", "mira", "bind_moondrop_head"},
		{"islands", "shoal_tiller", shoalPrefix + "nets", "rook", "bind_ashwing_hands"},
	} {
		t.Run(job.route, func(t *testing.T) {
			path := restSaveCopy(t, filepath.Join(root, job.route, "counter", job.start+".json"))
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, prepared: true}
			trialCheckpoint(p, dir)
			save := func(stage string) {
				if out := os.Getenv("KITHLANDS_BENCH_PROOF"); out != "" {
					if err := c.f.save(filepath.Join(out, job.route+"-"+stage+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			if job.route == "coal" {
				if c.v.Services["craft"].ID == job.site {
					c.fail("bench early")
				}
				p.turnInFitting(c.f.secondToll.coal.Yard.Jobs[1].Quest, 0)
			}
			if s := c.v.Services["craft"]; s.ID != job.site || s.Kind != "craft" {
				t.Fatalf("missing walkable service %s %+v", job.site, s)
			}
			start := c.f.Elapsed
			flax, sage, bandages := c.f.count("flax"), c.f.count("sage"), c.f.count("bandage")
			c.tick("make:" + job.recipe)
			if c.f.count("flax") != flax {
				c.fail("remote crafting")
			}
			c.visit(job.site)
			if c.v.Station != "craft" || !strings.Contains(c.v.Message, "Crafting") {
				c.fail("did not open bench")
			}
			trialCheckpoint(p, dir)
			save("before")
			for _, id := range []string{job.recipe, "bandage"} {
				if !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool { return r.ID == id && r.CanMake }) {
					t.Fatal("missing pattern", id, c.v.Station)
				}
			}
			prior := len(c.f.Equipment)
			c.tick("make:" + job.recipe)
			if len(c.f.Equipment) != prior+1 || c.f.count("flax") != flax-2 || c.f.count("sage") != sage-1 {
				c.fail("missing craft")
			}
			item := c.f.Equipment[prior]
			if c.f.wearer(item) != job.hero || c.f.requirement(item) != "" {
				t.Fatal("cannot wear", job.hero, item.Name, c.f.requirement(item))
			}
			before := c.f.gearBonus(job.hero)
			c.tick("equip:" + item.ID)
			c.tick("make:bandage")
			trialCheckpoint(p, dir)
			after := c.f.gearBonus(job.hero)
			if c.f.rewardLoadout(c.f.hero(job.hero)).worn[item.Slot].ID != item.ID || after.Power+after.Armor <= before.Power+before.Armor || c.f.count("bandage") != bandages+min(1, flax-2) || c.f.Leader != 0 {
				c.fail("gear or bandage mismatch")
			}
			save("after")
			t.Logf("%s in %.1fs, %s L%d %s, %+d power %+d armor, %d flax to %d, %d extra bandages", job.route, c.f.Elapsed-start, job.hero, item.Level, item.Name, after.Power-before.Power, after.Armor-before.Armor, flax, c.f.count("flax"), c.f.count("bandage")-bandages)
		})
	}
}

const courtFurnace = divePrefix + "furnace"

func TestCourtForgeAccess(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	site := f.place(courtFurnace)
	f.warp(site.point)
	f.questItem("done:salt_flask", 1)
	if _, ok := f.siteAction(site); ok || f.serviceRoutes()["forge"].ID == site.ID {
		t.Fatal("early forge")
	}
	b := f.secondToll.dive.Larder.Salvage
	if slices.Contains(f.provisionBundles(courtLarder), b) {
		t.Fatal("early salvage")
	}
	f.questItem("done:salt_type", 1)
	if s, _ := f.facilities(); s.ID != site.ID || s.Kind != "forge" {
		t.Fatal("missing forge")
	}
	if slices.Contains(f.provisionBundles(courtLarder), b) {
		t.Fatal("untrained salvage")
	}
	f.schoolAction("learn:Blacksmithing")
	if !slices.Contains(f.provisionBundles(courtLarder), b) || slices.Contains(f.provisionBundles("smokehouse"), b) {
		t.Fatal("wrong stock")
	}
	held := f.count(b.Item)
	f.Gold = b.Price - 1
	f.buyProvisions(courtLarder, b.action(f.Gold))
	if f.count(b.Item) != held || f.Gold != b.Price-1 {
		t.Fatal("unpaid salvage")
	}
	f.Gold = 2 * b.Price
	f.buyProvisions(courtLarder, b.action(f.Gold))
	f.buyProvisions(courtLarder, b.action(f.Gold))
	if f.count(b.Item) != held+b.Count || f.Gold != b.Price || slices.Contains(f.provisionBundles(courtLarder), b) {
		t.Fatal("duplicate salvage")
	}
}

func courtPilot(t *testing.T, team, stage string) *pilgrimage {
	root := os.Getenv("KITHLANDS_PRESS_ROUTE")
	if root == "" {
		t.Skip("requires Ink approach saves")
	}
	path := restSaveCopy(t, filepath.Join(root, team, stage+".json"))
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	trialCheckpoint(p, fieldShared)
	return p
}

func TestCourtForgeSafety(t *testing.T) {
	for _, test := range []struct{ team, stage string }{{"cleave", "spill"}, {"trio", "spill"}, {"trio", "sound"}} {
		t.Run(test.team+"/"+test.stage, func(t *testing.T) {
			p := courtPilot(t, test.team, test.stage)
			p.visit(courtFurnace)
			start := p.f.Elapsed
			for range 900 {
				p.tick("")
				if p.v.Combat || p.v.Station != "forge" || p.downs != 0 {
					p.fail("unsafe forge")
				}
			}
			t.Logf("Forging safely for %.1fs", p.f.Elapsed-start)
		})
	}
}

func TestEarnedCourtForge(t *testing.T) {
	for _, team := range []string{"cleave", "trio"} {
		for _, choice := range []string{"keep", "legs", "cloak"} {
			t.Run(team+"/"+choice, func(t *testing.T) {
				p := courtPilot(t, team, "spill")
				c := p.campaign
				start := c.f.Elapsed
				iron, crystal := c.f.count("iron"), c.f.count("crystal")
				if c.v.Services["forge"].ID != courtFurnace || crystal != 1 || iron < 2 {
					t.Fatal("missing forge or supplies", c.v.Services["forge"], iron, crystal)
				}
				c.tick("trade:learn:Blacksmithing")
				b := c.f.secondToll.dive.Larder.Salvage
				pierChoice(c, courtLarder, ":"+b.action(c.f.Gold))
				if c.f.count("iron") != iron+b.Count {
					c.fail("failed salvage")
				}
				c.tick("make:oreblade")
				if c.f.count("iron") != iron+b.Count {
					c.fail("remote smithing")
				}
				c.visit(courtFurnace)
				if c.v.Station != "forge" {
					c.fail("closed forge")
				}
				c.tick("make:oreblade")
				if c.f.tradeLevel("Blacksmithing") < 2 {
					c.fail("needs rank two")
				}
				for _, id := range []string{"bind_weirguard_legs", "bind_weirguard_cloak"} {
					if !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool { return r.ID == id && r.CanMake }) {
						t.Fatal("missing recipe", id, c.v.Station)
					}
				}
				save := func(stage string) {
					if dest := os.Getenv("KITHLANDS_PRESS_PROOF"); dest != "" {
						if err := c.f.save(filepath.Join(dest, team+"-"+choice+"-"+stage+".json")); err != nil {
							t.Fatal(err)
						}
					}
				}
				save("press")
				before := c.f.gearBonus("alden")
				if choice != "keep" {
					prior := len(c.f.Equipment)
					c.tick("make:bind_weirguard_" + choice)
					if len(c.f.Equipment) != prior+1 || c.f.count("iron") != iron+b.Count-4 || c.f.count("crystal") != 0 {
						c.fail("craft cost")
					}
					item := c.f.Equipment[prior]
					c.tick("equip:" + item.ID)
					c.tick("make:bind_weirguard_legs")
					if len(c.f.Equipment) != prior+1 {
						c.fail("reused crystal")
					}
					trialCheckpoint(p, fieldShared)
					if c.f.rewardLoadout(c.f.hero("alden")).worn[choice].ID != item.ID {
						c.fail("missing fitted item")
					}
					t.Logf("Fitted %s L%d %s", choice, item.Level, item.Name)
					save("worn")
				}
				after := c.f.gearBonus("alden")
				took := c.f.Elapsed
				c.low = 100
				ink := c.f.foe("dive_spill")
				if ink == nil {
					c.fail("no ink")
				}
				c.input(fieldCommand{Go: true, point: c.f.place(divePrefix + "gate").point})
				for i := 0; i < 160 && !c.v.Combat && ink.HP > 0; i++ {
					c.tick("")
				}
				if !c.v.Combat {
					c.fail("missed engagement")
				}
				pull := c.f.Elapsed
				c.turn("engage:dive_spill")
				for i := 0; i < 500 && ink.HP > 0 && c.wipes == 0; i++ {
					c.fight()
				}
				if ink.HP > 0 || c.downs != 0 {
					c.fail("lost ink")
				}
				t.Logf("Smith %s %s %.1fs press, %+d power %+d armor, %.1fs to kill, low %d%% hp %v", team, choice, took-start, after.Power-before.Power, after.Armor-before.Armor, c.f.Elapsed-pull, c.low, c.f.Progress.HP)
			})
		}
	}
}

func TestCourtForgeReplacement(t *testing.T) {
	p := courtPilot(t, "trio", "sound")
	c := p.campaign
	c.provisioned = true
	c.tick("trade:learn:Blacksmithing")
	b := c.f.secondToll.dive.Larder.Salvage
	pierChoice(c, courtLarder, ":"+b.action(c.f.Gold))

	c.visit(courtFurnace)
	c.tick("make:oreblade")
	fit := func() fieldItem {
		prior := len(c.f.Equipment)
		c.tick("make:bind_weirguard_legs")
		if len(c.f.Equipment) != prior+1 {
			c.fail("missing leggings")
		}
		item := c.f.Equipment[prior]
		c.tick("equip:" + item.ID)
		trialCheckpoint(p, fieldShared)
		if c.f.rewardLoadout(c.f.hero("alden")).worn["legs"].ID != item.ID {
			c.fail("lost fit")
		}
		return item
	}
	first := fit()
	start := c.f.Elapsed

	pilotMint(p, 1, true)
	c.visit(courtFurnace)
	prior := c.f.gearBonus("alden")
	quote := hollowRecipe(t, c.f, "bind_weirguard_legs")
	if out := os.Getenv("KITHLANDS_PRESS_PROOF"); out != "" {
		if err := c.f.save(filepath.Join(out, "mint-return.json")); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("Return quote %s", quote.Replacement)
	kit := c.f.rewardLoadout(c.f.hero("alden"))
	after := fit()
	if !strings.Contains(quote.Replacement, rewardComparison(c.f.comparison(after, &kit))) || !strings.Contains(quote.Replacement, quote.Ingredients) {
		c.fail("wrong recraft quote")
	}
	next := c.f.gearBonus("alden")
	t.Logf("Mint return %+d armor %+d power %+d mana", next.Armor-prior.Armor, next.Power-prior.Power, next.Mana-prior.Mana)
	if first.ID == after.ID || first.Level >= after.Level || c.wear.items[first.ID].firstSwapWear <= 0 {
		c.fail("missing replacement")
	}
	t.Logf("Replaced %s L%d after %.1fs worn of %.1fs with %s L%d", first.Name, first.Level, c.wear.items[first.ID].firstSwapWear, c.f.Elapsed-start, after.Name, after.Level)
}
