package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPilotTideSide(t *testing.T) {
	p := sideFounder(t, "fenn", "barrier", pilotConchRoute)
	c := p.campaign
	pilotShutters(c)
	sideVale(p, "fenn", "choir_room")
	q := newHomelandPilot(c, "H06", "fenn", "choir_", "board", false)
	q.offer("choir_room", 4)
	gauge := q.open("gauge")
	_, reading, _ := strings.Cut(gauge.Clue, "\n")
	var used int
	if _, err := fmt.Sscanf(reading, "Used · %d", &used); err != nil || used < 7 || used > 9 {
		c.fail("no gauge")
	}
	c.turn("reply:" + gauge.Replies[9-used].ID)
	q.say("bell", 1)
	q.say("pipe", 2)
	q.say("bass", 0)
	q.finish("choir_room")
	pilotPearl(c)
	sideReceipt(p, "fenn", "side_pearl", "side_beat", "pulse_glass")
}
func TestTideSidePaths(t *testing.T) { sidePaths(t, "fenn", "side_beat_", "side_pearl_") }

func TestTideSideReversal(t *testing.T) {
	f := contractParty(t, "fenn")
	f.questItem("done:conch_bubbles", 1)
	f.questItem("done:choir_room", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:fenn:side_beat")
	b := newHomelandPilot(c, "H06", "fenn", "side_beat_", "nell", false)
	b.offer("side_beat", 3)
	b.say("drum", 0)
	b.say("shutters", 0)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "Bar") {
		c.fail("missing shutter hint")
	}
	watchReturnReply(c, "side_beat_shutters", 1)
	b.say("drum", 0)
	if c.v.Side["side_beat"].(beatView).Count != 1 {
		c.fail("drum replay lost correct beat")
	}
	r := newHomelandPilot(c, "H06", "fenn", "side_pearl_", "diver", false)
	r.offer("side_pearl", 5)
	r.say("last", 0)
	r.say("middle", 0)
	r.say("first", 0)
	r.say("middle", 0)
	if _, ok := f.siteAction(f.place("side_pearl_cage")); ok {
		c.fail("empty cage usable")
	}
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:fenn:side_pearl")
	if c.v.Side["side_pearl"].(pearlView).Flow != 1 {
		c.fail("reversal lost on save")
	}
	r.say("middle", 0)
	r.say("cage", 0)
	r.finish("side_pearl")
}

func pilotShutters(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:fenn:side_beat")
	b := newHomelandPilot(c, "H06", "fenn", "side_beat_", "nell", false)
	b.offer("side_beat", 3)
	b.say("drum", 0)
	for _, v := range []int{1, 0, 0, 1} {
		b.say("shutters", v)
	}
	b.say("nell", 1)
	b.finish("side_beat")
}

func pilotPearl(c *campaign) {
	c.t.Helper()
	r := newHomelandPilot(c, "H06", "fenn", "side_pearl_", "diver", false)
	r.offer("side_pearl", 5)
	for i, site := range []string{"first", "middle", "last"} {
		r.say(site, 0)
		if c.v.Side["side_pearl"].(pearlView).Flow != i+1 {
			c.fail("pearl stopped early")
		}
	}
	r.say("cage", 0)
	ore, amber := c.f.count("silver"), c.f.count("amber")
	r.finish("side_pearl")
	if c.f.count("silver") != ore+2 || c.f.count("amber") != amber+1 {
		c.fail("lost amber or silver")
	}
}
