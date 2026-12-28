package main

import "testing"

func TestPilotFenSide(t *testing.T) {
	p := sideFounder(t, "oren", "cleave", pilotReedwayRoute)
	c := p.campaign
	pilotSnails(c)
	sideVale(p, "oren", "grovewalk_roofs")
	q := newHomelandPilot(c, "H08", "oren", "grovewalk_", "board", false)
	q.offer("grovewalk_roofs", 4)
	q.say("rule", 1)
	for i, id := range []string{"nest", "bell", "sail", "sedge", "fern"} {
		q.say(id, i%2)
	}
	q.finish("grovewalk_roofs")
	chairTrip(c, false)
	sideReceipt(p, "oren", "side_snails", "side_chair", "")
	c.turn("story:visit:oren")
	checkChair(c, "west")
	c.turn("story:leave")
}

func TestFenSidePaths(t *testing.T) { sidePaths(t, "oren", "side_snails_", "side_chair_") }

func TestFenSideDryRoots(t *testing.T) {
	f := contractParty(t, "oren")
	f.questItem("done:grovewalk_roofs", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:oren:side_chair")
	chairTrip(c, true)
	checkChair(c, "east")
}
func chairTrip(c *campaign, dry bool) {
	c.t.Helper()
	r := newHomelandPilot(c, "H08", "oren", "side_chair_", "keeper", false)
	r.offer("side_chair", 5)
	r.say("living", 1)
	r.say("sling", 0)
	r.say("living", 1)
	r.say("basin", 0)
	r.say("basin", 0)
	if dry {
		for range 340 {
			c.tick("")
		}
		if v := c.v.Side["side_chair"].(chairView); v.Left > 0 || v.Planted || c.f.sideRest() != "" {
			c.fail("stale wet sling")
		}
		r.say("basin", 0)
		r.say("basin", 1)
		r.say("east", 0)
	} else {
		r.say("west", 0)
	}
	if c.f.sideRest() != "" {
		c.fail("premature rest")
	}
	r.finish("side_chair")
}

func checkChair(c *campaign, id string) {
	c.t.Helper()
	action := "use:side_chair_" + id
	c.approachQuest(action)
	c.turn(action)
	if c.f.sideRest() == "" || c.v.RestArea == "" {
		c.fail("missing planted chair")
	}
}

func pilotSnails(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:oren:side_snails")
	s := newHomelandPilot(c, "H08", "oren", "side_snails_", "lessor", false)
	s.offer("side_snails", 3)
	s.say("basket", 0)
	beds := []string{"wet", "shade", "sun"}
	for i, id := range beds {
		s.say(id, i)
	}
	for i, id := range beds {
		c.approachQuest("use:side_snails_" + id)
		for range 155 {
			if c.v.Side["side_snails"].(snailView).Left[i] <= 0 {
				break
			}
			c.tick("")
		}
		s.say(id, 0)
	}
	s.say("lessor", 0)
	a, b := c.f.count("sage"), c.f.count("honey")
	s.finish("side_snails")
	if c.f.count("sage") != a+2 || c.f.count("honey") != b+1 {
		c.fail("missing rent")
	}
}
