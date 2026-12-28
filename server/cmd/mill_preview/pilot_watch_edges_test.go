package main

import "testing"

func TestWatchShiftPartyReturn(t *testing.T) {
	c := campaign{t: t, f: fresh(t), walkQuests: true, dodgeWarnings: true, low: 100}
	c.tick("")
	for _, hero := range []string{"alden", "rook", "mira"} {
		c.mission("story", hero)
	}
	c.turn("story:visit:alden")
	if c.v.Visiting != "alden" || len(c.v.Party) != 3 || c.v.Level < 3 {
		c.fail("unable to bring the party back for the watch")
	}
	for range c.f.freeSpaces(companyBag) {
		c.f.rollGear("", 1)
	}
	if !c.f.bagFull(companyBag) {
		c.fail("expected full company bag")
	}
	gear, food, flax := len(c.f.Equipment), c.f.count("ration"), c.f.count("flax")
	switched := false
	pilotWatchRoute(&c, func() {
		next := healer
		if c.v.Leader == next {
			c.fail("expected a different leader before rescue")
		}
		c.input(fieldCommand{Leader: &next})
		if c.v.Leader != next || c.v.Pinned != "shift_signal" {
			c.fail("lost control or tracking during rescue")
		}
		switched = true
		c.f = reloadOrders(t, c.f)
		c.tick("")
		if c.v.Leader != next || c.v.Guidance != "shift_signal" || c.v.Visiting != "alden" {
			c.fail("lost rescue after handoff and reload")
		}
	})
	if !switched || !c.f.done("shift_signal") || c.wipes != 0 {
		c.fail("rescue incomplete after leader switch")
	}
	c.turn("story:leave")
	back := reloadOrders(t, c.f)
	if back.Visiting != "" || !back.canSwap() || !back.done("shift_signal") || back.Pinned == "shift_signal" {
		c.fail("watch state lost on return to camp")
	}
	if back.count("ration") != food+2 || back.count("flax") != flax+3 || len(back.Equipment) != gear || back.freeSpaces(companyBag) != 0 {
		t.Fatalf("full bag after reload: rations %d→%d, flax %d→%d, gear %d→%d, free %d", food, back.count("ration"), flax, back.count("flax"), gear, len(back.Equipment), back.freeSpaces(companyBag))
	}
}
