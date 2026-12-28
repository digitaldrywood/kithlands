package main

import "testing"

func TestMasterScouts(t *testing.T) {
	masterRoutes(t, "chain", []string{"alden", "mira", "kest"}, pilotScouts)
}

func pilotScouts(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "snare_line_" + home
	start := f.Elapsed
	c.visit("farmer")
	c.acceptQuest(id)
	approach := point{-54, -5}
	c.input(fieldCommand{Go: true, point: approach})
	for range 240 {
		if f.anchor().dist(approach) < .05 {
			break
		}
		c.tick("")
	}
	for n, target := range []string{"pear_keeper", "den_horn"} {
		c.t.Log("approach", target, f.anchor(), f.Leader, c.v.Message)
		if n == 0 {
			c.input(fieldCommand{Target: target, Action: "spark"})
		} else {
			c.tick("engage:" + target)
		}
		for j := range 270 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[f.Leader] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id {
				c.fight()
				continue
			}
			if j%50 == 0 {
				c.t.Log(j, e.point, e.Chasing, e.Remaining, e.HP, f.anchor(), c.v.Message)
			}
			if n == 0 {
				c.tick("spark")
			} else if liveBlast(e) {
				if f.anchor().dist(point{-56.5, 4}) > .15 {
					c.input(fieldCommand{Go: true, point: point{-56.5, 4}})
				} else {
					c.tick("spark")
				}
			} else if e.dist(f.anchor()) > 4.2 && len(f.path) == 0 {
				c.input(fieldCommand{Go: true, point: e.point})
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned rescue " + target)
		}
	}
	finishDrill(c, home, id, "farmer", "CL06", start)
}
func TestMasterThread(t *testing.T) {
	f, d, q := trialMaster(t, "kest", "chain", striker)
	e := f.foe(d.Steps[0].ID)
	e.Chasing = true
	f.practiceStrike("spark", e)
	if e.Drill != "" {
		t.Fatal("already alerted")
	}
	e.Chasing = false
	armMaster(t, f, q)
	a, b := &f.Foes[0], &f.Foes[1]
	a.point, b.point = point{X: 11.5}, point{X: 11}
	a.Chasing, b.Chasing = true, true
	s := f.ability(f.tacticSkill("spark"))
	if s.Range != 12 || s.AOE {
		t.Fatal("wrong range", s)
	}
	f.castSpark(a, 20, false)
	if a.HP >= 500 || b.HP != 500 {
		t.Fatal("wrong trade", a.HP, b.HP)
	}
	delete(f.Marks, q.Event+":stance")
	a.point, b.point = point{X: 6}, point{X: 7}
	f.castSpark(a, 20, false)
	if b.HP >= 500 {
		t.Fatal("lost bounce")
	}
}
