package main

import "testing"

func pilotGrovewalk(c *campaign, design int) {
	c.t.Helper()
	if c.f.errandID() != "oren" || c.f.activeLevel() < 6 || !c.f.done("reedway_pool") || design < 1 || design > 2 {
		c.fail("expected level six visit to the clear sapling trail")
	}
	p := newHomelandPilot(c, "H08", "oren", "grovewalk_", "board", false)
	p.offer("grovewalk_roofs", 4)
	p.say("rule", 1)
	for i, s := range []string{"nest", "bell", "sail", "sedge", "fern"} {
		p.say(s, i%2)
	}
	if c.v.Grovewalk == nil || c.v.Grovewalk.Low != 21 || c.v.Grovewalk.Measured != 31 {
		c.fail("wrong low roofs")
	}
	p.finish("grovewalk_roofs")
	p.offer("grovewalk_shoulders", 5)
	p.say("iris", 1)
	p.say("elm", 0)
	if !c.v.Grovewalk.Hood || c.v.Grovewalk.Elders != 3 {
		c.fail("missing promise")
	}
	if design == 1 {
		p.say("west", 0)
		p.say("east", 0)
	} else {
		p.say("east", 0)
		p.say("west", 0)
	}
	if c.v.Grovewalk.Ropes != 3 || c.v.Grovewalk.Locked {
		c.fail("missed lift window")
	}
	p.say("pin", 1)
	n := len(c.f.Equipment)
	p.finish("grovewalk_shoulders")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "wrists" || c.f.PaidQuests["grovewalk_shoulders"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted cuffs")
	}
	p.offer("grovewalk_hinges", 6)
	p.say("board", design-1)
	if c.v.Grovewalk.Design != 0 {
		c.fail("spent timber before signing")
	}
	p.say("board", 0)
	p.say("nest", design-1)
	p.say("sail", 2-design)
	p.say("fern", design-1)
	p.say("far", 0)
	p.finish("grovewalk_hinges")
	if !c.v.Grovewalk.Open || c.v.Grovewalk.Guided != 3 || c.v.Grovewalk.Design != design || c.v.QuestHosts["grovewalk_board"] != "" {
		c.fail("missing footpath or stale offer")
	}
	p.say("near", 0)
	if !c.f.near(c.f.place("grovewalk_far")) {
		c.fail("missed Shingle Row")
	}
	p.say("far", 0)
	if !c.f.near(c.f.place("grovewalk_near")) {
		c.fail("missed Willow porch")
	}
}
func TestGrovewalkPilot(t *testing.T) {
	for i, name := range []string{"porches", "roofs"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "oren"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:oren"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotReedway(c)
			pilotGrovewalk(c, i+1)
		})
	}
}
