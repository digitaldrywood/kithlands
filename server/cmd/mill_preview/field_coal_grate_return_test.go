package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBurntGrate(t *testing.T) {
	dir := trialBandDir(t)
	for _, miss := range []bool{false, true} {
		t.Run(fmt.Sprint(miss), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("accepted:"+draftQuest, 1)
			f.openPressure(pressureBurst, true)
			for i := range f.Foes {
				if f.Foes[i].ID == cinderback {
					f.advanceFoe(i, .1)
				}
			}
			i, e := f.liveFoe(cinderback)
			if e == nil {
				t.Fatal("no Cinderback")
			}
			f.warp(e.point)
			e.Chasing = true
			f.markCast(e, f.currentPatrol(i).Opener.Name, 2, 3, e.point)
			d := f.secondToll.coal.Sounding.Pressure
			f.fallingCoals(e.point, 3, 0)
			if liveBlast(e) || e.Stun != d.Stun || f.Marks[pressureGrate] != 0 {
				t.Fatal("bait missed", e.Stun)
			}
			f.fallingCoals(e.point, 3, 1)
			if f.Marks[pressureGrate] != grateScorched {
				t.Fatal("no scorch")
			}
			f.clearPressure(pressureClear)
			i, e = f.liveFoe(boilerLouse)
			if e == nil {
				t.Fatal("missing louse")
			}
			f.warp(e.add(point{Z: -4}))
			f.advanceFoe(i, .1)
			if !liveBlast(e) || f.frame(false).Enemies[i].CastWarning != d.Steam {
				t.Fatal("no backdraft warning", e.Cast)
			}
			if !miss {
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if miss {
				if !liveBlast(e) || e.Cast != f.currentPatrol(i).Trap.FollowUp.Name {
					t.Fatal("missing second blast", e.Cast)
				}
			} else if e.Stun != d.Stun || liveBlast(e) || !e.BraceSpent {
				t.Fatal("block failed", e.Stun, e.Cast)
			}
			f.broodDrop(boilerLouse, &lootPile{})
			if !f.sowDormant(boilerLouse) {
				t.Fatal("returned twice")
			}
		})
	}
}

func TestEarnedGrateReturn(t *testing.T) {
	root := os.Getenv("KITHLANDS_GRATE_RETURN")
	if root == "" {
		t.Skip("earned gauges")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"overreach", "active", "idle", "solo"} {
		t.Run(mode, func(t *testing.T) {
			g := trialGame20(t)
			file := "3-gauge.json"
			if mode == "overreach" {
				file = "3-stoker.json"
			}
			if mode == "solo" {
				file = "1-gauge.json"
				g = testGame(t)
			}
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, file), mode)
			c := p.campaign
			c.pressure = &partyPressure{}
			c.tick("")
			j := c.f.secondToll.coal.Sounding.Jobs[2]
			gauge := j.Steps[1].Site
			start := c.f.Elapsed
			if mode == "overreach" {
				missLiveCoals(c, save)
			} else {
				c.visit(gauge)
				save("offer")
				if mode == "solo" {
					replyPier(c, gauge, ":1:0")
					pilotCaps(p, dir)
				} else {
					replyPier(c, gauge, ":1:2")
					c.companionsOnly = mode == "idle"
					pilotBrood(p)
					c.companionsOnly = false
				}
			}
			k := c.f.Marks[pressureGrate]
			t.Logf("after brood %s state=%d low=%d HP %v elapsed %.1fs", mode, k, c.low, c.f.Progress.HP, c.f.Elapsed-start)
			trialCheckpoint(p, dir)
			pierChoice(c, j.Steps[2].Site, ":2:1")
			pierChoice(c, j.Steps[3].Site, ":3:0")
			c.visit(j.Quest.NPC)
			save("result")
			p.turnInFitting(j.Quest, 1)
			c.fitBandWeapon(j.Quest)
			next := c.f.secondToll.coal.Sounding.Jobs[3]
			c.acceptQuest(next.Quest.ID)
			pierChoice(c, next.Steps[0].Site, ":0:1")
			save("approach")
			before := c.encounters
			if k == grateHot {
				checkHotGrate(p, g, dir, next.Reverse[0].Site, save)
			}
			c.visit(next.Reverse[0].Site)
			t.Logf("at trough %s state=%d fights=%d return=%d low=%d HP %v elapsed %.1fs", mode, c.f.Marks[pressureGrate], c.encounters, c.encounters-before, c.low, c.f.Progress.HP, c.f.Elapsed-start)
			if c.wipes != 0 || c.f.Marks[pressureGrate] != grateShut || (c.encounters > before) != (k == grateHot) {
				t.Fatal("unresolved pressure")
			}
			save("trough")
		})
	}
}

func missLiveCoals(c *campaign, save func(string)) {
	t := c.t
	i, e := c.f.liveFoe(pitchStoker)
	if e == nil {
		t.Fatal("missing stoker")
	}
	for range 32 {
		if e.Cast == c.f.currentPatrol(i).FollowUp.Name {
			break
		}
		c.tick("")
	}
	if e.Cast != c.f.currentPatrol(i).FollowUp.Name || !c.v.Enemies[i].PriorityWarning {
		t.Fatal("missed throw")
	}
	save("shot")
	c.input(fieldCommand{Go: true, point: point{X: e.AOEX, Z: e.AOEZ}})
	for range 27 {
		if !liveBlast(e) {
			break
		}
		c.tick("")
	}
	if c.f.Marks[pressureGrate] != grateScorched {
		t.Fatal("missed burn")
	}
	for n := 0; n < 160 && c.v.Combat && c.wipes == 0; n++ {
		c.fight()
	}
	if c.f.Marks[pressureGrate] != grateHot {
		t.Fatal("grate did not open")
	}
}

func checkHotGrate(p *pilgrimage, g *game, dir, site string, save func(string)) {
	c, t := p.campaign, p.t
	trialCheckpoint(p, dir)
	t.Run("east", func(t *testing.T) {
		detour, proof := earnedDrillWithGame(t, g, dir, p.path, "detour")
		goal := detour.f.place(site).point
		elbow := point{X: goal.X, Z: detour.f.anchor().Z}
		detour.input(fieldCommand{Go: true, point: elbow})
		for range 200 {
			if len(detour.f.path) == 0 || detour.v.Combat {
				break
			}
			detour.tick("")
		}
		if detour.f.anchor().dist(elbow) > 1 {
			t.Fatal("east approach blocked", detour.f.anchor())
		}
		detour.visit(site)
		if detour.encounters > 0 || detour.f.Marks[pressureGrate] != grateHot {
			t.Fatal("unsafe bypass", detour.encounters)
		}
		proof("trough")
	})
	c.input(fieldCommand{Go: true, point: c.f.place(site).point})
	for range 100 {
		if e := c.f.foe(boilerLouse); e != nil && liveBlast(e) {
			save("steam")
			trialCheckpoint(p, dir)
			t.Run("miss", func(t *testing.T) {
				m, proof := earnedDrillWithGame(t, g, dir, p.path, "miss")
				m.pressure = &partyPressure{}
				i, louse := m.f.liveFoe(boilerLouse)
				if louse == nil || !liveBlast(louse) || !m.v.Enemies[i].PriorityWarning {
					t.Fatal("missing rear warning")
				}
				m.input(fieldCommand{Go: true, point: point{X: louse.AOEX, Z: louse.AOEZ}})
				steam := louse.Cast
				for range 32 {
					if louse.Cast != steam {
						break
					}
					m.tick("")
				}
				if louse.Cast != m.f.currentPatrol(i).Trap.FollowUp.Name {
					t.Fatal("rear miss did not burst", louse.Cast, m.f.Progress.HP)
				}
				proof("burst")
				m.visit(site)
				if m.wipes > 0 || m.f.Marks[pressureGrate] != grateShut {
					t.Fatal("unrecoverable miss")
				}
				t.Log("miss low", m.low)
			})
			return
		}
		c.tick("")
	}
	t.Fatal("hot approach missed the grate")
}
