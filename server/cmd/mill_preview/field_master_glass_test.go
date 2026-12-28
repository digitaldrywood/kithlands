package main

import "testing"

func TestMasterWagon(t *testing.T) {
	masterRoutes(t, "barrier", []string{"fenn", "vara"}, pilotAxle)
}

func pilotAxle(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "glass_axle_" + home
	start := f.Elapsed
	c.visit("shaft")
	c.acceptQuest(id)
	if f.signatures() {
		orders := f.profilePair(tank).Normal
		orders.Moves = []string{"guard", "slash"}
		c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[tank], Slot: "normal", Switch: "normal", Profile: &orders}})
	}
	for n, target := range []string{"brake_rat", "trace_rat"} {
		c.tick("")
		at := []point{{30, -35}, {15, -35}}[n]
		for j := range 400 {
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
			switch {
			case c.v.LessonActor != nil && c.v.LessonActor.CanTend && f.Cooldowns["mend"] <= 0:
				c.tick("mend")
			case f.anchor().dist(at) > .3 && len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: at})
			default:
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned shield " + target)
		}
	}
	finishDrill(c, home, id, "shaft", "CL10", start)
}

func TestMasterGlass(t *testing.T) {
	f, d, q := trialMaster(t, "fenn", "barrier", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(f.place(d.Steps[0].Site).point)
	e.Chasing = true
	e.Remaining, e.Radius = 4, 2
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("early cover")
	}
	e.Chasing = false
	e.endWindup()
	f.Shield = 0
	ordinary := f.veilDuration(healer)
	armMaster(t, f, q)
	e = &f.Foes[0]
	initial := f.incomingDamage(e, tank, 80, true, true)
	f.castMend(20, false)
	if f.Shield != ordinary-1 || f.Cooldowns[cutGlass] != f.Shield {
		t.Fatal("wrong protection", ordinary, f.Shield, f.Cooldowns)
	}
	f.Shield = 4
	bonus := f.incomingDamage(e, tank, 80, true, true)
	if bonus != (initial*60+50)/100 {
		t.Fatal("wrong mitigation", initial, bonus)
	}
	e.Remaining = 2
	var after impactSequence
	if amount := after.add(f, tank, e, 80, true); amount != initial {
		t.Fatal("extended by guard", amount)
	}
	e.Remaining = .45
	var now impactSequence
	if amount := now.add(f, tank, e, 80, true); amount != bonus {
		t.Fatal("forecast omitted barrier", amount)
	}
}
