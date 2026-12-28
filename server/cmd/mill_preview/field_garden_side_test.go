package main

import (
	"strings"
	"testing"
)

func TestPilotGardenSide(t *testing.T) {
	p := sideFounder(t, "mira", "spring", pilotApiaryRoute)
	c := p.campaign
	pilotBowls(c)
	sideVale(p, "mira", "swarm_eaves_job")
	m := newHomelandPilot(c, "H03", "mira", "swarm_", "board", false)
	m.offer("swarm_eaves_job", 4)
	m.say("ribbon", 1)
	m.say("eaves", 0)
	m.say("shutters", 0)
	m.finish("swarm_eaves_job")
	pilotWasps(c)
	sideReceipt(p, "mira", "side_bowls", "side_wasps", "bee_veil")
}

func TestGardenSidePaths(t *testing.T) {
	sidePaths(t, "mira", "side_bowls_", "side_wasps_")
}

func TestGardenSideRecovery(t *testing.T) {
	f := contractParty(t, "mira")
	f.questItem("done:swarm_eaves_job", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:mira:side_wasps")
	w := newHomelandPilot(c, "H03", "mira", "side_wasps_", "fen", false)
	w.offer("side_wasps", 5)
	w.say("west", 1)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "sour") {
		c.fail("missing fruit hint")
	}
	watchReturnReply(c, "side_wasps_west", 0)
	if _, ok := c.f.siteAction(c.f.place("side_wasps_case")); ok {
		c.fail("unguarded satchel with one wasp")
	}
	w.say("east", 1)
	stale := "reply:" + w.open("case").Replies[0].ID
	for range 300 {
		if c.v.Side["side_wasps"].(waspView).Feeding[1] <= 0 {
			break
		}
		c.tick("")
	}
	c.turn(stale)
	if c.v.Side["side_wasps"].(waspView).Recovered {
		c.fail("expired window allowed stale retrieval")
	}
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:mira:side_wasps")
	w.say("west", 0)
	w.say("east", 1)
	w.say("case", 0)
	for range c.f.freeSpaces(companyBag) {
		c.f.rollGear("", 1)
	}
	count := c.f.count("apple")
	w.say("fen", 0)
	if c.f.done("side_wasps") || c.f.count("apple") != count {
		c.fail("full bag partially paid mixed reward")
	}
	c.f.Equipment = c.f.Equipment[:len(c.f.Equipment)-1]
	w.finish("side_wasps")
	if c.f.count("apple") != count+3 {
		c.fail("apples lost on retry")
	}
}

func pilotBowls(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:mira:side_bowls")
	b := newHomelandPilot(c, "H03", "mira", "side_bowls_", "elf", false)
	b.offer("side_bowls", 3)
	for range 3 {
		card := b.open("cards")
		choice := 0
		if strings.Contains(card.Clue, "pine") {
			choice = 1
		} else if strings.Contains(card.Clue, "frond") {
			choice = 2
		}
		c.turn("reply:" + card.Replies[choice].ID)
		b.say([]string{"milk", "roots", "pears"}[choice], 0)
	}
	wraps := c.f.count("mint_wrap")
	b.finish("side_bowls")
	if c.f.count("mint_wrap") != wraps+1 || c.v.Side["side_bowls"].(bowlView).Dressed != 7 {
		c.fail("missing mint wrap")
	}
}

func pilotWasps(c *campaign) {
	c.t.Helper()
	w := newHomelandPilot(c, "H03", "mira", "side_wasps_", "fen", false)
	w.offer("side_wasps", 5)
	fruit := c.f.count("apple")
	w.say("east", 1)
	w.say("west", 0)
	w.say("case", 0)
	w.finish("side_wasps")
	if c.f.count("apple") != fruit+3 || !c.v.Side["side_wasps"].(waspView).Recovered {
		c.fail("satchel reward missing")
	}
}
