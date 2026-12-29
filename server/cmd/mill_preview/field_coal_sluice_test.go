package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecondSluice(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := marchingTrio(t)
			if f.secondToll.coal.sluice != nil || f.sluiceBook(nil) != nil {
				t.Fatal("early sluice")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			f.questItem("done:coal_water", 1)
			f.questItem(coalWater, 2)
			p := newReliefPilot(t, f, dir)
			trialCheckpoint(p, dir)
			f = p.f
			if f.sluiceBook(nil) != nil {
				t.Fatal("opened before Orr")
			}
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:coal_orr", 1)
			f.questItem(choirRescueWon, i)
			f.warpInFormation(f.place("coal_bunks").point)
			f.Gold = 50
			p.turn("")
			pilotSecondSluice(p, dir, func(string) {})
		})
	}
}

func TestEarnedSecondSluice(t *testing.T) {
	root := os.Getenv("KITHLANDS_SLUICE_DIR")
	if root == "" {
		t.Skip("requires earned Orchard striker and rescue saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"duel", "rescue", "kiln"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, mode+".json"), "sluice-"+mode)
			c := p.campaign
			if mode == "kiln" {
				if c.f.Marks[coalWater] != 2 || !c.f.done("coal_orr") {
					t.Fatal("need a kiln-first party after Orr")
				}
				pilotSecondSluice(p, dir, save)
				return
			}
			j := c.f.secondToll.coal.Choir.Jobs[3]
			if mode == "duel" {
				pierChoice(c, j.Steps[0].Site, ":0:1")
				pilotChoirKeeper(p, j.Steps[1].Site)
			} else {
				for _, e := range c.f.Foes {
					if e.ID == choirKeeper && e.LootID != "" {
						c.turn("approach-loot:" + e.LootID)
						for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
							c.turn("")
						}
						c.turn("loot:" + e.LootID + ":all")
						break
					}
				}
			}
			if (c.f.Marks[choirRescueWon] == 1) != (mode == "rescue") || c.f.sluiceBook(nil) != nil {
				t.Fatal("wrong earned outcome")
			}
			c.visit(j.Quest.NPC)
			p.turnInFitting(j.Quest, 0)
			trialCheckpoint(p, dir)
			mintGuide(p, sluiceQuest, choirReturn, false)
			pierChoice(c, choirReturn, ":home")
			pilotSecondSluice(p, dir, save)
		})
	}
}

func pilotSecondSluice(p *pilgrimage, dir string, save func(string)) {
	c := p.campaign
	t := c.t
	t.Helper()
	start, walk := c.f.Elapsed, c.walked
	side := c.f.shoalIndex(coalWater)
	d := c.f.secondSluice()
	if d == nil {
		t.Fatal("no service order")
	}
	site := d.Branches[side].Site
	if c.f.done(sluiceQuest) {
		t.Fatal("order was already paid")
	}
	c.acceptQuest(sluiceQuest)
	mintGuide(p, sluiceQuest, d.Divider, true)
	c.visit(d.Divider)
	save("divider")
	replyPier(c, d.Divider, fmt.Sprintf(":sluice:pin:%d", 1-side))
	if c.v.Council == nil || c.v.Council.Question != d.Wrong || c.f.progress(d.Quest) != 0 {
		t.Fatal("no protected line feedback")
	}
	replyPier(c, d.Divider, fmt.Sprintf(":sluice:pin:%d", side))
	mintGuide(p, sluiceQuest, site, true)
	c.visit(site)
	save("gauge")
	replyPier(c, site, ":sluice:0:test")
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Miss) || c.f.progress(d.Quest) != 1 {
		t.Fatal("unearned test")
	}
	want := ":sluice:0:0"
	if c.f.Marks[choirRescueWon] == 1 {
		want = ":sluice:0:3"
	}
	replyPier(c, site, want)
	mask := c.f.Marks[sluicePins]
	c.tick("reply:toll:" + site + want)
	if c.f.Marks[sluicePins] != mask {
		t.Fatal("stale handle changed the flow")
	}
	trialCheckpoint(p, dir)
	c.visit(site)
	if mask == 5 {
		replyPier(c, site, ":sluice:5:2")
	} else if mask != 1 {
		t.Fatal("crew changed after reload", mask)
	}
	replyPier(c, site, ":sluice:1:1")
	save("test")
	replyPier(c, site, ":sluice:3:test")
	mintGuide(p, sluiceQuest, d.Quest.NPC, true)
	c.visit(d.Quest.NPC)
	c.claim(sluiceQuest)
	paid := c.f.PaidQuests[sluiceQuest]
	if paid.XP != 0 || paid.Gold != 0 || paid.GearID != "" || c.f.Marks[coalWater] != side+1 {
		t.Fatal("new payment or changed water", paid)
	}
	trialCheckpoint(p, dir)
	c.visit(coalStall)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Kitchen) {
		t.Fatal("missing kitchen service")
	}
	save("kitchen")
	old := c.f.Gold
	for k, idx := range []int{1 - side, side} {
		item := c.f.secondToll.coal.Spill.Wares[idx]
		before, gold := c.f.count(item.Item), c.f.Gold
		suffix := ":buy"
		if k == 0 {
			suffix = ":" + c.f.secondOrder()
		} else {
			c.visit(coalStall)
		}
		replyPier(c, coalStall, suffix)
		c.tick("reply:toll:" + coalStall + suffix)
		if c.f.Gold != gold-item.Price || c.f.count(item.Item) != before+1 {
			t.Fatal("incorrect kitchen order", idx, c.f.Gold, c.f.count(item.Item))
		}
	}
	t.Logf("second sluice water %d rescued %d %.1fs %.1fm downs %d XP %d kitchen %dg", side+1, c.f.Marks[choirRescueWon], c.f.Elapsed-start, c.walked-walk, c.downs, paid.XP, old-c.f.Gold)
}
