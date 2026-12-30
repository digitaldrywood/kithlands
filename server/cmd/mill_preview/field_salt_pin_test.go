package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBridleAccess(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.works.bridle
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+worksEnd, 1)
	f.schoolAction("learn:Enchanting")
	f.schoolAction("learn:Alchemy")
	f.schoolAction("learn:Blacksmithing")
	if !f.hasProfession("Mining") || f.hasProfession(d.Trade) || len(f.bridleBook(nil)) != 0 {
		t.Fatal("unlicensed smith")
	}
	f.questItem("accepted:"+bridleQuest, 1)
	f.bridleMine(d.Seams[0].Site)
	f.setCount(d.Ore, 6)
	f.warp(f.place(d.Swage).point)
	f.bridleReply("pin:2:0")
	if f.bridleStage() != 0 || f.count(d.Ore) != 6 {
		t.Fatal("ore without training")
	}
	for _, r := range f.economy.Recipes {
		if r.bridle != 0 {
			if err := f.checkSmithFits(r); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBridleNovice(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.works.bridle
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	f.schoolAction("learn:" + d.Trade)
	if f.tradeXP(d.Trade) != 0 || len(f.bridleBook(nil)) != 0 {
		t.Fatal("early access")
	}
	f.questItem("done:"+worksEnd, 1)
	f.questItem("accepted:"+bridleQuest, 1)
	f.setCount(d.Ore, 0)
	for _, s := range d.Seams {
		f.bridleMine(s.Site)
		f.bridleMine(s.Site)
	}
	if f.count(d.Ore) != 4 || f.bridleStage() != 2 {
		t.Fatal("repeated rail")
	}
	f.warp(f.place(d.Swage).point)
	f.setCount(d.Ore, 0)
	f.bridleReply("pin:2:0")
	if f.bridleStage() != 2 || f.bridleFit() != nil {
		t.Fatal("dry work")
	}
	f.setCount(d.Ore, 3)
	f.bridleReply("pin:2:0")
	f.bridleReply("pin:3:1")
	f.bridleReply("pin:4:0")
	if f.tradeLevel(d.Trade) < 2 || f.count(d.Ore) != 0 || f.bridleStage() != 5 {
		t.Fatal("novice stuck", f.tradeLevel(d.Trade), f.bridleStage())
	}
}
func TestEarnedBridle(t *testing.T) {
	root := os.Getenv("KITHLANDS_BRIDLE")
	if root == "" {
		t.Skip("needs solo.json and trio.json before Ren")
	}
	for k, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, name+".json"), "pin-"+name)
			c := p.campaign
			p.previous = c.f.Elapsed
			pilotSaltWorks(p, false, 4)
			p.sharesRecovery()
			d := c.f.secondToll.works.bridle
			q := d.Quest
			if c.f.hasProfession(d.Trade) || practiceRank(c.f.tradeXP(d.Trade)) != 1 || len(c.f.bridleBook(nil)) != 0 {
				c.fail("expected untrained")
			}
			start, battle, kills := c.f.Elapsed, c.combat, c.kills
			c.turn("trade:learn:" + d.Trade)
			c.acceptQuest(q.ID)
			save("start")
			for _, s := range d.Seams {
				p.saltDirection(q.ID, s.Site, true, false)
				c.visit(s.Site)
				if c.f.Marks["pin:"+s.Site] != 1 {
					c.fail("failed to mine " + s.Site)
				}
			}
			if c.f.count(d.Stone) == 0 {
				c.visit(d.Vein)
			}
			p.saltDirection(q.ID, d.Swage, true, false)
			c.visit(d.Swage)
			save("choice")
			ore := c.f.count(d.Ore)
			action := fmt.Sprintf(":pin:2:%d", k)
			index := slices.IndexFunc(c.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, action) })
			if index < 0 {
				c.fail("repair missing")
			}
			stale := c.v.Council.Replies[index].ID
			replyPier(c, d.Swage, action)
			if c.f.bridleStage() != 3 || c.f.count(d.Ore) != ore-1 {
				c.fail("smith did not draw pin")
			}
			c.turn("reply:" + stale)
			if c.f.bridleStage() != 3 || c.f.count(d.Ore) != ore-1 {
				c.fail("repeated payment")
			}
			trialCheckpoint(p, fieldShared)
			v := d.Repairs[k]
			for n, h := range v.Heats {
				pierChoice(c, d.Swage, fmt.Sprintf(":pin:%d:%d", n+3, 1-h.Correct))
				if c.f.bridleStage() != n+3 || c.f.count(d.Ore) != ore-1-n {
					c.fail("failed heat consumed ore")
				}
				replyPier(c, d.Swage, fmt.Sprintf(":pin:%d:%d", n+3, h.Correct))
			}
			if c.f.tradeLevel(d.Trade) < 2 || c.f.count(d.Ore) != ore-3 {
				c.fail("did not learn")
			}
			if c.f.count(d.Stone) == 0 {
				p.saltDirection(q.ID, d.Vein, true, false)
				c.visit(d.Vein)
			}
			if p.saltDirection(q.ID, d.Forge, true, false).Recipe != v.Recipe.ID {
				c.fail("recipe not visible")
			}
			c.visit(d.Forge)
			save("forge")
			j := len(c.f.Equipment)
			c.turn("make:" + d.Repairs[1-k].Recipe.ID)
			if len(c.f.Equipment) != j {
				c.fail("wrong plan")
			}
			idx := slices.IndexFunc(c.f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == v.Recipe.ID })
			r := c.f.economy.Recipes[idx]
			c.f.smithFit(&r)
			floor, ceiling := c.f.craftRange(r)
			base := c.f.gearAtSerial(r.Output, floor, ceiling, c.f.craftedLevel(r), c.f.Serial+1)
			c.turn("make:" + r.ID)
			if len(c.f.Equipment) != j+1 || c.f.bridleStage() != 6 {
				c.fail("no guards")
			}
			g := c.f.Equipment[j]
			if g.Source != q.ID || g.Slot != "wrists" || g.Armor != base.Armor+v.Bonus.Armor || g.Power != base.Power+v.Bonus.Power {
				c.fail(fmt.Sprintf("expected %v %+v, got %v", base, v.Bonus, g))
			}
			p.saltDirection(q.ID, q.NPC, true, true)
			c.visit(q.NPC)
			c.claim(q.ID)
			c.turn("equip:" + g.ID)
			trialCheckpoint(p, fieldShared)
			if !c.f.Equipment[j].Equipped || !c.f.knowsPattern(r) || c.f.Marks[bridleChoice] != k+1 || !c.f.done(q.ID) {
				c.fail("lost bridle")
			}
			save("paid")
			t.Logf("Bridle %s %.1fs combat %.1fs kills %d down %d skill %d %s %s L%d power %d armor %d", name, c.f.Elapsed-start, float64(c.combat-battle)*fieldPulse.Seconds(), c.kills-kills, c.downs, c.f.tradeXP(d.Trade), g.Name, g.Rarity, g.Level, g.Power, g.Armor)
		})
	}
}

func TestBridleRoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_BRIDLE_ROAD")
	if root == "" {
		t.Skip("needs paid saves from TestEarnedBridle")
	}
	for k, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, fieldShared, filepath.Join(root, "pin-"+name+"-paid.json"), "worn-"+name)
			c := p.campaign
			j := slices.IndexFunc(c.f.Equipment, func(g fieldItem) bool { return g.Source == bridleQuest && g.Equipped })
			if j < 0 || !c.f.done(bridleQuest) {
				c.fail("need fitted guards")
			}
			id := c.f.Equipment[j].ID
			start := c.f.Elapsed
			p.previous = start
			p.sharesRecovery()
			pilotSaltSound(p, false, 2, 3)
			pilotMint(p, 2, false)
			p.checkpoint("Bridle at the Mint")
			if !p.f.done("salt_wages") {
				p.fail("missing Mint")
			}
			dir := trialBandDir(t)
			a, _ := reservePilot(t, p.path, dir)
			orchardApproach(a, k, 2-k, false)
			pilotYard(a, dir, false, 2)
			a.checkpoint("Bridle in the yard")
			i := slices.IndexFunc(a.f.Equipment, func(g fieldItem) bool { return g.ID == id && g.Source == bridleQuest })
			if i < 0 || a.v.Level < 16 || a.f.bridleFit() == nil || a.f.Marks[bridleChoice] != k+1 {
				a.fail("guards or knowledge lost")
			}
			t.Logf("Bridle through Yard L%d %.1fs kills %d downs %d worn=%v", a.v.Level, a.f.Elapsed-start, c.kills+a.kills, c.downs+a.downs, a.f.Equipment[i].Equipped)
		})
	}
}
