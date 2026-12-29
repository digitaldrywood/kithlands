package main

import "testing"

func TestFenReturn(t *testing.T) {
	for route := 1; route <= 2; route++ {
		c := eliteFixture(t, "oren", "grovewalk_hinges", 8, false)
		c.f.questItem("grovewalk_design", route)
		winterTrip(c, route, route, true)
	}
}
func winterTrip(c *campaign, route, nest int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:oren:side_winter")
	s := newHomelandPilot(c, "H08", "oren", "side_winter_", "sedge", false)
	s.offer("side_winter", 8)
	c.turn("story:leave")
	c.turn("pin:side_winter")
	walkToFerry(c)
	c.visit("brine_down")
	s.say("chart", 0)
	if route == 1 {
		s.say("scar", 1)
	}
	s.say("stump", 0)
	if route == 2 {
		s.say("scar", 1)
	}
	if retry {
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		s.say("chart", 2)
		if c.v.Side["side_winter"].(winterView).Step != 2 {
			c.fail("wrong walker accepted")
		}
	}
	s.say("chart", 1)
	s.say("ridge", 0)
	s.say("nest", 0)
	s.say("nest", nest-1)
	c.visit("rowan_back")
	c.visit("camp")
	c.turn("story:visit:oren:side_winter")
	beds := []string{"willow", "shingle"}
	if retry {
		s.say(beds[2-nest], 2-route)
		if c.v.Side["side_winter"].(winterView).Step != 6 {
			c.fail("ignored roof decision")
		}
	}
	s.say(beds[2-nest], route-1)
	site := beds[nest-1]
	s.say(site, nest-1)
	s.say(site, 0)
	s.finish("side_winter")
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	if v := c.v.Side["side_winter"].(winterView); v.Nest != nest || !v.Returned || v.Prints != 3 {
		c.fail("missing shelter")
	}
	action := "use:side_winter_" + site
	c.approachQuest(action)
	c.tick(action)
	if c.v.Message == "" {
		c.fail("elder silent")
	}
}
func TestFenReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "oren", "grovewalk_hinges", 10, solo)
		grazerFight(c, solo)
	}
}
func grazerFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:oren:side_grazer")
	s := newHomelandPilot(c, "H08", "oren", "side_grazer_", "kip", false)
	s.offer("side_grazer", 10)
	s.say("cord", 0)
	if wipe {
		eliteWipe(c, "iron_grazer")
	}
	eliteClear(c, "iron_grazer", func(e *foeState) point {
		v := c.v.Side["side_grazer"].(eliteView)
		return c.f.place("side_grazer_" + []string{"mud", "willow", "ash"}[v.Last]).point
	})
	s.say("hull", 0)
	s.finish("side_grazer")
	if !c.v.Side["side_grazer"].(eliteView).Trophy {
		c.fail("missing carapace")
	}
}
func pilotWinterRefuge(t *testing.T, design, nest int) *pilgrimage {
	p := sideFounder(t, "oren", "cleave", pilotReedwayRoute)
	c := p.campaign
	pilotSnails(c)
	returnFromVale(p, "rook", "mira", "oren:grovewalk_roofs")
	pilotGrovewalk(c, design)
	chairTrip(c, false)
	returnFromCourt(p, "Shingle Row")
	winterTrip(c, design, nest, false)
	return p
}

func TestPilotFenReturn(t *testing.T) {
	p := pilotWinterRefuge(t, 2, 1)
	c := p.campaign
	earnEliteInvitation(p, "Wintering ground")
	grazerFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Nel’s prow")
}

func TestFenReturnRush(t *testing.T) {
	f := contractParty(t, "oren")
	d := f.homelandElites["iron_grazer"]
	e := &foeState{Trial: &eliteAttempt{}}
	hit := func(i int, clear bool) {
		p := f.place(d.Marks[i]).point
		e.point = p
		f.Members[f.Leader] = p
		if clear {
			f.Members[f.Leader] = p.add(point{X: d.Radius + 1})
		}
		d.impact(f, e, p)
	}
	hit(1, true)
	hit(0, false)
	if e.Trial.Last != 0 || e.Trial.Open > 0 {
		t.Fatal("dry trap or standing in charge credited")
	}
	hit(0, true)
	hit(2, true)
	if e.Trial.Last != 0 || e.Trial.Open > 0 {
		t.Fatal("wrong pot did not shed mud")
	}
	hit(0, true)
	hit(1, true)
	if e.Trial.Hits != 1 || e.Trial.Open != d.Window {
		t.Fatal("flagged pot did not open shell")
	}
}
