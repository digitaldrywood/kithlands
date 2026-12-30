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
					c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: b.Lineup[b.Leader], Switch: "auto"}})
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

func TestTideEelRearStrike(t *testing.T) {
	dir := trialBandDir(t)
	for _, response := range []string{"close", "interrupt", "evade", "guard", "ignore"} {
		t.Run(response, func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.unlock("rook")
			f.unlock("mira")
			i, e := f.liveFoe("shoal_eel")
			if e == nil {
				t.Fatal("missing tide eel")
			}
			f.awardXP(f.rules.Levels[e.Level-1])
			f.rest(&f.Progress)
			f.warpInFormation(e.add(point{X: -3}))
			f.Target = e.ID
			f.advanceFoe(i, .05)
			f.advanceFoe(i, .2)
			p := f.currentPatrol(i)
			if e.Cast != p.Opener.Name || p.Opener.VolleyBeyond != 2 || e.Remaining < 2 {
				t.Fatal("missing opening tell", e.fieldCast)
			}
			rear := healer
			if response == "guard" {
				rear = tank
			}
			f.Members = [3]point{e.add(point{X: -6.5}), e.add(point{X: -7}), e.add(point{X: -7.5})}
			target := e.add(point{X: -8})
			f.Members[rear] = target
			switch response {
			case "close":
				f.Members[tank] = e.add(point{X: -1})
			case "interrupt":
				f.stopCast(e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response == "close" || response == "interrupt" {
				if liveBlast(e) {
					t.Fatal("counter failed", e.fieldCast)
				}
				return
			}
			if e.Cast != p.FollowUp.Name || e.Remaining < 2 || (point{e.AOEX, e.AOEZ}) != target || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning {
				t.Fatal("wrong back line tell", e.fieldCast)
			}
			if response == "evade" {
				f.Members[rear] = e.point
			}
			if response == "guard" {
				f.Shield = 5
			}
			hp := f.Progress.HP[rear]
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || (f.afterWound(rear, 100) < 100) != (response == "ignore") || (hp == f.Progress.HP[rear]) != (response == "evade") {
				t.Fatal("unexpected brine outcome", hp, f.Progress.HP[rear], f.afterWound(rear, 100))
			}
		})
	}
}

func TestShaleCaskPatrol(t *testing.T) {
	dir := trialBandDir(t)
	for _, near := range []bool{true, false} {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		si, slug := f.liveFoe("shoal_slug")
		hi, hound := f.liveFoe("shoal_hound")
		if slug == nil || hound == nil {
			t.Fatal("missing cask patrol")
		}
		f.awardXP(f.rules.Levels[slug.Level-1])
		f.rest(&f.Progress)
		p := f.currentPatrol(hi)
		hound.point = p.point
		if near {
			hound.point = point{p.ToX, p.ToZ}
		}
		f.warp(slug.add(point{X: 10}))
		f.selectTarget("scout:" + slug.ID)
		aim := f.frame(false).Focus
		if aim == nil || aim.ApproachRisk != near || len(aim.AssistIDs) > 0 != near || near && aim.AssistIDs[0] != hound.ID {
			t.Fatal("wrong cask warning", near, aim)
		}
		f.warp(slug.add(point{X: 3}))
		f.advanceFoe(hi, .05)
		if hound.Chasing {
			t.Fatal("hound attacked before the pull")
		}
		f.advanceFoe(si, .05)
		f.advanceFoe(hi, .05)
		if !slug.Chasing || hound.Chasing != near {
			t.Fatal("misleading approach warning", near, slug.Chasing, hound.Chasing)
		}
	}
}
