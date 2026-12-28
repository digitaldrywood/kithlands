package main

import "testing"

func TestPilotHunterPull(t *testing.T) {
	c := pilotFounder(t, "chain")
	f := c.f
	if !c.v.CanTrackEnemies || f.Progress.Size != 1 || f.activeLevel() < 3 {
		c.fail("expected a solo hunter in the Vale")
	}
	pass := f.place("slate_pass").point
	lookout := f.foe("slate")
	rigger := f.foe("mine")
	if lookout == nil || rigger == nil {
		c.fail("missing quarry patrol")
	}
	start, downs := f.Elapsed, c.downs
	approach := pass.add(point{X: 6})
	c.input(fieldCommand{Go: true, point: approach})
	for range 800 {
		if c.downs != downs || lookout.HP == 0 || rigger.HP == 0 {
			c.fail("lost a combatant before linking the patrol")
		}
		if lookout.Chasing && rigger.Chasing {
			break
		}
		switch {
		case c.v.Combat && !lookout.Chasing && !rigger.Chasing:
			c.fight()
		case len(f.path) == 0:
			c.input(fieldCommand{Go: true, point: approach, Target: lookout.ID})
		default:
			c.tick("")
		}
	}
	if !lookout.Chasing || !rigger.Chasing {
		c.fail("quarry patrol did not link")
	}
	t.Logf("Hunter linked %s and %s at %v after %.1fs HP=%d mana=%.1f", lookout.ID, rigger.ID, f.anchor(), f.Elapsed-start, f.Progress.HP[0], f.Mana[0])
	safe := pass.add(point{X: -16})
	c.input(fieldCommand{Go: true, point: safe, Action: "spark", Target: lookout.ID})
	for i := 0; i < 120 && c.v.Combat; i++ {
		if len(f.path) == 0 {
			c.input(fieldCommand{Go: true, point: safe})
		} else {
			c.tick("")
		}
	}
	if c.v.Combat || lookout.Chasing || rigger.Chasing || lookout.HP == 0 || rigger.HP == 0 || c.downs != downs {
		c.fail("hunter failed to break contact with both living guards")
	}
	c.input(fieldCommand{Go: true, point: f.anchor(), Target: "clear"})
	hp, mana := f.Progress.HP[0], f.Mana[0]
	supply := "water"
	if hp < c.v.Party[0].MaxHP {
		supply = "ration"
	}
	count := f.count(supply)
	c.tick("consume:" + supply)
	for i := 0; i < 110 && f.supply.Cast != ""; i++ {
		c.tick("")
	}
	if f.count(supply) != count-1 || f.supply.Cast != "" || c.v.Combat || c.downs != downs || (supply == "water" && f.Mana[0] <= mana) || (supply == "ration" && f.Progress.HP[0] <= hp) {
		c.fail("hunter failed to recover with " + supply)
	}
	t.Logf("Hunter recovered with %s at %v after %.1fs HP=%d→%d mana=%.1f→%.1f", supply, f.anchor(), f.Elapsed-start, hp, f.Progress.HP[0], mana, f.Mana[0])
	c.visit("warden")
	if !f.near(f.place("warden")) || c.downs != downs || c.v.Combat {
		c.fail("hunter failed to return to Elin")
	}
}
