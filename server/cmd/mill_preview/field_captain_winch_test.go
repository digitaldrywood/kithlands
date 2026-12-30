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
	if !f.frame(false).Enemies[i].PriorityWarning || e.TowHero == "" {
		t.Fatal("lost tow warning")
	}
	mana := f.Mana
	f.stopCast(e)
	if e.TowHero != "" || mana != f.Mana || f.Progress.Message != d.Winch.Brace.Interrupted {
		t.Fatal("interrupted tow cost mana")
	}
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
		var names []string
		for j, m := range v.Party {
			struck := f.insideImpact(j, center, e.Radius)
			if struck {
				mask |= 1 << j
				names = append(names, f.impactName(j))
			}
			if struck != (m.Impact > 0) || e.TowHero == "" && struck != strings.Contains(a.CastWarning, f.impactName(j)) {
				t.Fatalf("slot %d hit=%t forecast=%v warning=%s", j, struck, m.Impact, a.CastWarning)
			}
		}
		if target := f.towTarget(e.TowHero); target >= 0 {
			forecast := fmt.Sprintf(d.Winch.Brace.Warning, f.impactName(target), d.Phases[1].Levy.Mana)
			if f.wheelBraced() {
				forecast = d.Winch.Brace.Hold
			}
			if len(names) > 0 {
				forecast = fmt.Sprintf(d.Winch.Brace.Wave, strings.Join(names, ", ")) + " " + forecast
			}
			if a.CastWarning != forecast {
				t.Fatal("wrong brace", forecast, a.CastWarning)
			}
		}
		if mask != a.ImpactSlots || e.TowHero == "" && mask == 0 && d.Winch.Clear != a.CastWarning || a.ExposedSlots&^mask != 0 {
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

func TestTowBrace(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "wheel.json")}
	trialCheckpoint(p, trialBandDir(t))
	f = p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem(lightActive, haulCrew)
	f.revivePatrol(lightCaptain)
	i, e := f.liveFoe(lightCaptain)
	d := &f.secondToll.shoals.Lightship
	wheel := f.place(f.secondToll.shoals.Jobs[16].Steps[1].Site).point
	far := wheel.add(point{X: 6})
	f.warpInFormation(far)
	for _, mode := range []string{"miss", "brace", "legacy", "solo"} {
		t.Run(mode, func(t *testing.T) {
			f.Members = [3]point{far, far, far}
			f.Members[healer] = wheel.add(point{X: 8})
			if mode == "solo" {
				f.Progress.Size = 1
			}
			e.Stun = 0
			e.Chasing = true
			e.Threat[tank] = 1
			e.Hits = 2
			if !f.winchPull(e, d.Phases[0].Name, wheel.add(point{X: -7}), d.Phases[0].Radius, 0, false) || !e.Aftershock {
				t.Fatal("chain didn't miss")
			}
			if mode == "solo" && e.TowHero != "" {
				t.Fatal("solo player hooked")
			}
			if mode != "solo" && e.TowHero != f.Lineup[healer] {
				t.Fatal("wrong crew member", e.TowHero)
			}
			if mode == "legacy" {
				e.TowHero = ""
			}
			clear := wheel.add(point{X: -6})
			f.Members = [3]point{clear, clear, clear}
			if mode == "brace" {
				f.Members[striker] = wheel
			}
			before := f.Mana
			e.Remaining = .1
			f.advanceFoe(i, .1)
			if mode == "miss" {
				before[healer] -= float64(d.Phases[1].Levy.Mana)
			}
			if e.TowHero != "" || f.Mana != before || (e.Stun > 0) != (mode == "brace") {
				t.Fatal(mode, e.TowHero, e.Stun, before, f.Mana)
			}
		})
	}
}

func TestEarnedWheelBrace(t *testing.T) {
	source := os.Getenv("KITHLANDS_WHEEL_TOW")
	if source == "" {
		t.Skip("requires the opening crew tow while the leader is at the Lightship helm")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"brace", "miss"} {
		t.Run(mode, func(t *testing.T) {
			p := trialMintRoad(t, source, dir, 3)
			c, f := p.campaign, p.f
			e := f.foe(lightCaptain)
			if e == nil || e.TowHero == "" || !f.wheelBraced() {
				t.Fatal("need a marked party and a reachable wheel")
			}
			target := f.towTarget(e.TowHero)
			if target < 0 || target == f.Leader {
				t.Fatal("expected a companion on the line")
			}
			wheel := f.place(f.shoalStep(16, 1).Site).point
			dest := wheel
			if mode == "miss" {
				out := f.anchor().sub(wheel)
				if out == (point{}) {
					out.X = 1
				}
				dest = wheel.add(out.mul(6 / out.dist(point{})))
			}
			before := f.Mana[target]
			c.input(fieldCommand{Go: true, point: dest})
			for k := 0; k < 40 && e.TowHero != ""; k++ {
				c.tick("")
			}
			if e.TowHero != "" || c.wipes > 0 {
				t.Fatal("tow did not resolve")
			}
			after := f.Mana[target]
			t.Logf("At impact %s mana %.1f → %.1f, stagger %.2fs", f.Lineup[target], before, after, e.Stun)
			if mode == "brace" {
				if e.Stun <= 0 || after < before {
					t.Fatal("wheel did not hold")
				}
				return
			}
			if e.Stun > 0 || after >= before {
				t.Fatal("unbraced line had no cost")
			}
			for k := 0; k < 640 && c.v.Combat && c.wipes == 0; k++ {
				c.haulTurn()
			}
			if c.v.Combat || c.wipes != 0 || e.HP > 0 {
				t.Fatal("could not recover after a missed tow")
			}
			stock := f.count("water")
			mp := f.Mana[target]
			c.packedBreak(target, "water")
			if f.Mana[target] <= mp || stock-f.count("water") != 1 || f.Leader != tank {
				t.Fatal("could not drink and return to the leader")
			}
		})
	}
}
