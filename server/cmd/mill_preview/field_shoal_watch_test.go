package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReefWatch(t *testing.T) {
	root := os.Getenv("KITHLANDS_REEF_REPLAY")
	if root == "" {
		t.Skip("requires earned TestEarnedChair start saves")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"trio", "solo"} {
		for _, route := range []string{"wreck", "chair"} {
			base := name + "-" + route
			t.Run(base, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-start.json"), base)
				f := p.f
				q := f.secondToll.shoals.Jobs[7].Quest
				if f.progress(q) != 0 || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
					p.fail("wrong arrival")
				}
				start := f.Elapsed
				for n := range q.Goal {
					s := f.shoalStep(7, n)
					switch {
					case n == 2 && route == "chair":
						pierChoice(p.campaign, s.Site, ":2:1:0")
					case n == 3 && route == "chair":
						for _, tag := range []string{":chair:1:6:0", ":chair:1:3:1", ":chair:2:6:1", ":chair:2:4:0", ":chair:2:2:0"} {
							pierChoice(p.campaign, s.Site, tag)
						}
					default:
						pierChoice(p.campaign, s.Site, ":"+f.shoalAnswer(7, n, s.Correct, s))
					}
				}
				p.visit(q.NPC)
				p.claim(q.ID)
				if !f.done(q.ID) || p.wipes != 0 {
					p.fail("lost rescue")
				}
				p.acceptQuest("shoal_reef")
				s := f.shoalStep(8, 0)
				pierChoice(p.campaign, s.Site, ":"+f.shoalAnswer(8, 0, s.Correct, s))
				rock := f.place(f.shoalStep(8, 1).Site).point
				walkShore(p.campaign, []point{rock.add(point{X: 12})})
				p.input(fieldCommand{Target: "scout:shoal_raider"})
				save("bell")
				if err := f.save(p.path); err != nil {
					t.Fatal(err)
				}
				t.Logf("Bell %s after %.1fs %v low=%d", base, f.Elapsed-start, f.anchor(), p.low)
				for _, mode := range []string{"direct", "split", "linked", "active"} {
					t.Run(mode, func(t *testing.T) {
						r, save := earnedDrillFrom(t, dir, p.path, base+"-"+mode)
						reefRun(r.campaign, mode, save)
					})
				}
			})
		}
	}
}

func reefRun(c *campaign, mode string, save func(string)) {
	f := c.f
	c.pressure = &partyPressure{}
	c.patrolCasts = map[string]int{}
	c.patrolImpacts = map[string]int{}
	c.patrolStops = map[string]int{}
	c.companionsOnly = mode == "linked" || mode == "split" && f.Progress.Size == 3
	c.soloBasics = mode == "linked"
	c.input(fieldCommand{Target: "scout:shoal_raider"})
	rock := f.place(f.shoalStep(8, 1).Site).point
	last := 0.0
	if mode != "direct" {
		clear := false
		for k := 0; k < 390 && !c.v.Combat && !clear; k++ {
			c.tick("")
			for _, e := range c.v.Enemies {
				if e.ID != "shoal_crab" {
					continue
				}
				gap, aim := e.dist(rock), c.v.Focus
				if aim != nil {
					if mode == "split" {
						clear = aim.CampCue == f.secondToll.shoals.Relief.Opening
						if clear && (gap < 16 || gap < last || aim.ApproachRisk || len(aim.AssistIDs) != 0) {
							c.fail("false opening at the reef")
						}
					} else {
						clear = last > 0 && gap < last && gap <= 7 && slices.Contains(aim.AssistIDs, e.ID)
					}
				}
				last = gap
			}
		}
		if !clear {
			c.fail(fmt.Sprintf("no opening gap=%.2f aim=%+v", last, c.v.Focus))
		}
		save("approach")
	}
	c.input(fieldCommand{Go: true, point: rock})
	seen := false
	for k := 0; k < 740 && c.wipes == 0; k++ {
		if c.v.Combat {
			if !seen {
				a, b := f.foe("shoal_crab"), f.foe("shoal_raider")
				if a != nil && b != nil && a.Chasing && b.Chasing {
					seen = true
					save("linked")
				}
			}
			c.fight()
		} else if c.combat > 0 {
			break
		} else {
			c.tick("")
		}
	}
	c.t.Logf("Reef %s linked=%t kills=%d down=%d wipe=%d low=%d combat=%.1fs hp=%v mana=%.1f casts=%v hits=%v stops=%v", mode, seen, c.kills, c.downs, c.wipes, c.low, float64(c.combat)/10, f.Progress.HP, f.Mana[2], c.patrolCasts, c.patrolImpacts, c.patrolStops)

	switch mode {
	case "linked":
		if !seen || c.downs == 0 && c.wipes == 0 {
			c.fail("ignored a double pull without losing a companion")
		}
	case "split":
		if seen || c.kills != 1 || c.downs != 0 || c.wipes != 0 || f.foe("shoal_raider") != nil {
			c.fail("isolated pilot not defeated")
		}
	case "active":
		if !seen || c.kills < 1 || c.downs != 0 || c.wipes != 0 || f.foe("shoal_raider") != nil {
			c.fail("could not counter a double pull")
		}
	case "direct":
		if c.kills < 1 || c.downs != 0 || c.wipes != 0 || f.foe("shoal_raider") != nil {
			c.fail("failed direct pull")
		}
	}
	if mode == "split" {
		s := f.shoalStep(8, 1)
		pierChoice(c, s.Site, ":"+f.shoalAnswer(8, 1, s.Correct, s))
		if f.progress(f.secondToll.shoals.Jobs[8].Quest) != 2 || c.kills != 1 || c.wipes != 0 {
			c.fail("patrol blocked the decoy")
		}
	}
}

func TestReefSignal(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	i, splitter := f.liveFoe("shoal_crab")
	pilot := f.foe("shoal_raider")
	if splitter == nil || pilot == nil {
		t.Fatal("missing reef pair")
	}
	f.awardXP(f.rules.Levels[splitter.Level-1])
	f.rest(&f.Progress)
	f.warp(pilot.add(point{X: 12}))
	f.selectTarget("scout:" + pilot.ID)
	check := func(linked bool) {
		t.Helper()
		p := f.currentPatrol(i)
		splitter.point = point{p.ToX, p.ToZ}
		aim := f.frame(false).Focus
		if aim == nil || aim.ApproachRisk != linked || slices.Contains(aim.AssistIDs, splitter.ID) != linked {
			t.Fatal("wrong scout report", linked, aim)
		}
	}
	f.questItem("accepted:shoal_pitch", 1)
	check(false)
	f.questItem("done:shoal_pitch", 1)
	check(true)
	f.questItem("tidal:shoal_reef", 2)
	check(false)
}
