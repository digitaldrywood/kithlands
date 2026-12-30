package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestSecondSitting(t *testing.T) {
	live := fresh(t)
	if live.secondToll.shoals.sitting != nil || live.place("shoal_ferry_pool").ID != "" || len(live.economy.Provisions) != 3 {
		t.Fatal("trial kitchen in live play")
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := f.secondToll.shoals.sitting
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+d.Quest.After, 1)
	f.questItem("accepted:"+sittingQuest, 1)
	f.warp(f.place(d.Galley).point)
	f.sittingReply(d.Galley, "sitting:pan:0")
	f.sittingReply(d.Galley, "sitting:serve:1")
	f.landSittingFish(d.Source)
	if !f.sittingStep(0) || f.Marks[sittingPan] != 0 {
		t.Fatal("skipped catch")
	}
	f.landSittingFish(d.Pool)
	f.landSittingFish(d.Pool)
	if !f.sittingStep(1) {
		t.Fatal("duplicate catch")
	}
	id := d.Stores[0]
	price, before := f.economy.Vendor[id], f.count(id)
	f.Gold = price - 1
	buy := func(g int) { f.sittingReply(d.Galley, fmt.Sprintf("sitting:buy:%s:%d", id, g)) }
	buy(price - 1)
	if f.Gold != price-1 || f.count(id) != before {
		t.Fatal("unpaid purchase")
	}
	f.Gold = price
	buy(price)
	buy(price)
	if f.Gold != 0 || f.count(id) != before+1 {
		t.Fatal("duplicate purchase")
	}
	f.saveTraining(d.Trade, tradeTraining{Skill: 6, Cap: 75})
	f.warp(f.place(d.Crate).point)
	f.setCount(id, 0)
	f.sittingReply(d.Crate, "sitting:sort:1")
	f.setCount(id, 2)
	f.sittingReply(d.Crate, "sitting:sort:1")
	if f.Marks[sittingCrate] != 1 || f.count(id) != 2 {
		t.Fatal("repeated crate")
	}
	f.setCount(id, 6)
	f.setCount("pike", 1)
	if f.ingredientClaims().needed("pike") != 1 || f.ingredientClaims().needed(id) != 1 {
		t.Fatal("missing supplies")
	}
	f.warp(f.place(d.Stove).point)
	for _, r := range f.economy.Recipes {
		if r.ID != d.Bait {
			continue
		}
		lot := f.recipeLot(r, d.Stove)
		if lot == nil || lot.quantity != 5 || !strings.Contains(lot.Detail, "Cooking 6 → 29") {
			t.Fatalf("projected lot %+v", lot)
		}
		f.saveTraining(d.Trade, tradeTraining{Skill: 73, Cap: 75})
		f.tradeLot(strings.TrimPrefix(lot.Command, "lot:"), f.place(d.Stove), "")
		capped := f.recipeLot(r, d.Stove)
		if f.count(id) != 6 || capped == nil || !strings.Contains(capped.Detail, "Cooking 73 → 73") {
			t.Fatal("stale lot or gray practice")
		}
	}
	f.saveTraining(d.Trade, tradeTraining{Skill: 25, Cap: 75})
	f.setCount(d.Stores[1], 1)
	f.warp(f.place(d.Galley).point)
	f.setCount(d.Bait, 2)
	f.landSittingSchool(d.Bank, false)
	if f.Marks[sittingNet] != 0 {
		t.Fatal("unearned catch")
	}
	f.sittingReply(d.Galley, sittingBait)
	f.sittingReply(d.Galley, sittingBait)
	if f.count(d.Bait) != 1 {
		t.Fatal("duplicate bait")
	}
	f.landSittingSchool(d.Bank, false)
	if f.count(d.Stores[1]) != 5 {
		t.Fatal("missing bait reward")
	}
	f.setCount(d.Stores[1], 0)
	f.landSittingSchool(d.Bank, true)
	if f.count(d.Stores[1]) != 0 {
		t.Fatal("duplicate crew catch")
	}
	f.saveTraining(d.Trade, tradeTraining{Skill: 50, Cap: 75})
	if site, _ := f.sittingPrep(d); site != d.Stove {
		t.Fatal("skilled cook sent to train")
	}
	f.Marks[sittingPan] = 3
	if f.sittingCrew() != nil {
		t.Fatal("bad pan")
	}
	for _, o := range d.Endings {
		if f.knowsPattern(f.economy.Provisions[o.Recipe.ID]) || !f.sowDormant(o.Guard) {
			t.Fatal("premature recipe or encounter")
		}
	}
}

func TestEarnedSecondSitting(t *testing.T) {
	source := os.Getenv("KITHLANDS_SITTING")
	if source == "" {
		t.Skip("requires an earned party at Drydock with Orr defeated")
	}
	dir := trialBandDir(t)
	for k := range 2 {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, source, fmt.Sprintf("sitting%d", k))
			c := p.campaign
			d := c.f.secondToll.shoals.sitting
			q := d.Quest
			o := d.Endings[k]
			if c.v.Level != 20 || c.f.shoalIsland(c.f.anchor()) != 4 || !c.f.done(q.After) || !c.f.done(d.Finish) || c.f.done(q.ID) {
				t.Fatal("wrong source")
			}
			start, gold, skill := c.f.Elapsed, c.f.Gold, c.f.secondarySkill(d.Trade)
			c.acceptQuest(q.ID)
			c.visit("shoal_bunk")
			p.learnSecondary(d.Trade)
			p.learnSecondary("Fishing")
			mintGuide(p, q.ID, d.Pool, true)
			save("accepted")
			land := func() {
				before := c.f.count("pike")
				c.visit(d.Pool)
				for range 10 {
					cmd := troutPull(c.v, d.Pool)
					if cmd == "" {
						break
					}
					c.turn(cmd)
				}
				if c.f.count("pike") <= before {
					c.fail("no silver pike")
				}
			}
			land()
			trialCheckpoint(p, dir)
			buy := func(id string) {
				was := c.f.count(id)
				pierChoice(c, d.Galley, fmt.Sprintf(":sitting:buy:%s:%d", id, c.f.Gold))
				if c.f.count(id) != was+1 {
					c.fail("missing purchase " + id)
				}
			}
			training := c.f.Elapsed
			beforeGold := c.f.Gold
			cook := func(id string) {
				mintGuide(p, q.ID, d.Stove, true)
				c.visit(d.Stove)
				old := c.f.secondarySkill(d.Trade)
				command, detail := "make:"+id, ""
				for _, r := range c.v.Recipes {
					if r.ID == id && r.Lot != nil {
						command, detail = r.Lot.Command, r.Lot.Detail
					}
				}
				c.turn(command)
				now := c.f.secondarySkill(d.Trade)
				if now <= old || detail != "" && !strings.Contains(detail, fmt.Sprintf("%s %d → %d", d.Trade, old, now)) {
					t.Fatalf("bad projection %s %d to %d: %s", id, old, now, detail)
				}
				t.Logf("Cooking order %s %d→%d at %.1fs", id, old, now, c.f.Elapsed-training)
			}
			if c.f.secondarySkill(d.Trade) < 25 {
				if a, _ := c.f.sittingNeeds(d); a > 0 {
					mintGuide(p, q.ID, d.Crate, true)
					c.visit(d.Crate)
					save("fruit")
					replyPier(c, d.Crate, ":sitting:sort:0")
					if c.f.Marks[sittingCrate] != 0 {
						c.fail("wet crate")
					}
					pierChoice(c, d.Crate, ":sitting:sort:1")
					trialCheckpoint(p, dir)
				}
				cook("ration")
				if c.f.count(d.Stores[0]) < 1 {
					c.fail("did not reserve an apple")
				}
			}
			if _, fish := c.f.sittingNeeds(d); fish > 0 {
				if k == 0 && c.f.canBaitNet(d) {
					mintGuide(p, q.ID, d.Galley, true)
					old := c.f.count(d.Bait)
					pierChoice(c, d.Galley, ":sitting:bait")
					if c.f.count(d.Bait) != old-1 || c.f.canBaitNet(d) {
						c.fail("bad bait")
					}
					trialCheckpoint(p, dir)
					mintGuide(p, q.ID, d.Bank, true)
				}
				c.visit(d.Bank)
				save("bank")
				for range 10 {
					cmd := troutPull(c.v, d.Bank)
					if cmd == "" {
						break
					}
					c.turn(cmd)
				}
				if c.f.Marks[sittingNet] != 1 {
					c.fail("no crew net")
				}
				trialCheckpoint(p, dir)
			}
			if c.f.secondarySkill(d.Trade) < 50 {
				cook("brook_skewer")
			}
			if c.f.secondarySkill(d.Trade) < 50 || c.f.Gold != beforeGold || c.f.count("pike") < 1 {
				c.fail("missing training or fish")
			}
			t.Logf("Practice: %d→%d · %.1fs · %dg · bait=%d", skill, c.f.secondarySkill(d.Trade), c.f.Elapsed-training, beforeGold-c.f.Gold, c.f.Marks[sittingBait])
			if c.f.count("apple") < 1 {
				buy("apple")
			}
			c.visit(d.Stove)
			save("feast")
			apple, pike := c.f.count("apple"), c.f.count("pike")
			c.turn("make:" + d.Recipe)
			if !c.f.sittingStep(2) || c.f.count("apple") != apple-1 || c.f.count("pike") != pike-1 {
				c.fail("no feast")
			}
			pierChoice(c, d.Galley, ":sitting:serve:0")
			if !c.f.sittingStep(2) {
				c.fail("wrong bonus")
			}
			trialCheckpoint(p, dir)
			pierChoice(c, d.Galley, fmt.Sprintf(":sitting:serve:%d", d.Correct))
			save("offer")
			pierChoice(c, d.Galley, fmt.Sprintf(":sitting:pan:%d", k))
			if c.f.Marks[sittingPan] != k+1 {
				c.fail("no branch")
			}
			trialCheckpoint(p, dir)
			mintGuide(p, q.ID, lightReturn, false)
			pierChoice(c, lightReturn, ":cross")
			mintGuide(p, q.ID, "salt_out", false)
			c.visit("salt_out")
			mintGuide(p, q.ID, coalTram, false)
			pierChoice(c, coalTram, ":out")
			mintGuide(p, q.ID, choirHoist, false)
			pierChoice(c, choirHoist, ":sink")
			mintGuide(p, q.ID, o.Site, true)
			c.visit(o.Site)
			save("charge")
			replyPier(c, o.Site, ":sitting:open")
			if !c.f.sittingGuard(o.Guard) {
				c.fail("missing guard")
			}
			save("fight")
			trialCheckpoint(p, dir)
			for range 350 {
				if c.f.Marks[sittingClear] == 1 {
					break
				}
				if c.v.Combat {
					c.fight()
				} else {
					c.tick("")
				}
			}
			if c.f.Marks[sittingClear] != 1 || c.wipes != 0 {
				c.fail("lost the pan")
			}
			pierChoice(c, o.Site, ":sitting:take")
			mintGuide(p, q.ID, d.Drum, true)
			pierChoice(c, d.Drum, fmt.Sprintf(":sitting:seal:%d", 1-k))
			if !c.f.sittingStep(5) {
				c.fail("wrong lid")
			}
			trialCheckpoint(p, dir)
			pierChoice(c, d.Drum, fmt.Sprintf(":sitting:seal:%d", k))
			mintGuide(p, q.ID, choirReturn, false)
			pierChoice(c, choirReturn, ":home")
			mintGuide(p, q.ID, coalHome, false)
			pierChoice(c, coalHome, ":back")
			mintGuide(p, q.ID, "salt_back", false)
			c.visit("salt_back")
			mintGuide(p, q.ID, lightFerry, false)
			pierChoice(c, lightFerry, ":cross")
			mintGuide(p, q.ID, q.NPC, true)
			c.visit(q.NPC)
			save("ready")
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			save("paid")
			r := c.f.economy.Provisions[o.Recipe.ID]
			other := c.f.economy.Provisions[d.Endings[1-k].Recipe.ID]
			if !c.f.knowsPattern(r) || c.f.knowsPattern(other) {
				c.fail("wrong pattern")
			}
			if c.f.count("pike") == 0 {
				land()
			}
			for _, item := range d.Stores {
				if c.f.count(item) < r.Needs[item] {
					buy(item)
				}
			}
			c.visit(d.Stove)
			if c.f.PackedMeal != "" {
				c.turn("serve:" + c.f.PackedMeal)
			}
			before := c.f.count("pike")
			c.turn("make:" + other.ID)
			if c.f.PackedMeal != "" || c.f.count("pike") != before {
				c.fail("wrong recipe consumed")
			}
			c.turn("make:" + r.ID)
			if c.f.PackedMeal != r.ID || c.f.count("pike") != before-1 {
				c.fail("no packed meal")
			}
			trialCheckpoint(p, dir)
			save("packed")
			c.turn("serve:" + r.ID)
			if c.f.PackedMeal != "" || c.f.Buffs[r.Output] <= c.f.Elapsed {
				c.fail("not served")
			}
			t.Logf("Sitting %s %.1fs combat=%.1f spent=%dg skill=%d→%d low=%d downs=%d wipes=%d", r.Name, c.f.Elapsed-start, float64(c.combat)*fieldPulse.Seconds(), gold-c.f.Gold, skill, c.f.secondarySkill(d.Trade), c.low, c.downs, c.wipes)
		})
	}
}
