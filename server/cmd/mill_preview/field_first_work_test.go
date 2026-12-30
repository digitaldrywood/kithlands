package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func tradeGuide(t *testing.T, v fieldFrame, name string) workStep {
	t.Helper()
	for _, p := range v.Professions {
		if p.Name == name {
			if p.First == nil || p.First.Hint == "" {
				t.Fatalf("no next step for %s %+v", name, p)
			}
			return *p.First
		}
	}
	t.Fatal("missing trade", name)
	return workStep{}
}

func TestFirstWorkRoutes(t *testing.T) {
	for _, name := range []string{"Weaving", "Blacksmithing", "Alchemy", "Leatherworking", "Tailoring", "Enchanting", "Mining", "Herbalism", "Logging", "Fishing", "Farming", "Cooking", "First Aid"} {
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.warp(f.place("camp").point)
			f.Pinned = "letter"
			v := f.frame(false)
			if _, ok := f.school.Primary[name]; ok {
				v = pulse(f, fieldCommand{Action: "trade:learn:" + name})
			} else if _, ok := f.school.Secondary[name]; ok {
				for _, p := range v.Professions {
					if p.Name == name {
						if p.Train == "" {
							t.Fatal("missing lesson", p)
						}
						v = pulse(f, fieldCommand{Action: p.Train})
						break
					}
				}
			}
			plan := f.economy.firstWork.Trades[name]
			want := plan.Recipe
			if plan.Part != "" {
				want = plan.Part
			}
			step := tradeGuide(t, v, name)
			t.Log(name, step)
			if step.Trade != "" {
				if f.hasProfession(step.Trade) || f.economy.firstWork.recipes[want].Profession != step.Trade && f.economy.firstWork.recipes[plan.Alternate].Profession != step.Trade {
					t.Fatal("invalid handoff", step)
				}
			} else if step.Recipe != want && step.Recipe != plan.Alternate {
				t.Fatal("wrong link", step, want)
			}
			if f.Pinned != "letter" || f.RecipePin != "" || len(f.primaries(f.Lineup[f.Leader])) > 1 {
				t.Fatal("changed the player's plans")
			}
			if plan.Part != "" {
				piece := f.economy.firstWork.recipes[plan.Part]
				for id, n := range piece.Needs {
					f.setCount(id, n)
				}
				f.warp(f.place("bench").point)
				made := pulse(f, fieldCommand{Action: "make:" + piece.ID})
				if f.count(piece.Output) < 1 || tradeGuide(t, made, name).Recipe != plan.Recipe {
					t.Fatal("missing next recipe", made.Message)
				}
			}
		})
	}
}

func TestFirstWorkOre(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Pinned = "letter"
	act := func(a string) fieldFrame { return pulse(f, fieldCommand{Action: a}) }
	v := act("trade:learn:Blacksmithing")
	expect := func(v fieldFrame, where string) {
		t.Helper()
		step := tradeGuide(t, v, "Blacksmithing")
		if !strings.Contains(step.Hint, where) || v.RecipePlan == nil || !strings.Contains(strings.Join(v.RecipePlan.Lines, " "), where) || f.Pinned != "letter" {
			t.Fatal(where, step, v.RecipePlan)
		}
	}
	if !f.hasProfession("Mining") || v.PrimaryLimit != 2 {
		t.Fatal("missing associated trade")
	}
	v = act("recipe-pin:oreblade")
	expect(v, "Mill road")
	save := func(name string) {
		if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
			path := filepath.Join(dir, "first-"+name+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	save("ore")
	use(t, f, "mill_iron")
	expect(f.frame(false), "S of Emberforge")
	use(t, f, "ridge_iron")
	expect(f.frame(false), "Emberforge")
	use(t, f, "smith")
	v = act("make:oreblade")
	if f.RecipePin != "" || f.Pinned != "letter" || f.Marks["craft:oreblade"] != 1 {
		t.Fatal("failed to finish", v.Message)
	}
	save("smith")
	act("trade:learn:Alchemy")
	v = act("trade:learn:Leatherworking")
	if !slices.Equal(f.primaries(f.Lineup[f.Leader]), []string{"Blacksmithing", "Alchemy"}) {
		t.Fatal("slots")
	}
	for _, p := range v.Professions {
		if p.Name == "Leatherworking" && p.First != nil {
			t.Fatal("unlearned tracking")
		}
	}
}

func TestFreshFirstWork(t *testing.T) {
	root := os.Getenv("KITHLANDS_DRILL_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_DRILL_SAVES for a fresh Vale workshop trip")
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c}
	save := func(stage string) {
		path := filepath.Join(root, "beginner-"+stage+".json")
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal(path)
		}
		if err := c.f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	freshCable(c, 0)
	c.turn("reply:homecoming:alden")
	p.visit("camp")
	start := f.Elapsed
	save("arrival")
	t.Run("woodsmoke", func(t *testing.T) {
		crew, write := earnedDrillFrom(t, fieldShared, filepath.Join(root, "beginner-arrival.json"), "woodsmoke")
		hero := crew.f
		stash := hero.Gold
		crew.turn("trade:learn:Logging")
		if step := tradeGuide(t, crew.v, "Logging"); step.Trade != "Cooking" {
			t.Fatalf("missed common training %+v", step)
		}
		crew.learnSecondary("Cooking")
		step := tradeGuide(t, crew.v, "Logging")
		if step.Recipe != "smoke_trout" {
			t.Fatal("cannot gather both materials", step)
		}
		crew.turn("recipe-pin:" + step.Recipe)
		write("pin")
		for _, id := range []string{"redcap", "crossing"} {
			crew.visit(id)
			for range 60 {
				if hero.gathering == "" {
					break
				}
				crew.tick("")
			}
		}
		crew.visit("hearth")
		crew.turn("make:" + step.Recipe)
		if hero.Buffs["Woodsmoke trout"] <= hero.Elapsed || hero.Gold != stash || len(hero.primaries("alden")) != 1 || hero.RecipePin != "" {
			crew.fail("no earned trout supper")
		}
		write("meal")
		t.Logf("Woodsmoke %.1fs from camp, %dg remaining", hero.Elapsed-start, hero.Gold)
	})
	c.turn("trade:learn:Blacksmithing")
	step := tradeGuide(t, c.v, "Blacksmithing")
	if step.Recipe != "oreblade" {
		c.fail("missing smith direction")
	}
	c.turn("recipe-pin:" + step.Recipe)
	save("pinned")
	for _, site := range []string{"mill_iron", "ridge_iron"} {
		c.visit(site)
		for range 60 {
			if f.gathering == "" {
				break
			}
			c.tick("")
		}
		if f.count("iron") >= 2 {
			break
		}
	}
	if f.count("iron") < 2 {
		c.fail("missing both roadside deposits")
	}
	p.visit("smith")
	before := len(f.Equipment)
	c.turn("make:oreblade")
	if f.RecipePin != "" || len(f.Equipment) != before+1 {
		c.fail("no personal blade")
	}
	blade := f.Equipment[before]
	c.turn("equip:" + blade.ID)
	if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == blade.ID && g.Equipped }) {
		c.fail("could not wear blade")
	}
	c.turn("trade:learn:Alchemy")
	p.visit("camp")
	p.learnSecondary("Cooking")
	p.learnSecondary("First Aid")
	save("common")
	if !f.hasProfession("Mining") || !f.hasProfession("Herbalism") || len(f.primaries("alden")) != 2 {
		c.fail("dropped a primary")
	}
	c.turn("recipe-pin:" + tradeGuide(t, c.v, "Alchemy").Recipe)
	for _, site := range []string{"mint", "well"} {
		c.visit(site)
		for range 60 {
			if f.gathering == "" {
				break
			}
			c.tick("")
		}
	}
	p.visit("distillery")
	potions := f.count("potion")
	c.turn("make:brew")
	if f.count("potion") <= potions || f.RecipePin != "" {
		c.fail("no potions")
	}
	save("stocked")
	t.Logf("First work %.1fs after camp, %s equipped, %d potions made", f.Elapsed-start, blade.Name, f.count("potion")-potions)
}

func TestFirstWorkCompanions(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	do := func(a string) fieldFrame { return pulse(f, fieldCommand{Action: a}) }
	do("trade:learn:Enchanting")
	v := do("trade:learn:Alchemy")
	if tradeGuide(t, v, "Mining").Recipe != "guild_ironink" || tradeGuide(t, v, "Herbalism").Recipe != "brew" {
		t.Fatal("missing included craft")
	}
	f = reloadOrders(t, f)
	if tradeGuide(t, f.frame(false), "Mining").Recipe != "guild_ironink" {
		t.Fatal("lost the smithing route after reload")
	}
	f = fresh(t)
	f.openSchool()
	do("trade:learn:Mining")
	do("trade:learn:Alchemy")
	f.setCount("iron", 1)
	step := tradeGuide(t, f.frame(false), "Mining")
	if step.Trade != "" || step.Recipe != "" || !strings.Contains(step.Hint, "Sell spare") {
		t.Fatal("suggested a third primary", step)
	}
}
