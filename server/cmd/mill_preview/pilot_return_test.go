package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotReturn(t *testing.T) {
	if os.Getenv("KITHLANDS_RETURN") != "1" {
		t.Skip("set KITHLANDS_RETURN=1 for the complete Weir return")
	}
	for i, name := range []string{"families", "ferrymen"} {
		t.Run(name, func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			pilotLesson(c)
			pilotSupply(c)
			c.visit("camp")
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "return.json"), bonds: 1}
			p.checkpoint("First supplies")
			c.collectNearby = true
			for _, id := range []string{"rook", "mira"} {
				p.visit("camp")
				p.recruit(id)
			}
			p.orders()
			p.route("market", "buy:mint", "millrace")
			p.vale()
			p.report("Road to the Weir")
			p.visit("camp")
			c.turn("tracking:off")
			c.turn("story:visit:alden")
			pilotVote(c, i+1)
			c.turn("story:leave")
			p.checkpoint("Return to the Vale")
			if !c.v.HideObjective || c.f.Marks["shift_crew"] != i+1 {
				c.fail("lost watch decision or tracking state")
			}
			next := int(healer)
			c.input(fieldCommand{Leader: &next})
			if c.f.Leader != next {
				c.fail("healer handoff failed")
			}
			pilotToll(c, i+1)
			p.checkpoint("Return to camp")
			if c.f.Leader != next || !c.v.HideObjective || c.f.Marks["toll:claimant"] != i+1 || c.f.Marks["shift_crew"] != i+1 {
				c.fail("lost claimant, crew, tracking or leader")
			}
			next = 0
			c.input(fieldCommand{Leader: &next})
			if c.f.Leader != 0 || c.wipes > 0 {
				c.fail("return to founder")
			}
		})
	}
}
