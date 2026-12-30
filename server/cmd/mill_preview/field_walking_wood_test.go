package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWalkingWood(t *testing.T) {
	dir := trialBandDir(t)
	for i, start := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		for side := range 2 {
			t.Run(fmt.Sprintf("party%d/side%d", i, side), func(t *testing.T) {
				f := start(t)
				if f.place(woodCart).ID != "" {
					t.Fatal("wood in live save")
				}
				f.openSchool()
				f.awardXP(f.rules.Levels[14] - f.Progress.XP)
				f.rest(&f.Progress)
				f.warpInFormation(f.place("salt_clerk").point)
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "wood.json")}
				trialCheckpoint(p, dir)
				if dest, _ := c.f.woodCross(woodCart); dest != "" {
					t.Fatal("underlevel cart")
				}
				c.f.awardXP(c.f.rules.Levels[19] - c.f.Progress.XP)
				c.f.Seed = c.f.Seed&^8 | int64(side)<<3
				c.f.rest(&c.f.Progress)
				trialCheckpoint(p, dir)
				pilotWood(p, dir, i, side)
				pilotWoodYard(p, dir, i, side)
			})
		}
	}
}

func woodFixture(c *campaign, label string) {
	if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
		for prefix, z := range map[string]float64{"": 0, "row": 1770, "bank": 1810} {
			path := filepath.Join(root, prefix+label+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			image := *c.f
			if z > 0 {
				image.Facing = point{Z: -1}
				image.warpInFormation(point{-27, z})
			}
			if err := image.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
}

func pilotWood(p *pilgrimage, dir string, choice, side int) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	defended := 0
	d := &c.f.secondToll.wood
	guide := func(id, site string) { c.t.Helper(); mintGuide(p, id, site, true) }
	mintGuide(p, "wood_rings", woodCart, false)
	pierChoice(c, woodCart, ":cross")
	if c.v.Wood == nil || c.v.Wood.Side != side*2-1 || c.v.Wood.Stage != 0 {
		c.fail("no survey")
	}
	if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("wood_cot").point {
		c.fail("missing local grave")
	}
	for i, j := range d.Jobs[:3] {
		q := j.Quest
		c.acceptQuest(q.ID)
		if i == 1 && side == 0 {
			woodFixture(c, fmt.Sprintf("before%d", choice))
		}
		for n := range j.Steps {
			if i == 1 && n == 1 {
				defended = pilotYoke(p, dir)
			}
			if i == 2 && n < 2 {
				to := c.f.woodCradle(n == 1)
				guide(q.ID, to)
				pierChoice(c, to, ":cross")
			}
			s := c.f.woodStep(i, n)
			guide(q.ID, s.Site)
			press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k)) }
			if i == 1 && n == 0 {
				press(choice)
				c.turn(fmt.Sprintf("reply:toll:%s:1:0:%d", s.Site, 1-choice))
				if c.f.Marks[woodRoute] != choice+1 {
					c.fail("changed house plans")
				}
			} else {
				want := 0
				if i == 0 && n == 2 {
					want = side
				}
				if i == 1 && n == 1 || i == 2 && n == 2 {
					want = choice
				}
				if len(s.Choices) > 1 {
					press(1 - want)
					if c.f.progress(q) != n {
						c.fail("wrong reading accepted")
					}
				}
				press(want)
			}
			if c.f.progress(q) != n+1 {
				c.fail("lost step " + s.Site)
			}
			if i == 1 && n == 2 || i == 2 && n == 0 {
				trialCheckpoint(p, dir)
				if side == 0 {
					for c.f.woodSeconds() > 0 {
						c.turn("")
					}
					c.v = c.f.frame(false)
					guide(q.ID, s.Site)
					pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:0", i, n+1))
					if c.f.woodSeconds() <= 0 || c.f.progress(q) != n+1 {
						c.fail("restart lost progress")
					}
				}
			}
		}
		if i == 1 {
			if !c.f.woodOpen() || c.v.Wood.Stage != 3 {
				c.fail("failed to open")
			}
			if c.f.anchor().Z > 1790 {
				pierChoice(c, c.f.woodCradle(true), ":cross")
			}
		}
		guide(q.ID, q.NPC)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
		if !c.f.done(q.ID) {
			c.fail("unpaid job " + q.ID)
		}
		if i == 2 && side == 0 {
			woodFixture(c, fmt.Sprintf("after%d", choice))
		}
	}
	if c.f.woodCradle(false) != woodPrefix+d.Sides[side^choice]+"_north" {
		c.fail("wrong cradle")
	}
	pierChoice(c, woodPrefix+d.Sides[1-(side^choice)]+"_north", ":leave")
	pierChoice(c, c.f.woodCradle(false), ":cross")
	trialCheckpoint(p, dir)
	pierChoice(c, c.f.woodCradle(true), ":cross")
	pierChoice(c, woodHome, ":cross")
	if !c.f.wild.Reach.inside(c.f.anchor()) || c.v.Wood != nil || c.kills != kills+defended || c.wipes > 0 {
		c.fail("unsafe return")
	}
	c.t.Logf("Wood elapsed=%.1f xp=%d route=%d side=%d kills=%d", c.f.Elapsed-start, c.f.Progress.XP-xp, choice, side, c.kills-kills)
}

func TestWoodHabitat(t *testing.T) {
	dir := trialBandDir(t)
	load := func(t *testing.T, path string) *fieldSession {
		t.Helper()
		f, err := testGame(t).newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		if f.almanac.Places["wood"].Name == "" || f.almanac.Circles["wood"].Title == "" {
			t.Fatal("missing yard")
		}
		return f
	}
	t.Run("formation", func(t *testing.T) { checkSquareWorkers(t, load(t, ""), "wood") })
	for i, prize := range []string{"apple", "flax"} {
		t.Run(prize, func(t *testing.T) {
			f := load(t, "")
			f.warp(f.place("wood_cot").point)
			act := func(action string) skyReport { return pulse(f, fieldCommand{Action: "sky:" + action}).Sky }
			mintGuide(&pilgrimage{campaign: &campaign{f: f, t: t, v: f.frame(false)}}, f.wild.Delta.Tale.ID, woodHome, false)
			dawn := act("Dawn")
			if dawn.Place != "wood" || !dawn.Present || !dawn.Gather || dawn.Weather == "" || dawn.RoadFronts["wood"] != dawn.Weather {
				t.Fatal("missing pip hare or residents", dawn)
			}
			act("observe:wood")
			act(fmt.Sprintf("circle:wood:%d", i+1))
			act("Dusk")
			act("circle:wood:return")
			day := act("Day")
			if day.Work == nil || day.Work.Command == "" || day.Work.Prize != f.material(prize).Name {
				t.Fatal("missing shelf", day.Work)
			}
			count := f.count(prize)
			act(day.Work.Command)
			path := filepath.Join(t.TempDir(), "shelf.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f = load(t, path)
			after := act(day.Work.Command)
			if f.count(prize) != count+1 || after.Work == nil || after.Work.Wait <= 0 || len(after.Seen) != 1 || after.Seen[0] != "wood" {
				t.Fatal("lost record or repeated gift", after)
			}
		})
	}
}
