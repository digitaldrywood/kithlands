package main

import (
	"math"
	"strings"
	"testing"
)

func TestMasterSkate(t *testing.T) {
	masterRoutes(t, "frost", []string{"kest", "fenn", "vara"}, pilotSkate)
}

func pilotSkate(c *campaign) { runSkate(c, nil) }
func runSkate(c *campaign, save func(string)) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "reed_flags_" + home
	start := f.Elapsed
	c.visit("hermit")
	c.acceptQuest(id)
	for n, target := range []string{"reed_fang", "slip_fang"} {
		captured, hit, stumble := false, false, false
		guided := false
		step := f.drills["frost"].Steps[n]
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+step.Site && strings.Contains(row.Objective, f.ability(f.tacticSkill("spark")).Name) {
				guided = true
			}
		}
		if !guided {
			c.fail("missing skate directions")
		}
		c.t.Log("approach", target, f.anchor(), f.Leader, c.v.Message)
		c.tick("engage:" + target)
		for j := range 230 {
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
			if !captured && liveBlast(e) {
				if save != nil {
					save(target)
				}
				captured = true
			}
			if !stumble && n == 1 && e.Stun > 0 {
				if save != nil {
					save("stumble")
				}
				stumble = true
			}
			if j%15 == 0 {
				c.t.Log(j, e.point, e.HP, e.Remaining, e.Stun, e.Drill, f.anchor(), f.Target, c.v.Message)
			}
			if n == 1 && liveBlast(e) {
				if f.anchor().Z > e.AOEZ-5 {
					c.input(fieldCommand{Go: true, point: point{-18, e.AOEZ - 5.2}})
				} else {
					c.tick("")
				}
			} else if e.dist(f.anchor()) > 2.4 && len(f.path) == 0 {
				c.tick("engage:" + target)
			} else if (n == 0 && liveBlast(e) || n == 1 && e.Stun > 0) && drillSpellCue(c, target) {
				if save != nil && !hit {
					save(target + "-strike")
				}
				hit = true
				c.tick("spark")
			} else {
				c.tick("")
			}
		}
		if !hit || f.Marks["drill:"+id] != n+1 {
			c.fail("no earned ice " + target)
		}
	}
	finishDrill(c, home, id, "hermit", "CL07", start)
}

func TestMasterBlueIce(t *testing.T) {
	f, d, q := trialMaster(t, "vara", "frost", striker)
	f.practiceStrike("spark", f.foe(d.Steps[0].ID))
	if f.foe(d.Steps[0].ID).Drill != "" {
		t.Fatal("early strike")
	}
	initial := f.freezeDuration(striker, false)
	armMaster(t, f, q)
	e := &f.Foes[0]
	duration := f.freezeDuration(striker, false)
	if math.Abs(duration-initial-.8) > .00001 || f.freezeDuration(striker, true) != duration*f.rules.Traits["frost"].EliteScale {
		t.Fatal("wrong resistance", duration, initial)
	}
	damage, _ := f.projectAttack(striker, e, f.sparkPower(striker, 20), "spark")
	f.castSpark(e, 20, false)
	delete(f.Marks, q.Event+":stance")
	normal, _ := f.projectAttack(striker, e, f.sparkPower(striker, 20), "spark")
	if e.HP != 500-damage || damage != (normal*80+50)/100 || e.Stun != duration {
		t.Fatal("wrong cost", e.HP, damage, normal, e.Stun)
	}
}

func TestFrostDrillDaze(t *testing.T) {
	f, d, q := trialMaster(t, "kest", "frost", striker)
	e := f.foe(d.Steps[0].ID)
	f.warpInFormation(e.point)
	f.Target = e.ID
	e.Chasing = true
	f.markCast(e, "Short rush", 1.5, 3, f.anchor())
	skill := f.ability(f.tacticSkill("interrupt"))
	if f.interruptTarget(tank, e, skill, false) != nil {
		t.Fatal("Auto stole the practice rush")
	}
	hp := f.Progress.HP[striker]
	f.Progress.HP[striker] = 1
	if f.interruptTarget(tank, e, skill, false) != e {
		t.Fatal("Auto ignored lethal rush")
	}
	f.Progress.HP[striker] = hp
	e.Drill = q.ID
	if f.interruptTarget(tank, e, skill, false) != e {
		t.Fatal("ignored a normal cast after the lesson")
	}
	e.Drill = ""
	f.cast("interrupt")
	if e.Stun <= 0 || e.Remaining > 0 || f.Cooldowns["interrupt"] == 0 || e.Drill == q.ID || f.Marks[q.Event] != 0 {
		t.Fatal("manual Daze or practice credit changed", f.Progress.Message)
	}
}
