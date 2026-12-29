package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBenchSplice(t *testing.T) {
	if slices.ContainsFunc(fresh(t).economy.Recipes, func(r fieldRecipe) bool { return r.ID == "starsplice" }) {
		t.Fatal("trial pattern reached public rules")
	}
	dir := trialBandDir(t)
	for _, id := range []string{yardPrefix + "bench", shoalPrefix + "nets"} {
		t.Run(id, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			pulse(f, fieldCommand{Action: "trade:learn:Weaving"})
			f.give("flax", 3)
			f.give("crystal", 1)
			f.give("iron", 1)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "splice.json"), trialDir: dir}
			trialCheckpoint(p, dir)
			f = p.f
			f.Foes = nil
			f.warpInFormation(f.place("bench").point)
			r := hollowRecipe(t, f, "starsplice")
			if r.Learned || r.CanMake || !r.Pattern || !slices.Contains(f.planRecipe(r, p.v.Sky).Lines, r.Source) {
				t.Fatal("missing discovery", r)
			}
			before, flax, crystal := len(f.Equipment), f.count("flax"), f.count("crystal")
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != before || f.count("flax") != flax || f.count("crystal") != crystal {
				t.Fatal("early craft")
			}
			site := f.place(id)
			f.questItem("done:"+site.BenchAfter, 1)
			f.warpInFormation(site.point)
			trialCheckpoint(p, dir)
			f = p.f
			r = hollowRecipe(t, f, "starsplice")
			if !r.Learned || !r.CanMake || !strings.Contains(r.Description, "Rook 2") || !strings.Contains(r.Description, "Mira 2") {
				t.Fatal("missing choice", r, p.v.Station)
			}
			if !slices.ContainsFunc(p.v.Professions, func(trade profession) bool { return trade.Name == r.Profession && trade.Suggested == r.ID }) {
				t.Fatal("missing empty-slot suggestion")
			}
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != before+1 || f.count("flax") != flax-2 || f.count("crystal") != crystal-1 || f.wearer(f.Equipment[before]) != "rook" || hollowRecipe(t, f, "makeriverwrap").CanMake || !hollowRecipe(t, f, "makeweircuff").CanMake {
				t.Fatal("wrong payment or recipient", f.Progress.Message)
			}
		})
	}
}

func TestEarnedBenchSplice(t *testing.T) {
	root := os.Getenv("KITHLANDS_SPLICE_PROOF")
	if root == "" {
		t.Skip("requires earned coal_catch and shoal_rig checkpoints")
	}
	dir := trialBandDir(t)
	for _, route := range []struct{ quest, site string }{{"shoal_rig", shoalPrefix + "nets"}, {"coal_catch", yardPrefix + "bench"}} {
		for side, size := range []int{1, 3} {
			input := fmt.Sprintf("%s-%d", route.quest, size)
			for _, choice := range []struct{ id, hero string }{{"keep", ""}, {"makeweircuff", "alden"}, {"makeriverwrap", "mira"}, {"starsplice", "rook"}}[:size+1] {
				t.Run(input+"/"+choice.id, func(t *testing.T) {
					path := restSaveCopy(t, filepath.Join(root, input+".json"))
					g := testGame(t)
					g.chooseFounder = true
					f, err := g.newField(dir, path)
					if err != nil {
						t.Fatal(err)
					}
					c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
					p := &pilgrimage{campaign: c, path: path, trialDir: dir, prepared: true}
					trialCheckpoint(p, dir)
					if c.f.Progress.Size != size || !c.f.done(route.quest) {
						t.Fatal("wrong checkpoint")
					}
					c.tick("trade:learn:Weaving")
					c.visit(route.site)
					if c.v.Station != "craft" || !c.f.hasProfession("Weaving") {
						c.fail("bench unavailable")
					}
					if choice.hero == "" {
						c.tick("")
						c.tick("")
						trialCheckpoint(p, dir)
						if err := c.f.save(filepath.Join(root, input+"-offer.json")); err != nil {
							t.Fatal(err)
						}
					} else {
						r := hollowRecipe(t, c.f, choice.id)
						if !r.CanMake || r.NoUpgrade {
							t.Fatal("unavailable", r)
						}
						before := c.f.rewardLoadout(c.f.hero(choice.hero))
						prior := len(c.f.Equipment)
						c.tick("make:" + choice.id)
						if len(c.f.Equipment) != prior+1 {
							c.fail("failed to weave")
						}
						item := c.f.Equipment[prior]
						change := c.f.comparison(item, &before)
						if max(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) <= 0 && change.Gain == "" {
							t.Fatal("no improvement", change)
						}
						c.tick("equip:" + item.ID)
						trialCheckpoint(p, dir)
						after := c.f.rewardLoadout(c.f.hero(choice.hero))
						if after.worn[item.Slot].ID != item.ID || after.haste-before.haste != change.Haste || after.ward-before.ward != change.Ward || c.f.Leader != 0 {
							t.Fatal("lost upgrade", before, after)
						}
						t.Logf("%s %s, %s, %s", choice.hero, rewardComparison(change), r.Description, r.Replacement)
						if err := c.f.save(filepath.Join(root, input+"-"+choice.id+".json")); err != nil {
							t.Fatal(err)
						}
					}
					start := c.f.Elapsed
					t.Logf("Remaining flax %d, crystal %d, iron %d", c.f.count("flax"), c.f.count("crystal"), c.f.count("iron"))
					if route.quest == "shoal_rig" {
						pilotLightship(p, dir, side)
					} else {
						pilotYard(p, dir, false, 4)
					}
					if c.kills == 0 || c.wipes != 0 {
						c.fail("no clean encounter")
					}
					t.Logf("%s %s %.1fs combat %.1fs kills %d low %d%% downs %d", input, choice.id, c.f.Elapsed-start, float64(c.combat)/10, c.kills, c.low, c.downs)
				})
			}
		}
	}
}
