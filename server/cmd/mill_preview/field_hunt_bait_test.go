package main

import (
	"path/filepath"
	"testing"
	"time"
)

func pilotBait(c *campaign, site, id string, b huntBait, mode string) {
	c.t.Helper()
	f := c.f
	gold, food, water := f.Gold, f.count(b.Food), f.count(b.Water)
	pierChoice(c, site, ":"+mode)
	if mode == baitBuy {
		gold -= b.Price
	} else {
		food--
		if b.Water != "" {
			water--
		}
	}
	verb := mode
	if id == pressHound {
		verb = "press:" + verb
	}
	c.tick("reply:toll:" + site + ":" + verb)
	if f.Gold != gold || f.count(b.Food) != food || f.count(b.Water) != water || f.Marks["bait:"+id] != 1 {
		c.fail("wrong bait charge")
	}
}

func TestHuntBait(t *testing.T) {
	for _, mode := range []string{baitBuy, baitPack, "basic_pack"} {
		t.Run(mode, func(t *testing.T) {
			p := pressFixture(t, true)
			p.f.Gold = 35
			p.f.give("ration", 1)
			p.f.give("water", 1)
			pilotPress(p, mode)
			if mode == "basic_pack" {
				return
			}
			if p.f.Marks["bait:"+pressHound] != 0 || p.f.Marks[inkWash] != 0 || p.downs > 0 {
				p.fail("unused press preparations")
			}
		})
	}
	for _, mode := range []string{"", baitPack} {
		t.Run("crown"+mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.give("ration", 1)
			f.warp(f.place("rush_guide").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, pressure: &partyPressure{}}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "reed.json")}
			pilotReedBait(p, true, false, mode)
			if p.f.Marks["bait:"+rushCrown] != 0 || p.downs > 0 {
				p.fail("unused Crown bait")
			}
		})
	}
}

func TestInkWash(t *testing.T) {
	f := pressFixture(t, true).f
	b := f.secondToll.sound.Press.Bait
	f.setCount(b.Food, 1)
	f.setCount(b.Water, 0)
	f.Gold = b.Price - 1
	if b.arm(f, pressHound, baitPack) || b.arm(f, pressHound, baitBuy) || f.count(b.Food) != 1 || f.Gold != b.Price-1 {
		t.Fatal("partial bait payment")
	}
	f.give(b.Water, 1)
	if !b.arm(f, pressHound, baitPack) || f.count(b.Food) != 0 || f.count(b.Water) != 0 {
		t.Fatal("failed to pack rinse")
	}
	f = reloadOrders(t, f)
	i, e := f.liveFoe(pressScribe)
	phase := f.combatSpec(e.fieldEnemy).Phases[0]
	f.warp(e.point)
	e.Chasing = true
	for n := range 2 {
		f.rest(&f.Progress)
		f.Members = [3]point{e.point, e.point, e.point}
		f.Mana = [3]float64{100, 100, 100}
		e.endWindup()
		f.markCast(e, phase.Name, phase.Windup, phase.Radius, e.point)
		e.Remaining = .01
		f.advanceFoe(i, .02)
		want := 100 - float64(n*phase.Levy.Mana)
		if f.Marks[inkWash] != 0 || f.Mana != [3]float64{want, want, want} {
			t.Fatalf("wash cast %d mana=%v expected %.0f, HP %v, status %s, cast %s aftershock=%t, msg=%q, events=%v", n, f.Mana, want, f.Progress.HP, e.Status, e.Cast, e.Aftershock, f.Progress.Message, f.events)
		}
	}
}
