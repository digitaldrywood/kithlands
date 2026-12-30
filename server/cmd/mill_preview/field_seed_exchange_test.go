package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSeedExchange(t *testing.T) {
	if fresh(t).secondToll.coal.roots != nil {
		t.Fatal("exchange in live economy")
	}
	dir := trialBandDir(t)
	for start := range 2 {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.step(fieldCommand{}, time.Unix(1, 0))
		f.openSchool()
		f.awardXP(f.rules.Levels[15] - f.Progress.XP)
		f.rest(&f.Progress)
		f.questItem("done:salt_wages", 1)
		d := f.secondToll.coal.roots
		if f.knowsPattern(d.Recipe) {
			t.Fatal("pattern bypass")
		}
		f.questItem("accepted:"+rootQuest, 1)
		f.Gold = 0
		f.gainTrade("Farming", 6)
		if start == 0 {
			f.gainTrade("Farming", 4)
			f.questItem("done:coal_water", 1)
			f.questItem("accepted:"+sliceQuest, 1)
			f.questItem(f.secondToll.coal.slice.Quest.Event, 1)
			f.setCount("apple", 1)
			f.setCount("sage", 1)
			for _, plot := range d.Plots {
				f.warpInFormation(f.place(plot.Press).point)
				card := f.pierCard(f.place(plot.Press))
				if card == nil || card.Clue != d.Reserve || len(card.Replies) != 0 {
					t.Fatal("used Neve’s reserved ingredients", card)
				}
			}
		}
		c := &campaign{t: t, f: f}
		for i := range 2 {
			p := d.Plots[i^start]
			f.warpInFormation(f.place(p.Bed).point)
			c.v = f.step(fieldCommand{}, time.Unix(2, 0))
			pilotRootPlot(c, i^start, func(string) {})
		}
		if f.progress(d.Quest) != d.Quest.Goal || f.count(rootRecipe) != d.Portions || f.Gold != 0 || f.knowsPattern(d.Recipe) {
			t.Fatal("invalid harvest or receipt")
		}
		f.questItem("done:"+rootQuest, 1)
		p := d.Plots[0]
		f.warpInFormation(f.place(p.Press).point)
		c.v = f.frame(false)
		pierChoice(c, p.Press, ":roots:plant")
		if f.Beds[p.Bed].ID != p.Crop {
			t.Fatal("no saved stock")
		}
		f.warpInFormation(f.place("coal_slice_pan").point)
		c.v = f.frame(false)
		makeRootCordial(c)
		potion := f.tacticSkill("potion")
		for i := range f.Progress.Size {
			f.Mana[i] = 100
		}
		f.startSupply(rootRecipe)
		if f.count(rootRecipe) != d.Portions+1 {
			t.Fatal("wasted dose")
		}
		f.Mana[0] = 25
		f.startSupply(rootRecipe)
		f.startSupply(rootRecipe)
		if f.Mana[0] != 49 || f.count(rootRecipe) != d.Portions || f.Cooldowns[potion.ID] <= 0 {
			t.Fatal("cooldown", f.Mana, f.Cooldowns, f.Progress.Message)
		}
	}
}

func makeRootCordial(c *campaign) {
	c.t.Helper()
	if !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool { return r.ID == rootRecipe && r.Learned && r.LessonSource != "" }) {
		c.fail("cordial missing in professions")
	}
	prior := c.f.count(rootRecipe)
	c.turn("make:" + rootRecipe)
	if c.f.count(rootRecipe) != prior+1 {
		c.fail("no cordial")
	}
}

func pilotRootPlot(c *campaign, i int, save func(string)) {
	c.t.Helper()
	f := c.f
	p := f.secondToll.coal.roots.Plots[i]
	start, practice := f.Elapsed, f.tradeXP("Farming")
	crop := func() {
		c.t.Helper()
		c.visit(p.Bed)
		for range 12 {
			if f.Beds[p.Bed].Due <= f.Elapsed {
				break
			}
			j := slices.IndexFunc(c.v.Channels, func(row farmPlay) bool { return row.ID == p.Bed })
			if j < 0 || c.v.Channels[j].Command == "" {
				c.fail("no channel controls at " + p.Bed)
			}
			row := c.v.Channels[j]
			op := "a"
			if row.Board {
				op = fmt.Sprint(plotChoice(row.Wet))
			}
			c.turn(row.Command + op)
		}
		c.visit(p.Bed)
		if f.Beds[p.Bed].ID != "" {
			c.fail("missed harvest")
		}
	}
	for n := 0; n < 3; n++ {
		if n > 0 && f.count(p.Base) > f.ingredientClaims().needed(p.Base) && f.tradeLevel("Farming") >= f.seed(p.Crop).Level {
			break
		}
		crop()
	}
	pierChoice(c, p.Press, ":roots:trade")
	if f.Beds[p.Bed].ID != p.Crop {
		c.fail("no trade planting")
	}
	save(p.Bed)
	crop()
	c.visit(p.Press)
	if c.v.Council == nil || c.v.Council.Place != p.Place {
		c.fail("wrong garden location")
	}
	save(p.Press)
	choice := []string{":roots:save", ":roots:press"}[i]
	replyPier(c, p.Press, choice)
	c.tick("reply:toll:" + p.Press + choice)
	if f.Marks[rootPress+p.Press] != i+1 {
		c.fail("missing settlement")
	}
	c.t.Logf("Roots %s %.1fs Farming %d to %d · %s", p.Bed, f.Elapsed-start, practice, f.tradeXP("Farming"), choice)
}

func TestEarnedSeedExchange(t *testing.T) {
	src := os.Getenv("KITHLANDS_ROOTS")
	if src == "" {
		t.Skip("requires earned Twinmarked trio")
	}
	dir := trialBandDir(t)
	p := trialMintRoad(t, src, dir, 3)
	c := p.campaign
	save := func(stage string) {
		if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
			if err := c.f.writeSave(filepath.Join(dest, stage+".json"), os.Link); err != nil {
				t.Fatal(err)
			}
		}
	}
	p.continuous, p.skipBunks = true, true
	if !c.f.inCoal(c.f.anchor()) {
		t.Fatal("start in Orchard")
	}
	pilotGardenStop(c, 0, save)
	p.continuous = false
	trialCheckpoint(p, dir)
	p.continuous = true
	pierChoice(c, coalHome, ":back")
	pilotShoalRoute(p, dir, 1, nil, "", c.f.secondToll.shoals.Jobs[3].Quest.ID)
	pilotGardenStop(c, 1, save)
	p.continuous = false
	trialCheckpoint(p, dir)
	if !c.f.done(rootQuest) || c.f.count(rootRecipe) != 3 {
		c.fail("lost cordial")
	}
}

func pilotGardenStop(c *campaign, i int, save func(string)) {
	c.t.Helper()
	f := c.f
	prior := f.Leader
	slot := slices.Index(f.Lineup[:f.Progress.Size], "rook")
	if slot < 0 {
		c.fail("no Rook")
	}
	c.input(fieldCommand{Leader: &slot})
	if i == 0 {
		c.acceptQuest(rootQuest)
		save("accepted")
	}
	pilotRootPlot(c, i, save)
	if i == 0 {
		row := mintGuideEntry(c.t, c.v, rootQuest)
		if row.Action != "use:"+coalHome || row.Local {
			c.fail("wrong crossing direction " + row.Action)
		}
	} else {
		c.visit(f.secondToll.coal.roots.Plots[1].NPC)
		c.claim(rootQuest)
		c.visit("shoal_root_pan")
		save("recipe")
		makeRootCordial(c)
		save("bottle")
	}
	c.input(fieldCommand{Leader: &prior})
	if f.Leader != prior {
		c.fail("did not return control")
	}
}
