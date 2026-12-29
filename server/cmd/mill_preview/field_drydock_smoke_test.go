package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestEarnedSmokehouse(t *testing.T) {
	src := os.Getenv("KITHLANDS_SMOKE")
	if src == "" {
		t.Skip("requires an earned pike-paid.json from TestDrydockFishing with a trio")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"power", "armor", "plain"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, "smoker-"+mode)
			c := p.campaign
			d := c.f.secondToll.shoals.Lightship.fishing
			s := d.Smoking
			if !c.f.done(d.Quest.ID) {
				p.claim(d.Quest.ID)
			}
			stock := c.f.count(s.Item)
			if stock < 1 || c.f.Progress.Size != 3 {
				t.Fatal("requires a catch and three heroes")
			}
			change := func(i int) {
				c.input(fieldCommand{Leader: &i})
				if c.f.Leader != i {
					c.fail("cannot switch leader")
				}
			}
			change(2)
			c.visit(d.Line)
			if c.v.Council == nil || c.v.Council.Clue != s.Learn {
				c.fail("no Cooking direction")
			}
			save("learn")
			c.visit("shoal_bunk")
			c.tick("trade:train:" + s.Trade + ":75:" + c.f.Lineup[2])
			if c.f.secondarySkill(s.Trade) != 1 {
				c.fail("missing apprenticeship")
			}
			c.visit(d.Line)
			save("rack")
			rack := int(c.f.Seed & 1)
			pierChoice(c, d.Line, fmt.Sprintf(":rack:%d", 1-rack))
			if c.f.count(s.Item) != stock || c.f.Marks[smokeRack] != 0 || c.v.Council == nil || c.v.Council.Clue != s.Retry[rack] {
				c.fail("bad retry")
			}
			save("retry")
			pierChoice(c, d.Line, fmt.Sprintf(":rack:%d", rack))
			save("choice")
			trialCheckpoint(p, dir)
			index := 0
			if mode == "armor" {
				index = 1
			}
			id := s.Meals[index]
			other := s.Meals[1-index]
			r := c.f.economy.Provisions[id]
			pierChoice(c, d.Line, ":order:"+other)
			pierChoice(c, d.Line, ":order:"+id)
			c.visit(d.Smokehouse)
			save("pack")
			if c.v.Council == nil || len(c.v.Council.Replies) != 4 || !strings.Contains(c.v.Council.Clue, r.Name) {
				c.fail("no supply counter or meal")
			}
			claim := "reply:toll:" + d.Smokehouse + ":smoke:"
			c.tick(claim + other)
			if c.f.count(s.Item) != stock {
				c.fail("stale choice")
			}
			c.tick(claim + id)
			c.tick(claim + id)
			trialCheckpoint(p, dir)
			if c.f.secondarySkill(s.Trade) != 6 || c.f.count(s.Item) != stock-1 || c.f.PackedMeal != id || c.f.Buffs[r.Output] > c.f.Elapsed {
				c.fail("incorrect payment")
			}
			change(0)
			save("packed")
			var before [3]gearStats
			for i := range 3 {
				before[i].Power, before[i].Armor, before[i].Mana = c.f.bonus(i)
			}
			if mode != "plain" {
				c.tick("serve:" + id)
				save("served")
				e := c.f.economy.Effects[r.Output]
				if c.f.PackedMeal != "" || c.f.Buffs[r.Output] <= c.f.Elapsed {
					c.fail("not served")
				}
				for i, prior := range before {
					power, armor, mana := c.f.bonus(i)
					if power-prior.Power != e.Power || armor-prior.Armor != e.Armor || mana-prior.Mana != e.Mana {
						c.fail("wrong bonus")
					}
				}
			}
			p.prepared = true
			p.continuous = true
			start, combat := c.f.Elapsed, c.combat
			pilotLightship(p, dir, 1)
			p.continuous = false
			trialCheckpoint(p, dir)
			if c.wipes > 0 || c.v.Level != 20 || c.f.count(s.Item) != stock-1 || c.f.Marks[smokeServed] != 1 || (c.f.PackedMeal == id) != (mode == "plain") {
				c.fail("lost service")
			}
			t.Logf("SMOKE %s to level 20 %.1fs, combat %.1fs, %d kills, min HP %d%%, downs %d", mode, c.f.Elapsed-start, float64(c.combat-combat)/10, c.kills, c.low, c.downs)
		})
	}
}

func TestSmokehouseGuards(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := f.secondToll.shoals.Lightship.fishing
	s := d.Smoking
	item := s.Meals[0]
	f.openSchool()
	f.warpInFormation(f.place(d.Line).point)
	f.questItem("done:"+d.Quest.After, 1)
	f.give(s.Item, 2)
	rack := fmt.Sprintf("rack:%d", f.Seed&1)
	f.drydockReply(d.Line, rack)
	if f.pierCard(f.place(d.Line)) != nil || f.Marks[smokeRack] != 0 {
		t.Fatal("bypassed fishing")
	}
	f.questItem("done:"+d.Quest.ID, 1)
	f.drydockReply(d.Line, rack)
	if f.Marks[smokeRack] != 0 {
		t.Fatal("untrained cook took a job")
	}
	f.saveTraining(s.Trade, tradeTraining{Skill: 75, Cap: 75})
	f.drydockReply(d.Line, "order:"+item)
	if f.Marks[smokeOrder] != 0 {
		t.Fatal("skipped tide check")
	}
	f.drydockReply(d.Line, rack)
	f.drydockReply(d.Line, "order:"+item)
	f.warpInFormation(f.place(d.Smokehouse).point)
	trade := func() { f.drydockReply(d.Smokehouse, "smoke:"+item) }
	f.PackedMeal = s.Meals[1]
	trade()
	if f.PackedMeal != s.Meals[1] || f.count(s.Item) != 2 {
		t.Fatal("overwrote packed meal")
	}
	f.serveMeal(s.Meals[1])
	f.take(s.Item, 2)
	trade()
	if f.PackedMeal != "" || f.Marks[smokeServed] != 0 {
		t.Fatal("no fish")
	}
	f.give(s.Item, 2)
	trade()
	if f.PackedMeal != item || f.count(s.Item) != 1 || f.secondarySkill(s.Trade) != 75 {
		t.Fatal("trade or skill cap")
	}
	f.serveMeal(item)
	trade()
	if f.PackedMeal != "" || f.count(s.Item) != 1 || f.pierCard(f.place(d.Line)) != nil {
		t.Fatal("gave a second meal")
	}
	card := f.pierCard(f.place(d.Smokehouse))
	if card == nil || card.Clue != d.Provisions || len(card.Replies) != 3 {
		t.Fatal("lost normal stock")
	}
}
