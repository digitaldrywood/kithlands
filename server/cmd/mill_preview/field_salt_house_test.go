package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotHouse(p *pilgrimage) {
	c := p.campaign
	j := c.f.secondToll.house.Jobs[0]
	q := j.Quest
	xp := c.f.Progress.XP
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		s := c.f.houseStep(j, n)
		p.saltDirection(q.ID, s.Site, true, false)
		pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
		if c.f.progress(q) != n+1 {
			c.fail("missing trail " + s.Site)
		}
		if n == 1 {
			p.checkpoint("Cradle cloth")
		}
	}
	p.saltDirection(q.ID, q.NPC, true, true)
	c.visit(q.NPC)
	c.claim(q.ID)
	if !c.f.done(q.ID) || c.f.Progress.XP < xp+q.XP {
		c.fail("missing berth payment")
	}
	p.checkpoint(q.Name)
}

func TestSaltHouse(t *testing.T) {
	for _, seed := range []int{1, 9} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[10] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("salt_netkeeper").point)
			f.questItem("done:salt_type", 1)
			f.Seed = int64(seed)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "loft.json")}
			pilotHouse(p)
		})
	}
}
