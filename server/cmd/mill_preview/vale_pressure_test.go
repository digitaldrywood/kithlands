package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCinderSouthernPull(t *testing.T) {
	f := fresh(t)
	i, wolf := f.liveFoe("scoria")
	j, thief := f.liveFoe("saddle_thief")
	f.awardXP(f.rules.Levels[wolf.Level-1])
	f.rest(&f.Progress)
	f.warpInFormation(point{36, -5})
	p := f.world.Patrols[i]
	wolf.point = point{p.ToX, p.ToZ}
	stop := wolf.toward(f.anchor(), f.approachReach())
	assist := max(patrolAssistRange, f.world.Patrols[j].AssistRange)
	if thief.dist(stop) <= assist || thief.dist(f.place("slag_road").point) > assist {
		t.Fatal("the southern approach should isolate the wolf while the bend risks both", stop, wolf.point, thief.point)
	}
	f.selectTarget(wolf.ID)
	aim := f.frame(false).Focus
	if aim == nil || aim.ApproachRisk || len(aim.AssistIDs) > 0 {
		t.Fatal("unexpected linked patrol from south", aim)
	}
	pulse(f, fieldCommand{Action: "engage:" + wolf.ID})
	waitFor(t, f, func() bool { return wolf.Chasing && wolf.dist(f.anchor()) <= f.attackReach(f.Leader) })
	if thief.Chasing || f.Progress.HP[0] <= 0 {
		t.Fatal("failed southern pull", wolf.point, thief.point)
	}
}

func valeWalk(c *campaign, dest point, waitFor string) {
	f := c.f
	for range 800 {
		if c.wipes > 0 || c.v.Afterlife != nil {
			return
		}
		if e := f.foe(waitFor); waitFor != "" && e != nil && e.Chasing {
			return
		}
		switch {
		case c.v.Combat && waitFor == "":
			c.fight()
		case f.anchor().dist(dest) < .3:
			return
		case len(f.path) == 0:
			c.input(fieldCommand{Go: true, point: dest})
		default:
			c.tick("")
		}
	}
	c.fail("unreachable " + fmt.Sprint(dest))
}

func valeFourPulls(c *campaign, fight func()) {
	f := c.f
	for _, id := range []string{"briar", "archer", "scoria", "saddle_thief"} {
		e := f.foe(id)
		if e == nil || f.level() != e.Level {
			c.fail("expected isolated same-level pull " + id)
		}
		switch id {
		case "archer":
			valeWalk(c, point{38, 6}, id)
		case "scoria":
			if c.dodgeWarnings {
				(&homelandPilot{c: c}).recover()
			}
			valeWalk(c, point{36, -5}, id)
		}
		c.turn("engage:" + id)
		for range 95 {
			if c.v.Combat || e.HP <= 0 {
				break
			}
			c.tick("")
		}
		fight()
		c.t.Logf("After %s HP=%v low=%d%% kills=%d", id, f.Progress.HP, c.low, c.kills)
		if c.wipes > 0 || c.v.Afterlife != nil {
			return
		}
		if e.HP > 0 {
			c.fail("unresolved " + id)
		}
	}
}

func valeMeasure(t *testing.T, start, kind, mode string) {
	c := ferryCheckpoint(t, start)
	f := c.f
	c.dodgeWarnings = mode == "dodge"
	c.patrolCasts = map[string]int{}
	c.patrolStops = map[string]int{}
	c.patrolImpacts = map[string]int{}
	peak := 0
	fight := func() {
		for range 600 {
			if c.wipes > 0 || c.v.Afterlife != nil || !c.v.Combat {
				return
			}
			count := 0
			for i := range f.Foes {
				if e := &f.Foes[i]; e.Chasing && e.HP > 0 {
					count++
				}
			}
			peak = max(count, peak)
			if mode == "idle" {
				c.tick("")
			} else {
				c.fight()
			}
		}
		c.fail("combat timeout")
	}
	want, pack := 4, 1
	switch kind {
	case "chain":
		valeFourPulls(c, fight)
	case "bank":
		want, pack = 2, 2
		valeWalk(c, point{14, 36}, "ravens")
		fight()
	case "rush":
		want, pack = 3, 3
		for range 350 {
			if e := f.foe("reedling"); e != nil && e.Z > 24 && !e.Reverse {
				break
			}
			c.tick("")
		}
		valeWalk(c, point{14, 36}, "ferry")
		valeWalk(c, point{9, 28}, "reedling")
		fight()
	}
	t.Logf("size=%d %s %s peak=%d hp=%v low=%d%% down=%d wipes=%d kills=%d casts=%v stops=%v hits=%v counters=%d meals=%d seconds=%.1f", f.Progress.Size, kind, mode, peak, f.Progress.HP, c.low, c.downs, c.wipes, c.kills, c.patrolCasts, c.patrolStops, c.patrolImpacts, c.counters, c.meals, float64(c.ticks)*fieldPulse.Seconds())
	if peak != pack {
		c.fail("unexpected pack size")
	}
	if mode == "idle" {
		if kind == "bank" && c.downs == 0 {
			c.fail("ignoring both rush and dive should cost a hero")
		}
		return
	}
	if c.downs != 0 || c.kills != want {
		c.fail("lost controlled encounter")
	}
	if kind == "bank" && mode == "active" && c.patrolStops["Bank rush"] == 0 {
		c.fail("missed bank interrupt")
	}
	if kind == "chain" && c.dodgeWarnings && f.Progress.Size == 1 && c.meals == 0 {
		c.fail("restored without food")
	}
}

func TestValePressure(t *testing.T) {
	root := os.Getenv("KITHLANDS_PASS_INPUT")
	if root == "" {
		t.Skip("set KITHLANDS_PASS_INPUT to the TestValeEscape proof directory")
	}
	for _, size := range []int{1, 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			c := ferryCheckpoint(t, filepath.Join(root, fmt.Sprintf("before-%d.json", size)))
			c.dodgeWarnings = true
			c.provisioned = true
			for _, quest := range []string{"letter", "watch", "waterline"} {
				if c.f.level() >= 4 {
					break
				}
				c.patrolQuests(quest)
			}
			c.visit("camp")
			t.Logf("Earned xp=%d Lv%d party=%v hp=%v food=%d water=%d", c.f.Progress.XP, c.f.level(), size, c.f.Progress.HP, c.f.count("ration"), c.f.count("water"))
			if c.f.level() != 4 || c.f.Progress.Size != size || c.downs != 0 {
				c.fail("opening level")
			}
			path := filepath.Join(t.TempDir(), "camp.json")
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
			for _, kind := range []string{"chain", "bank", "rush"} {
				t.Run(kind, func(t *testing.T) {
					c := ferryCheckpoint(t, path)
					c.dodgeWarnings = true
					dest := point{4, 36}
					if kind == "chain" {
						dest = point{34, 5}
					}
					valeWalk(c, dest, "")
					if c.downs > 0 || c.v.Combat || c.f.level() != 4 {
						c.fail("approach")
					}
					start := filepath.Join(t.TempDir(), "start.json")
					if err := c.f.save(start); err != nil {
						t.Fatal(err)
					}
					for _, mode := range []string{"idle", "active", "dodge"} {
						t.Run(mode, func(t *testing.T) { valeMeasure(t, start, kind, mode) })
					}
				})
			}
		})
	}
}
