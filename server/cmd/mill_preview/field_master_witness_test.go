package main

import "testing"

func TestMasterWitness(t *testing.T) {
	masterRoutes(t, "oath", []string{"alden", "rook", "brin", "sol"}, pilotWitness)
}

func pilotWitness(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "stile_witness_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	if f.signatures() {
		orders := f.profilePair(tank).Normal
		orders.Moves = []string{"guard", "slash"}
		c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[tank], Slot: "normal", Switch: "normal", Profile: &orders}})
	}
	for n, target := range []string{"lane_archer", "ferry_archer"} {
		c.tick("")
		at := []point{{-10, 25.5}, {-17.5, 36}}[n]
		for j := range 620 {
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
			case c.v.LessonActor != nil && f.anchor().dist(at) < .35 && c.v.LessonActor.CanTend && f.Cooldowns["mend"] <= 0:
				c.tick("mend")
			case f.anchor().dist(at) > .3 && len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: at})
			default:
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned cover " + target)
		}
	}
	finishDrill(c, home, id, "warden", "CL12", start)
}

func TestMasterSolemnVow(t *testing.T) {
	f, d, q := trialMaster(t, "sol", "oath", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(point{-10, 22.5})
	e.Chasing = true
	e.Remaining, e.Radius = 2, 2
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("shield from behind")
	}
	f.warp(point{-10, 25.5})
	f.castMend(20, false)
	if e.Drill != "cover:"+q.ID {
		t.Fatal("missing cover", e.Drill)
	}
	f.warp(point{-10, 22.5})
	f.rescueImpact(e, 0)
	if e.Drill != "" {
		t.Fatal("abandoned post")
	}
	e.Chasing = false
	e.endWindup()
	initial := f.veilDuration(healer)
	if f.intercedeDamage(40) != 20 {
		t.Fatal("normal mitigation")
	}
	armMaster(t, f, q)
	f.Progress.HP[tank] = 23
	f.castMend(20, false)
	if f.veilDuration(healer) != initial-2 || f.Cooldowns["intercede:alden"] != initial-2 || f.absorbIntercede(tank, 40) != 12 || f.absorbIntercede(tank, 40) != 40 {
		t.Fatal("wrong vow", initial, f.veilDuration(healer), f.Cooldowns)
	}
}
