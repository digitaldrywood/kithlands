package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWoodDew(t *testing.T) {
	woodBranchRuns(t, "wild", func(p *pilgrimage, dir string, site, wild int) {
		c := p.campaign
		for _, q := range c.f.openBook() {
			if q.ID == woodDewQuest {
				c.fail("dewheart offered without the graft")
			}
		}
		c.f.questItem("wood:graft", site+1)
		c.f.questItem("done:wood_graft", 1)
		if wild == 1 {
			c.visit("wood_cot")
			c.turn("trade:learn:Herbalism")
			c.f.gainTrade("Herbalism", 9)
			if len(c.f.dewStep(0).Choices) != 1 || c.f.tradeLevel("Herbalism") != 2 {
				c.fail("early field lesson")
			}
			c.f.gainTrade("Herbalism", 1)
			c.f.questItem("done:second_spring", 1)
		}
		if strings.Contains(c.f.dewStep(0).Line, c.f.secondToll.wood.Dew.Ribbon) != (wild == 1) {
			c.fail("wrong Sunspool history")
		}
		c.tick("")
		pilotDew(p, dir, fmt.Sprintf("bed%d%d", site, wild), wild)
	})
}

func TestEarnedWoodDew(t *testing.T) {
	source := os.Getenv("KITHLANDS_DEW_FROM")
	if source == "" {
		t.Skip("requires earned afterLine.json and afterDrawroot.json")
	}
	dir := trialBandDir(t)
	for i, file := range []string{"afterLine.json", "afterDrawroot.json"} {
		t.Run(file, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, restSaveCopy(t, filepath.Join(source, file)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("wood_line") || f.done(woodDewQuest) || len(f.PaidQuests) < 20 {
				t.Fatal("expected earned graft")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "dew.json"), trialDir: dir}
			if i == 0 {
				if f.done("wood_graft") || f.Marks[woodShaft] != 2 || f.done("wood_plumb") {
					t.Fatal("expected a working pear sling before the well")
				}
				pierChoice(c, woodCart, ":cross")
				pierChoice(c, c.f.woodCradle(false), ":cross")
				runRootboundWell(p, dir, 0, 1)
			}
			if !c.f.done("wood_graft") || c.f.graftSide() != 1-i {
				t.Fatal("expected both earned graft choices")
			}
			if c.f.belowWell(c.f.anchor()) {
				pierChoice(c, lowerCage, ":cross")
			}
			if c.f.anchor().Z > c.f.place(c.f.woodCradle(true)).Z-2 {
				pierChoice(c, c.f.woodCradle(true), ":cross")
			}
			pilotDew(p, dir, fmt.Sprintf("earned%d", c.f.graftSide()), len(c.f.dewStep(0).Choices)-1)
		})
	}
}

func pilotDew(p *pilgrimage, dir, label string, wild int) {
	c := p.campaign
	start, xp, walk := c.f.Elapsed, c.f.Progress.XP, c.walked
	d := c.f.secondToll.wood.Dew
	trade := d.Trade
	rare := c.f.economy.Specialties[trade].Rare
	before := c.f.count(rare)
	q := c.f.secondToll.wood.Jobs[woodDewJob].Quest
	c.f.dewDetails(&q)
	if c.v.Wood == nil || c.v.Wood.Nursery != 0 || q.After != "wood_graft" || (q.NPC == d.Host) != (c.f.graftSide() == 1) {
		c.fail("wrong nursery")
	}
	c.acceptQuest(q.ID)
	save := func(key string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, label+"-"+key+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	for n := range q.Goal {
		s := c.f.woodStep(woodDewJob, n)
		mintGuide(p, q.ID, s.Site, true)
		c.approachQuest("use:" + s.Site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != s.Site {
			c.fail("wrong F at " + s.Site)
		}
		if n == 0 {
			save("before")
		}
		k := s.Correct
		if n == 0 {
			k = wild
			if len(s.Choices) != wild+1 {
				c.fail("wrong profession option")
			}
		} else {
			if (n == 1 || n == 2) && (s.Site == d.Field[n-1].Site) != (wild == 1) {
				c.fail("lost field choice")
			}
			pierChoice(c, s.Site, ":"+c.f.woodToken(woodDewJob, n, 1-k))
			if c.f.progress(q) != n || c.f.count(rare) != before || c.v.Council == nil || c.v.Council.Question != s.Retry {
				c.fail("incorrect cutting advanced")
			}
		}
		cmd := c.f.woodToken(woodDewJob, n, k)
		pierChoice(c, s.Site, ":"+cmd)
		c.turn("reply:toll:" + s.Site + ":" + cmd)
		if c.f.progress(q) != n+1 || c.v.Wood.Nursery != 0 {
			c.fail("duplicate nursery progress")
		}
		if n == 1 {
			trialCheckpoint(p, dir)
			save("order")
		}
	}
	if c.f.count(rare) != before+1 || c.f.dewLeaf(c.f.dewStep(0).Site) != "" {
		c.fail("wrong sample before turn-in")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	bed := c.f.dewStep(3).Site
	c.approachQuest("use:" + bed)
	save("grown")
	if c.v.Wood.Nursery != c.f.graftSide()+1 || c.f.count(rare) != before+1 {
		c.fail("lost the nursery")
	}
	c.visit(bed)
	if c.v.Council == nil || c.v.Council.Clue == "" {
		c.fail("no nursery interaction")
	}
	if wild == 1 && strings.HasPrefix(label, "bed") {
		if c.f.dewLeaf(bed) != "" {
			c.fail("free harvest")
		}
		c.f.discover(trade, d.Herbs[0])
		trialCheckpoint(p, dir)
		if c.f.dewLeaf(c.f.dewStep(1).Site) != "" || c.f.dewLeaf(bed) != d.Herbs[1] {
			c.fail("wrong sample after reload")
		}
		token := ":dew:" + d.Herbs[1]
		pierChoice(c, bed, token)
		c.turn("reply:toll:" + bed + token)
		trialCheckpoint(p, dir)
		if c.f.count(rare) != before+2 || len(c.f.Samples[trade]) != 0 || c.f.dewLeaf(bed) != "" {
			c.fail("repeat sample")
		}
	}
	if c.wipes != 0 {
		c.fail("wiped")
	}
	c.t.Logf("%s nursery %d wild %d %.1fs %dm XP %d to %d fights %d", label, c.v.Wood.Nursery, wild, c.f.Elapsed-start, int(c.walked-walk), xp, c.f.Progress.XP, c.encounters)
}
