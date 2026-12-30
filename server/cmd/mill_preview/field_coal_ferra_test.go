package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func saveFerra(c *campaign, stage string) {
	if dir := os.Getenv("KITHLANDS_FERRA_SAVES"); dir != "" {
		name := filepath.Join(dir, fmt.Sprintf("%d-%s.json", c.f.Progress.Size, stage))
		if _, err := os.Lstat(name); !os.IsNotExist(err) {
			c.t.Fatal(name)
		}
		if err := c.f.save(name); err != nil {
			c.t.Fatal(err)
		}
	}
}

func pilotCatch(p *pilgrimage, dir string) {
	c := p.campaign
	c.visit(cartStart)
	if p.continuous {
		saveFerra(c, "catch")
	}
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	replyPier(c, cartStart, ":divert:2")
	if !c.f.ferraChase() {
		c.fail("missing brake thief at catch")
	}
	for range 20 {
		if e := c.f.foe(cartThief); e != nil && e.Cast != "" {
			break
		}
		c.tick("")
	}
	if p.continuous {
		saveFerra(c, "sweep")
	} else {
		trialCheckpoint(p, dir)
	}
	destination := point{}
	for _, r := range c.v.Quests {
		if r.ID == "coal_roof" && r.Beacon != nil && r.Beacon.ID == choirPrefix+"catch" {
			destination = r.Beacon.point
		}
	}
	if destination != c.f.ferraCatch() {
		c.fail(fmt.Sprintf("missing siding marker at %+v", destination))
	}
	c.input(fieldCommand{Go: true, point: destination})
	for range 120 {
		if !c.f.ferraChase() {
			break
		}
		c.tick("")
	}
	if c.f.Marks[ferraCaught] != 1 || c.f.Marks[cartSignal] != 0 || c.f.Marks[cartShoe] != 0 || c.f.foe(cartThief) != nil || c.f.Progress.XP != xp || c.kills != kills {
		c.fail(fmt.Sprintf("lost thief at %+v: %+v", c.f.anchor(), c.f.foe(cartThief)))
	}
	c.t.Logf("Ferra caught the thief in %.1fs at %+v", c.f.Elapsed-start, c.f.anchor())
}

func TestFerra(t *testing.T) {
	dir := trialBandDir(t)
	for k := range 2 {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			p := choirPilot(t, dir, k == 1)
			c := p.campaign
			f := c.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			j := f.secondToll.coal.Choir.Jobs[4]
			f.questItem("done:"+j.Quest.After, 1)
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.warpInFormation(f.place(j.Steps[0].Site).point)
			c.tick("")
			pierChoice(c, j.Steps[0].Site, fmt.Sprintf(":0:%d", k))
			c.visit(cartStart)
			c.tick("reply:toll:" + cartStart + ":divert:2")
			if f.Marks[cartSignal] != cartChoose || len(f.choirStep(4, 1).Choices) != 2 {
				t.Fatal("unearned rescue")
			}
			f.questItem(coalPicker, 2)
			f.questItem(bottleCrew, k+1)
			pierChoice(c, cartStart, ":divert:2")
			c.input(fieldCommand{Go: true, point: f.place(choirReturn).point})
			for range 160 {
				if f.Marks[cartSignal] != cartDefend {
					break
				}
				c.tick("")
			}
			if f.Marks[cartSignal] != cartChoose || f.Marks[ferraCaught] != 0 || f.foe(cartThief) != nil {
				t.Fatal("failed retreat", f.Marks[cartSignal], f.Marks[ferraCaught], f.foe(cartThief))
			}
			pilotCatch(p, dir)
			trialCheckpoint(p, dir)
			f = c.f
			if f.Marks[ferraCaught] != 1 || f.ferraReady() {
				t.Fatal("catch not retained")
			}
			f.questItem("done:coal_roof", 1)
			f.warpInFormation(f.place(coalHome).point)
			b := f.secondToll.coal.Yard.Bottles.Crews[1-k]
			old := f.count(b.Item)
			f.packBottles()
			f.packBottles()
			if f.count(b.Item) != old+b.Units {
				t.Fatal("wrong shelter bundle")
			}
		})
	}
}

func TestEarnedFerraReturn(t *testing.T) {
	root := os.Getenv("KITHLANDS_FERRA_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_FERRA_REPLAY to the two earned trolley decisions")
	}
	dir := trialBandDir(t)
	for _, size := range []int{1, 3} {
		for _, catch := range []bool{false, true} {
			t.Run(fmt.Sprintf("party%d/catch%t", size, catch), func(t *testing.T) {
				p := trialMintRoad(t, filepath.Join(root, fmt.Sprintf("%d-catch.json", size)), dir, size)
				c := p.campaign
				if !c.f.ferraReady() || c.f.Marks[cartSignal] != cartChoose {
					t.Fatal("expected rescue before the trolley")
				}
				if !catch {
					pierChoice(c, cartStart, ":divert:1")
					if c.f.ferraChase() || c.f.foe(cartThief) == nil || c.f.combatSpec(c.f.foe(cartThief).fieldEnemy).Projectile == "" {
						t.Fatal("ordinary fight lost its sling")
					}
					for range 350 {
						if c.kills > 0 || c.wipes > 0 {
							break
						}
						c.haulTurn()
					}
					if c.kills != 1 || c.f.Marks[cartShoe] != cartRecovered || c.f.Marks[ferraCaught] != 0 || c.f.Marks[cartSignal] != 0 {
						c.fail("lost the ordinary fight")
					}
					return
				}
				pilotCatch(p, dir)
				j := c.f.secondToll.coal.Choir.Jobs[4]
				pilotSlate(p, dir, j.Quest, false)
				pierChoice(c, j.Steps[1].Site, ":1:0")
				c.visit(j.Quest.NPC)
				c.claim(j.Quest.ID)
				if os.Getenv("KITHLANDS_CAGE_PARCEL") != "" {
					pilotCageShipment(p, dir)
					pierChoice(c, choirReturn, ":home")
					if c.f.cageShipment() || !c.f.near(c.f.place(coalHome)) {
						c.fail("lost cage delivery")
					}
					return
				}
				pierChoice(c, choirReturn, ":home")
				trialCheckpoint(p, dir)
				pilotFerraParcel(p, dir)
			})
		}
	}
}

func pilotFerraParcel(p *pilgrimage, dir string) {
	c := p.campaign
	if !c.f.near(c.f.place(coalHome)) || c.f.Marks[ferraCaught] != 1 || c.f.Marks[bottlePaid] != 0 {
		c.fail("missing return parcel")
	}
	beforeFood, beforeOre := c.f.count("barley_supper"), c.f.count("silver")
	saveFerra(c, "parcel")
	pierChoice(c, coalHome, ":parcel")
	trialCheckpoint(p, dir)
	c.tick("reply:toll:" + coalHome + ":parcel")
	food, ore := c.f.count("barley_supper")-beforeFood, c.f.count("silver")-beforeOre
	if food != 2*(3-c.f.Marks[bottleCrew]) || ore != c.f.Marks[bottleCrew] || c.f.Marks[bottlePaid] != 1 {
		c.fail(fmt.Sprintf("wrong parcel %d food %d ore", food, ore))
	}
	c.t.Logf("Ferra parcel at %.1fs XP %d gold %d barley supper %d → %d silver %d → %d", c.f.Elapsed, c.f.Progress.XP, c.f.Gold, beforeFood, c.f.count("barley_supper"), beforeOre, c.f.count("silver"))
}
