package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestSteamFilterLimits(t *testing.T) {
	p := choirPilot(t, trialBandDir(t), true)
	f := p.f
	f.awardXP(700)
	d := &f.secondToll.coal.Choir
	lamp := f.place(d.Jobs[0].Steps[0].Site)
	m := d.Filter
	f.warpInFormation(lamp.point)
	f.questItem("done:coal_breath", 1)
	if f.pierCard(lamp) != nil {
		t.Fatal("available before Pell")
	}
	f.questItem("accepted:coal_draw", 1)
	f.Marks[coalWater] = 1
	if f.pierCard(lamp) != nil {
		t.Fatal("available on eastern route")
	}
	f.Marks[coalWater] = 2
	f.Gold = m.Price - 1
	f.setCount(m.Item, 0)
	if card := f.pierCard(lamp); card == nil || len(card.Replies) != 1 || !strings.Contains(card.Clue, fmt.Sprint(m.Price)) {
		t.Fatal("missing supply hint", card)
	}
	f.fitSteamCloth(lamp.ID, "filter:buy")
	f.fitSteamCloth(lamp.ID, "filter:wrap")
	if f.Gold != m.Price-1 || f.Marks[steamCloth] != 0 {
		t.Fatal("free cloth")
	}
	f.Gold = m.Price
	f.fitSteamCloth(lamp.ID, "filter:buy")
	if f.Gold != 0 || f.Marks[steamCloth] != filterReady {
		t.Fatal("exact change")
	}
	if f.stopCondense(choirThief, m.opener, 0) || f.stopCondense(m.Enemy, "other", 0) {
		t.Fatal("wrong strike spent filter")
	}
	f.questItem(d.Jobs[1].Quest.Event, 1)
	if f.stopCondense(m.Enemy, m.opener, 0) {
		t.Fatal("filter after trough")
	}
}

func checkEarnedFilter(t *testing.T, dir, path, name string) {
	var baseline, damage, bought int
	for _, mode := range []string{"leave", "filter:buy", "filter:wrap"} {
		p, save := earnedDrillFrom(t, dir, path, "cloth-"+name+"-"+strings.TrimPrefix(mode, "filter:"))
		c := p.campaign
		d := &p.f.secondToll.coal.Choir
		site := d.Jobs[0].Steps[0].Site
		m := d.Filter
		stock, gold := c.f.count(m.Item), c.f.Gold
		c.visit(site)
		card := c.v.Council
		if card == nil || len(card.Replies) != 3 || !strings.Contains(card.Clue, "Condense") || !strings.Contains(card.Replies[1].Label, fmt.Sprint(m.Price)) {
			t.Fatal("missing cloth offer", card)
		}
		save("lamp")
		action := "reply:toll:" + site + ":" + mode
		c.turn(action)
		c.turn(action)
		ready := mode != "leave"
		if mode == "filter:buy" {
			gold -= m.Price
		}
		if mode == "filter:wrap" {
			stock--
		}
		trialCheckpoint(p, dir)
		f := c.f
		if f.Gold != gold || f.count(m.Item) != stock || (f.Marks[steamCloth] == filterReady) != ready || (f.pierCard(f.place(site)) == nil) != ready {
			t.Fatal("lost preparation", mode, f.Gold, f.count(m.Item), f.Marks[steamCloth])
		}
		save("ready")
		c.pressure = &partyPressure{}
		c.input(fieldCommand{Go: true, point: f.place(f.choirStep(1, 0).Site).point})
		for range 450 {
			if c.v.Combat {
				break
			}
			c.tick("")
		}
		if !c.v.Combat || c.v.Target != m.Enemy {
			t.Fatal("missed steam bladder", c.v.Target)
		}
		c.tick("engage:" + m.Enemy)
		start := f.Elapsed
		poisoned := false
		for n := 0; n < 480 && c.v.Combat; n++ {
			if f.Elapsed-start < 5 {
				c.tick("")
			} else {
				c.fight()
			}
			for _, id := range f.Lineup[:f.Progress.Size] {
				poisoned = poisoned || f.Cooldowns["poison:"+id] > 0
			}
		}
		t.Logf("West %s %s low=%d%% poison=%t direct damage=%d gold=%d bandages=%d", name, mode, c.low, poisoned, c.pressure.damage, f.Gold, f.count(m.Item))
		if c.kills != 1 || c.downs != 0 || poisoned == ready || (f.Marks[steamCloth] == filterSpent) != ready {
			t.Fatal("filter outcome", mode)
		}
		if !ready {
			baseline, damage = c.low, c.pressure.damage
			continue
		}
		if c.low <= baseline || c.pressure.damage != damage || mode == "filter:wrap" && c.low != bought {
			t.Fatal("filter reduced impact or failed to prevent poison")
		}
		bought = c.low
		trialCheckpoint(p, dir)
		if c.f.Marks[steamCloth] != filterSpent || c.f.stopCondense(m.Enemy, m.opener, 0) {
			t.Fatal("filter reused")
		}
	}
}
