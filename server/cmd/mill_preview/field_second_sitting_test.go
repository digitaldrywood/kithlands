package main

import (
	"fmt"
	"os"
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
			mintGuide(p, q.ID, d.Galley, true)
			trialCheckpoint(p, dir)
			buy := func(id string) {
				was := c.f.count(id)
				pierChoice(c, d.Galley, fmt.Sprintf(":sitting:buy:%s:%d", id, c.f.Gold))
				if c.f.count(id) != was+1 {
					c.fail("missing purchase " + id)
				}
			}
			if a, b, cost := c.f.sittingBasket(d); a+b > 1 {
				prev := c.f.Gold
				pierChoice(c, d.Galley, fmt.Sprintf(":sitting:kit:%d:%d:%d", a, b, prev))
				if c.f.Gold != prev-cost {
					c.fail("basket")
				}
			}
			c.visit(d.Stove)
			for range 20 {
				old := c.f.secondarySkill(d.Trade)
				if old >= 50 {
					break
				}
				item, recipe := "apple", "ration"
				if old >= 25 {
					item, recipe = "brook", "brook_skewer"
				}
				if c.f.count(item) < 1 {
					buy(item)
					c.visit(d.Stove)
				}
				c.turn("make:" + recipe)
				if c.f.secondarySkill(d.Trade) <= old {
					c.fail("no practice " + recipe)
				}
			}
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
