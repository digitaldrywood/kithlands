package main

import (
	"os"
	"testing"
)

func TestLanternPressure(t *testing.T) {
	var activeLow int
	for _, style := range []string{"idle", "active", "moving"} {
		f := fresh(t)
		f.unlock("rook")
		f.unlock("mira")
		f.Progress.XP = f.rules.Levels[2]
		f.rest(&f.Progress)
		i, jelly := f.liveFoe("ruin")
		route := f.currentPatrol(i)
		wolf := f.foe("shadeleaf")
		jelly.point = point{route.ToX, route.ToZ}
		f.warp(point{-38, 38})
		c := &campaign{
			t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:ruin"}),
			low: 100, dodgeWarnings: style == "moving", patrolImpacts: map[string]int{},
		}
		for c.ticks < 400 && c.v.Combat {
			if style == "idle" {
				c.tick("")
			} else {
				c.fight()
			}
		}
		t.Logf("%s low=%d downs=%d wipes=%d ticks=%d hits=%v", style, c.low, c.downs, c.wipes, c.ticks, c.patrolImpacts)
		if style == "idle" {
			if c.patrolImpacts["Caustic bloom"] != 3 || c.downs == 0 {
				t.Error("stacking through both opening attacks left the whole party standing")
			}
			continue
		}
		if c.downs != 0 || c.v.Combat || jelly.HP > 0 || wolf.HP > 0 {
			t.Error(style, "failed to clear both level three patrols intact")
		}
		if style == "active" {
			activeLow = c.low
		} else if c.low <= activeLow || len(c.patrolImpacts) != 0 {
			t.Error("dodging both warnings did not preserve more health")
		}
	}
}

func TestStackedSpillFixture(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.journalAction("guide:seen")
	i, jelly := f.liveFoe("ruin")
	f.warp(jelly.add(point{-1.5, 0}))
	f.Members[striker] = f.anchor().add(point{-.5, -1.22})
	f.Members[healer] = f.anchor().add(point{-.5, 1.22})
	f.Target = jelly.ID
	for _, slot := range []int{striker, healer} {
		plan := f.profilePair(slot).Normal
		plan.Moves = []string{}
		plan.Evade = false
		setProfile(t, f, slot, "normal", plan)
		f.Attack[slot] = 6
	}
	f.advanceFoe(i, .05)
	checkSavedReleases(t, f, i, os.Getenv("KITHLANDS_STACKED_SPILL_SAVE"), "acid", 2)
	power := f.announcedPower(jelly)
	if v := f.frame(false).Enemies[i]; v.CastWarning != "Spread · 3 inside · +4 power" || v.ExposedSlots != 7 {
		t.Fatal("missing stacked bloom warning", v.CastWarning, v.ExposedSlots)
	}
	f.Members[striker].Z -= 2
	if v := f.frame(false).Enemies[i]; v.CastWarning != "Spread · 2 inside · +2 power" || power-f.announcedPower(jelly) != 2 {
		t.Fatal("bloom ignored the first escape", v.CastWarning, f.announcedPower(jelly))
	}
	f.Members[healer].Z += 2
	base := f.combatSpec(jelly.fieldEnemy).Power + jelly.Level
	if v := f.frame(false).Enemies[i]; v.CastWarning != f.currentPatrol(i).Trap.Opener.Warning || v.ExposedSlots != 1 || f.announcedPower(jelly) != base {
		t.Fatal("bloom kept crowd bonus against one hero", v.CastWarning, v.ExposedSlots, f.announcedPower(jelly))
	}
}
