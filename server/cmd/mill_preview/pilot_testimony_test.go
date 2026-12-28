package main

import "testing"

func TestTestimonyEarly(t *testing.T) {
	pilotLocalClasses(t, "vara", []string{"frost", "leech", "barrier", "song"}, pilotTestimonyRoute)
}
func pilotTestimony(c *campaign) { pilotTestimonyRoute(c, false) }
func pilotTestimonyRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B07", "vara", "testimony_", "board", early)
	job := c.f.hero("vara").ClassID
	p.offer("testimony_watch", 1)
	if job == "song" {
		p.say("steps", 0)
		p.say("arch", 0)
	} else {
		p.say("arch", 0)
		p.say("steps", 0)
	}
	p.say("mirror", 0)
	if c.v.Testimony == nil || c.v.Testimony.Delay <= 0 || c.v.Testimony.Heard {
		c.fail("mirror did not delay its answer")
	}
	for range 45 {
		if c.v.Testimony.Heard {
			break
		}
		c.tick("")
	}
	p.say("mirror", 1)
	p.finish("testimony_watch")
	p.offer("testimony_frost", 2)
	p.say("mirror", 0)
	if job == "leech" || c.f.Lineup[c.f.Leader] != "vara" {
		p.say("loom", 1)
	} else {
		p.say("mirror", 0)
	}
	if !c.v.Testimony.Fixed {
		c.fail("lost frost print")
	}
	p.say("cell", 1)
	p.say("dais", 0)
	p.finish("testimony_frost")
	p.offer("testimony_mouth", 3)
	p.recover()
	p.say("mirror", 0)
	if c.v.Testimony.Angle != 1 || c.v.Testimony.Exposed {
		c.fail("wrong mirror angle")
	}
	p.say("mirror", 2)
	p.battle("testimony_mouth", "echo", func() bool { return c.v.Testimony.Quiet })
	p.say("cell", 0)
	p.finish("testimony_mouth")
	if !c.v.Testimony.Freed || c.v.QuestHosts["testimony_board"] != "" {
		c.fail("missing voice or stale offer")
	}
}
