package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWeaveExpedition(t *testing.T) {
	source := os.Getenv("KITHLANDS_WEAVE_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_WEAVE_REPLAY to a post-Choir trio with Alden as a weaver at camp")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, route := range []string{"merchant", "tailor"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sash.json")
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
				if dest := os.Getenv("KITHLANDS_WEAVE_PROOF"); dest != "" {
					if err := c.f.save(filepath.Join(dest, route+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			started, gold := f.Elapsed, f.Gold
			p.visit("camp")
			pilotWeaving(c)
			for range 3 {
				if f.tradeLevel("Weaving") >= 2 {
					break
				}
				p.route("market", "buy:flax", "buy:mint", "bench", "make:field_blotter")
			}
			l := f.studiesB.weave
			q := l.forHero(f.Lineup[f.Leader])
			t.Logf("training %.1fs, Weaving XP %d %v", f.Elapsed-started, f.tradeXP("Weaving"), f.Goods)
			c.acceptQuest(q.ID)
			p.route("jetty", "millrace", "marsh")
			if f.count("riverpearl") == 0 {
				p.visit("crossing")
			}
			if f.count("riverpearl") == 0 || f.count("reed") == 0 {
				t.Log(f.Goods, f.Samples)
				c.fail("missing fishery or reed harvest")
			}
			buy := func(label string) {
				t.Helper()
				p.visit(l.Post)
				if c.v.Council == nil || len(c.v.Council.Replies) != 1 {
					c.fail("Hob has no linen")
				}
				proof(label)
				cash := c.f.Gold
				c.turn("reply:" + c.v.Council.Replies[0].ID)
				if c.f.Gold != cash-l.Price || c.f.count(l.Linen) != 1 {
					c.fail("wrong linen sale")
				}
			}
			if route == "merchant" {
				buy("linen")
			} else {
				p.route("camp", "trade:learn:Tailoring", "farm", "mint", "market", "buy:mint", "buy:flax", "bench", "make:guild_flaxlinen", "make:guild_flaxlinen")
			}
			p.route("bench", "make:"+l.Recipe, l.Post)
			if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
				t.Log(f.Goods)
				c.fail("no repair options")
			}
			proof("fit")
			slot, bag := 0, companyBag
			if route == "tailor" {
				slot, bag = 1, c.f.Lineup[c.f.Leader]
			}
			c.turn("reply:" + c.v.Council.Replies[slot].ID)
			p.visit(q.NPC)
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if c.f.weaverSpace(bag) != 1 {
				c.fail("lost bag lining")
			}
			if route == "merchant" {
				buy("restock")
			}
			p.visit("bench")
			proof("bench")
			id := p.project("Weaving", false)
			trialCheckpoint(p, dir)
			t.Logf("Sash %s %.1fs gold %+d bag %s stock %v", route, c.f.Elapsed-started, c.f.Gold-gold, bag, c.f.Goods)
			proof("crafted")
			if route == "merchant" {
				_, elapsed := trialMusterGear(p, dir, id, "sash", "rook", proof)
				if len(elapsed) == 2 && elapsed["sash"] > elapsed["pack"] {
					t.Fatalf("slower after ranged upgrade %v", elapsed)
				}
			}
		})
	}
}
