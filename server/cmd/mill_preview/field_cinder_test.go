package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestCinder(t *testing.T) {
	for route := 1; route <= 2; route++ {
		for _, hard := range []bool{false, true} {
			t.Run(fmt.Sprintf("route%d/live%t", route, hard), func(t *testing.T) {
				c := eliteFixture(t, "rook", "flue_choice", 7, route == 1)
				c.f.questItem("flue_route", route)
				c.turn("story:visit:rook:side_cinder")
				pilotCinder(c, route, hard, true)
			})
		}
	}
}

func TestCinderThroughFlue(t *testing.T) {
	if os.Getenv("KITHLANDS_CINDER_ORCHARD") == "" {
		t.Skip("set KITHLANDS_CINDER_ORCHARD to play through nursery and flue")
	}
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "rook"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:rook"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotNursery(c)
			pilotFlue(c, i+1)
			c.turn("story:leave")
			c.turn("story:visit:rook:side_cinder")
			pilotCinder(c, i+1, true, false)
		})
	}
}

func pilotCinder(c *campaign, route int, hard, exercise bool) {
	const id = "side_cinder"
	p := newHomelandPilot(c, "H02", "rook", id+"_", "seam", false)
	p.offer(id, 7)
	cold := 3 - route
	home := []string{"baths", "market"}[cold-1]
	near := []string{"wool", "tin"}[cold-1]
	far := []string{"hood", "plate"}[cold-1]
	state := func() cinderView { return c.v.Side[id].(cinderView) }
	save := func(label, site string) {
		if !exercise {
			return
		}
		at := c.f.place(p.prefix + site).point
		at.Z += 3
		yardFixture(c, fmt.Sprintf("cinder%d%t%s", route, hard, label), at)
	}
	reload := func() {
		v := state()
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		if state() != v {
			c.fail("charcoal changed on reload")
		}
	}
	if state().Cold != cold || p.row(id).Action != "use:"+p.prefix+home {
		c.fail("funded household got the return")
	}
	apples, rings := c.f.count("apple"), c.f.count("cider_rings")
	p.say(home, 0)
	p.say(near, 0)
	p.say(far, 0)
	save("source", "forge")
	if exercise {
		p.say("forge", 1)
		if hard {
			p.say(far, cold-1)
			if state().Heat > 0 || state().Wards != 0 || !strings.Contains(c.v.Message, "dark") {
				c.fail("wind did not extinguish coal")
			}
		} else {
			c.approachQuest("use:" + p.prefix + home)
			if state().Heat != 0 || state().Wards != 0 {
				c.fail("unguarded carry survived")
			}
		}
		reload()
	}
	fire := 1
	if hard {
		fire = 2
		p.say("forge", 1)
		card := p.open(far)
		v := state()
		if v.Heat <= 0 || v.Heat >= v.Limit || !strings.Contains(card.Question, "m left") {
			c.fail("distance gauge missing")
		}
		for range 10 {
			c.tick("")
		}
		if state() != v {
			c.fail("reading spent heat")
		}
		token := "reply:" + card.Replies[2-cold].ID
		c.turn(token)
		if state().Wards != 1 || state().Heat != v.Limit {
			c.fail("lost first windbreak")
		}
		reload()
		c.turn(token)
		if state().Wards != 1 {
			c.fail("stale shutter counted twice")
		}
		save("hood", far)
		p.say(near, cold-1)
		if state().Wards != 3 || state().Heat != v.Limit {
			c.fail("lost second windbreak")
		}
		reload()
		rings += 2
	} else {
		p.say("forge", 0)
	}
	save("home", home)
	p.say(home, 0)
	if state().Fire != fire || state().Done || state().Heat != 0 {
		c.fail("wrong hearth before handoff")
	}
	reload()
	p.finish(id)
	reload()
	save("result", home)
	if !state().Done || state().Fire != fire || c.f.count("apple") != apples+3 || c.f.count("cider_rings") != rings || c.f.PaidQuests[id].GearID != "" {
		c.fail("incorrect charcoal receipt")
	}
	c.approachQuest("use:" + p.prefix + home)
	c.tick("use:" + p.prefix + home)
	if c.v.Message == "" || c.f.count("apple") != apples+3 || c.f.count("cider_rings") != rings {
		c.fail("missing reunion or duplicated fruit")
	}
}

func TestCinderLeave(t *testing.T) {
	const id = "side_cinder"
	c := eliteFixture(t, "rook", "flue_choice", 6, false)
	c.f.questItem("flue_route", 2)
	if c.f.localInvitation("rook", id) != nil {
		t.Fatal("charcoal invitation before level seven")
	}
	c.f.awardXP(c.f.rules.Levels[6] - c.f.Progress.XP)
	row := c.f.localInvitation("rook", id)
	if row == nil || !row.Offer {
		t.Fatal("missing invitation at level seven")
	}
	c.turn(row.Action)
	p := newHomelandPilot(c, "H02", "rook", id+"_", "seam", false)
	p.offer(id, 7)
	p.say("baths", 0)
	p.say("wool", 0)
	p.say("hood", 0)
	p.say("forge", 1)
	old := p.open("hood")
	c.turn("reply:" + old.Replies[1].ID)
	if c.f.Marks[cinderHeat] == 0 || c.f.Marks[cinderWards] != 1 {
		c.fail("missing hot coal")
	}
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	row = c.f.localInvitation("rook", id)
	if row == nil || row.Offer || row.Ready || c.f.Marks[cinderHeat] != 0 || c.f.Marks[cinderWards] != 0 {
		c.fail("invalid incomplete journey")
	}
	c.turn(row.Action)
	if p.row(id).Action != "use:side_cinder_forge" {
		c.fail("no route back to Tess")
	}
	p.say("forge", 1)
	card := p.open("hood")
	c.turn("reply:" + old.Replies[1].ID)
	if c.f.Marks[cinderWards] != 0 {
		c.fail("old attempt used by new run")
	}
	c.turn("reply:" + card.Replies[1].ID)
	if c.f.Marks[cinderWards] != 1 {
		c.fail("restart failed")
	}
}
