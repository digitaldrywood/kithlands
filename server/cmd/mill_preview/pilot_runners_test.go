package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunners(t *testing.T) {
	source := os.Getenv("KITHLANDS_RUNNERS_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_RUNNERS_REPLAY to a post-Choir trio with Alden as a weaver at camp")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, route := range []string{"plain", "joint", "woven", "alternative"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "boots.json")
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
				if dest := os.Getenv("KITHLANDS_RUNNERS_PROOF"); dest != "" {
					if err := c.f.save(filepath.Join(dest, route+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			started, gold := f.Elapsed, f.Gold
			p.visit("camp")
			var id string
			if route == "woven" || route == "alternative" {
				pilotWeaving(c)
				for range 3 {
					if f.tradeLevel("Weaving") >= 2 {
						break
					}
					p.route("market", "buy:flax", "buy:mint", "bench", "make:field_blotter")
				}
				recipe := "bind_ashwing_feet"
				if route == "alternative" {
					pilotLeather(c)
					p.route("apiary", "bench", "make:guild_riverhide")
				}
				p.route("market", "buy:flax", "buy:flax", "bench")
				if route == "alternative" {
					trialCheckpoint(p, dir)
					f = c.f
					recipe = runnerAlternative(t, c.v)
					if recipe == "" {
						c.fail("no cloth route")
					}
				}
				proof("offer")
				before := len(f.Equipment)
				p.turn("make:" + recipe)
				if len(f.Equipment) != before+1 {
					t.Log(f.Goods)
					c.fail("no woven boot")
				}
				id = f.Equipment[before].ID
			} else {
				pilotLeather(c)
				joint := route == "joint"
				if joint {
					p.route("apiary", "bench", "make:guild_riverhide")
					proof("boots")
					boot := p.project("Leatherworking", false)
					if f.requirement(reviewedGear(t, f, boot)) == "" {
						c.fail("cloth hero could wear leather")
					}
				}
				p.route("bench", "make:guild_riverhide")
				if joint {
					if f.count("fly") != 1 {
						c.fail("no silver fly")
					}
					p.turn("prepare:Fishing:pack")
				}
				p.route("jetty", "millrace", "crossing", "bench")
				t.Log("supplies", f.Goods, f.Trades)
				if joint && f.count("opalscale") != 1 {
					c.fail("no opal scale")
				}
				proof("offer")
				id = p.project("Fishing", joint)
			}
			item := reviewedGear(t, f, id)
			t.Logf("%s %s %.1fs %+dg L%d %s delta %+v fit %q", route, item.Name, f.Elapsed-started, f.Gold-gold, item.Level, item.Rarity, item.Change, item.Requirement)
			if item.Change == nil || f.wearer(item) != "rook" {
				c.fail("no fit")
			}
			proof("review")
			trialCheckpoint(p, dir)
			if route != "alternative" {
				_, elapsed := trialMusterGear(p, dir, id, "gear", "rook", proof)
				if len(elapsed) == 2 && elapsed["gear"] > elapsed["pack"] {
					t.Fatalf("slower after fitting %v", elapsed)
				}
			}
		})
	}
}

func runnerAlternative(t *testing.T, v fieldFrame) string {
	t.Helper()
	for _, r := range v.Recipes {
		if r.ID == "project_leatherworking" && r.Project != nil {
			if r.Project.PartnerID != "project_fishing" {
				t.Fatal("lost partner")
			}
			if id := r.Project.Alternative; id != "" {
				if id != "bind_ashwing_feet" || !strings.Contains(r.Project.AlternativeLabel, "Rook") {
					t.Fatal(r.Project)
				}
				return id
			}
			return ""
		}
	}
	t.Fatal("missing boot project")
	return ""
}

func TestRunnerAlternative(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("camp").point)
	f.commerce("trade:learn:Leatherworking")
	f.gainTrade("Leatherworking", 5)
	f.gainTrade("Weaving", 5)
	if runnerAlternative(t, f.frame(false)) != "" {
		t.Fatal("untrained trade")
	}
	f.commerce("trade:learn:Weaving")
	if runnerAlternative(t, f.frame(false)) == "" {
		t.Fatal("missing cloth footwear")
	}
	v := f.frame(false)
	for i := range v.Recipes {
		r := &v.Recipes[i]
		if r.ID == "bind_ashwing_feet" {
			r.Reserved = true
		}
		if r.Project != nil {
			r.Project.Alternative = ""
		}
	}
	f.suggestEquipment(&v, nil)
	if runnerAlternative(t, v) != "" {
		t.Fatal("reserved recipe")
	}
}
