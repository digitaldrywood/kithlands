package main

import "testing"

func TestOrchardReturn(t *testing.T) {
	for i, seat := range []string{"baths", "market"} {
		c := eliteFixture(t, "rook", "flue_choice", 8, false)
		c.f.questItem("flue_route", i+1)
		c.turn("story:visit:rook:side_cup")
		s := newHomelandPilot(c, "H02", "rook", "side_cup_", "potter", false)
		s.offer("side_cup", 8)
		c.turn("story:leave")
		c.turn("pin:side_cup")
		walkToFerry(c)
		c.visit("brine_down")
		c.visit("rowan_down")
		s.say("chart", 0)
		s.say("bluff", 0)
		c.f = reloadOrders(t, c.f)
		c.tick("")
		s.say("shale", 0)
		s.say("test", 1)
		c.visit("clinker_back")
		c.visit("camp")
		c.turn("story:visit:rook:side_cup")
		s.say("kiln", 0)
		if i == 0 {
			s.say("hot", 0)
			if c.v.Side["side_cup"].(cupView).Bands != 0 {
				c.fail("expected glaze to split")
			}
			s.say("kiln", 0)
		}
		for range 6 {
			v := c.v.Side["side_cup"].(cupView)
			if v.Bands == 5 {
				break
			}
			if v.Bands > 2 {
				s.say("cold", 0)
			} else {
				s.say("hot", 0)
			}
		}
		s.say(seat, 0)
		s.finish("side_cup")
		action := "use:side_cup_" + seat
		c.approachQuest(action)
		c.tick(action)
		if !c.v.Side["side_cup"].(cupView).Visitor {
			c.fail("cannot call Pip")
		}
	}
}
func TestOrchardReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "rook", "flue_choice", 10, solo)
		c.turn("story:visit:rook:side_shell")
		s := newHomelandPilot(c, "H02", "rook", "side_shell_", "ranger", false)
		s.offer("side_shell", 10)
		s.say("gate", 0)
		if solo {
			eliteWipe(c, "shell_whiteback")
		}
		eliteClear(c, "shell_whiteback", func(e *foeState) point {
			if e.Trial != nil && e.Trial.Last == 1 {
				return c.f.place("side_shell_east").point
			}
			return c.f.place("side_shell_west").point
		})
		s.say("plate", 0)
		s.finish("side_shell")
		checkEliteAttire(c, "side_shell", "whiteback_mantle")
	}
}
