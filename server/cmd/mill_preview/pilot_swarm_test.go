package main

import (
	"slices"
	"testing"
)

func pilotSwarm(c *campaign, route int) {
	c.t.Helper()
	if c.f.errandID() != "mira" || c.f.activeLevel() < 6 || !c.f.done("apiary_quiet") || route < 1 || route > 2 {
		c.fail("expected level six visit to the restored hives")
	}
	p := newHomelandPilot(c, "H03", "mira", "swarm_", "board", false)
	p.offer("swarm_eaves_job", 4)
	p.say("ribbon", 1)
	p.say("eaves", 0)
	p.say("shutters", 0)
	if c.v.Swarm == nil || c.v.Swarm.Traced != 3 {
		c.fail("lost flight line")
	}
	n := len(c.f.Equipment)
	p.finish("swarm_eaves_job")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "head" || c.f.PaidQuests["swarm_eaves_job"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted hood")
	}
	p.offer("swarm_screen_job", 5)
	p.say("mason", 0)
	for i := range 3 {
		side := slices.Index([]string{"left", "center", "right"}, c.v.Swarm.Wind)
		if side < 0 {
			c.fail("no thread moving")
		}
		p.say("screen", side)
		if c.v.Swarm.Gust <= 0 || c.v.Swarm.Side != c.v.Swarm.Wind {
			c.fail("screen failed to move")
		}
		for range 45 {
			if c.v.Swarm.Gust <= 0 {
				break
			}
			c.tick("")
		}
		p.say("screen", 0)
		if c.v.Swarm.Bursts != i+1 {
			c.fail("clean screen not recorded")
		}
	}
	p.say("mason", 0)
	p.finish("swarm_screen_job")
	if !c.v.Swarm.Workshop {
		c.fail("missing pattern")
	}
	p.offer("swarm_common", 6)
	p.say("fork", route-1)
	if c.v.Swarm.Route != 0 {
		c.fail("spent the screen too early")
	}
	p.say("fork", 0)
	if route == 1 {
		p.say("arch", 0)
		p.say("shade", 1)
	} else {
		p.say("roof", 1)
		p.say("rail", 0)
	}
	p.say("meadow", 0)
	p.finish("swarm_common")
	if !c.v.Swarm.Open || !c.v.Swarm.Bloom || c.v.Swarm.Route != route || c.v.Swarm.Guided != 3 || c.v.QuestHosts["swarm_board"] != "" {
		c.fail("missing garden or stale offer")
	}
	if c.f.Gold >= 8 {
		gold, honey := c.f.Gold, c.f.count("honey")
		p.say("stall", 0)
		if c.f.Gold != gold-8 || c.f.count("honey") != honey+1 {
			c.fail("honey purchase failed")
		}
	}
}

func TestSwarmPilot(t *testing.T) {
	for i, name := range []string{"arch", "roof"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "mira"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:mira"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotApiary(c)
			pilotSwarm(c, i+1)
		})
	}
}
