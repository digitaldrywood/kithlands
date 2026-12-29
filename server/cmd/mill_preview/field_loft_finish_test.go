package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoftFinish(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.give("flax", 2)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "trial.json")}
	trialCheckpoint(p, dir)
	f = p.f
	d := f.secondToll.shoals.bolts
	if f.loftPatterns(d) != "" {
		t.Fatal("untrained weaver")
	}
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{d.Salvage.Trade}}
	if s := f.loftPatterns(d); !strings.Contains(s, "Ashwing Wind veil") || !strings.Contains(s, "Moondrop River cape") || !strings.Contains(s, "River bindings") {
		t.Fatalf("wrong cloth choice %q", s)
	}
	f.Lineup[1], f.Lineup[2] = "vara", "fenn"
	if s := f.loftPatterns(d); !strings.Contains(s, "Pinewatch Weather cape") || !strings.Contains(s, "Tideglass Foam mantle") || strings.Contains(s, "Ashwing") {
		t.Fatalf("wrong leather choice %q", s)
	}
	f.questItem("done:"+d.Quest.ID, 1)
	f.questItem(boltChoice, 1)
	held := f.count(d.Finish.Item)
	f.Gold = d.Finish.Price - 1
	offer := func(site string) {
		f.boltReply(site, fmt.Sprintf("bolt:%d:finish:%s", f.Marks[boltRevision], f.Lineup[f.Leader]))
	}
	offer(d.Orders[0].Site)
	if f.count(d.Finish.Item) != held || f.Gold != d.Finish.Price-1 {
		t.Fatal("unfunded lot")
	}
	f.Gold = d.Finish.Price * 2
	offer(d.Orders[1].Site)
	if f.count(d.Finish.Item) != held || f.Gold != d.Finish.Price*2 {
		t.Fatal("wrong crew")
	}
	offer(d.Orders[0].Site)
	offer(d.Orders[0].Site)
	if f.count(d.Finish.Item) != held+1 || f.Gold != d.Finish.Price || f.loftPatterns(d) != "" {
		t.Fatal("lost lot or repeat sale")
	}
}

func TestEarnedLoftFinish(t *testing.T) {
	source := os.Getenv("KITHLANDS_LOFT_MIRA")
	if source == "" {
		t.Skip("requires a fresh Mira Spring save after the Mint")
	}
	dir := trialBandDir(t)
	g := trialGame20(t)
	load := func(t *testing.T, from string) *pilgrimage {
		path := restSaveCopy(t, from)
		f, err := g.newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true, provisioned: true}
		return &pilgrimage{campaign: c, trialDir: dir, path: path, continuous: true, prepared: true}
	}
	p := load(t, source)
	pilotShoalRoute(p, dir, 0, nil, "", "shoal_reef")
	pilotLoftDelivery(p, "mira-")
	trialCheckpoint(p, dir)
	for _, recipe := range []string{"bind_moondrop_cloak", "makeriverwrap"} {
		t.Run(recipe, func(t *testing.T) {
			run := load(t, p.path)
			c, f := run.campaign, run.f
			d := f.secondToll.shoals.bolts
			b := d.Orders[0]
			price, flax := f.Gold, 2
			if f.count(d.Finish.Item) != 0 || f.count("flax") != flax {
				c.fail("unexpected stock")
			}
			c.visit(b.Site)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "Moondrop River cape") || !strings.Contains(c.v.Council.Question, "River bindings") {
				c.fail("no healer choice")
			}
			if recipe == "bind_moondrop_cloak" {
				run.saveLoftProof("mira-counter")
				pierChoice(c, b.Site, ":finish:mira")
				price -= d.Finish.Price
				flax = 1
				if f.count(d.Finish.Item) != 1 {
					c.fail("missing nettle")
				}
			} else {
				flax = 0
			}
			c.visit(d.Board)
			r := hollowRecipe(t, f, recipe)
			if !r.CanMake || r.NoUpgrade {
				c.fail("blocked " + r.Name)
			}
			run.saveLoftProof(recipe + "-bench")
			before := f.rewardLoadout(f.hero("mira"))
			n := len(f.Equipment)
			cmd := "make:" + r.ID
			if r.BatchReview != nil {
				cmd = r.BatchReview.Command
			}
			c.tick(cmd)
			if len(f.Equipment) != n+1 || f.Gold != price || f.count("flax") != flax || f.count(d.Finish.Item) != 0 {
				c.fail("wrong costs")
			}
			item := f.Equipment[n]
			diff := f.comparison(item, &before)
			c.tick("equip:" + item.ID)
			trialCheckpoint(run, dir)
			saved := load(t, run.path)
			if !bandImprovement(diff) || saved.f.rewardLoadout(saved.f.hero("mira")).worn[item.Slot].ID != item.ID || saved.f.lightSpliceReady() != (flax == 1) {
				c.fail("failed fit or splice: " + rewardComparison(diff))
			}
			run.saveLoftProof(recipe + "-worn")
			t.Logf("L%d %s %s gold %d flax %d", item.Level, item.Name, rewardComparison(diff), price, flax)
		})
	}
}
