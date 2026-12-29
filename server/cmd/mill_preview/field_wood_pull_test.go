package main

import (
	"fmt"
	"os"
	"testing"
)

func TestEarnedBellPull(t *testing.T) {
	path := os.Getenv("KITHLANDS_PULL_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_PULL_REPLAY to an earned afterWood save")
	}
	dir := trialBandDir(t)
	for k, tag := range []string{"song", "hammer"} {
		t.Run(tag, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, tag)
			c := p.campaign
			if !c.f.done("wood_sills") || c.f.done("wood_shadow") {
				t.Fatal("expected wood_sills return")
			}
			pierChoice(c, woodCart, ":cross")
			for i := 17; i <= 18; i++ {
				q := c.f.secondToll.wood.Jobs[i].Quest
				c.acceptQuest(q.ID)
				for n := 0; n < q.Goal; n++ {
					s := c.f.woodStep(i, n)
					choice := s.Correct
					if i == 18 && n == 1 && k == 1 {
						fightPip(c, q)
						continue
					}
					if i == 18 && n == 0 {
						choice = k
					}
					pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, choice))
				}
				c.visit(q.NPC)
				c.claim(q.ID)
				trialCheckpoint(p, dir)
			}
			save("pip")
			pilotBellPull(p, dir, save, false)
		})
	}
}

func TestWoodBellPull(t *testing.T) {
	woodBranchRuns(t, "echo", func(p *pilgrimage, dir string, homes, lure int) {
		p.f.questItem("done:wood_pip", 1)
		p.f.questItem(woodLure, lure+1)
		p.tick("")
		pilotBellPull(p, dir, func(string) {}, true)
	})
}

func pilotBellPull(p *pilgrimage, dir string, save func(string), retry bool) {
	c := p.campaign
	start, kills := c.f.Elapsed, c.kills
	q := c.f.secondToll.wood.Jobs[pullIndex].Quest
	north, south := c.f.secondCradle(false), c.f.secondCradle(true)
	if dest, _ := c.f.woodCross(north); dest != "" || c.v.Wood.Pull != 0 {
		c.fail("early second crossing")
	}
	c.acceptQuest(q.ID)
	walk := func(at point) {
		c.input(fieldCommand{Go: true, point: at})
		for k := 0; k < 165 && len(c.f.path) != 0; k++ {
			c.tick("")
		}
		if at.dist(c.f.anchor()) > .75 {
			c.fail(fmt.Sprintf("could not reach %v", at))
		}
	}
	for n := 0; n < q.Goal; n++ {
		s := c.f.woodStep(pullIndex, n)
		if n == 3 {
			first := c.f.woodCradle(false)
			mintGuide(p, q.ID, first, true)
			pierChoice(c, first, ":cross")
		}
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, ":"+c.f.woodToken(pullIndex, n, k)) }
		if len(s.Choices) == 2 && retry {
			press(1 - s.Correct)
			if c.f.progress(q) != n {
				c.fail("bad fitting advanced")
			}
		}
		if n == 5 {
			if c.v.Wood.Tug == nil || c.v.Wood.Pull != 1 {
				c.fail("no coil")
			}
			home := c.f.place(south).point
			turn := *c.v.Wood.Tug
			shown := false
			for _, row := range c.v.Quests {
				if row.ID == q.ID && row.Beacon != nil && row.Beacon.point == turn {
					shown = true
				}
			}
			if !shown {
				c.fail("missing coil beacon")
			}
			save("coil")
			if retry {
				c.tick("reply:toll:" + south + ":" + c.f.woodToken(pullIndex, n, 0))
				if c.f.progress(q) != n {
					c.fail("skipped pull")
				}
				walk(point{0, home.Z})
				if c.f.Marks[pullMark] != pullSnag {
					c.fail("missed loose line")
				}
				trialCheckpoint(p, dir)
				walk(home)
				if c.f.Marks[pullMark] != pullOut {
					c.fail("tug did not reset")
				}
			}
			walk(turn)
			if c.f.Marks[pullMark] != pullBack {
				c.fail("missed coil")
			}
			trialCheckpoint(p, dir)
			save("turn")
			if c.v.Wood.Tug == nil || *c.v.Wood.Tug != turn {
				c.fail("moved coil")
			}
			walk(home)
			if c.f.Marks[pullMark] != pullReady {
				c.fail("line did not ring")
			}
		}
		press(s.Correct)
		if c.f.progress(q) != n+1 {
			c.fail("lost wire at " + s.Site)
		}
	}
	first := c.f.woodCradle(true)
	mintGuide(p, q.ID, first, true)
	pierChoice(c, first, ":cross")
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.v.Wood.Pull != 2 || c.v.Wood.Tug != nil || c.kills != kills {
		c.fail("did not restore second cradle")
	}
	elapsed := c.f.Elapsed - start
	for _, site := range []string{north, south, c.f.woodCradle(false), c.f.woodCradle(true)} {
		dest, _ := c.f.woodCross(site)
		if dest == "" {
			c.fail("lost cradle " + site)
		}
		pierChoice(c, site, ":cross")
		if !c.f.near(c.f.place(dest)) {
			c.fail("wrong bank")
		}
		if site == north {
			save("open")
			row := journalEntry{ID: woodPullQuest, Action: "use:" + c.f.secondCradle(false)}
			c.f.woodDirection(&row, c.f.anchor())
			if row.Action != "use:"+south {
				c.fail("wrong return crossing " + row.Action)
			}
		}
	}
	c.t.Logf("bell pull %s lure %d %.1fs kills %d", north, c.f.Marks[woodLure], elapsed, c.kills-kills)
}
