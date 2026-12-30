package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPortHandTerms(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.sound.Port
	q := d.Quest
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	if len(f.portBook(nil)) != 0 {
		t.Fatal("found Avice before the seven came home")
	}
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 6)
	f.Marks[portBell] = portLoan
	press := d.Steps[6].Site
	gem := f.secondToll.sound.Prize
	f.Gold = d.Fee - 1
	f.give(gem, 1)
	f.warp(f.place(press).point)
	f.portReply(press, "port:pay")
	f.portReply(press, "port:hammer")
	if f.progress(q) != 6 || f.count(gem) != 1 || f.Gold != d.Fee-1 {
		t.Fatal("untrained or underfunded commission")
	}
	f.Marks[portBell] = portMelt
	f.portReply(press, "port:pay")
	f.portReply(press, "port:pay")
	if f.progress(q) != 7 || f.count(gem) != 0 || f.Gold != d.Saving-1 {
		t.Fatal("wrong melted commission")
	}
	gate := d.Steps[0].Site
	f.warp(f.place(gate).point)
	f.give(d.Fish, 1)
	f.questItem("done:"+q.ID, 1)
	f.portReply(gate, "port:fish")
	if f.count(d.Fish) != 1 {
		t.Fatal("crew used a melted bell")
	}
	f.Marks[portBell] = portLoan
	food := f.secondToll.sound.Press.Relief
	before := f.count(food.Food)
	f.portReply(gate, "port:fish")
	f.portReply(gate, "port:fish")
	if f.count(food.Food) != before+food.Portions || f.count(d.Fish) != 0 {
		t.Fatal("extra parcel or missed fish")
	}
}

func TestPortHandFittings(t *testing.T) {
	f := fresh(t)
	q := f.secondToll.sound.Port.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Progress.Size, f.Leader = 1, 0
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			h := f.hero(origin.ID)
			for _, affix := range q.Keepsake.Affixes {
				g := f.keepsakeGear(q, affix)
				if h.ClassID != class || g.Slot != "ring_2" || g.ArmorType != "" || g.Rarity != "epic" || g.Role != h.Role || g.Level != 14 || f.requirement(g) != "" {
					t.Fatal(origin.ID, class, affix, g, f.requirement(g))
				}
				f.Equipment = []fieldItem{g}
				f.commerce("equip:" + g.ID)
				if f.rewardLoadout(h).worn["ring_2"].ID != g.ID {
					t.Fatal("unable to wear", origin.ID, class, g.Name)
				}
			}
			paths++
		}
	}
	t.Logf("Fitted both rings to %d paths", paths)
}

func TestEarnedPortHand(t *testing.T) {
	root := os.Getenv("KITHLANDS_PORT_HAND")
	if root == "" {
		t.Skip("requires earned level 14 crews at Otta")
	}
	for i, mode := range []string{"lend", "melt"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, "1-watch-sound.json"), mode)
			c := p.campaign
			p.continuous = true
			c.collectNearby = true
			if !c.f.done("salt_cove") || c.f.done("salt_press") || c.f.done("salt_tax") || c.v.Level != 14 {
				c.fail("need a crew newly ashore with Otta")
			}
			start, xp := c.f.Elapsed, c.f.Progress.XP
			p.previous = start
			pilotPress(p, []string{"active", "signal"}[i])
			d := &c.f.secondToll.sound.Port
			q := d.Quest
			save("offer")
			c.acceptQuest(q.ID)
			before := c.f.Elapsed
			choose := func(n, k int) { pierChoice(c, d.Steps[n].Site, fmt.Sprintf(":port:%d:%d", n, k)) }
			choose(0, 0)
			p.visit("salt_camp")
			c.visit(d.Steps[1].Site)
			save("cast")
			choose(1, 0)
			p.checkpoint("Salt casts")
			for k, r := range c.f.secondToll.sound.Bearing.Ranges {
				p.saltDirection(q.ID, r.Site, true, false)
				c.visit(r.Site)
				v := c.v.Bearing
				if v == nil || v.Stage != k+1 {
					c.fail("missing sounding alignment")
				}
				if !v.Aligned {
					c.f.portReply(r.Site, fmt.Sprintf("port:%d:0", k+2))
					if c.f.portStage() != k+2 {
						c.fail("recorded a false sounding")
					}
				}
				goal := point{X: r.Near.X, Z: c.f.place(r.Site).Z}
				for range 90 {
					if c.f.anchor().dist(goal) < .1 {
						break
					}
					eliteWalk(c, goal)
				}
				if v = c.v.Bearing; v == nil || !v.Aligned {
					c.fail("line failed to settle")
				}
				save(fmt.Sprintf("bench%d", k))
				choose(k+2, 0)
			}
			turns := c.f.portKnocks()
			choose(4, 1-turns)
			if c.f.portStage() != 4 {
				c.fail("accepted wrong length")
			}
			save("wheel")
			choose(4, turns)
			p.checkpoint("Chain found")
			c.acceptQuest("salt_tax")
			j := c.f.secondToll.sound.Jobs[3]
			pierChoice(c, j.Steps[0].Site, ":0:0")
			c.input(fieldCommand{Formation: "spread"})
			gem := c.f.secondToll.sound.Prize
			stock := c.f.count(gem)
			e := c.f.foe(soundTax)
			if e == nil {
				c.fail("missing Bow Tax")
			}
			c.collectNearby = false
			c.input(fieldCommand{Go: true, point: c.f.place(d.Steps[5].Site).point})
			for tick := 0; tick < 90 && !c.v.Combat && e.dist(c.f.anchor()) > 12; tick++ {
				c.turn("")
			}
			c.turn("engage:" + soundTax)
			for range 500 {
				if !c.f.saltGuardAlive(soundTax) {
					break
				}
				if c.v.Combat {
					c.fight()
				} else {
					c.turn("")
				}
			}
			if c.f.saltGuardAlive(soundTax) || e.LootID == "" {
				c.fail("Bow Tax still guards the bell")
			}
			c.turn("approach-loot:" + e.LootID)
			for k := 0; k < 75 && c.f.lootWalk != nil; k++ {
				c.turn("")
			}
			c.turn("loot:" + e.LootID + ":all")
			if c.f.count(gem) <= stock {
				c.fail("missed crystal")
			}
			c.visit(d.Steps[5].Site)
			save("bell")
			choose(5, i)
			c.visit(q.NPC)
			p.claimSaltFitting(j.Quest)
			p.checkpoint("Pilot pair")
			if i == 1 {
				p.visit("salt_camp")
				c.tick("trade:learn:" + d.Trade)
				c.visit(courtFurnace)
				c.tick("make:oreblade")
				if c.f.tradeLevel(d.Trade) < d.Rank {
					c.fail("missing smith training")
				}
			}
			site := d.Steps[6].Site
			c.visit(site)
			save("forge")
			gold, stock, iron, practice := c.f.Gold, c.f.count(gem), c.f.count(d.Metal), c.f.tradeXP(d.Trade)
			pierChoice(c, site, ":port:"+[]string{"pay", "hammer"}[i])
			if c.f.count(gem) != stock-1 || c.f.count(d.Metal) != iron || c.f.Gold != gold-(1-i)*d.Fee || c.f.tradeXP(d.Trade) != practice+i {
				c.fail("incorrect forge costs")
			}
			c.visit(q.NPC)
			save("claim")
			p.claimSaltFitting(q)
			p.continuous = false
			p.checkpoint("Sounding ring")
			id := c.f.PaidQuests[q.ID].GearID
			n := slices.IndexFunc(c.v.Inventory, func(g fieldItem) bool { return g.ID == id })
			if n < 0 || !c.v.Inventory[n].Equipped || c.v.Inventory[n].Slot != d.Slot || c.f.Marks[portBell] != i+1 || !c.f.done("salt_tax") || c.wipes > 0 {
				c.fail("lost pilot ring or crew after reload")
			}
			if !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool { return g.ID == c.f.PaidQuests["salt_tax"].GearID && g.Equipped }) {
				c.fail("lost Linn’s ring")
			}
			save("ring")
			t.Logf("Port %s %.1fs (%.1fs with press), %dm, %d kills, %d downs, %d wipes, low HP %d%%, +%d XP, %dg at press, %s %d power %d armor %d mana", mode, c.f.Elapsed-before, c.f.Elapsed-start, int(c.walked), c.kills, c.downs, c.wipes, c.low, c.f.Progress.XP-xp, gold-c.f.Gold, c.v.Inventory[n].Name, c.v.Inventory[n].Power, c.v.Inventory[n].Armor, c.v.Inventory[n].Mana)
			if i == 0 {
				p.visit("salt_pike")
				c.visit(d.Steps[0].Site)
				save("galley")
				food := c.f.secondToll.sound.Press.Relief
				stock, fish := c.f.count(food.Food), c.f.count(d.Fish)
				pierChoice(c, d.Steps[0].Site, ":port:fish")
				if c.f.count(d.Fish) != fish-1 || c.f.count(food.Food) != stock+food.Portions {
					c.fail("galley service not available after loan")
				}
				save("served")
			}
		})
	}
}
