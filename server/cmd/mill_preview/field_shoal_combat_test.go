package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestShoalPressure(t *testing.T) {
	dir := trialBandDir(t)
	path := os.Getenv("KITHLANDS_REPLAY")
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		f := mk(t)
		f.openSchool()
		f.Seed = 2048
		f.awardXP(4132 - f.Progress.XP)
		p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "tide.json")}
		trialCheckpoint(p, dir)
		if path != "" {
			g := testGame(t)
			g.chooseFounder = true
			saved, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if saved.Progress.Size != f.Progress.Size {
				continue
			}
			p.f = saved
		}
		raw, err := json.Marshal(p.f.expedition)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"shoal_snare", "shoal_brute", "shoal_slug", "shoal_crab", "shoal_eel", "shoal_bloom", lightCaptain} {
			if i == 1 && id != lightCaptain && id != "shoal_bloom" || i == 0 && id == lightCaptain {
				continue
			}
			for _, mode := range []string{"idle", "react"} {
				b := *p.f
				b.expedition = expedition{}
				if err := json.Unmarshal(raw, &b.expedition); err != nil {
					t.Fatal(err)
				}
				if id == lightCaptain {
					b.questItem(lightActive, 1)
					b.Marks[lightLens] = 2
					b.revivePatrol(id)
				}
				e := b.foe(id)
				if e == nil || b.Progress.XP > b.rules.Levels[e.Level-1] {
					t.Fatalf("need a pre-Tidemarks party for %s", id)
				}
				b.awardXP(b.rules.Levels[e.Level-1] - b.Progress.XP)
				b.rest(&b.Progress)
				b.Facing = point{Z: 1}
				b.warpInFormation(e.point.add(point{Z: -9}))
				c := &campaign{t: t, f: &b, v: b.frame(false), low: 100, dodgeWarnings: mode == "react", patrolCasts: map[string]int{}}
				if id == lightCaptain {
					c.input(fieldCommand{Formation: "spread"})
				}
				c.turn("engage:" + id)
				for c.ticks < 950 && c.wipes == 0 && e.HP > 0 {
					if mode == "idle" {
						c.tick("")
					} else if id == lightCaptain {
						c.haulTurn()
					} else {
						c.fight()
					}
				}
				t.Logf("SHOAL %s team=%d mode=%s %.1fs low%d hp=%d kills%d downs%d wipes%d counters%d casts%v", id, b.Progress.Size, mode, float64(c.combat)/10, c.low, e.HP, c.kills, c.downs, c.wipes, c.counters, c.patrolCasts)
				if c.combat == 0 || c.kills == 0 && c.wipes == 0 {
					t.Errorf("%s %s did not resolve", id, mode)
				}
				if mode == "react" && (e.HP != 0 || c.wipes > 0) {
					t.Errorf("failed to counter %s", id)
				}
				if mode == "idle" && path == "" && (i == 0 || id == lightCaptain) && (c.wipes == 0 || c.combat < 50) {
					t.Errorf("%s should punish missed warnings after giving time to respond", id)
				}
			}
		}
	}
}
