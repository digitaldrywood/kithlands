package main

import "testing"

func TestGalleryReturn(t *testing.T) {
	for route := 1; route <= 2; route++ {
		c := eliteFixture(t, "vara", "hearing_order", 8, false)
		c.f.questItem("hearing_route", route)
		appealTrip(c, route, true)
	}
}
func appealTrip(c *campaign, route int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:vara:side_appeal")
	s := newHomelandPilot(c, "H07", "vara", "side_appeal_", "tess", false)
	s.offer("side_appeal", 8)
	c.turn("story:leave")
	c.turn("pin:side_appeal")
	s.say("bollard", 0)
	if route == 1 {
		s.say("log", 0)
	}
	s.say("buoy", 0)
	if retry {
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		s.say("winch", 0)
		if c.v.Side["side_appeal"].(appealView).Record&1 != 0 {
			c.fail("wrong rope accepted")
		}
	}
	s.say("winch", 1)
	if route == 2 {
		s.say("log", 0)
	}
	s.say("bunk", 1)
	c.visit("camp")
	c.turn("story:visit:vara:side_appeal")
	site := []string{"horn", "copy"}[route-1]
	if retry {
		s.say(site, 0)
		if c.v.Side["side_appeal"].(appealView).Step != 3 {
			c.fail("bad translation")
		}
	}
	s.say(site, route)
	s.say("seal", 0)
	s.say("seal", route-1)
	s.finish("side_appeal")
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	if v := c.v.Side["side_appeal"].(appealView); v.Seal != route || !v.Filed || v.Record != 7 {
		c.fail("missing seal")
	}
}
func TestGalleryReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "vara", "hearing_order", 10, solo)
		counselFight(c, solo)
	}
}
func counselFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:vara:side_counsel")
	s := newHomelandPilot(c, "H07", "vara", "side_counsel_", "lyss", false)
	s.offer("side_counsel", 10)
	s.say("bar", 0)
	if wipe {
		eliteWipe(c, "silver_advocate")
	}
	eliteClear(c, "silver_advocate", func(e *foeState) point {
		v := c.v.Side["side_counsel"].(eliteView)
		if e.Remaining > 0 || v.Last == 0 {
			return e.point
		}
		return c.f.place("side_counsel_" + []string{"west", "north", "east", "south"}[v.Last-1]).point
	})
	s.say("boss", 0)
	s.finish("side_counsel")
	if !c.v.Side["side_counsel"].(eliteView).Trophy {
		c.fail("missing buckler")
	}
}
func pilotAnchorAppeal(t *testing.T, route int) *pilgrimage {
	p := sideFounder(t, "vara", "frost", pilotTestimonyRoute)
	c := p.campaign
	pilotWhisper(c)
	returnFromVale(p, "alden", "mira", "vara:hearing_tube_test")
	pilotHearing(c, route)
	pilotMasks(c)
	returnFromCourt(p, "Public hearing")
	appealTrip(c, route, false)
	return p
}

func TestPilotGalleryReturn(t *testing.T) {
	p := pilotAnchorAppeal(t, 2)
	c := p.campaign
	earnEliteInvitation(p, "Jory's case")
	counselFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Court behind the glass")
}

func TestGalleryReturnShadow(t *testing.T) {
	f := contractParty(t, "vara")
	d := f.homelandElites["silver_advocate"]
	e := &foeState{Trial: &eliteAttempt{Last: 2}}
	p := f.place(d.Marks[1]).point
	f.Members[f.Leader] = p
	d.impact(f, e, p)
	if e.Trial.Open != 0 || e.Trial.Last == 2 {
		t.Fatal("standing under gavel opened shield")
	}
	f.Members[f.Leader] = p.add(point{Z: d.Radius + 1})
	d.impact(f, e, p)
	if e.Trial.Open != 0 {
		t.Fatal("stale shadow opened shield")
	}
	target := f.place(d.Marks[e.Trial.Last-1]).point
	f.Members[f.Leader] = target.add(point{Z: d.Radius + 1})
	d.impact(f, e, target)
	if e.Trial.Open != d.Window || e.Trial.Hits != 1 {
		t.Fatal("clean dodge failed")
	}
}
