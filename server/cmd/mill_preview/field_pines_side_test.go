package main

import "testing"

func TestPilotPinesSide(t *testing.T) {
	p := sideFounder(t, "kest", "chain", pilotRoostRoute)
	c := p.campaign
	pilotSpool(c)
	sideVale(p, "kest", "lift_fee")
	q := newHomelandPilot(c, "H05", "kest", "lift_", "board", false)
	q.offer("lift_fee", 4)
	q.say("bill", 0)
	q.say("tally", 0)
	q.say("latch", 0)
	q.say("board", 1)
	q.finish("lift_fee")
	pilotPins(c)
	sideReceipt(p, "kest", "side_pins", "side_spool", "blue_feather")
}

func TestPinesSidePaths(t *testing.T) { sidePaths(t, "kest", "side_spool_", "side_pins_") }

func TestPinesSideExchange(t *testing.T) {
	f := contractParty(t, "kest")
	f.questItem("done:roost_hookprint", 1)
	f.questItem("done:lift_fee", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:kest:side_spool")
	s := newHomelandPilot(c, "H05", "kest", "side_spool_", "bird", false)
	s.offer("side_spool", 3)
	s.say("broker", 0)
	s.say("dyer", 0)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:kest:side_spool")
	s.say("broker", 0)
	s.say("dyer", 1)
	s.say("box", 0)
	s.finish("side_spool")
	pins := newHomelandPilot(c, "H05", "kest", "side_pins_", "smith", false)
	pins.offer("side_pins", 5)
	pins.say("low", 0)
	pins.say("mid", 0)
	pins.say("top", 0)
	pins.say("jaw", 3)
	stale := watchReturnReply(c, "side_pins_jaw", 0)
	if c.v.Side["side_pins"].(pinView) != (pinView{Collected: 7}) {
		c.fail("hollow pin held")
	}
	pins.say("jaw", 1)
	pins.open("jaw")
	c.turn(stale)
	if c.v.Side["side_pins"].(pinView).Tested {
		c.fail("replayed test released spring")
	}
}

func pilotSpool(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:kest:side_spool")
	s := newHomelandPilot(c, "H05", "kest", "side_spool_", "bird", false)
	s.offer("side_spool", 3)
	s.say("broker", 1)
	s.say("dyer", 1)
	s.say("box", 0)
	s.finish("side_spool")
}

func pilotPins(c *campaign) {
	c.t.Helper()
	pins := newHomelandPilot(c, "H05", "kest", "side_pins_", "smith", false)
	pins.offer("side_pins", 5)
	pins.say("top", 0)
	pins.say("mid", 0)
	pins.say("low", 0)
	pins.say("jaw", 1)
	pins.say("jaw", 0)
	pins.say("lock", 0)
	ore := c.f.count("silver")
	pins.finish("side_pins")
	if c.f.count("silver") != ore+2 || !c.v.Side["side_pins"].(pinView).Fixed {
		c.fail("missing pin reward")
	}
}
