package main

import (
	"strings"
	"testing"
)

func TestTideReturn(t *testing.T) {
	for venue := 1; venue <= 2; venue++ {
		c := eliteFixture(t, "fenn", "choir_verse", 8, false)
		c.f.questItem("choir_venue", venue)
		c.f.questItem("done:conch_crabs", 1)
		songTrip(c, venue, true)
		c.turn("story:leave")
		c.f = reloadOrders(t, c.f)
		c.tick("")
		walkToFerry(c)
		c.approachQuest("use:side_refrain_quay")
		c.tick("use:side_refrain_quay")
		v := c.v.Side["side_refrain"].(portSong)
		if v.Credit != venue || v.Playing == 0 || !v.Open || v.Source != "side_refrain_quay" || v.Voice != 1 {
			c.fail("the quay lost its signal or plaque")
		}
		want := [][]int{{1, 2, 3, 2, 3}, {1, 1, 3, 2, 3}}[venue-1]
		bars := 0
		for i := 0; i < 70 && v.Playing != 0; i++ {
			if v.Voice != want[v.Playing-1] {
				c.fail("wrong harbor note")
			}
			bars = max(bars, v.Playing)
			c.tick("")
			v = c.v.Side["side_refrain"].(portSong)
		}
		if bars != 5 || v.Playing != 0 {
			c.fail("incomplete refrain")
		}
	}
}
func songTrip(c *campaign, venue int, retry bool) {
	c.t.Helper()
	c.turn("story:visit:fenn:side_refrain")
	s := newHomelandPilot(c, "H06", "fenn", "side_refrain_", "yen", false)
	s.offer("side_refrain", 8)
	c.turn("story:leave")
	c.turn("pin:side_refrain")
	walkToFerry(c)
	s.say("quay", 0)
	for _, west := range []bool{venue == 1, venue != 1} {
		if west {
			s.say("cricket", 0)
			s.say("reed", 0)
		} else {
			s.say("chapel", 0)
			s.say("jar", 1)
		}
	}
	s.say("quay", 1)
	s.say("quay", venue-1)
	c.visit("brine_back")
	c.visit("camp")
	c.turn("story:visit:fenn:side_refrain")
	stairs := newHomelandPilot(c, "H06", "fenn", "choir_", "board", false)
	stairs.say("foot", 0)
	hall := []string{"west", "east"}[venue-1]
	s.say(hall, 0)
	state := func() portSong { return c.v.Side["side_refrain"].(portSong) }
	if retry {
		s.say("bass", 0)
		s.say("pipe", 0)
		if state().Note != 0 {
			c.fail("missed rehearsal still counted")
		}
		for i := 0; i < 400 && state().Left > 0; i++ {
			c.tick("")
		}
		s.say(hall, 0)
	}
	for i := 0; i < 5; i++ {
		site := strings.TrimPrefix(s.row("side_refrain").Action, "use:side_refrain_")
		s.say(site, 0)
		if state().Note != i+1 {
			c.fail("could not follow score")
		}
	}
	stairs.say("top", 0)
	s.finish("side_refrain")
	if !state().Open {
		c.fail("missing refrain")
	}
}
func TestTideReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "fenn", "choir_verse", 10, solo)
		brokerFight(c, solo)
	}
}
func brokerFight(c *campaign, wipe bool) {
	c.t.Helper()
	c.turn("story:visit:fenn:side_siphon")
	s := newHomelandPilot(c, "H06", "fenn", "side_siphon_", "rusk", false)
	s.offer("side_siphon", 10)
	s.say("chain", 0)
	if wipe {
		eliteWipe(c, "breath_broker")
	}
	eliteClear(c, "breath_broker", func(_ *foeState) point {
		row := s.row("side_siphon")
		return c.f.place(strings.TrimPrefix(row.Action, "use:")).point
	})
	s.say("spiral", 0)
	s.finish("side_siphon")
	if !c.v.Side["side_siphon"].(eliteView).Trophy {
		c.fail("horn missing")
	}
}
func pilotQuay(t *testing.T, venue int) *pilgrimage {
	p := sideFounder(t, "fenn", "barrier", pilotConchRoute)
	c := p.campaign
	pilotShutters(c)
	returnFromVale(p, "alden", "rook", "fenn:choir_room")
	pilotChoir(c, venue)
	pilotPearl(c)
	returnFromCourt(p, "Apprentices sing")
	songTrip(c, venue, false)
	return p
}

func TestPilotTideReturn(t *testing.T) {
	p := pilotQuay(t, 2)
	c := p.campaign
	earnEliteInvitation(p, "The Cricket horn")
	brokerFight(c, false)
	c.turn("story:leave")
	p.checkpoint("Breath vault")
}

func TestTideCurrent(t *testing.T) {
	c := eliteFixture(t, "fenn", "choir_verse", 10, false)
	c.turn("story:visit:fenn:side_siphon")
	s := newHomelandPilot(c, "H06", "fenn", "side_siphon_", "rusk", false)
	s.offer("side_siphon", 10)
	s.say("chain", 0)
	e := c.f.foe("breath_broker")
	for i := 0; i < 80 && (e.Trial == nil || e.Trial.Last == 0); i++ {
		eliteWalk(c, c.f.place("side_siphon_west").point)
	}
	c.input(fieldCommand{Go: true, point: c.f.anchor()})
	before := e.dist(c.f.anchor())
	for range 10 {
		c.tick("")
	}
	if before-e.dist(c.f.anchor()) < 1 || e.Trial.Last != 1 {
		c.fail("no inward current at the open valve")
	}
	for i := 0; i < 65 && e.Remaining <= 0; i++ {
		c.tick("")
	}
	if e.Remaining <= 0 || e.Trial.Last != 0 || e.Trial.Open > 0 {
		c.fail("missed vent did not trigger a pressure wave")
	}
}
