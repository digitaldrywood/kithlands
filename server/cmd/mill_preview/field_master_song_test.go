package main

import (
	"math"
	"testing"
)

func TestMasterSong(t *testing.T) {
	masterRoutes(t, "song", []string{"brin", "fenn", "vara", "oren"}, pilotSong)
}

func pilotSong(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "hoof_time_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	c.visit("mill_span")
	for n, target := range []string{"cart_axe", "cart_rope"} {
		c.tick("")
		c.t.Log("approach", target, f.anchor(), f.Leader, c.v.Message)
		for j := range 600 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[f.Leader] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id || c.v.Combat && f.Target != target && !e.Chasing {
				c.fight()
				continue
			}
			at := point{24, -.75}
			if n == 1 {
				at = point{34, 5}
			}
			if f.Cooldowns["drill:"+id+":beat"] > 0 && e.Drill != "" {
				at.Z = 4 - at.Z
			}
			if j%40 == 0 {
				c.t.Log(j, e.point, e.HP, e.Remaining, e.Drill, f.anchor(), f.Target, c.v.Message)
			}
			if f.anchor().dist(at) > .16 {
				if len(f.path) == 0 || f.path[len(f.path)-1].dist(at) > .16 {
					c.input(fieldCommand{Go: true, point: at})
				} else {
					c.tick("")
				}
			} else if f.Cooldowns["spark"] <= 0 {
				c.input(fieldCommand{Target: target, Action: "spark"})
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned beat " + target)
		}
	}
	finishDrill(c, home, id, "warden", "CL08", start)
}

func TestMasterRoadSong(t *testing.T) {
	f, d, q := trialMaster(t, "brin", "song", striker)
	e := f.foe(d.Steps[0].ID)
	f.practiceStrike("spark", e)
	if e.Drill == q.ID {
		t.Fatal("first beat completed the verse")
	}
	f.tickCooldowns(10)
	f.warp(point{24, 5})
	f.practiceStrike("spark", e)
	if e.Drill == q.ID {
		t.Fatal("late answer")
	}
	armMaster(t, f, q)
	f.castSpark(&f.Foes[0], 20, false)
	if f.Haste != 0 || f.Cooldowns[roadSong] != 7 || f.speedAt(0, 0, 0) != 1.3 {
		t.Fatal("wrong tempo", f.Haste, f.Cooldowns)
	}
	encore := techniqueCast{technique: technique{Effect: "encore"}, actor: striker, value: 1}
	if !encore.apply(f, 1, "") {
		t.Fatal("Encore missed")
	}
	if f.Cooldowns[roadSong] != 8 || f.Haste > 0 {
		t.Fatal("lost Encore")
	}
	f.Haste = .5
	f.Cooldowns[roadSong] = 1
	f.Attack[0] = 2
	if f.speedAt(0, 0, .1) != 1.6 || f.speedAt(0, 0, .75) != 1.3 || f.speedAt(0, 0, 1.1) != 1 || math.Abs(f.basicActionDelay(0)-1.55) > .0001 {
		t.Fatal("wrong forecast", f.basicActionDelay(0))
	}
}
