package main

import (
	"strings"
	"testing"
)

func TestPilotOrchardSide(t *testing.T) {
	p := sideFounder(t, "rook", "flame", pilotNurseryRoute)
	c := p.campaign
	c.turn("story:visit:rook:side_glass")
	pilotGlass(c)
	sideVale(p, "rook", "flue_mortar")
	m := newHomelandPilot(c, "H02", "rook", "flue_", "board", false)
	m.offer("flue_mortar", 4)
	m.say("mason", 0)
	m.say("mason", 0)
	m.say("north", 0)
	m.say("south", 1)
	m.say("arch", 0)
	m.finish("flue_mortar")
	n := newHomelandPilot(c, "H02", "rook", "side_newts_", "keeper", false)
	n.offer("side_newts", 5)
	n.say("dust", 1)
	n.say("gully", 0)
	n.say("bark", 0)
	n.say("kiln", 1)
	n.say("den", 0)
	n.finish("side_newts")
	sideReceipt(p, "rook", "side_glass", "side_newts", "newt_print")
}

func pilotGlass(c *campaign) {
	c.t.Helper()
	a := newHomelandPilot(c, "H02", "rook", "side_glass_", "grower", false)
	a.offer("side_glass", 3)
	for _, tree := range []string{"russet", "gold", "red"} {
		for range 2 {
			a.say(tree, 0)
			card := a.open(tree)
			selected := 0
			if strings.Contains(card.Clue, "rainbow") || strings.Contains(card.Clue, "straight sides") {
				selected = 1
			}
			c.turn("reply:" + card.Replies[selected].ID)
		}
	}
	fruit, honey := c.f.count("apple"), c.f.count("honey")
	a.finish("side_glass")
	if c.f.count("apple") != fruit+4 || c.f.count("honey") != honey+1 || c.v.Side["side_glass"].(glassView).Glass != 2 {
		c.fail("orchard split incorrect")
	}
}

func TestOrchardSideRecovery(t *testing.T) {
	f := contractParty(t, "rook")
	if f.storyAction("story:visit:rook:side_glass") {
		t.Fatal("premature invitation")
	}
	f.questItem("done:nursery_seam", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:rook:side_glass")
	a := newHomelandPilot(c, "H02", "rook", "side_glass_", "grower", false)
	a.offer("side_glass", 3)
	a.say("red", 0)
	stale := watchReturnReply(c, "side_glass_red", 0)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "Look again") {
		c.fail("no retry for missed splinter")
	}
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:rook:side_glass")
	if c.v.Side["side_glass"].(glassView).Lens != 1 || c.v.QuestHosts["side_newts_keeper"] != "" {
		c.fail("lost lens or premature newts")
	}
	a.say("red", 1)
	c.turn(stale)
	if c.v.Side["side_glass"].(glassView).Sorted != 1 {
		c.fail("stale apple sorted")
	}
}

func TestOrchardSidePaths(t *testing.T) {
	sidePaths(t, "rook", "side_glass_", "side_newts_")
}
