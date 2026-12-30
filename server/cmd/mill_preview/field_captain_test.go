package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type chainResult struct {
	low, wipes, down, chains int
	damage, heals            int
}

func TestCaptainChain(t *testing.T) {
	dir := trialBandDir(t)
	path := os.Getenv("KITHLANDS_CAPTAIN_SAVE")
	if path == "" {
		f := marchingTrio(t)
		f.openSchool()
		f.Seed = 2048
		f.awardXP(4132 - f.Progress.XP)
		path = filepath.Join(t.TempDir(), "captain.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	for _, lens := range []int{1, 2} {
		answer := captainChainRun(t, dir, path, lens, true)
		ignore := captainChainRun(t, dir, path, lens, false)
		if answer.chains < 2 || ignore.chains < 1 || answer.wipes != 0 || ignore.wipes == 0 && ignore.low >= answer.low {
			t.Errorf("lens %d lost the cost of missing a chain: %+v vs %+v", lens, answer, ignore)
		}
	}
}

func captainChainRun(t *testing.T, dir, path string, lens int, answer bool) chainResult {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Progress.Size != 3 {
		t.Fatal("need a trial crew")
	}
	earned := f.Marks[lightActive] != 0
	if !earned {
		f.questItem(lightActive, 1)
		f.revivePatrol(lightCaptain)
		f.awardXP(f.rules.Levels[19] - f.Progress.XP)
		f.rest(&f.Progress)
		f.Facing = point{Z: 1}
		f.warpInFormation(f.foe(lightCaptain).point.add(point{Z: -9}))
	}
	f.Marks[lightLens] = lens
	e := f.foe(lightCaptain)
	c := &campaign{t: t, f: f, v: f.frame(false), low: 100, dodgeWarnings: true, pressure: &partyPressure{}}
	c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
	c.input(fieldCommand{Formation: "spread"})
	if earned {
		c.input(fieldCommand{Go: true, point: f.place(f.secondToll.shoals.Jobs[16].Steps[1].Site).point})
		for k := 0; k < 60 && e.dist(f.anchor()) > 12 && !c.v.Combat; k++ {
			c.turn("")
		}
	}
	c.turn("engage:" + lightCaptain)
	var result chainResult
	chain := f.secondToll.shoals.Lightship.Phases[0]
	warned := false
	for c.ticks < 1800 && c.wipes == 0 && e.HP > 0 {
		marked := e.Cast == chain.Name && e.Remaining > 0
		if marked && !warned {
			result.chains++
			seen := false
			for _, v := range c.v.Enemies {
				if v.ID == e.ID && v.CastWarning == chain.Levy.Warning && v.Radius > 0 {
					seen = true
				}
			}
			if !seen {
				t.Fatal("hidden chain mark")
			}
		}
		warned = marked
		if marked && !answer {
			c.tick("")
		} else {
			c.haulTurn()
		}
	}
	result.damage, result.heals = c.pressure.damage, c.pressure.heal
	if c.wipes == 0 && c.kills == 0 {
		t.Fatalf("unresolved duel lens=%d answer=%t hp=%v captain=%d combat=%t distance=%.1f leader=%d target=%s mana=%v message=%q", lens, answer, f.Progress.HP, e.HP, c.v.Combat, e.dist(f.anchor()), f.Leader, f.Target, f.Mana, c.v.Message)
	}
	result.low, result.wipes, result.down = c.low, c.wipes, c.downs
	t.Logf("Captain lens=%d respond=%t combat=%.1fs result=%+v mana=%v", lens, answer, float64(c.combat)/10, result, f.Mana)
	return result
}

func TestCaptainLens(t *testing.T) {
	dir := trialBandDir(t)
	for _, lens := range []int{1, 2} {
		f := marchingTrio(t)
		f.openSchool()
		f.awardXP(10287 - f.Progress.XP)
		f.rest(&f.Progress)
		path := filepath.Join(t.TempDir(), "lens.json")
		p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: path}
		trialCheckpoint(p, dir)
		f = p.f
		f.awardXP(f.rules.Levels[19] - f.Progress.XP)
		f.questItem(lightActive, 1)
		f.questItem(lightLens, lens)
		f.revivePatrol(lightCaptain)
		f.warpInFormation(f.foe(lightCaptain).point.add(point{Z: -9}))
		trialCheckpoint(p, dir)
		f = p.f
		e := f.foe(lightCaptain)
		d := &f.secondToll.shoals.Lightship
		v := pulse(f, fieldCommand{Target: "scout:" + lightCaptain})
		if v.Combat || v.Focus == nil || !v.Focus.Scouting || v.Focus.CampCue != d.Glass[lens-1] {
			t.Fatalf("lens %d missing from scout after reload: %+v", lens, v.Focus)
		}
		e.Chasing = true
		chain := f.combatSpec(e.fieldEnemy).Phases[0]
		f.markLevy(e, chain, tank)
		center := point{e.AOEX, e.AOEZ}
		f.Members[striker] = center.add(point{X: (d.Radius + d.broad[0].Radius) / 2})
		trialCheckpoint(p, dir)
		f = p.f
		e = f.foe(lightCaptain)
		if e == nil || e.Cast != chain.Name || e.Radius != chain.Radius || e.Remaining != chain.Windup || f.insideImpact(striker, center, e.Radius) != (lens == 2) {
			t.Fatalf("lens %d lost marked area", lens)
		}
		want := d.Phases[0].Windup
		if lens == 2 {
			want += d.Delay
		}
		if e.Remaining != want {
			t.Fatalf("lens %d warning %f want %f", lens, e.Remaining, want)
		}
	}
}

func TestCaptainPatrolOrder(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.questItem(lightActive, 1)
	f.revivePatrol(lightCaptain)
	i, e := f.liveFoe(lightCaptain)
	if e == nil || i < 1 {
		t.Fatal("missing captain")
	}
	shifted := *f
	other := f.world.Patrols[0]
	other.ID = "distant_patrol"
	foe := f.Foes[0]
	foe.ID = other.ID
	shifted.world.Patrols = slices.Insert(slices.Clone(f.world.Patrols), i, other)
	shifted.Foes = slices.Insert(slices.Clone(f.Foes), i, foe)
	turned := false
	for range 240 {
		f.Elapsed += combatStep
		shifted.Elapsed = f.Elapsed
		f.patrol(i, combatStep)
		shifted.patrol(i+1, combatStep)
		b := shifted.Foes[i+1]
		if e.point != b.point || e.Pause != b.Pause || e.Reverse != b.Reverse {
			t.Fatalf("roster changed the patrol at %.2fs", f.Elapsed)
		}
		turned = turned || e.Reverse
	}
	if !turned {
		t.Fatal("captain never turned at the helm")
	}
}
