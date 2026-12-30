package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSaltStill(t *testing.T) {
	f := fresh(t)
	d := f.secondToll.works.still
	f.openSchool()
	f.schoolAction("learn:" + d.Trade)
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.warp(f.place(d.Glass).point)
	f.questItem("done:"+d.Quest.After, 1)
	if len(f.stillBook(nil)) != 1 {
		t.Fatal("no assignment")
	}
	f.questItem("accepted:"+glassQuest, 1)
	f.stillReply(d.Glass, "glass:choose:"+d.Moulds[0].Recipe.ID)
	for _, s := range d.Samples {
		f.stillSample(s.Site)
		f.stillSample(s.Site)
	}
	f.stillReply(d.Glass, "glass:test:0")
	if f.progress(d.Quest) != 3 || f.mould() != nil {
		t.Fatal("unearned glass")
	}
	f.stillReply(d.Glass, "glass:test:1")
	f.stillReply(d.Glass, "glass:choose:"+d.Moulds[0].Recipe.ID)
	if f.progress(d.Quest) != 4 || f.mould() != nil {
		t.Fatal("untrained mould")
	}
	f.gainTrade(d.Trade, 5)
	f.stillReply(d.Glass, "glass:choose:"+d.Moulds[0].Recipe.ID)
	f.stillReply(d.Glass, "glass:choose:"+d.Moulds[1].Recipe.ID)
	if f.progress(d.Quest) != 5 || f.Marks[glassChoice] != 1 {
		t.Fatal("mould changed")
	}
}

func TestEarnedSaltStill(t *testing.T) {
	root := os.Getenv("KITHLANDS_STILL")
	if root == "" {
		t.Skip("needs solo.json and trio.json before Ren")
	}
	for k, name := range []string{"solo", "trio", "trio"} {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, name+".json"), fmt.Sprintf("glass%d", k))
			c := p.campaign
			d := c.f.secondToll.works.still
			q := d.Quest
			if c.f.done(q.After) || !c.f.done("salt_oar") || c.f.hasProfession(d.Trade) {
				t.Fatal("expected first visit without Alchemy")
			}
			pilotSaltWorks(p, false, 1)
			p.sharesRecovery()
			start, kills, combat, gold := c.f.Elapsed, c.kills, c.combat, c.f.Gold
			c.turn("trade:learn:" + d.Trade)
			if !c.f.hasProfession(d.Trade) {
				c.fail("no alchemy")
			}
			c.acceptQuest(q.ID)
			save("start")
			for _, s := range d.Samples {
				p.saltDirection(q.ID, s.Site, true, false)
				c.visit(s.Site)
				if c.f.Marks["still:"+s.Site] != 1 {
					c.fail("missing " + s.Site)
				}
			}
			if c.f.count(d.Resin) == 0 {
				c.fail("missing dewheart")
			}
			trialCheckpoint(p, fieldShared)
			p.saltDirection(q.ID, d.Glass, true, false)
			c.visit(d.Glass)
			save("test")
			replyPier(c, d.Glass, ":glass:test:0")
			if c.f.progress(q) != 3 {
				c.fail("wrong diagnosis")
			}
			pierChoice(c, d.Glass, fmt.Sprintf(":glass:test:%d", d.Correct))
			p.saltDirection(q.ID, d.Bench, true, false)
			c.visit(d.Bench)
			save("practice")
			for range 3 {
				if c.f.tradeLevel(d.Trade) >= d.Rank {
					break
				}
				before := c.f.tradeXP(d.Trade)
				c.turn("make:" + d.Practice)
				if c.f.tradeXP(d.Trade) <= before {
					c.fail("no practice")
				}
			}
			r := d.Moulds[k].Recipe
			p.saltDirection(q.ID, d.Glass, true, false)
			c.visit(d.Glass)
			save("choose")
			replyPier(c, d.Glass, ":glass:choose:"+r.ID)
			trialCheckpoint(p, fieldShared)
			p.saltDirection(q.ID, d.Bench, true, false)
			c.visit(d.Bench)
			save("bench")
			count := len(c.f.Equipment)
			c.turn("make:" + d.Moulds[(k+1)%len(d.Moulds)].Recipe.ID)
			if len(c.f.Equipment) != count {
				c.fail("used different mould")
			}
			c.turn("make:" + r.ID)
			if len(c.f.Equipment) != count+1 || c.f.progress(q) != q.Goal {
				c.fail("missing charm")
			}
			gear := c.f.Equipment[count]
			p.saltDirection(q.ID, q.NPC, true, true)
			c.visit(q.NPC)
			c.claim(q.ID)
			trialCheckpoint(p, fieldShared)
			save("paid")
			if c.f.Marks[glassChoice] != k+1 || !c.f.done(q.ID) {
				c.fail("lost mould")
			}
			t.Logf("Still %s %.1fs gold %+d kills %d combat %.1fs low %d downs %d Alchemy %d gear %s level %d armor %d power %d", name, c.f.Elapsed-start, c.f.Gold-gold, c.kills-kills, float64(c.combat-combat)*fieldPulse.Seconds(), c.low, c.downs, c.f.tradeXP(d.Trade), gear.Name, gear.Level, gear.Armor, gear.Power)
			wearer := c.f.wearer(gear)
			if c.f.heroLevel(wearer) < gear.Minimum {
				c.turn("equip:" + gear.ID)
				if c.f.Equipment[count].Equipped {
					c.fail("ignored minimum level")
				}
				for limit := 2; limit <= 4 && c.f.heroLevel(wearer) < gear.Minimum; limit++ {
					pilotSaltWorks(p, false, limit)
				}
				trialCheckpoint(p, fieldShared)
				save("wear")
			}
			compareStill(t, p, gear)
		})
	}
}

func compareStill(t *testing.T, p *pilgrimage, g fieldItem) {
	game := testGame(t)
	game.chooseFounder = true
	for _, wear := range []bool{false, true} {
		f, err := game.newField(fieldShared, p.path)
		if err != nil {
			t.Fatal(err)
		}
		c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, pressure: &partyPressure{}}
		if wear {
			c.turn("equip:" + g.ID)
		} else {
			c.turn("")
		}
		j := slices.IndexFunc(f.Equipment, func(item fieldItem) bool { return item.ID == g.ID })
		if j < 0 || f.Equipment[j].Equipped != wear || wear && f.Equipment[j].OwnerID != f.wearer(g) {
			c.fail("wrong loadout")
		}
		start := f.Elapsed
		c.visit("salt_camp")
		c.visit("toll_pier_works_shutter")
		if c.kills == 0 || c.wipes != 0 || f.Equipment[j].Equipped != wear {
			c.fail("charm field trial")
		}
		t.Logf("Compare %s worn=%v by %s %.1fs kills %d combat %.1f damage %d low %d downs %d", g.Name, wear, f.Equipment[j].OwnerID, f.Elapsed-start, c.kills, float64(c.combat)*fieldPulse.Seconds(), c.pressure.damage, c.low, c.downs)
	}
}
