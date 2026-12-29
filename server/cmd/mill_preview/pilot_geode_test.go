package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestGeodeExpedition(t *testing.T) {
	source := os.Getenv("KITHLANDS_GEODE_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_GEODE_REPLAY to a post-Choir trio with an untrained miner at camp")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, crew := range []string{"shallow", "deep"} {
		t.Run(crew, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "guard.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, collectNearby: true}
			p := &pilgrimage{campaign: c, path: path, prepared: true, trialDir: dir}
			proof := func(label string) {
				t.Helper()
				if dest := os.Getenv("KITHLANDS_GEODE_PROOF"); dest != "" {
					if err := c.f.save(filepath.Join(dest, crew+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			started, gold := f.Elapsed, f.Gold
			p.visit("camp")
			pilotMining(c)
			t.Logf("First lesson %.1fs Mining XP %d", f.Elapsed-started, f.tradeXP("Mining"))
			for _, site := range []string{"ridge_iron", "barrow", "silver", "crystal", "iron", "mill_iron", "ridge_iron", "barrow"} {
				if c.f.tradeLevel("Mining") >= 3 && c.f.count("amber") > 0 {
					break
				}
				if c.f.Refill[site] <= c.f.Elapsed {
					c.visit(site)
				}
			}
			trialCheckpoint(p, dir)
			l := c.f.studiesB.geode
			q := l.forHero(c.f.Lineup[c.f.Leader])
			t.Logf("Training %.1fs Mining XP %d", c.f.Elapsed-started, c.f.tradeXP("Mining"))
			proof("trained")
			c.acceptQuest(q.ID)
			site, source, bonus := l.Post, "mill_iron", "wedge"
			if crew == "deep" {
				site, source, bonus = l.Extra[0], l.Stone, "riftglass"
				for range 160 {
					e := c.f.foe(l.Guard)
					if e == nil && !c.v.Combat {
						break
					}
					switch {
					case c.v.Combat:
						c.fight()
					case len(c.f.path) > 0 || c.f.engaging != "":
						c.turn("")
					case e.dist(c.f.anchor()) <= engageRange:
						c.turn("engage:" + l.Guard)
					default:
						c.input(fieldCommand{Go: true, point: e.point})
					}
				}
			}
			contract := func(label string) {
				t.Helper()
				c.visit(site)
				if c.v.Council == nil || len(c.v.Council.Replies) != 1 {
					c.fail("no " + label + " at " + site)
				}
				proof(label)
				c.turn("reply:" + c.v.Council.Replies[0].ID)
			}
			contract("crew")
			if c.v.Council == nil || c.v.Council.Clue != l.Shop {
				c.fail("ink unavailable after cut")
			}
			trialCheckpoint(p, dir)
			contract("ink")
			c.visit(q.To)
			proof("forge")
			id := p.project("Mining", false)
			c.visit(q.NPC)
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			prev := c.f.count(bonus)
			for range 760 {
				if c.f.Refill[source] <= c.f.Elapsed {
					break
				}
				c.tick("")
			}
			p.visit(source)
			if c.f.count(bonus) <= prev || c.f.Marks["cutday:"+q.ID] != c.f.provisionDay() {
				c.fail("missing daily tool")
			}
			p.visit("camp")
			t.Logf("Geode %s %.1fs gold %+d tool %s %+d stock %v", crew, c.f.Elapsed-started, c.f.Gold-gold, bonus, c.f.count(bonus)-prev, c.f.Goods)
			proof("return")
			if crew == "deep" {
				return
			}
			damage, _ := trialMusterGear(p, dir, id, "guard", "alden", proof)
			if !t.Failed() && len(damage) == 2 && damage["guard"] >= damage["pack"] {
				t.Fatalf("no shield protection %v", damage)
			}
		})
	}
}

func trialMusterGear(p *pilgrimage, dir, id, gear, wearer string, proof func(string)) (map[string]int, map[string]float64) {
	c := p.campaign
	t := c.t
	g := testGame(t)
	g.chooseFounder = true
	elapsed := map[string]float64{}
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	pierChoice(c, coalTram, ":out")
	p.visit("coal_dorm")
	d := c.f.secondToll.coal.Yard.Muster
	for range 3 {
		c.visit(d.Site)
		if c.v.Council != nil && slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return a.ID == "toll:"+d.Site+":muster" }) {
			break
		}
		for range 250 {
			if c.v.Combat {
				c.fight()
			} else {
				c.tick("")
			}
		}
	}
	trialCheckpoint(p, dir)
	proof("cradle")
	if w := c.wear.items[id]; w != nil {
		t.Logf("Preparation save %s %s worn %.1fs, carried %.1fs before the two independent Muster runs", id, w.name, w.worn, w.carried)
	}
	damage := map[string]int{}
	for _, mode := range []string{"pack", gear} {
		t.Run(mode, func(t *testing.T) {
			f, err := g.newField(dir, p.path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, pressure: &partyPressure{}}
			if mode == gear {
				c.turn("equip:" + id)
			} else {
				c.turn("")
			}
			c.input(fieldCommand{Formation: "wedge"})
			i := slices.IndexFunc(f.Equipment, func(g fieldItem) bool { return g.ID == id })
			if i < 0 {
				c.fail("missing project item")
			}
			item := f.Equipment[i]
			t.Log("gear", mode, item.Name, item.Armor, item.Level, f.gearBonus(wearer), item.OwnerID, f.Progress.HP)
			if item.Equipped != (mode == gear) || mode == gear && item.OwnerID != wearer {
				c.fail("wrong project loadout")
			}
			w := c.wear.items[id]
			worn, carried := w.worn, w.carried
			start := f.Elapsed
			pierChoice(c, d.Site, ":muster")
			for range 1100 {
				if !c.v.Combat || c.wipes > 0 {
					break
				}
				c.fight()
			}
			damage[mode] = c.pressure.damage
			elapsed[mode] = f.Elapsed - start
			worn, carried = w.worn-worn, w.carried-carried
			t.Logf("Muster %s %.1fs %s worn %.1fs carried %.1fs HP %v low %d%% damage %d mana %.1f downs %d kills %d", mode, elapsed[mode], id, worn, carried, f.Progress.HP, c.low, c.pressure.damage, f.Mana[2], c.downs, c.kills)
			duration := carried
			if mode == gear {
				duration = worn
			}
			if duration <= 0 || math.Abs(duration-elapsed[mode]) > 1e-6 {
				c.fail("project item did not stay in the selected loadout throughout Muster")
			}
			if c.v.Combat || c.wipes > 0 || c.kills != 2 {
				c.fail("lost pair")
			}
		})
	}
	return damage, elapsed
}
