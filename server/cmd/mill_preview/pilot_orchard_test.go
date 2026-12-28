package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOrchardJourney(t *testing.T) {
	for _, job := range []string{"flame", "ward", "leech", "oath"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "orchard.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			c.measureGearWear()
			if !c.v.Creating {
				t.Fatal("roster already populated")
			}
			c.tick("create:rook:" + job + ":Cora")
			checkFounderInventory(t, c.v)
			if f.hero("rook").ClassID != job {
				c.fail("unexpected Rook class")
			}
			p := &pilgrimage{campaign: c, path: path}
			p.recruit("rook")
			p.visit("camp")
			p.checkpoint("Ashfall Orchard")
			if c.v.Level < 3 {
				p.patrolQuests("letter")
			}
			if c.v.Level < 3 {
				p.patrolQuests("watch")
			}
			p.visit("camp")
			c.turn("story:visit:rook")
			pilotNursery(c)
			c.turn("story:leave")
			p.checkpoint("First Vale arrival")
			if job == "flame" {
				pilotEmber(c)
			}
			pilotToll(c, tollClerk)
			p.checkpoint("Nessa")
			p.patrolQuests("letter")
			p.patrolQuests("watch")
			if c.v.Level < 5 {
				p.route("market", "buy:mint", "buy:brook")
				p.acceptQuest("soup")
				p.visit("hearth")
				p.learnSecondary("Cooking")
				p.route("make:broth", "warden", "quest:soup")
			}
			p.visit("camp")
			p.checkpoint("Before forging")
			p.visit("market")
			for c.f.count("ration") < 8 {
				before := c.f.count("ration")
				c.turn("buy:ration")
				if c.f.count("ration") != before+1 {
					c.fail("could not buy food for the mine")
				}
			}
			c.provisioned = true
			(&homelandPilot{c: c}).recover()
			pilotSmith(c)
			p.checkpoint("Emberforge")
			p.prepared = true
			p.refit()
			p.patrolQuests("mine")
			p.visit("camp")
			p.checkpoint("Quarry return")
			if c.downs != 0 || c.wipes != 0 {
				c.fail("unsafe start")
			}
		})
	}
}
