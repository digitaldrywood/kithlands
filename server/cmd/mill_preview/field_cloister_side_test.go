package main

import (
	"strings"
	"testing"
)

func TestPilotCloisterSide(t *testing.T) {
	p := sideFounder(t, "sol", "oath", pilotAssayRoute)
	c := p.campaign
	pilotSalt(c)
	sideVale(p, "sol", "wage_hours")
	q := newHomelandPilot(c, "H09", "sol", "wage_", "board", false)
	q.offer("wage_hours", 4)
	q.say("cook", 0)
	q.say("veteran", 0)
	q.say("rota", 1)
	q.finish("wage_hours")
	pilotLadle(c)
	sideReceipt(p, "sol", "side_salt", "side_ladle", "")
}

func TestCloisterSidePaths(t *testing.T) { sidePaths(t, "sol", "side_salt_", "side_ladle_") }
func TestCloisterSideNewCord(t *testing.T) {
	f := contractParty(t, "sol")
	f.questItem("done:wage_hours", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:sol:side_ladle")
	l := newHomelandPilot(c, "H09", "sol", "side_ladle_", "cook", false)
	l.offer("side_ladle", 5)
	l.say("page", 0)
	l.say("knight", 0)
	l.say("shop", 0)
	l.say("frame", 1)
	l.say("page", 0)
	if c.v.Side["side_ladle"].(ladleView).Tested != 1 {
		c.fail("first trial lost")
	}
	l.say("knight", 0)
	if v := c.v.Side["side_ladle"].(ladleView); v.Peg != 0 || v.Tested != 0 {
		c.fail("mismatched heights combined")
	}
	l.say("frame", 3)
	l.say("shop", 1)
	l.say("frame", 0)
	l.say("knight", 0)
	l.say("page", 0)
	l.finish("side_ladle")
}

func TestCloisterSideRinse(t *testing.T) {
	f := contractParty(t, "sol")
	f.questItem("done:assay_wax", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:sol:side_salt")
	s := newHomelandPilot(c, "H09", "sol", "side_salt_", "caster", false)
	s.offer("side_salt", 3)
	s.say("font", 0)
	s.say("bird", 0)
	before := c.v.Side["side_salt"].(saltView)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:sol:side_salt")
	if c.v.Side["side_salt"].(saltView) != before || before.Cups != 1 || before.Rinsed != 1 {
		c.fail("lost water or evidence")
	}
	s.say("sun", 0)
	s.say("font", 0)
	s.say("leaf", 0)
	leak := c.v.Side["side_salt"].(saltView).Leak
	s.say("shelf", leak%3)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "drying sheets") {
		c.fail("mistagged a clean mould")
	}
	watchReturnReply(c, "side_salt_shelf", leak-1)
	s.say("shelf", 1)
	s.finish("side_salt")
	if c.v.Side["side_salt"].(saltView).Display != 2 {
		c.fail("lost mould decision")
	}
}

func pilotSalt(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:sol:side_salt")
	s := newHomelandPilot(c, "H09", "sol", "side_salt_", "caster", false)
	s.offer("side_salt", 3)
	s.say("font", 0)
	s.say("sun", 0)
	s.say("leaf", 0)
	if c.v.Side["side_salt"].(saltView).Cups != 0 || s.row("side_salt").Action != "use:side_salt_font" {
		c.fail("unexpected rinse")
	}
	s.say("font", 0)
	s.say("bird", 0)
	card := s.open("shelf")
	cracked := -1
	for i, line := range strings.Split(card.Clue, "\n")[1:] {
		if strings.Contains(line, "beads") {
			cracked = i
		}
	}
	if cracked < 0 || cracked >= len(card.Replies) {
		c.fail("unreadable drying sheets")
	}
	c.turn("reply:" + card.Replies[cracked].ID)
	s.say("shelf", 0)
	a, b := c.f.count("iron"), c.f.count("market_spice")
	s.finish("side_salt")
	if c.f.count("iron") != a+2 || c.f.count("market_spice") != b+1 {
		c.fail("missing payment for rinsing")
	}
}

func pilotLadle(c *campaign) {
	c.t.Helper()
	l := newHomelandPilot(c, "H09", "sol", "side_ladle_", "cook", false)
	l.offer("side_ladle", 5)
	l.say("knight", 0)
	l.say("page", 0)
	l.say("shop", 0)
	l.say("frame", 2)
	l.say("page", 0)
	l.say("knight", 0)
	food := c.f.count("barley_supper")
	l.finish("side_ladle")
	if c.f.count("barley_supper") != food+1 {
		c.fail("missing supper")
	}
}
