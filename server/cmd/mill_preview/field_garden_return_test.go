package main

import (
	"strings"
	"testing"
)

func TestGardenReturn(t *testing.T) {
	for i := range 2 {
		c := eliteFixture(t, "mira", "swarm_common", 8, false)
		c.f.questItem("swarm_route", i+1)
		gardenTrip(c, i)
		c.f = reloadOrders(t, c.f)
		c.tick("")
		if v := c.v.Side["side_pear"].(pearView); v.Ripe || v.Spare != (i == 1) {
			c.fail("harvest reset after save")
		}
		c.f.RestMinutes += 1440
		c.tick("")
		if !c.v.Side["side_pear"].(pearView).Ripe {
			c.fail("missing next crop")
		}
		leader := c.f.Leader
		before := c.f.member(c.f.Progress, leader).MaxHP / 2
		c.f.Progress.HP[leader] = before
		fruit := c.f.count("red_pear")

		c.tick("consume:red_pear")
		if c.f.count("red_pear") != fruit-1 || c.f.supply.Cast == "" {
			c.fail("pear did not start a meal")
		}
		waitFor(t, c.f, func() bool { return c.f.supply.Cast == "" })
		if c.f.Progress.HP[leader] <= before || c.f.count("red_pear") != fruit-1 {
			c.fail("expected recovery from one pear")
		}
	}
}
func gardenTrip(c *campaign, i int) {
	c.t.Helper()
	c.turn("story:visit:mira:side_pear")
	s := newHomelandPilot(c, "H03", "mira", "side_pear_", "linn", false)
	s.offer("side_pear", 8)
	c.turn("story:leave")
	c.turn("pin:side_pear")
	walkToFerry(c)
	c.visit("brine_down")
	for j, id := range []string{"book", "sap", "bud", "moss"} {
		if s.row("side_pear").Action != "use:side_pear_"+id {
			c.fail("lost Hartwood route")
		}
		s.say(id, []int{0, 1, i, 1}[j])
	}
	c.visit("rowan_back")
	c.visit("camp")
	c.turn("story:visit:mira:side_pear")
	s.say("kit", 0)
	site := []string{"arch", "roof"}[i]
	s.say(site, 1-i)
	s.finish("side_pear")
	act := "use:side_pear_" + site
	c.approachQuest(act)
	n := c.f.count("red_pear")
	c.tick(act)
	c.tick(act)
	if c.f.count("red_pear") != n+1 {
		c.fail("expected one harvest today")
	}
}

func TestGardenReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "mira", "swarm_common", 10, solo)
		gardenQueenFight(c, solo)
	}
}
func gardenQueenFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:mira:side_queen")
	s := newHomelandPilot(c, "H03", "mira", "side_queen_", "pell", false)
	s.offer("side_queen", 10)
	s.say("gate", 0)
	if wipe {
		eliteWipe(c, "velvet_queen")
	}
	eliteClear(c, "velvet_queen", func(_ *foeState) point {
		row := s.row("side_queen")
		return c.f.place(strings.TrimPrefix(row.Action, "use:")).point
	})
	s.say("silk", 0)
	s.finish("side_queen")
	checkEliteAttire(c, "side_queen", "velvet_wing")
}
func pilotGardenHarvest(t *testing.T, route int) *pilgrimage {
	p := sideFounder(t, "mira", "spring", pilotApiaryRoute)
	c := p.campaign
	pilotBowls(c)
	c.turn("story:leave")
	p.visit("camp")
	p.recruit("alden")
	p.visit("camp")
	p.recruit("rook")
	p.orders()
	p.visit("camp")
	p.route("market", "buy:mint", "buy:flax", "millrace")
	p.vale()
	p.visit("camp")
	pilotToll(c, tollCrew)
	c.turn("story:visit:mira:swarm_eaves_job")
	pilotSwarm(c, route)
	pilotWasps(c)
	c.turn("story:leave")
	p.refit()
	p.checkpoint("Mira reaches the meadow")
	p.reachCourt()
	p.fightVesper()
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.visit("camp")
	p.checkpoint("Garden invitation")
	gardenTrip(c, route-1)
	c.turn("story:leave")
	p.checkpoint("First crop")
	return p
}

func TestPilotGardenReturn(t *testing.T) {
	p := pilotGardenHarvest(t, 2)
	c := p.campaign
	if c.v.Level < 10 {
		p.patrolQuests("")
		p.visit("camp")
	}
	p.refit()
	if c.v.Level < 10 {
		p.fail("need more earned experience for the glasshouse")
	}
	gardenQueenFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Velvet Wing")
}

func TestGardenReturnCocoon(t *testing.T) {
	c := eliteFixture(t, "mira", "swarm_common", 10, false)
	c.turn("story:visit:mira:side_queen")
	s := newHomelandPilot(c, "H03", "mira", "side_queen_", "pell", false)
	s.offer("side_queen", 10)
	s.say("gate", 0)
	e := c.f.foe("velvet_queen")
	for _, id := range []string{"west", "east", "north"} {
		to := c.f.place("side_queen_" + id).point
		for i := 0; i < 80 && c.f.anchor().dist(to) > .6; i++ {
			eliteWalk(c, to)
		}
	}
	if e.Trial.Last != 7 || e.Trial.Clock <= 0 || !strings.Contains(s.row("side_queen").Action, "south") {
		c.fail("missing final anchor")
	}
	e.HP = e.MaxHP / 2
	before := e.HP
	for i := 0; i < 80 && e.Trial.Clock > 0; i++ {
		c.tick("")
	}
	if e.Trial.Last != 0 || e.Trial.Open != 0 || e.HP <= before || !strings.Contains(s.row("side_queen").Action, "west") {
		c.fail("a missed knot should heal the queen and reset the run")
	}
}
