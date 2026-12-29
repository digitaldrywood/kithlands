package main

import (
	"strings"
	"testing"
)

func TestCloisterReturn(t *testing.T) {
	for premium := 1; premium <= 3; premium++ {
		c := eliteFixture(t, "sol", "wage_table", 8, false)
		rule := 1 + premium%2
		c.f.questItem("wage_service", rule)
		paydayTrip(c, rule, premium, true)
	}
}
func paydayTrip(c *campaign, rule, premium int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:sol:side_payday")
	s := newHomelandPilot(c, "H09", "sol", "side_payday_", "mott", false)
	s.offer("side_payday", 8)
	s.say("token", 0)
	c.turn("story:leave")
	c.turn("pin:side_payday")
	walkToFerry(c)
	c.visit("brine_down")
	c.visit("rowan_down")
	s.say("exchange", 0)
	s.say("store", []int{1, 0, 0}[premium-1])
	if retry {
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		if premium == 1 {
			s.say("barge", 1)
			if v := c.v.Side["side_payday"].(paydayView); v.Step != 3 || v.Balance != 5 {
				c.fail("overspent token")
			}
		}
	}
	s.say("barge", []int{0, 1, 0}[premium-1])
	if retry && premium == 3 {
		s.say("road", 0)
		if v := c.v.Side["side_payday"].(paydayView); v.Step != 4 || v.Balance != 3 {
			c.fail("lost apprentice wage")
		}
	}
	s.say("road", []int{0, 0, 1}[premium-1])
	c.visit("clinker_back")
	c.visit("camp")
	c.turn("story:visit:sol:side_payday")
	s.say([]string{"table", "shop"}[rule-1], 0)
	if retry {
		s.say("board", premium%3)
		if c.v.Side["side_payday"].(paydayView).Posted {
			c.fail("false receipt")
		}
	}
	s.say("board", premium-1)
	s.say("seat", 0)
	s.finish("side_payday")
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	if v := c.v.Side["side_payday"].(paydayView); v.Project != rule || v.Premium != premium || !v.Seated || !v.Posted || v.Balance != 0 {
		c.fail("missing receipt")
	}
}
func TestCloisterReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "sol", "wage_table", 10, solo)
		treasurerFight(c, solo)
	}
}
func treasurerFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:sol:side_treasurer")
	s := newHomelandPilot(c, "H09", "sol", "side_treasurer_", "errel", false)
	s.offer("side_treasurer", 10)
	s.say("door", 0)
	if wipe {
		eliteWipe(c, "hollow_treasurer")
	}
	eliteClear(c, "hollow_treasurer", func(e *foeState) point {
		v := c.v.Side["side_treasurer"].(eliteView)
		if v.Last < 1 {
			return e.point
		}
		return c.f.place(strings.TrimPrefix(s.row("side_treasurer").Action, "use:")).point
	})
	s.say("heart", 0)
	s.finish("side_treasurer")
	if !c.v.Side["side_treasurer"].(eliteView).Trophy {
		c.fail("missing bell")
	}
}
func pilotFirstWage(t *testing.T, project, premium int) *pilgrimage {
	p := sideFounder(t, "sol", "oath", pilotAssayRoute)
	c := p.campaign
	pilotSalt(c)
	returnFromVale(p, "alden", "rook", "sol:wage_hours")
	pilotWage(c, project)
	pilotLadle(c)
	returnFromCourt(p, "Tav’s first order")
	paydayTrip(c, project, premium, false)
	return p
}

func TestPilotCloisterReturn(t *testing.T) {
	p := pilotFirstWage(t, 2, 3)
	c := p.campaign
	earnEliteInvitation(p, "Tav's first wage")
	treasurerFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Hollow bell")
}

func TestCloisterReturnPaths(t *testing.T) {
	sidePaths(t, "sol", "side_payday_shop", "side_treasurer_")
	sidePaths(t, "sol", "side_payday_board", "side_payday_seat")
	sidePaths(t, "sol", "side_payday_table", "side_payday_token")
}

func TestCloisterReturnRecount(t *testing.T) {
	f := contractParty(t, "sol")
	d := f.homelandElites["hollow_treasurer"]
	e := &foeState{Trial: &eliteAttempt{}}
	north := f.place(d.Marks[0]).point
	f.Members[f.Leader] = north
	d.impact(f, e, north)
	if e.Trial.Last != 0 || e.Trial.Open > 0 {
		t.Fatal("failed dodge received weight")
	}
	f.Members[f.Leader] = f.place(d.Hunt.Site).point
	d.impact(f, e, north)
	f.Members[f.Leader] = north
	d.update(f, e, .1)
	f.Members[f.Leader] = f.place(d.Marks[3]).point
	d.update(f, e, .1)
	if e.Trial.Last != 2 || e.Trial.Open > 0 {
		t.Fatal("low pan credited")
	}
	d.update(f, e, d.Interval)
	if e.Remaining == 0 || e.Trial.Last != -1 {
		t.Fatal("late delivery did not call hammer")
	}
}
