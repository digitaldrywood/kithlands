package main

import "testing"

func TestMasterSeedlings(t *testing.T) {
	masterRoutes(t, "bloom", []string{"mira", "kest", "oren"}, pilotSled)
}

func pilotSled(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "bare_root_" + home
	start := f.Elapsed
	c.visit("farmer")
	c.acceptQuest(id)
	if f.signatures() {
		orders := f.profilePair(tank).Normal
		orders.Moves = []string{"guard", "slash"}
		c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[tank], Slot: "normal", Switch: "normal", Profile: &orders}})
	}
	c.visit("mill_span")
	for n, target := range []string{"sedge_gall", "moss_gall"} {
		c.tick("")
		at := []point{{15, 36}, {29, 35}}[n]
		for j := range 760 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[f.Leader] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id || c.v.Combat && !e.Chasing && f.Target != target {
				c.fight()
				continue
			}
			if j%24 == 0 {
				c.t.Log(j, e.point, e.HP, e.Remaining, e.Drill, f.anchor(), f.Target, c.v.Message, c.v.LessonActor)
			}
			if liveBlast(e) {
				at = []point{{21, 36}, {23, 35}}[n]
			}
			switch {
			case c.v.LessonActor != nil && f.anchor().dist(at) < 1.75 && c.v.LessonActor.CanTend && f.Cooldowns["mend"] <= 0:
				c.tick("mend")
			case f.anchor().dist(at) > .3 && len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: at})
			default:
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned crossing " + target)
		}
	}
	finishDrill(c, home, id, "farmer", "CL11", start)
}

func TestMasterShoots(t *testing.T) {
	f, _, q := trialMaster(t, "oren", "bloom", healer)
	armMaster(t, f, q)
	f.Progress.HP[tank] = 20
	f.Members[healer] = point{}
	f.Members[tank] = point{1, 0}
	f.Cooldowns["disease:"+f.Lineup[tank]] = 2.1
	amounts := f.mendAmounts(healer, 20, true, false)
	if amounts[tank] != 22 {
		t.Fatal("initial heal", amounts)
	}
	f.castMend(20, false)
	hp := f.Progress.HP[tank]
	var party impactParty
	for _, at := range []float64{.3, 1, 1.1, 2.3, 3, 4} {
		party.previewGreen(f, at)
	}
	if party[tank].greenSpent != 3 || party[tank].recovered != 2*woundHealing(5, 30)+5 {
		t.Fatal("forecast", party[tank])
	}
	for range 90 {
		f.tickCooldowns(.05)
		f.greenTick(.05)
	}
	if f.Progress.HP[tank] != hp+party[tank].recovered {
		t.Fatal("pulses", hp, f.Progress.HP, party[tank])
	}
	f.castMend(20, false)
	f.resetActions()
	if f.Cooldowns[greenKey+f.Lineup[tank]] > 0 {
		t.Fatal("stale growth")
	}
}
