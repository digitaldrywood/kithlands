package main

import "testing"

func TestReedwayEarly(t *testing.T) {
	pilotLocalClasses(t, "oren", []string{"bloom", "cleave", "ward", "song"}, pilotReedwayRoute)
}
func pilotReedway(c *campaign) { pilotReedwayRoute(c, false) }
func pilotReedwayRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B08", "oren", "reedway_", "board", early)
	job := c.f.hero("oren").ClassID
	p.offer("reedway_porch", 1)
	if job == "ward" {
		p.say("willow", 2)
		p.say("alder", 0)
	} else {
		p.say("alder", 0)
		p.say("willow", 2)
	}
	if c.v.Reedway == nil || c.v.Reedway.Porches != 3 {
		c.fail("lost porch measurements")
	}
	p.say("board", 1)
	p.finish("reedway_porch")
	p.offer("reedway_roots", 2)
	hoop := job == "song" || c.f.Lineup[c.f.Leader] != "oren"
	if hoop {
		p.say("hoop", 0)
	}
	p.say("bank", 0)
	p.say("bend", 1)
	p.say("stone", 0)
	if c.v.Reedway.Tested != 7 || c.v.Reedway.Growing != 5 || c.v.Reedway.Hoop != hoop {
		c.fail("wrong survey results")
	}
	p.say("trap", 0)
	p.finish("reedway_roots")
	p.offer("reedway_pool", 3)
	for i, id := range []string{"fish_1", "fish_2"} {
		p.recover()
		p.say("trap", 0)
		p.battle("reedway_pool", id, func() bool { return c.v.Reedway.Cleared == i+1 })
	}
	if c.v.Reedway.Lifted {
		c.fail("trap already lifted")
	}
	p.say("trap", 1)
	p.finish("reedway_pool")
	if !c.v.Reedway.Stable || !c.v.Reedway.Lifted || c.v.QuestHosts["reedway_board"] != "" {
		c.fail("missing trail or stale offer")
	}
}
