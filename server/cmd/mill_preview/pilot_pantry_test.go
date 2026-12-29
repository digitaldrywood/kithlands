package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshPantry(t *testing.T) {
	if os.Getenv("KITHLANDS_PANTRY") != "1" {
		t.Skip("set KITHLANDS_PANTRY=1 for the fresh recovery comparison")
	}
	t.Setenv("KITHLANDS_HANDLINE", "1")
	t.Setenv("KITHLANDS_REED", "")
	c := pilotFounderBudget(t, "cleave", &journeyBudget{})
	p := pilotWinterLoads(c, "solo")
	p.visit("camp")
	if c.wipes > 0 || !p.f.done("load_dose") {
		p.fail("lost winter supplies")
	}
	t.Logf("Home after %.1fs L%d XP%d gold%d stock %v", p.f.Elapsed, p.v.Level, p.f.Progress.XP, p.f.Gold, p.f.Goods)
	previous := p.f.count("ration")
	pilotToll(c, tollCrew)
	if !p.f.done("shift_knots") || !p.f.done("toll_dock") || p.f.count("ration") < previous+2 || p.f.count("ration") < p.f.rules.Supplies["ration"].Starter+4 {
		p.fail("missing earned rations")
	}
	home := filepath.Join(t.TempDir(), "home.json")
	if err := p.f.save(home); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(home)
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"caught", "earned", "vendor", "none"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			if err := os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, collectNearby: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			item := "ration"
			start, coins, skill := f.Elapsed, f.Gold, f.secondarySkill("Cooking")
			cost := 0
			switch route {
			case "vendor":
				p.visit("market")
				before := f.Gold
				goal := f.count(item) + 4
				p.supply(item, goal)
				cost = before - f.Gold
				if cost <= 0 || f.count(item) != goal {
					c.fail("bad purchase")
				}
			case "caught":
				pilotPantryFish(c)
				pilotReliefCrop(c, "apple", 4)
				c.visit("hearth")
				for range 4 {
					c.turn("make:ration")
				}
				for tries := 0; tries < 4 && f.count("brook") < 4; tries++ {
					for range 300 {
						if f.Refill["millrace"] <= f.Elapsed {
							break
						}
						c.tick("")
					}
					pilotPantryFish(c)
				}
				item = "brook_skewer"
				c.visit("hearth")
				for range 4 {
					c.turn("make:" + item)
				}
				if f.count(item) < 4 || f.secondarySkill("Cooking") < 25 {
					c.fail("unable to stock skewers")
				}
			}
			t.Logf("%s preparation %.1fs cost %dg net %+dg Cooking %d to %d stock %v", route, f.Elapsed-start, cost, f.Gold-coins, skill, f.secondarySkill("Cooking"), f.Goods)
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
			r := f.wild.Regions[3]
			p.visit(r.Hunt.Host)
			p.turn("reply:accept:" + r.Hunt.Host)
			combatStart, kills, money, stock := f.Elapsed, c.kills, f.Gold, f.count(item)
			c.low = 100
			waiting := 0.
			actual := 0
			patrols := []string{"rime_pack0", "rime_pack1", "rime_pack2", "rime_pack3"}
			for i := range 10 {
				id := patrols[i%len(patrols)]
				pilotPantryPull(c, id)
				if i%2 == 0 || route == "none" || stock-f.count(item) >= 4 || c.v.Party[0].HP >= c.v.Party[0].MaxHP {
					continue
				}
				before, hp := f.Elapsed, c.v.Party[0].HP
				pilotConsume(c, item)
				waiting += f.Elapsed - before
				actual += c.v.Party[0].HP - hp
			}
			if !f.huntNotice(r).Ready {
				c.fail("unfinished pass")
			}
			p.visit(r.Hunt.Host)
			p.turn("reply:complete:" + r.Hunt.Host)
			t.Logf("%s round %.1fs XP %d L%d minHP %d%% kills %d earned %dg consumed %d x %s restored %dHP in %.1fs downs %d", route, f.Elapsed-combatStart, f.Progress.XP, c.v.Level, c.low, c.kills-kills, f.Gold-money, stock-f.count(item), item, actual, waiting, c.downs)
			if route != "none" && (stock-f.count(item) != 4 || actual <= 0) {
				c.fail("missing recovery")
			}
			if c.wipes != 0 || !f.done(r.Hunt.Host) || c.v.Level < 10 {
				c.fail("unfinished road to 10")
			}
		})
	}
}

func pilotPantryFish(c *campaign) {
	before := c.f.count("brook")
	c.visit("millrace")
	for range 8 {
		cmd := troutPull(c.v, "millrace")
		if cmd == "" {
			break
		}
		c.turn(cmd)
	}
	if c.f.count("brook") <= before {
		c.fail("no catch at millrace")
	}
}

func pilotPantryPull(c *campaign, id string) {
	wins := c.kills
	site := c.f.place(id + "_ground")
	for range 180 {
		switch {
		case c.wipes > 0:
			c.fail("wiped near " + id)
		case c.v.Combat:
			c.fight()
		case c.kills > wins && c.f.foe(id) == nil && len(c.f.path) == 0:
			return
		case len(c.f.path) > 0 || c.f.engaging != "":
			c.turn("")
		case !c.f.near(site):
			c.input(fieldCommand{Go: true, point: site.point})
		case c.f.foe(id) != nil:
			c.turn("engage:" + id)
		default:
			c.turn("")
		}
	}
	c.fail("stalled " + id)
}
