package main

import "testing"

func TestPilotLodgeSide(t *testing.T) {
	p := sideFounder(t, "brin", "ward", pilotPlumbRoute)
	c := p.campaign
	pilotTin(c)
	sideVale(p, "brin", "quorum_sight")
	q := newHomelandPilot(c, "H04", "brin", "quorum_", "board", false)
	q.offer("quorum_sight", 4)
	q.say("apprentice", 0)
	q.say("stool", 0)
	q.say("dais", 0)
	q.say("dais", 0)
	q.say("dais", 2)
	q.finish("quorum_sight")
	pilotRamp(c)
	sideReceipt(p, "brin", "side_tin", "side_ramp", "")
	c.turn("story:visit:brin")
	if !c.v.Side["side_ramp"].(rampView).Paved {
		c.fail("lost permanent ramp")
	}
	c.turn("story:leave")
}

func TestLodgeSidePaths(t *testing.T) { sidePaths(t, "brin", "side_ramp_", "side_tin_") }

func TestLodgeSideReset(t *testing.T) {
	f := contractParty(t, "brin")
	f.questItem("done:plumb_footing", 1)
	f.questItem("done:quorum_sight", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:brin:side_tin")
	tin := newHomelandPilot(c, "H04", "brin", "side_tin_", "cook", false)
	tin.offer("side_tin", 3)
	tin.say("lever", 1)
	if c.v.Side["side_tin"].(pressView).Braked {
		c.fail("braked on wrong stroke")
	}
	r := newHomelandPilot(c, "H04", "brin", "side_ramp_", "saw", false)
	r.offer("side_ramp", 5)
	r.say("heel", 0)
	r.say("seam", 0)
	r.say("sill", 0)
	r.say("cart", 0)
	if c.v.Side["side_ramp"].(rampView) != (rampView{}) {
		c.fail("bad ramp accepted")
	}
	r.say("seam", 2)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:brin:side_ramp")
	r.say("sill", 0)
	r.say("heel", 0)
	r.say("cart", 0)
	if !c.v.Side["side_ramp"].(rampView).Paved {
		c.fail("lost wedge after reload")
	}
}

func pilotTin(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:brin:side_tin")
	tin := newHomelandPilot(c, "H04", "brin", "side_tin_", "cook", false)
	tin.offer("side_tin", 3)
	tin.say("lever", 0)
	tin.say("lever", 0)
	tin.say("lever", 1)
	tin.say("drawer", 0)
	before := c.f.count("ration")
	tin.finish("side_tin")
	if c.f.count("ration") != before+3 {
		c.fail("lost rations")
	}
}

func pilotRamp(c *campaign) {
	c.t.Helper()
	r := newHomelandPilot(c, "H04", "brin", "side_ramp_", "saw", false)
	r.offer("side_ramp", 5)
	r.say("heel", 1)
	r.say("seam", 1)
	r.say("sill", 0)
	r.say("cart", 0)
	ore := c.f.count("silver")
	r.finish("side_ramp")
	if c.f.count("silver") != ore+2 {
		c.fail("lost ore")
	}
}
