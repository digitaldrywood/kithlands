package main

import "testing"

func pilotLift(c *campaign, tariff int) {
	c.t.Helper()
	if c.f.errandID() != "kest" || c.f.activeLevel() < 6 || !c.f.done("roost_martens") || tariff < 1 || tariff > 2 {
		c.fail("expected level six visit to the reopened market")
	}
	p := newHomelandPilot(c, "H05", "kest", "lift_", "board", false)
	p.offer("lift_fee", 4)
	p.say("bill", 0)
	p.say("tally", 0)
	p.say("latch", 0)
	p.say("board", 1)
	p.finish("lift_fee")
	if c.v.Lift == nil || !c.v.Lift.Quill || c.v.Lift.Papers != 3 {
		c.fail("quill or tallies missing")
	}
	p.offer("lift_ballast", 5)
	p.say("winch", 0)
	p.say("west", 0)
	p.say("east", 0)
	weights := c.v.Lift.Readings
	if weights[0] > weights[1] {
		p.say("west", 0)
		p.say("east", 0)
	} else {
		p.say("east", 0)
		p.say("west", 0)
	}
	if c.v.Lift.Released != 3 || c.v.Lift.Landed {
		c.fail("platform did not wait on brake")
	}
	p.recover()
	p.say("winch", 1)
	p.battle("lift_ballast", "kite_1", func() bool { return c.v.Lift.Cleared == 1 })
	p.recover()
	p.say("pack", 0)
	p.battle("lift_ballast", "kite_2", func() bool { return c.v.Lift.Cleared == 2 })
	n := len(c.f.Equipment)
	p.finish("lift_ballast")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "feet" || c.f.PaidQuests["lift_ballast"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted boots")
	}
	p.offer("lift_tariff", 6)
	p.say("post", tariff-1)
	if c.v.Lift.Tariff != 0 {
		c.fail("adopted tariff without signature")
	}
	p.say("post", 0)
	p.say("pack", tariff)
	if !c.v.Lift.Carrying || c.v.Lift.Tariff != tariff {
		c.fail("did not collect trial cargo")
	}
	p.say("lower", 0)
	if c.v.Lift.Carrying || !c.v.Lift.Sent || c.v.Lift.Delivered || c.v.Lift.Open {
		c.fail("passenger lift open early")
	}
	p.say("upper", 1)
	p.say("post", 0)
	p.finish("lift_tariff")
	if !c.v.Lift.Delivered || !c.v.Lift.Open || c.v.QuestHosts["lift_board"] != "" {
		c.fail("stale offer or closed passenger lift")
	}
	p.say("upper", 0)
	if !c.f.near(c.f.place("lift_lower")) {
		c.fail("missed Hook landing")
	}
	p.say("lower", 0)
	if !c.f.near(c.f.place("lift_upper")) {
		c.fail("missed Cliff landing")
	}
}
func TestLiftPilot(t *testing.T) {
	for i, name := range []string{"weight", "basket"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "kest"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:kest"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotRoost(c)
			pilotLift(c, i+1)
		})
	}
}
