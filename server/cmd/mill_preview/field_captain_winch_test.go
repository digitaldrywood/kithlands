package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaptainWinch(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "helm.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem(lightActive, haulCrew)
	f.revivePatrol(lightCaptain)
	i, e := f.liveFoe(lightCaptain)
	d := &f.secondToll.shoals.Lightship
	wheel := f.place(f.secondToll.shoals.Jobs[16].Steps[1].Site).point
	far := wheel.add(point{X: 6})
	f.warpInFormation(far)
	e.Chasing = true
	e.Threat[0] = 1
	e.Hits = 2
	chain := d.Phases[0]
	check := func(expected string) {
		t.Helper()
		for _, v := range f.frame(false).Enemies {
			if v.ID == lightCaptain && v.CastWarning == expected {
				return
			}
		}
		t.Fatalf("missing wheel warning %q", expected)
	}
	f.markCast(e, chain.Name, .1, chain.Radius, wheel)
	check(d.Winch.Aligned)
	f.advanceFoe(i, .1)
	if !e.HelmCut || e.Stun <= 0 || e.Aftershock || f.Progress.Message != d.Winch.Success {
		t.Fatal("wheel held after clean dodge", e.Stun, e.Cast, f.Progress.Message)
	}
	trialCheckpoint(p, dir)
	f = c.f
	i, e = f.liveFoe(lightCaptain)
	if !e.HelmCut {
		t.Fatal("line repaired on reload")
	}
	f.markLevy(e, chain, tank)
	if e.Cast != "" || e.Stun != chain.Windup || f.Progress.Message != d.Winch.Broken {
		t.Fatal("broken chain threatened the party")
	}
	e.Stun = 0
	f.markCast(e, chain.Name, .1, chain.Radius, wheel.add(point{X: -6}))
	f.advanceFoe(i, .1)
	if e.Aftershock || e.Stun > 0 {
		t.Fatal("severed line pulled twice")
	}
	e.disengage()
	if e.HelmCut {
		t.Fatal("cut retained after retreat")
	}
	e.Chasing, e.Returning = true, false
	e.Threat[0] = 1
	f.markCast(e, chain.Name, .1, chain.Radius, wheel.add(point{X: -6}))
	check(fmt.Sprintf(d.Winch.Wide, f.impactName(f.aftershockTarget(e, point{e.AOEX, e.AOEZ}))))
	f.advanceFoe(i, .1)
	if e.Cast != d.Winch.Strike || !e.Aftershock {
		t.Fatal("missing second drum", e.Cast)
	}
	trialCheckpoint(p, dir)
	f = c.f
	i, e = f.liveFoe(lightCaptain)
	if !f.frame(false).Enemies[i].PriorityWarning {
		t.Fatal("lost tow warning")
	}
	f.stopCast(e)
	f.markCast(e, chain.Name, .1, chain.Radius, wheel)
	f.stopCast(e)
	if !e.HelmCut || e.Stun <= 0 {
		t.Fatal("interrupted hook missed wheel")
	}
	e.HelmCut = false
	e.Stun = 0
	f.Marks[lightActive] = 1
	f.markCast(e, chain.Name, .1, chain.Radius, wheel)
	check(chain.Levy.Warning)
	f.advanceFoe(i, .1)
	if e.HelmCut || e.Aftershock || e.Stun > 0 {
		t.Fatal("older duel changed")
	}
}

func TestEarnedCaptainWheel(t *testing.T) {
	root := os.Getenv("KITHLANDS_CAPTAIN_HARBOR")
	if root == "" {
		t.Skip("requires earned trio home from the Lightship watch")
	}
	dir := trialBandDir(t)
	for _, delay := range []int{0, 13, 27} {
		for _, mode := range []string{"wheel", "wide", "miss", "ignore"} {
			trial := fmt.Sprintf("%s%d", mode, delay)
			t.Run(trial, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, root, trial)
				c := p.campaign
				f := c.f
				if c.v.Level != 20 || f.Progress.Size != 3 || !f.done("shoal_light") || f.foe(lightCaptain) != nil {
					t.Fatal("need a level 20 crew after peaceful crossing")
				}
				pierChoice(c, lightFerry, ":cross")
				p.visit("shoal_bunk")
				q := f.secondToll.shoals.Jobs[16].Quest
				c.acceptQuest(q.ID)
				s := f.shoalStep(16, 0)
				c.visit(s.Site)
				save("offer")
				answer := f.shoalAnswer(16, 0, 0, s)
				replyPier(c, s.Site, ":"+answer)
				if f.Marks[lightActive] != haulCrew {
					t.Fatal("no payroll crew")
				}
				for range delay {
					c.tick("")
				}
				save("challenge")
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
				c.input(fieldCommand{Formation: "spread"})
				c.pressure = &partyPressure{}
				d := f.secondToll.shoals.Lightship
				e := f.foe(lightCaptain)
				wheel := f.place(f.shoalStep(16, 1).Site).point
				dest := wheel
				if mode != "wheel" {
					dest.X += 6
				}
				c.input(fieldCommand{Go: true, point: dest})
				for k := 0; k < 60 && e.dist(f.anchor()) > 12 && !c.v.Combat; k++ {
					c.turn("")
				}
				c.turn("engage:" + lightCaptain)
				waves, chains, casts := 0, 0, 0
				cut := false
				prior := ""
				for k := 0; k < 850 && e.HP > 0 && c.wipes == 0; k++ {
					if e.HelmCut && !cut {
						save("cut")
						cut = true
					}
					if prior != e.Cast {
						if e.Cast != "" {
							casts++
						}
						switch e.Cast {
						case d.Phases[0].Name:
							if chains == 0 {
								save("chain")
							}
							chains++
						case d.Winch.Strike:
							if waves == 0 {
								save("wave")
							}
							waves++
						}
						prior = e.Cast
					}
					if mode == "ignore" || mode == "miss" && e.Cast == d.Winch.Strike {
						c.tick("")
						continue
					}
					if !e.HelmCut && e.Remaining <= 0 && f.anchor().dist(dest) > 1 && e.HP*100 <= e.MaxHP*89 {
						if len(f.path) == 0 {
							c.input(fieldCommand{Go: true, point: dest})
						} else {
							c.tick("")
						}
						continue
					}
					if e.Cast == d.Phases[0].Name && mode != "wheel" {
						c.ignoreCounters = true
						c.fight()
						c.ignoreCounters = false
					} else {
						c.haulTurn()
					}
				}
				t.Logf("wheel %s %.1fs casts %d chains %d cut %t tow %d damage %d healed %d min %d%% downs %d wipes %d", trial, float64(c.combat)/10, casts, chains, e.HelmCut, waves, c.pressure.damage, c.pressure.heal, c.low, c.downs, c.wipes)
				if mode == "wheel" && (!e.HelmCut || e.HP > 0 || c.wipes != 0 || f.Marks[lightActive] != 0 || e.LootID == "") {
					t.Fatal("crew missed the helm")
				}
				if (mode == "wide" || mode == "miss") && waves == 0 {
					t.Fatal("second drum silent")
				}
				if e.HP == 0 {
					c.tick("reply:toll:" + s.Site + ":" + answer)
					if f.Marks[lightActive] != 0 || f.progress(q) != q.Goal {
						t.Fatal("duplicate challenge")
					}
				}
			})
		}
	}
}

func TestEarnedTowWarning(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOW_REPLAY")
	if root == "" {
		t.Skip("requires an off-wheel cast from TestEarnedCaptainWheel")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, filepath.Join(root, "wide0-chain.json"), "tow")
	c := p.campaign
	verify := func() fieldEnemy {
		t.Helper()
		f := c.f
		i, e := f.liveFoe(lightCaptain)
		if e == nil {
			t.Fatal("captain missing")
		}
		v := f.frame(false)
		a := v.Enemies[i]
		if !a.PriorityWarning || a.ID != e.ID {
			t.Fatal("crew cue lost", a.Cast, a.CastWarning)
		}
		d := f.secondToll.shoals.Lightship
		center := point{a.AOEX, a.AOEZ}
		if a.Cast == d.Phases[0].Name {
			next := f.impactName(f.aftershockTarget(e, center))
			if a.ReboundTarget != next || !strings.Contains(a.CastWarning, next) {
				t.Fatal("wrong tow prediction", a.ReboundTarget, next, a.CastWarning)
			}
			return a
		}
		if a.Cast != d.Winch.Strike || !a.FollowUp || a.ReboundTarget != "" {
			t.Fatal("lost wave", a.Cast, a.ReboundTarget)
		}
		mask := 0
		for j, m := range v.Party {
			struck := f.insideImpact(j, center, e.Radius)
			if struck {
				mask |= 1 << j
			}
			if struck != (m.Impact > 0) || struck != strings.Contains(a.CastWarning, f.impactName(j)) {
				t.Fatalf("slot %d hit=%t forecast=%v warning=%s", j, struck, m.Impact, a.CastWarning)
			}
		}
		if mask != a.ImpactSlots || mask == 0 && d.Winch.Clear != a.CastWarning || a.ExposedSlots&^mask != 0 {
			t.Fatal("wrong impact", mask, a.ImpactSlots, a.CastWarning)
		}
		return a
	}
	start := verify()
	shot := start
	last := ""
	for k := 0; k < 45; k++ {
		last = shot.ReboundTarget
		c.tick("")
		shot = verify()
		if shot.FollowUp {
			break
		}
	}
	if !shot.FollowUp || shot.ImpactSlots == 0 || last == "" || !strings.Contains(shot.CastWarning, last) {
		t.Fatal("lost final tow target", last, shot.CastWarning)
	}
	save("hit")
	trialCheckpoint(p, dir)
	loaded := verify()
	if loaded.CastWarning != shot.CastWarning || loaded.AOEX != shot.AOEX || loaded.AOEZ != shot.AOEZ || loaded.Remaining != shot.Remaining {
		t.Fatal("moved on reload")
	}
	slot := -1
	for i := range c.f.Progress.Size {
		if loaded.ImpactSlots&(1<<i) != 0 {
			slot = i
			break
		}
	}
	c.input(fieldCommand{Leader: &slot})
	if c.v.Leader != slot {
		t.Fatal("handoff refused")
	}
	moved := verify()
	if moved.AOEX != shot.AOEX || moved.AOEZ != shot.AOEZ {
		t.Fatal("tow followed handoff")
	}
	save("handoff")
	t.Logf("chain %s → %s, wave %s, switched to %s at %.1fs remaining", start.ReboundTarget, last, shot.CastWarning, c.f.impactName(slot), moved.Remaining)
	p, _ = earnedDrillFrom(t, dir, filepath.Join(root, "wide0-wave.json"), "clear")
	c = p.campaign
	clear := verify()
	if clear.ImpactSlots != 0 {
		t.Fatal("expected group clear")
	}
	trialCheckpoint(p, dir)
	if after := verify(); after.CastWarning != clear.CastWarning {
		t.Fatal("lost all-clear")
	}
}
