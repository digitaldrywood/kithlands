package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPilotJourney(t *testing.T) {
	for _, job := range []string{"cleave", "chain", "spring", "oath"} {
		t.Run(job, func(t *testing.T) {
			c := pilotFounder(t, job)
			if job != "oath" {
				pilotLesson(c)
			}
			pilotSupply(c)
			c.visit("camp")
			c.report("P04 " + job)
			if c.wipes != 0 || c.downs != 0 || c.v.Combat || !c.f.near(c.f.place("camp")) {
				c.fail("unsafe return from pilot journey")
			}

		})
	}
}

func pilotFounder(t *testing.T, job string) *campaign {
	return pilotFounderBudget(t, job, nil)
}

func pilotFounderBudget(t *testing.T, job string, budget *journeyBudget) *campaign {
	return pilotFounderRules(t, job, budget, testGame(t), fieldShared)
}

func pilotFounderRules(t *testing.T, job string, budget *journeyBudget, g *game, rules string) *campaign {
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "pilot.json")
	f, err := g.newField(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	start := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	if !start.Creating {
		t.Fatal("expected blank roster")
	}
	c := &campaign{t: t, f: f, v: start, walkQuests: true, low: 100, dodgeWarnings: true}
	c.budget = budget
	if budget != nil || os.Getenv("KITHLANDS_PRESSURE") == "1" {
		c.pressure = &partyPressure{}
	}
	c.tick("create:alden:" + job + ":Rowan")
	checkFounderInventory(t, c.v)
	if c.pressure != nil {
		c.pacing = &questIntervals{paid: make(map[string]bool), at: f.Elapsed, xp: c.v.XP, gold: c.v.Gold}
	}
	if f.hero("alden").ClassID != job {
		t.Fatal("wrong class")
	}
	pilotFirstWatch(c)
	return c
}

func pilotFirstWatch(c *campaign) {
	t, f := c.t, c.f
	t.Logf("control %.1fs ration=%d water=%d", f.Elapsed, f.count("ration"), f.count("water"))
	pilotBakery(c)
	t.Logf("bakery %.1fs level=%d xp=%d", f.Elapsed, c.v.Level, f.Progress.XP)
	if choice := os.Getenv("KITHLANDS_APPRENTICE_ROUTE"); choice == "bell" || choice == "reed" {
		j := 0
		if choice == "reed" {
			j = 1
		}
		pilotRescuePupil(c, f.story("alden"), j)
	} else {
		p := pilgrimage{campaign: c}
		p.recruit("alden")
	}
	t.Logf("first watch %.1fs level=%d xp=%d gold=%d kills=%d", f.Elapsed, c.v.Level, f.Progress.XP, f.Gold, c.kills)
	c.visit("camp")
	c.turn("story:visit:alden")
	pilotWatch(c)
	if !f.done("shift_signal") {
		c.fail("watch incomplete")
	}
	c.turn("story:leave")
}
