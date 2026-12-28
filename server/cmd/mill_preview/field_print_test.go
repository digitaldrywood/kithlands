package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPrintBuilds(t *testing.T) {
	for i, home := range []string{"rook", "vara", "sol"} {
		t.Run(home, func(t *testing.T) {
			c := utilityPilot(t, home, "leech", i)
			pilotPrints(c, i%2)
		})
	}
}

func pilotPrints(c *campaign, east int) {
	c.t.Helper()
	id := "last_round_" + c.f.Lineup[c.f.Leader]
	start := c.f.Elapsed
	c.acceptQuest(id)
	if c.v.Sky.Watch < 2 {
		c.utilityUse("utility_print_lamp", 0)
		if c.v.Sky.Watch < 2 || c.f.Marks["utility:"+id] != 0 {
			c.fail("wrong watch")
		}
	}
	c.utilityUse("utility_print_lamp", 0)
	c.utilityUse("utility_print_clay", 1)
	c.utilityUse("utility_print_heath", east)
	arms := []string{"utility_print_chapel", "utility_print_ditch"}
	for _, index := range []int{east, 1 - east} {
		row := c.utilityRow(id)
		if row.Action != "use:"+arms[index] {
			c.fail("wrong trail " + row.Action)
		}
		c.utilityUse(arms[index], 0)
	}
	c.utilityUse("utility_print_grate", 2)
	if !c.utilityRow(id).Ready {
		c.fail("no rescue")
	}
	c.visit("warden")
	c.claim(id)
	c.utilityUse("utility_print_bridge", 0)
	if !strings.Contains(c.v.Message, "m away") || c.v.CanTrackEnemies || c.downs != 0 {
		c.fail("missing or overbroad footprint reading")
	}
	c.t.Logf("CL03.2 %s %.1fs minHP=%d%% kills=%d east=%d trail=%s", id, c.f.Elapsed-start, c.low, c.kills, east, c.v.Message)
}

func TestPrintReturn(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.unlock("sol")
	f.swap("sol")
	f.changeClass("sol:leech")
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	_, q, ok := f.currentUtility()
	if !ok || q.ID != "last_round_sol" {
		t.Fatal("no dusk knight", f.Lineup, f.hero("sol").ClassID)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("offer")
	}
	choose := localResponder(t, &f, "utility_print_")
	f.skyAction("look:moon")
	day := choose("lamp", 0)
	if f.skyReport().Watch != 2 || f.progress(q) != 0 {
		t.Fatal("cosmetic sky changed clock")
	}
	f.reply(day)
	if f.progress(q) != 0 {
		t.Fatal("stale day input")
	}
	choose("lamp", 0)
	choose("clay", 0)
	if f.progress(q) != 1 {
		t.Fatal("wrong prints")
	}
	choose("clay", 1)
	choose("heath", 1)
	f = reloadOrders(t, f)
	if _, ok := f.siteAction(f.place("utility_print_chapel")); ok {
		t.Fatal("wrong branch on reload")
	}
	choose("ditch", 0)
	choose("chapel", 0)
	choose("grate", 0)
	if f.progress(q) != 5 {
		t.Fatal("wrong call")
	}
	choose("grate", 2)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("turn-in")
	}
	f = reloadOrders(t, f)
	site := f.place("utility_print_road")
	_, _, s, ok := f.utilityAt(site)
	if !ok || !strings.Contains(s.Clue, f.place("crown").Name) {
		t.Fatal("wrong trail", s)
	}
	f.Refill["crown"] = 1
	_, _, updated, ok := f.utilityAt(site)
	if !ok || updated.Revision == s.Revision || strings.Contains(updated.Clue, f.place("crown").Name) {
		t.Fatal("opened chest retained", updated)
	}
	for _, key := range []string{"altar", "abbey", "cache"} {
		f.Refill[key] = 1
	}
	for _, key := range []string{"road", "bridge", "marsh"} {
		_, _, home, ok := f.utilityAt(f.place("utility_print_" + key))
		if !ok || home.Revision != 0 || !strings.Contains(home.Clue, f.place("camp").Name) {
			t.Fatal("wrong home direction", home)
		}
	}
	f.warp(f.rules.Spawn)
	f.changeClass("sol:ward")
	if slices.Contains(f.frame(false).Available, site.ID) {
		t.Fatal("prints persisted in another class")
	}
}
