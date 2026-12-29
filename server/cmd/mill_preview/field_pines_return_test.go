package main

import (
	"strings"
	"testing"
)

func TestPinesReturn(t *testing.T) {
	for rule := 1; rule <= 2; rule++ {
		c := eliteFixture(t, "kest", "lift_tariff", 8, false)
		c.f.questItem("done:roost_martens", 1)
		c.f.questItem("lift_tariff", rule)
		parcelTrip(c, rule, rule, true)
		c.f = reloadOrders(t, c.f)
		c.tick("")
		if c.v.Side["side_parcel"].(parcelView).Stock {
			c.fail("consignment duplicated")
		}
		c.f.RestMinutes += 1440
		c.tick("")
		if !c.v.Side["side_parcel"].(parcelView).Stock {
			c.fail("no new consignment")
		}
	}
}
func parcelTrip(c *campaign, rule, order int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:kest:side_parcel")
	s := newHomelandPilot(c, "H05", "kest", "side_parcel_", "oss", false)
	s.offer("side_parcel", 8)
	c.turn("story:leave")
	c.turn("pin:side_parcel")
	walkToFerry(c)
	c.visit("brine_down")
	c.visit("rowan_down")
	c.visit("clinker_down")
	s.say("book", order-1)
	source := []string{"bell", "glass"}[order-1]
	if s.row("side_parcel").Action != "use:side_parcel_"+source {
		c.fail("lost supplier")
	}
	s.say(source, order-1)
	s.say("wax", 0)
	c.visit("rime_back")
	c.visit("camp")
	c.turn("story:visit:kest:side_parcel")
	ticket := 2
	if rule == 1 {
		ticket = 2 - order
	}
	s.say("rate", ticket)
	l := newHomelandPilot(c, "H05", "kest", "lift_", "board", false)
	l.say("upper", 0)
	state := func() parcelView { return c.v.Side["side_parcel"].(parcelView) }
	if retry {
		s.say("load", rule+1)
		if state().Step != 4 {
			c.fail("shipped unbalanced")
		}
	}
	for i := 0; i < 6 && state().Left != state().Right; i++ {
		choice := 0
		if state().Left > state().Right {
			choice = 1
		}
		s.say("load", choice)
	}
	if state().Left != state().Right {
		c.fail("cannot balance hooks")
	}
	if retry {
		s.say("load", 4-rule)
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		if state().Step != 4 || state().Left != state().Right {
			c.fail("wrong lane lost load")
		}
	}
	s.say("load", rule+1)
	l.say("lower", 0)
	s.say("tag", 2-order)
	s.say("stall", 0)
	s.finish("side_parcel")
	item := []string{"silver", "crystal"}[order-1]
	before := c.f.count(item)
	c.approachQuest("use:side_parcel_stall")
	c.tick("use:side_parcel_stall")
	c.tick("use:side_parcel_stall")
	if !state().Open || state().Stock || c.f.count(item) != before+1 {
		c.fail("incorrect daily consignment")
	}
}
func TestPinesReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "kest", "lift_tariff", 10, solo)
		rayFight(c, solo)
	}
}
func rayFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:kest:side_ray")
	s := newHomelandPilot(c, "H05", "kest", "side_ray_", "vie", false)
	s.offer("side_ray", 10)
	s.say("start", 0)
	if wipe {
		eliteWipe(c, "kite_eater")
	}
	eliteClear(c, "kite_eater", func(_ *foeState) point {
		row := s.row("side_ray")
		return c.f.place(strings.TrimPrefix(row.Action, "use:")).point
	})
	s.say("spar", 0)
	s.finish("side_ray")
	if !c.v.Side["side_ray"].(eliteView).Trophy {
		c.fail("kite not recovered")
	}
	c.turn("story:leave")
	c.turn("story:visit:kest")
	if !c.v.Side["side_ray"].(eliteView).Trophy || c.f.foe("kite_eater") != nil {
		c.fail("kite missing after revisit")
	}
}
func pilotConsignment(t *testing.T, rule, order int) *pilgrimage {
	p := sideFounder(t, "kest", "chain", pilotRoostRoute)
	c := p.campaign
	pilotSpool(c)
	c.turn("story:leave")
	p.visit("camp")
	p.recruit("alden")
	p.visit("camp")
	p.recruit("mira")
	p.orders()
	p.visit("camp")
	p.route("market", "buy:mint", "buy:flax", "millrace")
	p.vale()
	p.visit("camp")
	pilotToll(c, tollCrew)
	c.turn("story:visit:kest:lift_fee")
	pilotLift(c, rule)
	pilotPins(c)
	c.turn("story:leave")
	p.refit()
	p.checkpoint("Kest posts the tariff")
	p.reachCourt()
	p.fightVesper()
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.visit("camp")
	p.checkpoint("Cliff invitation")
	parcelTrip(c, rule, order, false)
	c.turn("story:leave")
	p.checkpoint("Cloudbreak consignment")
	return p
}

func TestPilotPinesReturn(t *testing.T) {
	p := pilotConsignment(t, 1, 2)
	c := p.campaign
	if c.v.Level < 10 {
		p.patrolQuests("")
		p.visit("camp")
	}
	p.refit()
	if c.v.Level < 10 {
		p.fail("need more earned experience for the kite drum")
	}
	rayFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Forked tail")
}

func TestPinesLineRecovery(t *testing.T) {
	c := eliteFixture(t, "kest", "lift_tariff", 10, false)
	c.turn("story:visit:kest:side_ray")
	s := newHomelandPilot(c, "H05", "kest", "side_ray_", "vie", false)
	s.offer("side_ray", 10)
	s.say("start", 0)
	e := c.f.foe("kite_eater")
	for i := 0; i < 70 && (e.Trial == nil || e.Trial.Last == 0); i++ {
		eliteWalk(c, c.f.place("side_ray_west").point)
	}
	if e.Trial == nil || e.Trial.Last != 1 {
		c.fail("failed to hook decoy")
	}
	for i := 0; i < 140 && e.Trial.Last > 0; i++ {
		eliteWalk(c, e.point)
	}
	if e.Trial.Last != 0 || e.Trial.Open > 0 {
		c.fail("line did not go slack")
	}
	for i := 0; i < 160 && e.Remaining <= 0; i++ {
		eliteWalk(c, c.f.place(strings.TrimPrefix(s.row("side_ray").Action, "use:")).point)
	}
	if e.Trial.Last != 4 || e.Remaining <= 0 {
		c.fail("no sweep after reeling")
	}
	for i := 0; i < 40 && e.Remaining > 0; i++ {
		eliteWalk(c, e.point)
	}
	if e.Trial.Last != 0 || e.Trial.Open > 0 {
		c.fail("ray landed after hitting the leader")
	}
	for i := 0; i < 180 && e.Trial.Open == 0; i++ {
		eliteWalk(c, c.f.place(strings.TrimPrefix(s.row("side_ray").Action, "use:")).point)
	}
	for _, enemy := range c.v.Enemies {
		if enemy.ID == e.ID && enemy.Variant == "grounded" && e.Trial.Open > 0 {
			return
		}
	}
	c.fail("a clean dodge should visibly ground the ray")
}
