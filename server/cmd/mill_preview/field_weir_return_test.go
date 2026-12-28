package main

import "testing"

func TestWeirReturn(t *testing.T) {
	for _, crew := range []int{1, 2} {
		c := eliteFixture(t, "alden", "shift_vote", 8, false)
		c.f.questItem("shift_crew", crew)
		c.turn("story:visit:alden:side_alarm")
		s := newHomelandPilot(c, "H01", "alden", "side_alarm_", "sella", false)
		s.offer("side_alarm", 8)
		c.turn("story:leave")
		c.turn("pin:side_alarm")
		if c.v.Pinned != "side_alarm" || s.row("side_alarm").Action != "use:side_alarm_wreck" {
			c.fail("lost road clue")
		}
		s.say("wreck", 0)
		c.f = reloadOrders(t, c.f)
		c.tick("")
		s.say("reeds", 1)
		c.visit("camp")
		c.turn("story:visit:alden:side_alarm")
		s.say("jig", 0)
		s.say("crew", 0)
		s.say("mast", 2-crew)
		s.finish("side_alarm")
		if _, ok := c.f.siteAction(c.f.place("side_alarm_mast")); !ok || !c.v.Side["side_alarm"].(alarmView).Raised {
			c.fail("mast missing")
		}
	}
}
func TestWeirReturnElite(t *testing.T) {
	for _, solo := range []bool{true, false} {
		c := eliteFixture(t, "alden", "shift_vote", 10, solo)
		c.turn("story:visit:alden:side_hook")
		s := newHomelandPilot(c, "H01", "alden", "side_hook_", "tully", false)
		s.offer("side_hook", 10)
		s.say("plank", 0)
		if solo {
			eliteWipe(c, "hook_venn")
		}
		eliteClear(c, "hook_venn", func(e *foeState) point {
			if e.Trial != nil && e.Trial.Last == 1 {
				return c.f.place("side_hook_east").point
			}
			return c.f.place("side_hook_west").point
		})
		s.say("chain", 0)
		s.finish("side_hook")
		if !c.v.Side["side_hook"].(eliteView).Trophy {
			c.fail("lost brass hook")
		}
	}
}
