package main

import (
	"strings"
	"testing"
)

func TestBeaconBuilds(t *testing.T) {
	for i, home := range []string{"rook", "brin", "sol", "rook"} {
		t.Run(home, func(t *testing.T) { pilotBeacon(utilityPilot(t, home, "flame", i-1)) })
	}
}

func pilotBeacon(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	id := "ridge_signal_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	for i, site := range []string{"utility_beacon_walk", "utility_beacon_moor", "utility_beacon_descent"} {
		c.visit(site)
		if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			c.fail("no signal basket")
		}
		signal := c.v.Council
		choice := -1
		for j, dir := range []string{"east.", "west.", "south."} {
			if strings.Contains(signal.Question, dir) {
				choice = j
			}
		}
		if choice < 0 {
			c.fail("missing wind direction")
		}
		c.tick("reply:" + signal.Replies[choice].ID)
		if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			c.fail("wrong wind guard")
		}
		c.tick("reply:" + c.v.Council.Replies[[]int{1, 2, 0}[i]].ID)
	}
	if !c.utilityRow(id).Ready {
		c.fail("cart stranded")
	}
	c.visit("hermit")
	c.claim(id)
	c.utilityUse("utility_beacon_fort", 0)
	if v := c.v.Utility["utility_beacon_fort"]; v != 11 && !(v == 10 && strings.Contains(c.v.Message, "rested")) {
		c.fail("no roadside fire")
	}
	c.t.Logf("CL05.2 %s %.1fs minHP=%d%% kills=%d", id, c.f.Elapsed-start, c.low, c.kills)
}

func TestBeaconRecovery(t *testing.T) {
	f := utilityPilot(t, "rook", "flame", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_beacon_")
	for i, site := range []string{"walk", "moor", "descent"} {
		wind := (int(uint64(f.Seed)%3) + i) % 3
		choice := []int{1, 2, 0}[i]
		choose(site, (wind+1)%3)
		choose(site, wind)
		choose(site, (choice+1)%3)
		stale := choose(site, wind)
		f = reloadOrders(t, f)
		f.reply(stale)
		if f.progress(q) != i || f.Marks[q.Event+":shield"] != 1 {
			t.Fatal("signal leaked")
		}
		choose(site, choice)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	f.Mana[0] = fieldMaxMana
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP
	choose("hill", 0)
	if f.Refill["utility_beacon_hill"] > 0 {
		t.Fatal("wasted fuel")
	}
	f.Mana[0] = 0
	f.Progress.HP[0] = 1
	stale := choose("hill", 0)
	if f.Progress.HP[0] != 1+(f.member(f.Progress, 0).MaxHP*25+50)/100 || f.Mana[0] != 25 {
		t.Fatal("wrong warmth", f.Progress.HP, f.Mana)
	}
	f = reloadOrders(t, f)
	hp, mp := f.Progress.HP, f.Mana
	f.reply(stale)
	choose("hill", 0)
	if hp != f.Progress.HP || mp != f.Mana || f.Refill["utility_beacon_hill"] <= f.Elapsed {
		t.Fatal("repeated recovery")
	}
	f.Elapsed = f.Refill["utility_beacon_hill"]
	choose("hill", 0)
	if f.Mana[0] != 50 {
		t.Fatal("no new fuel")
	}
}
