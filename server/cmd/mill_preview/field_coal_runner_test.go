package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKitchenRunner(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"pack", "hire"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:coal_water", 1)
			f.questItem(coalWater, 1)
			f.warpInFormation(f.place(coalStall).point)
			if f.kitchenOpen() {
				t.Fatal("early hire")
			}
			p := newReliefPilot(t, f, dir)
			trialCheckpoint(p, dir)
			f = p.f
			d := &f.secondToll.coal.Spill.Runner
			f.setCount(d.Item, 4)
			f.Gold = d.Price - 1
			f.kitchenReply(coalStall, "hire")
			if f.Marks[kitchenRoute] != 0 {
				t.Fatal("spent unearned gold")
			}
			f.Gold = d.Price
			f.PackedMeal = d.Menu[0]
			f.serveMeal(f.PackedMeal)
			f.kitchenReply(coalStall, mode)
			if f.Marks[kitchenRoute] != 0 || f.Gold != d.Price || f.count(d.Item) != 4 || !strings.Contains(f.pierCard(f.place(coalStall)).Clue, f.economy.Provisions[d.Menu[0]].Name) {
				t.Fatal("charged before meal ended")
			}
			f.Elapsed += 300
			use(t, f, coalStall)
			f.reply("reply:toll:" + coalStall + ":basket:" + mode)
			f.kitchenReply(coalStall, mode)
			stock, gold := 4, 0
			if mode == "pack" {
				stock -= len(d.Stops)
				gold = d.Price - d.Packed
			}
			if f.count(d.Item) != stock || f.Gold != gold || f.Marks[kitchenRoute] != 1 {
				t.Fatal("bad hire", f.Progress.Message, f.count(d.Item), f.Gold)
			}
			trialCheckpoint(p, dir)
			for i, s := range d.Stops {
				f = p.f
				f.warpInFormation(f.place(s.Site).point)
				if i > 0 {
					prior := f.Marks[kitchenRoute]
					f.kitchenReply(s.Site, d.Menu[1])
					if prior != f.Marks[kitchenRoute] {
						t.Fatal("overwrote last delivery")
					}
					f.Elapsed += float64(d.Seconds + 1)
				}
				id := d.Menu[i%2]
				r := f.economy.Provisions[id]
				b := f.economy.Effects[r.Output]
				power, armor, _ := f.bonus(0)
				use(t, f, s.Site)
				f.reply("reply:toll:" + s.Site + ":basket:" + id)
				pwr, arm, _ := f.bonus(0)
				if pwr-power != b.Power || arm-armor != b.Armor || f.Buffs[r.Output]-f.Elapsed != float64(d.Seconds) {
					t.Fatal("bad delivery", s.Site, f.Progress.Message, f.Buffs)
				}
				trialCheckpoint(p, dir)
				if p.f.kitchenWait() == "" {
					t.Fatal("lost meal")
				}
			}
			f = p.f
			f.Elapsed += float64(d.Seconds + 1)
			f.kitchenReply(d.Stops[2].Site, d.Menu[1])
			if f.Marks[kitchenRoute] != 15 || f.kitchenWait() != "" || f.Gold != gold || f.count(d.Item) != stock {
				t.Fatal("repeat delivery")
			}
		})
	}
}

func pilotKitchenProof(c *campaign, key string) {
	if dir := os.Getenv("KITHLANDS_KITCHEN_PROOF"); dir != "" {
		file := filepath.Join(dir, filepath.Base(c.t.Name())+"-"+key+".json")
		if _, err := os.Lstat(file); !os.IsNotExist(err) {
			c.t.Fatal(file)
		}
		if err := c.f.save(file); err != nil {
			c.t.Fatal(err)
		}
	}
}

func pilotKitchenHire(c *campaign) {
	mode := os.Getenv("KITHLANDS_KITCHEN")
	if c.roles == nil || c.roles.matched == nil || mode == "" {
		return
	}
	d := &c.f.secondToll.coal.Spill.Runner
	c.visit(coalStall)
	pilotKitchenProof(c, "hire")
	gold, food := c.f.Gold, c.f.count(d.Item)
	replyPier(c, coalStall, ":basket:"+mode)
	if c.f.Marks[kitchenRoute] != 1 {
		c.fail("hire")
	}
	c.t.Logf("Cerys hire %dg and %d rations", gold-c.f.Gold, food-c.f.count(d.Item))
}

func pilotKitchenStop(c *campaign, site string) {
	d := &c.f.secondToll.coal.Spill.Runner
	i := d.stop(site)
	if i < 0 || c.f.Marks[kitchenRoute]&(2<<i) != 0 {
		return
	}
	pilotKitchenProof(c, fmt.Sprint(i))
	id := d.Menu[i%2]
	c.turn("reply:toll:" + site + ":basket:" + id)
	if c.f.Marks[kitchenRoute]&(2<<i) == 0 || c.f.kitchenWait() == "" {
		c.fail("lost delivery " + site)
	}
	c.t.Logf("Cerys at %s %.1fs %s", site, c.f.Elapsed, c.f.kitchenWait())
}
