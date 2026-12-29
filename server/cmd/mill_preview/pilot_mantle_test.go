package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMantle(t *testing.T) {
	source := os.Getenv("KITHLANDS_MANTLE_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_MANTLE_REPLAY to a post-Choir trio with Alden as a weaver at camp")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, route := range []string{"plain", "joint"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "mantle.json")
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
				if dest := os.Getenv("KITHLANDS_MANTLE_PROOF"); dest != "" {
					if err := c.f.save(filepath.Join(dest, route+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			started, gold := f.Elapsed, f.Gold
			p.visit("camp")
			joint := route == "joint"
			if joint {
				pilotWeaving(c)
				for range 3 {
					if f.tradeLevel("Weaving") >= 2 {
						break
					}
					p.route("market", "buy:flax", "buy:mint", "bench", "make:field_blotter")
				}
				p.visit("camp")
			}
			pilotTailoring(c)
			for range 4 {
				if f.tradeLevel("Tailoring") >= 2 && (!joint || f.count("flaxlinen") >= 3) {
					break
				}
				p.route("market", "buy:flax", "buy:mint", "bench", "make:guild_flaxlinen")
			}
			p.visit("camp")
			p.turn("recipe-pin:project_tailoring")
			lead := striker
			p.input(fieldCommand{Leader: &lead})
			if c.v.RecipePlan == nil || !strings.Contains(strings.Join(c.v.RecipePlan.Lines, " "), "Lead with "+f.Company[tank].Name) {
				t.Log(c.v.RecipePlan)
				c.fail("missing herbalist hint")
			}
			proof("handoff")
			lead = tank
			p.input(fieldCommand{Leader: &lead})
			p.route("apiary", "mint", "fern", "marsh", "camp")
			if f.count("dewheart") == 0 {
				p.route("moss", "camp")
			}
			if joint {
				p.route("jetty", "millrace", "crossing", "bench")
				p.project("Weaving", false)
				p.turn("make:guild_mooncord")
			}
			p.visit("bench")
			t.Log("stock", f.Goods, f.Trades)
			proof("offer")
			id := p.project("Tailoring", joint)
			item := reviewedGear(t, f, id)
			t.Logf("%s %s %.1fs %+dg L%d %s change %+v fit %q", route, item.Name, f.Elapsed-started, f.Gold-gold, item.Level, item.Rarity, item.Change, item.Requirement)
			if f.wearer(item) != "mira" || item.Change == nil {
				c.fail("not usable by Mira")
			}
			proof("review")
			trialCheckpoint(p, dir)
			trialMusterGear(p, dir, id, "mantle", "mira", proof)
		})
	}
}
