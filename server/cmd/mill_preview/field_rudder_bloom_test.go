package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedRudderBloom(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIG_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_RIG_REPLAY to the two earned winch saves")
	}
	dir := trialBandDir(t)
	for _, size := range []int{1, 3} {
		modes := []string{"passive", "active"}
		if size == 3 {
			modes = append(modes, "preset", "spread")
		}
		for _, mode := range modes {
			name := fmt.Sprintf("%d-%s", size, mode)
			t.Run(name, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, fmt.Sprintf("%d-winch.json", size)), name)
				c, f := p.campaign, p.f
				d := f.secondToll.shoals
				if f.Progress.Size != size || f.progress(d.Jobs[12].Quest) != 2 || f.shoalToken() != 0 {
					t.Fatal("expected unloaded winch")
				}
				for range d.Lightship.Tension {
					for _, k := range []int{0, 1} {
						pierChoice(c, d.Jobs[12].Steps[2].Site, fmt.Sprintf(":2:%d:%d", k, f.shoalToken()))
					}
				}
				c.visit(d.Jobs[12].Quest.NPC)
				c.claim(d.Jobs[12].Quest.ID)
				c.acceptQuest(d.Jobs[13].Quest.ID)
				s := f.shoalStep(13, 0)
				pierChoice(c, s.Site, fmt.Sprintf(":0:%d:%d", s.Correct, f.shoalToken()))
				l := f.rigGuard(13, 1)
				if l == nil || l.Guard != "shoal_bloom" || c.wipes+c.kills != 0 {
					t.Fatal("expected guarded rudder")
				}
				if mode == "preset" || mode == "spread" {
					p.roadOrders("preset")
					checkRudderOrder(c, l.Guard, mode == "spread", save)
					return
				}
				save("rudder")
				runReleaseFight(c, l.Guard, f.shoalStep(13, 1).Site, mode)
				if mode == "active" && f.rigGuard(13, 1) != nil {
					t.Fatal("rudder still blocked")
				}
			})
		}
	}
}

func checkRudderOrder(c *campaign, id string, spread bool, save func(string)) {
	f := c.f
	i, e := f.liveFoe(id)
	patrol := f.currentPatrol(i)
	c.input(fieldCommand{Go: true, point: f.place(f.shoalStep(13, 1).Site).point})
	for k := 0; k < 180 && e.dist(f.anchor()) > 12 && !c.v.Combat; k++ {
		c.tick("")
	}
	c.turn("engage:" + id)
	for k := 0; k < 100 && !liveBlast(e); k++ {
		c.tick("")
	}
	if e.Cast != patrol.Opener.Name {
		c.fail("missing tiller cast")
	}
	save("cast")
	if spread {
		c.input(fieldCommand{Formation: "spread"})
	}
	for k := 0; k < 80 && e.Cast == patrol.Opener.Name; k++ {
		c.tick("")
	}
	c.t.Logf("After tiller spread=%t mana=%v next=%q", spread, f.Mana, e.Cast)
	if e.Cast == patrol.Opener.Name || (e.Cast == patrol.FollowUp.Name) == spread {
		c.fail("unexpected spill after tiller")
	}
	save("impact")
	for k := 0; k < 160 && c.v.Combat && c.wipes == 0; k++ {
		c.haulTurn()
	}
	if c.wipes != 0 || f.rigGuard(13, 1) != nil {
		c.fail("could not recover after spill")
	}
}

func TestRudderBloomSpread(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "bloom.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	i, e := f.liveFoe("shoal_bloom")
	if e == nil {
		t.Fatal("missing bloom")
	}
	f.warp(e.add(point{Z: -3}))
	f.Target = e.ID
	f.advanceFoe(i, combatStep)
	patrol := f.currentPatrol(i)
	if !liveBlast(e) || e.Cast != patrol.Opener.Name || patrol.Opener.CrowdDrain <= 0 {
		t.Fatal("missing rudder warning")
	}
	mark := point{e.AOEX, e.AOEZ}
	outside := mark.add(point{X: e.Radius + 1})
	f.Members = [3]point{mark, mark, mark}
	for _, inside := range []int{1, 2, 3} {
		t.Run(fmt.Sprint(inside), func(t *testing.T) {
			p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "cast.json")}
			trialCheckpoint(p, dir)
			b := p.f
			a := b.foe(e.ID)
			want := b.Mana
			for j := range b.Progress.Size {
				if j >= inside {
					b.Members[j] = outside
				} else if inside >= 2 {
					want[j] -= float64(patrol.Opener.CrowdDrain)
				}
			}
			b.advanceFoe(i, a.Remaining+combatStep)
			if b.Mana != want || (a.Cast == patrol.FollowUp.Name) != (inside >= 2) {
				t.Fatalf("mana %v, expected %v, next cast %q", b.Mana, want, a.Cast)
			}
		})
	}
}
