package main

import (
	"strings"
	"testing"
)

func TestSeedbedBuilds(t *testing.T) {
	for i, home := range []string{"mira", "kest", "oren", "oren"} {
		t.Run(home, func(t *testing.T) { pilotSeedbed(utilityPilot(t, home, "bloom", i-1)) })
	}
}

func pilotSeedbed(c *campaign) {
	c.t.Helper()
	id := "sisters_plot_" + c.f.Lineup[c.f.Leader]
	start, kills := c.f.Elapsed, c.kills
	c.acceptQuest(id)
	c.utilityUse("utility_seedbed_granary", 0)
	c.utilityUse("utility_seedbed_row", 1)
	c.utilityUse("utility_seedbed_wall", 0)
	c.visit("utility_seedbed_bed")
	if c.v.Council == nil {
		c.fail("missing seedbed")
	}
	marks := strings.Fields(c.v.Council.Clue)
	if len(marks) != 9 {
		c.fail("missing seed token")
	}
	for _, n := range []int{2, 4, 6} {
		if marks[0] == "Flower" {
			n = 8 - n
		}
		choice, ok := map[string]int{"water": 0, "light": 1, "moss": 2}[marks[n]]
		if !ok || c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			c.fail("missing mark " + marks[n])
		}
		c.tick("reply:" + c.v.Council.Replies[choice].ID)
	}
	c.utilityUse("utility_seedbed_bed", 0)
	if !c.utilityRow(id).Ready {
		c.fail("missing shoot")
	}
	c.visit("farmer")
	c.claim(id)
	before := c.f.count("blossom_seed")
	c.utilityUse("utility_seedbed_oak", 0)
	c.utilityUse("utility_seedbed_rise", 0)
	c.utilityUse("utility_seedbed_gate", 0)
	if c.f.count("blossom_seed") != before+2 || len(c.v.LootReceipt) == 0 {
		c.fail("lost seed jar")
	}
	c.t.Logf("CL11.2 %s %.1fs minHP=%d%% kills=%d", id, c.f.Elapsed-start, c.low, c.kills-kills)
}

func TestSeedbedSleep(t *testing.T) {
	f := utilityPilot(t, "oren", "bloom", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_seedbed_")
	choose("granary", 0)
	choose("row", 0)
	choose("row", 1)
	choose("wall", 0)
	sequence := [][]int{{0, 2, 1}, {2, 1, 0}, {1, 0, 2}}[uint64(f.Seed)%3]
	choose("bed", sequence[0])
	choose("bed", (sequence[1]+1)%3)
	if f.Marks[q.Event+":growth"] != 0 || f.progress(q) != 3 {
		t.Fatal("bed did not close")
	}
	for _, n := range sequence {
		choose("bed", n)
		f = reloadOrders(t, f)
	}
	choose("bed", 1)
	choose("bed", 0)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	before := f.count("sunroot_seed")
	choose("oak", 1)
	choose("hollow", 0)
	stale := choose("reed", 0)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.count("sunroot_seed") != before+2 {
		t.Fatal("seed jar paid twice")
	}
	choose("oak", 0)
	choose("rise", 0)
	choose("gate", 0)
	if _, ok := f.utilityOption(f.place("utility_seedbed_oak")); ok {
		t.Fatal("all jars claimed")
	}
}
