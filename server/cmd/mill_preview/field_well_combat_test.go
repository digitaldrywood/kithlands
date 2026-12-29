package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDrawroot(t *testing.T) {
	dir := trialBandDir(t)
	for shaft, name := range []string{"press", "sling"} {
		t.Run(name, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.Seed = 2048
			f.unlock("rook")
			f.unlock("mira")
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			equipTrialNecklaces(t, f)
			f.rest(&f.Progress)
			f.warpInFormation(point{-26, 1880})
			if f.foe(drawroot) != nil || f.wakeWell() || f.wellGuardsClear() {
				t.Fatal("early wake")
			}
			f.questItem("done:wood_line", 1)
			f.questItem(woodShaft, shaft+1)
			if f.wakeWell() {
				t.Fatal("unguarded wake")
			}
			c := &campaign{t: t, f: f, low: 100, dodgeWarnings: true, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0))}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "drawroot.json")}
			c.input(fieldCommand{Formation: "spread"})
			if shaft == 0 {
				f.questItem("wood:quiet", 1)
				f.prepareWellCombat()
			} else {
				c.turn("engage:" + wellGnawer)
				linked := false
				for n := 0; n < 180 && c.wipes == 0 && !f.wellGuardsClear(); n++ {
					if bat, wolf := f.foe(wellBat), f.foe(wellGnawer); bat != nil && wolf != nil && bat.Chasing && wolf.Chasing {
						linked = true
					}
					if c.v.Combat {
						c.fight()
					} else if !linked && f.engaging != "" {
						c.tick("")
					} else {
						c.fail("linked pair escaped")
					}
				}
				if !linked || c.kills != 2 {
					c.fail("pair failed to defend basket")
				}
			}
			trialCheckpoint(p, dir)
			f = c.f
			if !f.wellGuardsClear() || f.foe(wellBat) != nil || f.foe(wellGnawer) != nil {
				c.fail("guards returned")
			}
			f.warpInFormation(point{-60, 1872})
			if !f.wakeWell() || !f.wellActive() || f.wakeWell() {
				c.fail("wake failed")
			}
			trialCheckpoint(p, dir)
			f = c.f
			boss := f.foe(drawroot)
			if boss == nil || !f.wellActive() {
				c.fail("missing Drawroot")
			}
			phases := f.combatSpec(boss.fieldEnemy).Phases
			w := f.secondToll.wood.WellCombat
			if len(phases) != 3 || phases[2].ResonateOnHit != (shaft == 1) || (phases[0].Windup > w.Phases[0].Windup) != (shaft == 0) {
				t.Fatal("wrong machine effects")
			}
			copyBoss := *boss
			f.wellImpact(&copyBoss, phases[1].Name, 1)
			f.wellImpact(&copyBoss, phases[0].Name, 0)
			if copyBoss.HP != boss.HP {
				t.Fatal("incorrect tear")
			}
			f.wellImpact(&copyBoss, phases[1].Name, 0)
			if (copyBoss.HP < boss.HP) != (shaft == 1) || (copyBoss.Stun > 0) != (shaft == 1) {
				t.Fatal("sling response")
			}
			start := f.Elapsed
			c.turn("engage:" + drawroot)
			for n := 0; n < 350 && c.wipes == 0 && !f.wellDefeated(); n++ {
				if !c.v.Combat {
					c.turn("engage:" + drawroot)
				} else if c.v.Party[f.Leader].DodgeExit != nil && boss.Remaining > 0 && len(f.path) == 0 {
					z := boss.AOEZ + boss.Radius + .5
					if boss.AOEZ > 1878 {
						z = boss.AOEZ - boss.Radius - .5
					}
					c.input(fieldCommand{Go: true, point: point{f.anchor().X, z}})
				} else {
					c.fight()
				}
			}
			t.Logf("Drawroot %.1fs low %d%% downs %d HP %d/%d", f.Elapsed-start, c.low, c.downs, boss.HP, boss.MaxHP)
			if !f.wellDefeated() || f.wakeWell() {
				c.fail("encounter incomplete")
			}
			trialCheckpoint(p, dir)
			if !c.f.wellDefeated() || c.f.wakeWell() || c.f.foe(drawroot) != nil {
				c.fail("repeat boss")
			}
		})
	}
}
