package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func pilotWoodYard(p *pilgrimage, dir string, homes, machine int) {
	p.t.Helper()
	pilotWoodYardUntil(p, dir, homes, machine, 7)
}

func pilotWoodYardUntil(p *pilgrimage, dir string, homes, machine, last int) {
	c := p.campaign
	c.t.Helper()
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	travel, combat, walked := c.travel, c.combat, c.walked
	d := &c.f.secondToll.wood
	hunt := homes == 1 && machine == 1
	mintGuide(p, "wood_burr", woodCart, false)
	pierChoice(c, woodCart, ":cross")
	mintGuide(p, "wood_burr", c.f.woodCradle(false), true)
	pierChoice(c, c.f.woodCradle(false), ":cross")
	pierChoice(c, westTruck, ":leave")
	for i := 3; i <= last; i++ {
		j := d.Jobs[i]
		q := j.Quest
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) {
				token := c.f.woodToken(i, n, k)
				if i == 6 && n == 1 && c.v.Council != nil && c.f.detourHost == s.Site {
					c.turn("reply:toll:" + s.Site + ":" + token)
					return
				}
				pierChoice(c, s.Site, ":"+token)
			}
			pick := 0
			switch {
			case i == 3 && n == 2:
				pick = homes
			case i == 4 && n == 1 && hunt:
				s = j.Reverse[0]
				c.input(fieldCommand{Go: true, point: point{64, 1865}})
				for range 300 {
					if c.f.anchor().dist(point{64, 1865}) < .4 {
						break
					}
					c.tick("")
				}
				c.turn("engage:" + yardWolf)
				for range 360 {
					if c.wipes != wipes || c.kills != kills {
						break
					}
					if c.v.Combat {
						c.fight()
					} else {
						c.turn("")
					}
				}
				if c.kills != kills+1 || c.wipes != wipes {
					c.fail("wolf encounter")
				}
			case i == 4 && n == 2 && hunt:
				pick = 1
			case i == 5 && n == 2:
				pick = machine
			case i == 6 && n == 1:
				for range 3 {
					press(1)
				}
				if c.f.progress(q) != n || c.v.Council == nil || c.v.Wood.Tension != 0 || c.v.Wood.Target != 11+2*machine {
					c.fail("pawl did not reset")
				}
				duplicate := "reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 0)
				press(0)
				c.turn(duplicate)
				trialCheckpoint(p, dir)
				yardFixture(c, fmt.Sprintf("drum%d%d", homes, machine), point{0, 1863})
				if c.v.Wood.Tension != 3 {
					c.fail("replayed pull or lost tension")
				}
				press(1)
				pick = machine
			case i == 6 && n == 2:
				pick = machine
			case i == 7 && n == 1:
				pick = 1 - machine
			}
			inventory := ""
			if i == 4 && n == 1 {
				inventory = "flax"
				if hunt {
					inventory = "iron"
				}
			} else if i == 7 && n == 3 {
				inventory = []string{"apple", "honey"}[machine]
			}
			if inventory != "" {
				count := c.f.count(inventory)
				old := "reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, pick)
				press(pick)
				c.turn(old)
				if c.f.count(inventory) != count+2 {
					c.fail("lost or duplicate stores")
				}
			} else {
				press(pick)
			}
			if c.f.progress(q) != n+1 || c.wipes != wipes {
				c.fail("failed at " + s.Site)
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
		if !c.f.done(q.ID) {
			c.fail("lost yard turn-in")
		}
	}
	if last < 7 {
		return
	}
	if !c.v.Wood.Tram || c.v.Wood.Shaft != machine+1 || !hunt && c.kills != kills {
		c.fail("lost axle or unexpected fight")
	}
	yardFixture(c, fmt.Sprintf("west%d%d", homes, machine), point{-62, 1847})
	yardFixture(c, fmt.Sprintf("east%d%d", homes, machine), point{63, 1847})
	yardFixture(c, fmt.Sprintf("well%d%d", homes, machine), point{0, 1878})
	pierChoice(c, westTruck, ":cross")
	if !c.f.near(c.f.place(eastTruck)) {
		c.fail("failed eastbound tram")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, eastTruck, ":cross")
	if !c.f.near(c.f.place(westTruck)) {
		c.fail("failed westbound tram")
	}
	pierChoice(c, c.f.woodCradle(true), ":cross")
	pierChoice(c, woodHome, ":cross")
	if !c.f.wild.Reach.inside(c.f.anchor()) {
		c.fail("lost return")
	}
	c.t.Logf("Yard homes=%d machine=%d kills=%d xp=%d elapsed=%.1f travel=%.1f combat=%.1f meters=%.1f low=%d downs=%d", homes, machine, c.kills-kills, c.f.Progress.XP-xp, c.f.Elapsed-start, float64(c.travel-travel)/10, float64(c.combat-combat)/10, c.walked-walked, c.low, c.downs)
}

func yardFixture(c *campaign, label string, at point) {
	if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
		image := *c.f
		image.Facing = point{Z: -1}
		image.warpInFormation(at)
		path := filepath.Join(root, label+".json")
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			c.t.Fatal("expected unused path", path)
		}
		if err := image.save(path); err != nil {
			c.t.Fatal(err)
		}
	}
}

func TestWoodYardFromArrival(t *testing.T) {
	root := os.Getenv("KITHLANDS_WOOD_YARD_FROM")
	if root == "" {
		t.Skip("set KITHLANDS_WOOD_YARD_FROM to staged arrival saves")
	}
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, filepath.Join(root, fmt.Sprintf("after%d.json", i)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("wood_grate") || f.Marks[woodRoute] != i+1 || f.done("wood_burr") {
				t.Fatal("expected Wenna arrival save")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "yard.json")}
			pierChoice(c, woodHome, ":cross")
			pilotWoodYard(p, dir, i, i)
		})
	}
}

func TestYardWolfRequired(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	q := f.secondToll.wood.Jobs[4].Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	site := woodPrefix + "wolf"
	f.warp(f.place(site).point)
	for _, returning := range []bool{false, true} {
		wolf := f.foe(yardWolf)
		if wolf == nil {
			t.Fatal("missing wolf")
		}
		wolf.Returning = returning
		before := f.count("iron")
		f.woodReply(site, "4:1:0")
		if f.progress(q) != 1 || f.count("iron") != before || f.Marks[woodIron] != 0 {
			t.Fatal("stole iron", returning)
		}
	}
}
