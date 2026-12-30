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
				pilotDockRig(c, d.Jobs[12].Steps[2].Site)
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

func TestRudderWatch(t *testing.T) {
	live := fresh(t)
	live.awardXP(live.rules.Levels[14] - live.Progress.XP)
	if live.level() != 15 || live.foe("shoal_darter") != nil || live.foe("shoal_bloom") != nil || len(live.secondToll.shoals.Jobs) != 0 {
		t.Fatal("drydock encounter reached public rules")
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	fi, fry := f.liveFoe("shoal_darter")
	bi, bloom := f.liveFoe("shoal_bloom")
	if fry == nil || bloom == nil {
		t.Fatal("missing rudder patrol")
	}
	home := f.currentPatrol(fi).point
	f.questItem("done:shoal_rig", 1)
	f.Marks[belayFirst] = 2
	if f.currentPatrol(fi).point != home {
		t.Fatal("starboard disturbed the infirmary")
	}
	f.Marks[belayFirst] = 1
	fry.point = f.currentPatrol(fi).point
	if fry.point == home {
		t.Fatal("port did not draw the fry")
	}
	f.warpInFormation(bloom.add(point{X: -3, Z: -2}))
	if ids, _ := f.patrolAssistIDs(bi); len(ids) != 1 || ids[0] != fry.ID {
		t.Fatal("missing fry warning from the road", ids)
	}
	f.warpInFormation(bloom.add(point{Z: 4}))
	if ids, _ := f.patrolAssistIDs(bi); len(ids) != 0 {
		t.Fatal("unexpected helper on the south side", ids)
	}
	f.questItem("done:shoal_tiller", 1)
	if f.currentPatrol(fi).point != home {
		t.Fatal("fry never returned to the infirmary")
	}
}

func TestEarnedRudderApproach(t *testing.T) {
	root := os.Getenv("KITHLANDS_RUDDER_REPLAY")
	if root == "" {
		t.Skip("requires 1-active-rudder and 3-active-rudder saves from TestEarnedRudderBloom")
	}
	dir := trialBandDir(t)
	for _, size := range []int{1, 3} {
		for _, mode := range []string{"direct", "south"} {
			name := fmt.Sprintf("%d-%s", size, mode)
			t.Run(name, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, fmt.Sprintf("%d-active-rudder.json", size)), name)
				c, f := p.campaign, p.f
				site := f.place(f.shoalStep(13, 1).Site)
				c.pressure = &partyPressure{}
				c.patrolCasts, c.patrolImpacts = map[string]int{}, map[string]int{}
				if f.Progress.Size != size || f.rigGuard(13, 1) == nil || f.belayMark(belayFirst) != 1 {
					t.Fatal("expected a guarded rudder with the spare line to port")
				}
				if mode == "south" {
					pointSouth := point{X: 58, Z: 1630}
					c.input(fieldCommand{Go: true, point: pointSouth})
					for k := 0; k < 300 && f.anchor().dist(pointSouth) > 0.5 && !c.v.Combat; k++ {
						c.tick("")
					}
					if c.v.Combat || f.anchor().dist(pointSouth) > 0.5 {
						c.fail("unexpected southern threat")
					}
				}
				c.input(fieldCommand{Go: true, point: site.point})
				linked := false
				for k := 0; k < 500 && c.wipes == 0 && (c.kills == 0 || c.v.Combat); k++ {
					a, b := f.foe("shoal_darter"), f.foe("shoal_bloom")
					if a != nil && b != nil && a.Chasing && b.Chasing && !linked {
						linked = true
						save("pair")
					}
					if c.v.Combat {
						c.haulTurn()
					} else {
						c.tick("")
					}
				}
				t.Logf("Rudder %s linked=%t low=%d mana=%.1f damage=%d kills=%d downs=%d wipes=%d casts=%v hits=%v", name, linked, c.low, c.pressure.mana, c.pressure.damage, c.kills, c.downs, c.wipes, c.patrolCasts, c.patrolImpacts)
				if c.wipes != 0 || c.downs != 0 || c.f.rigGuard(13, 1) != nil || c.v.Combat || linked != (mode == "direct") {
					c.fail("wrong rudder pull")
				}
				trialCheckpoint(p, dir)
				if c.f.rigGuard(13, 1) != nil {
					c.fail("rudder guard returned")
				}
			})
		}
	}
}
