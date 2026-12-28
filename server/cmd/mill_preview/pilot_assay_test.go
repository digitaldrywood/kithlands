package main

import "testing"

func TestAssayEarly(t *testing.T) {
	pilotLocalClasses(t, "sol", []string{"leech", "ward", "flame", "oath"}, pilotAssayRoute)
}
func pilotAssay(c *campaign) { pilotAssayRoute(c, false) }
func pilotAssayRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B09", "sol", "assay_", "board", early)
	job := c.f.hero("sol").ClassID
	p.offer("assay_float", 1)
	p.say("rack", 0)
	if c.v.Assay == nil || !c.v.Assay.Collected || c.v.Assay.Tested != 0 {
		c.fail("offering rack did not empty before test")
	}
	for i := 0; i < 5; i++ {
		p.say("basin", 0)
		if c.v.Assay == nil || c.v.Assay.Tested&(1<<i) == 0 {
			c.fail("missing offering reading")
		}
		p.say("basin", (c.v.Assay.Floating>>i)&1)
	}
	if c.v.Assay.SetAside != c.v.Assay.Floating {
		c.fail("wrong offerings set aside")
	}
	p.say("board", 0)
	p.finish("assay_float")
	p.offer("assay_wax", 2)
	tray := job == "oath" || c.f.Lineup[c.f.Leader] != "sol"
	if tray {
		p.say("tray", 0)
	}
	p.say("stove", 0)
	if !c.v.Assay.Warm || tray != c.v.Assay.Tray {
		c.fail("cup not warmed")
	}
	p.say("seal", 1)
	if !c.v.Assay.Exposed {
		c.fail("missing stamp")
	}
	p.finish("assay_wax")
	p.offer("assay_tin", 3)
	p.recover()
	p.say("gong", 1)
	p.battle("assay_tin", "scavenger", func() bool { return c.v.Assay.Defeated })
	if c.v.Assay.Recovered {
		c.fail("gold collected at a distance")
	}
	p.say("cache", 0)
	p.finish("assay_tin")
	if !c.v.Assay.Returned || !c.v.Assay.Recovered || c.v.QuestHosts["assay_board"] != "" {
		c.fail("missing gold or stale offer")
	}
}
