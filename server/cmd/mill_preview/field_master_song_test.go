package main

import (
	"math"
	"strings"
	"testing"
)

func TestMasterSong(t *testing.T) {
	masterRoutes(t, "song", []string{"brin", "fenn", "vara", "oren"}, pilotSong)
}

func pilotSong(c *campaign) { runSong(c, nil) }

func runSong(c *campaign, save func(string)) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "hoof_time_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	c.visit("mill_span")
	for n, target := range []string{"cart_axe", "cart_rope"} {
		step := f.drills["song"].Steps[n]
		guided := false
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+step.Site && strings.Contains(row.Objective, f.ability(f.tacticSkill("spark")).Name) {
				guided = true
			}
		}
		if !guided {
			c.fail("missing song directions")
		}
		strokes := 0
		crossed := false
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
			at := f.place(step.Site).point
			south := n == 1
			for _, foe := range c.v.Enemies {
				if foe.ID == target && strings.HasPrefix(foe.DrillHint, "Move ") {
					south = strings.Contains(foe.DrillHint, "south")
					if south != (n == 1) && !crossed {
						crossed = true
						if save != nil {
							save(target + "-cross")
						}
					}
				}
			}
			if crossed && strokes == 1 {
				south = n == 0
			}
			if south {
				at.Z += step.Verge + 1
			} else {
				at.Z -= step.Verge + 1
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
			} else if f.Target != target {
				c.tick("engage:" + target)
			} else if drillSpellCue(c, target) {
				strokes++
				if save != nil && strokes <= 2 {
					label := target
					if strokes == 2 {
						label += "-answer"
					}
					save(label)
				}
				c.input(fieldCommand{Target: target, Action: "spark"})
			} else {
				c.tick("")
			}
		}
		if !crossed || strokes < 2 || f.Marks["drill:"+id] != n+1 {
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

func TestSkaldHold(t *testing.T) {
	f, d, q := trialMaster(t, "fenn", "song", striker)
	step := d.Steps[0]
	e := f.foe(step.ID)
	at := f.place(step.Site).point
	at.Z -= step.Verge
	f.warpInFormation(at)
	e.point = f.Members[tank]
	e.Chasing = true
	f.Target = e.ID
	basic := func() bool { return f.basicTarget(tank, e, tacticProfile{}, false) == e }
	if !basic() {
		t.Fatal("held fire before first beat")
	}
	f.practiceStrike("spark", e)
	if basic() || f.basicTarget(striker, e, tacticProfile{}, false) == e || !strings.Contains(f.drillInstruction(d, 0), "pause basic attacks") {
		t.Fatal("missing companion hold")
	}
	f.markCast(e, "Wheel wedge", 2, 2.3, f.anchor())
	f.cast("interrupt")
	if e.Stun <= 0 || e.Remaining > 0 || f.Cooldowns["interrupt"] == 0 || !f.awaitSongAnswer(e) {
		t.Fatal("manual order blocked or verse lost", f.Progress.Message)
	}
	hp := f.Progress.HP[striker]
	f.Progress.HP[striker] = 0
	if !basic() {
		t.Fatal("held after losing Skald")
	}
	f.Progress.HP[striker] = hp
	f.tickCooldowns(step.Window + .1)
	if !basic() {
		t.Fatal("held after verse expired")
	}
	f.practiceStrike("spark", e)
	if basic() {
		t.Fatal("no hold on retry")
	}
	f.Marks[q.Event]++
	if !basic() {
		t.Fatal("held after moving on")
	}
	f.Marks[q.Event]--
	at.Z += 2 * step.Verge
	f.warpInFormation(at)
	e.point = f.Members[tank]
	f.practiceStrike("spark", e)
	if !basic() || e.Drill != q.ID {
		t.Fatal("held after answer")
	}
}
