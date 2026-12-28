package main

import "testing"

func TestMasterDivers(t *testing.T) {
	masterRoutes(t, "spring", []string{"alden", "mira", "fenn"}, pilotDivers)
}

func pilotDivers(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "two_floats_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	if f.signatures() {
		orders := f.profilePair(tank).Normal
		orders.Moves = []string{"guard", "slash"}
		c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[tank], Slot: "normal", Switch: "normal", Profile: &orders}})
	}
	c.visit("mill_span")
	for n, target := range []string{"bobbin_eel", "dive_eel"} {
		c.tick("")
		at := []point{{9, 17}, {8, 29}}[n]
		for j := range 500 {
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
			if j%30 == 0 {
				c.t.Log(j, e.point, e.HP, e.Remaining, e.Drill, f.anchor(), f.Target, c.v.Message, c.v.LessonActor)
			}
			switch {
			case n == 1 && liveBlast(e):
				c.input(fieldCommand{Go: true, point: point{8, e.AOEZ - 3}})
			case c.v.LessonActor != nil && c.v.LessonActor.CanTend && f.Cooldowns["mend"] <= 0:
				c.tick("mend")
			case f.anchor().dist(at) > .3 && len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: at})
			default:
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned rescue " + target)
		}
	}
	finishDrill(c, home, id, "warden", "CL09", start)
}

func TestMasterCurrent(t *testing.T) {
	f, d, q := trialMaster(t, "mira", "spring", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(f.place(d.Steps[0].Site).point)
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("early rescue")
	}
	e.Chasing = true
	e.Remaining, e.Radius = 3, 2
	f.CastID, f.CastTarget = "mend", e.ID
	f.finishCast()
	if e.Drill != q.ID {
		t.Fatal("hostile target replaced patient")
	}
	e.Chasing = false
	e.endWindup()
	armMaster(t, f, q)
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, []fieldRect{{point: point{3, 0}, W: 1, D: 8}})
	f.Members = [3]point{{6, 0}, {10, 0}, {0, 0}}
	if f.aidVisible(healer, tank) || f.mendLane(healer, striker) {
		t.Fatal("bad cover")
	}
	amount := f.mendAmounts(healer, 20, true, false)
	if amount != [3]int{42, 0, 42} {
		t.Fatal("wrong reach", amount)
	}
	f.Progress.HP[tank] = 50
	preview := f.projectMend(healer, false, "")
	f.castMend(20, false)
	if preview[tank] == 0 || f.Progress.HP[tank] != 50+preview[tank] {
		t.Fatal("forecast", preview, f.Progress.HP)
	}
	delete(f.Marks, q.Event+":stance")
	if restored := f.mendAmounts(healer, 20, true, false); restored != [3]int{0, 0, 56} {
		t.Fatal("retained after switch", restored)
	}
}
