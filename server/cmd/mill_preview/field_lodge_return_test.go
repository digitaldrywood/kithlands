package main

import "testing"

func TestLodgeReturn(t *testing.T) {
	for rule := 1; rule <= 2; rule++ {
		c := eliteFixture(t, "brin", "quorum_vote", 8, false)
		c.f.questItem("quorum_rule", rule)
		c.f.questItem("done:plumb_brace", 1)
		freightTrip(c, rule, true)
		c.f = reloadOrders(t, c.f)
		c.tick("")
		c.approachQuest("use:side_freight_push")
		c.tick("use:side_freight_push")
		if !c.v.Side["side_freight"].(freightView).Loaded {
			c.fail("no cart on rail")
		}
		c.f = reloadOrders(t, c.f)
		c.tick("")
		q := newHomelandPilot(c, "H04", "brin", "quorum_", "board", false)
		q.say("near", 0)
		c.approachQuest("use:side_freight_brake")
		item := []string{"ration", "water"}[rule-1]
		n := c.f.count(item)
		c.tick("use:side_freight_brake")
		if c.f.count(item) != n {
			c.fail("delivery paid before arrival")
		}
		for i := 0; i < 400 && c.v.Side["side_freight"].(freightView).Left > 0; i++ {
			c.tick("")
		}
		c.tick("use:side_freight_brake")
		c.tick("use:side_freight_brake")
		if c.f.count(item) != n+1 {
			c.fail("delivery lost or duplicated")
		}
		q.say("far", 0)
		c.approachQuest("use:side_freight_push")
		c.tick("use:side_freight_push")
		if c.v.Side["side_freight"].(freightView).Loaded {
			c.fail("duplicate delivery")
		}
		c.f.RestMinutes += 1440
		c.tick("use:side_freight_push")
		if !c.v.Side["side_freight"].(freightView).Loaded {
			c.fail("no new load after dawn")
		}
	}
}

func freightTrip(c *campaign, rule int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:brin:side_freight")
	s := newHomelandPilot(c, "H04", "brin", "side_freight_", "rem", false)
	s.offer("side_freight", 8)
	c.turn("story:leave")
	c.turn("pin:side_freight")
	for i, id := range []string{"list", "gauge", "ring", "race"} {
		if s.row("side_freight").Action != "use:side_freight_"+id {
			c.fail("lost quarry route")
		}
		s.say(id, []int{0, 0, 2, 0}[i])
	}
	c.visit("camp")
	c.turn("story:visit:brin:side_freight")
	s.say("roll", 1)
	s.say("seal", rule-1)
	s.say("push", 0)
	if retry {
		for i := 0; i < 400 && c.v.Side["side_freight"].(freightView).Left > 0; i++ {
			c.tick("")
		}
		if s.row("side_freight").Action != "use:side_freight_push" {
			c.fail("missed cart did not return")
		}
		s.say("push", 0)
	}
	q := newHomelandPilot(c, "H04", "brin", "quorum_", "board", false)
	q.say("near", 0)
	s.say("brake", 0)
	q.say("far", 0)
	s.finish("side_freight")
	if !c.v.Side["side_freight"].(freightView).Open {
		c.fail("freight service unavailable")
	}
}
func TestLodgeReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "brin", "quorum_vote", 10, solo)
		dissentFight(c, solo)
	}
}
func dissentFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:brin:side_dissent")
	s := newHomelandPilot(c, "H04", "brin", "side_dissent_", "elka", false)
	s.offer("side_dissent", 10)
	s.say("switch", 0)
	if wipe {
		eliteWipe(c, "brass_dissenter")
	}
	eliteClear(c, "brass_dissenter", func(e *foeState) point {
		if e.Trial != nil && e.Trial.Last == 1 {
			return c.f.place("side_dissent_east").point
		}
		return c.f.place("side_dissent_west").point
	})
	s.say("count", 0)
	s.finish("side_dissent")
	if !c.v.Side["side_dissent"].(eliteView).Trophy {
		c.fail("no counter")
	}
	c.turn("story:leave")
	c.turn("story:visit:brin")
	if !c.v.Side["side_dissent"].(eliteView).Trophy || c.f.foe("brass_dissenter") != nil {
		c.fail("counter reverted after revisit")
	}
}
func pilotFirstCart(t *testing.T, rule int) *pilgrimage {
	p := sideFounder(t, "brin", "ward", pilotPlumbRoute)
	c := p.campaign
	pilotTin(c)
	c.turn("story:leave")
	p.visit("camp")
	p.recruit("mira")
	p.visit("camp")
	p.recruit("rook")
	p.orders()
	p.visit("camp")
	p.route("market", "buy:mint", "buy:flax", "millrace")
	p.vale()
	p.visit("camp")
	pilotToll(c, tollCrew)
	c.turn("story:visit:brin:quorum_sight")
	pilotQuorum(c, rule)
	pilotRamp(c)
	c.turn("story:leave")
	p.refit()
	p.checkpoint("Brin opens the bridge")
	p.reachCourt()
	p.fightVesper()
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.visit("camp")
	p.checkpoint("Lodge invitation")
	freightTrip(c, rule, false)
	c.turn("story:leave")
	p.checkpoint("First cart")
	return p
}

func TestPilotLodgeReturn(t *testing.T) {
	p := pilotFirstCart(t, 2)
	c := p.campaign
	if c.v.Level < 10 {
		p.patrolQuests("")
		p.visit("camp")
	}
	p.refit()
	if c.v.Level < 10 {
		p.fail("need more earned experience for the counting house")
	}
	dissentFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Brass counter")
}
