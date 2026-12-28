package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotWeirSide(t *testing.T) {
	if os.Getenv("KITHLANDS_WEIR_SIDE") != "1" {
		t.Skip("set KITHLANDS_WEIR_SIDE=1 for both Weir errands")
	}
	c := pilotFounder(t, "cleave")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "weir.json"), prepared: true}
	c.turn("story:visit:alden:side_shirts")
	shirts := newHomelandPilot(c, "H01", "alden", "side_shirts_", "nan", false)
	shirts.offer("side_shirts", 3)
	shirts.say("middle", 0)
	shirts.say("west", 2)
	shirts.say("east", 1)
	shirts.say("road", 0)
	shirts.finish("side_shirts")
	c.turn("story:leave")
	p.checkpoint("Net yard")
	p.refit()
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	pilotToll(c, tollClerk)
	p.route("market", "buy:mint", "buy:brook")
	p.acceptQuest("soup")
	p.visit("hearth")
	p.learnSecondary("Cooking")
	p.route("make:broth", "warden", "quest:soup")
	p.visit("camp")
	if c.v.Level < 5 {
		c.fail("return before level five")
	}
	c.turn("story:visit:alden:shift_signs")
	pilotWarningSigns(c)
	c.turn("story:leave")
	p.checkpoint("Warning signs")
	c.turn("story:visit:alden:side_sieve")
	mill := newHomelandPilot(c, "H01", "alden", "side_sieve_", "pell", false)
	mill.offer("side_sieve", 5)
	mill.say("grate", 0)
	mill.say("wheel", 0)
	mill.say("bench", 0)
	mill.say("bench", 1)
	mill.say("bench", 0)
	mill.finish("side_sieve")
	c.turn("story:leave")
	p.checkpoint("Supper")
	if !p.f.done("side_sieve") || !p.f.done("side_shirts") || len(p.f.sideInvitations("alden")) != 0 || !p.f.done("shift_signs") || p.f.done("shift_key") {
		c.fail("wrong watch state after supper")
	}
}

func pilotWarningSigns(c *campaign) {
	c.t.Helper()
	for _, s := range []struct {
		site   string
		choice int
	}{{"ivo", 0}, {"lantern", 0}, {"neta", 0}, {"netb", 1}, {"netb", 0}, {"signpost", 1}, {"ivo", 0}} {
		watchReturnReply(c, "shift_"+s.site, s.choice)
	}
}
