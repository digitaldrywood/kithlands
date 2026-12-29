package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotPlumb(c *campaign) {
	c.t.Helper()
	if c.f.errandID() != "brin" || c.f.activeLevel() < 3 {
		c.fail("expected a level three or higher visit to Splitstone")
	}
	pilotPlumbRoute(c, false)
}

func pilotPlumbRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B04", "brin", "plumb_", "board", early)
	job := c.f.hero("brin").ClassID
	p.offer("plumb_cups", 1)
	seats := []string{"lamp", "rope", "pick"}
	if job == "song" || job == "flame" {
		slices.Reverse(seats)
	}
	for _, seat := range seats {
		p.say(seat, 0)
	}
	if c.v.Plumb == nil || c.v.Plumb.Cups != 7 || c.v.Plumb.Ripple != 0 {
		c.fail("cup count or press timing incorrect")
	}
	p.say("press", 0)
	ripple := -1
	for _, note := range strings.Split(p.row("plumb_cups").Description, "\n") {
		if strings.Contains(note, "water jumps") {
			ripple = slices.Index([]string{"Lamplighter", "Ropemaker", "Miner"}, strings.Fields(note)[0])
		}
	}
	if ripple < 0 || c.v.Plumb.Ripple != 1<<ripple {
		c.fail("journal and water disagree")
	}
	p.say("press", ripple)
	p.finish("plumb_cups")
	p.offer("plumb_footing", 2)
	tool := 0
	if job != "song" && c.f.Lineup[c.f.Leader] == "brin" {
		tool = 1
	}
	p.say("board", tool)
	for _, seat := range seats {
		p.say(seat, 0)
	}
	if c.v.Plumb.Legs != 7 || c.v.Plumb.Trace != tool {
		c.fail("wrong floor route after sounding the legs")
	}
	if tool == 0 {
		p.say("sill", 1)
	}
	p.say("joint", 0)
	p.say("foot", 1)
	if !c.v.Plumb.Chalk {
		c.fail("missing chalk mark")
	}
	p.finish("plumb_footing")
	p.offer("plumb_brace", 3)
	for i, enemy := range []string{"plumb_mite_1", "plumb_mite_2"} {
		p.recover()
		card := p.open("lever")
		if len(card.Replies) != 1 {
			c.fail("missing lever handle")
		}
		if early && i == 0 && job == "song" {
			for range 120 {
				if c.v.Plumb.Tremor && c.v.Plumb.Window > 0.3 {
					break
				}
				c.tick("")
			}
			c.tick("reply:" + card.Replies[0].ID)
			if c.v.Council == nil || c.v.Plumb.Hold != 0 || len(c.v.Council.Replies) != 1 || c.v.Council.Replies[0].ID != card.Replies[0].ID {
				c.fail("premature pull lost the brace prompt")
			}
		}
		for range 120 {
			if c.v.Plumb != nil && !c.v.Plumb.Tremor && c.v.Plumb.Window >= 2.3 {
				break
			}
			c.tick("")
		}
		c.tick("reply:" + card.Replies[0].ID)
		if c.v.Plumb == nil || c.v.Plumb.Hold <= 0 {
			c.fail("lever did not start its hold")
		}
		for range 28 {
			if c.v.Plumb.Hold <= 0 {
				break
			}
			c.tick("")
		}
		action := "engage:" + enemy
		if c.v.Plumb.Braces != i+1 || p.row("plumb_brace").Action != action {
			c.fail("tooth failed to latch or wrong mite released")
		}
		for range 300 {
			if c.v.Plumb == nil {
				c.fail("left Splitstone during mite fight")
			}
			if c.v.Combat {
				c.fight()
				continue
			}
			if c.v.Plumb.Mites == i+1 {
				break
			}
			c.turn(action)
		}
		if c.v.Plumb.Mites != i+1 {
			c.fail("could not clear " + enemy)
		}
	}
	if !c.v.Plumb.Settled || c.v.Plumb.Petition {
		c.fail("the petition should still be on the floor")
	}
	p.say("table", 0)
	p.finish("plumb_brace")
	if !c.v.Plumb.Petition || c.v.QuestHosts["plumb_board"] != "" {
		c.fail("missing petition or stale offer")
	}
}

func TestPlumbEarly(t *testing.T) {
	for _, job := range []string{"ward", "cleave", "flame", "oath", "song"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "splitstone.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:brin:" + job + ":Dara")
			checkFounderInventory(t, c.v)
			if f.hero("brin").ClassID != job || c.v.Level != 1 || f.soloID() != "brin" {
				c.fail("wrong Brin starting state")
			}
			pilotPlumbRoute(c, true)
			if c.v.Visiting == "brin" {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin("brin") {
				p := pilgrimage{campaign: c, path: path}
				p.recruit("brin")
			}
			c.visit("camp")
			if !c.f.completedOrigin("brin") || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early council and origin run")
			}
			p := pilgrimage{campaign: c, path: path}
			p.checkpoint("Splitstone council · " + job)
			if job == "ward" {
				pilotStonebreaker(c)
				p.visit("camp")
			}
			pilotMining(c)
			p.visit("camp")
			p.checkpoint("Mining · " + job)
			if c.downs != 0 || !c.f.plumbState().Petition {
				c.fail("lost party member or petition")
			}
		})
	}
}
