package main

import (
	"testing"
	"time"
)

func TestWinchDefense(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[6] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("bell_roper").point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	pilotWinch(c)
}

func pilotWinchCaller(c *campaign) {
	c.t.Helper()
	c.acceptQuest("sunken_mile")
	pierChoice(c, ropeBell, ":sound")
	pierChoice(c, ropePost, ":trace")
	c.visit("bell_roper")
	c.claim("sunken_mile")
	c.acceptQuest("stolen_lay")
	pierChoice(c, ropeDrum, ":bait")
	for range 400 {
		if c.f.Marks[ropeActive] == 0 {
			break
		}
		if e := c.f.foe("ropewalk_caller"); e != nil && e.Remaining > 0 {
			c.input(fieldCommand{Target: e.ID, Action: "interrupt"})
		} else {
			c.fight()
		}
	}
	if c.f.Marks["ropewalk:stolen_lay"] != 1 {
		c.fail("failed to silence Tassel")
	}
	c.visit("bell_roper")
	c.claim("stolen_lay")
}

func pilotWinch(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	pilotWinchCaller(c)
	c.acceptQuest("two_hooks")
	pierChoice(c, ropeDrum, ":defend")
	c.input(fieldCommand{Go: true, point: point{X: -23, Z: 25}})
	for range 650 {
		if c.f.Marks[ropeActive] == 0 {
			break
		}
		if len(c.f.path) > 0 {
			c.tick("")
		} else {
			c.fight()
		}
	}
	if c.f.Marks["ropewalk:two_hooks"] != 1 {
		c.fail("lost cable")
	}
	c.visit("bell_roper")
	c.claim("two_hooks")
	if c.f.questAction("quest:two_hooks") {
		c.fail("duplicate salvage")
	}
	c.t.Logf("Winch %.1fs minHP %d%% downs %d", c.f.Elapsed-start, c.low, c.downs)
}

func TestWinchRetreat(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[6] - f.Progress.XP)
	f.warp(f.place(ropeDrum).point)
	q := f.secondToll.walk.Quests[0]
	f.questItem("accepted:"+q.ID, 1)
	f.ropeReply("bait")
	if f.Marks[ropeActive] != 0 {
		t.Fatal("stale bait started a fight")
	}
	f.Marks["done:"+q.ID] = 1
	f.Marks["accepted:stolen_lay"] = 1
	f.ropeReply("bait")
	caller := f.foe("ropewalk_caller")
	if caller == nil || !f.ropeStrike(caller, caller.point, 1) || f.foe(caller.ID) != nil {
		t.Fatal("missed call did not end attempt")
	}
	f.Marks["done:stolen_lay"] = 1
	f.Marks["accepted:two_hooks"] = 1
	f.ropeReply("defend")
	if f.Marks[ropeActive] != 2 {
		t.Fatal("no defense")
	}
	f.warp(f.place("bell_roper").point)
	f.checkRopeDefense()
	if f.Marks[ropeActive] != 0 || f.foe("ropewalk_hound") != nil {
		t.Fatal("retreat left active defenders")
	}
	f.warp(f.place(ropeDrum).point)
	f.ropeReply("defend")
	hook := f.foe("ropewalk_left")
	if hook == nil || !f.ropeStrike(hook, f.place(ropeDrum).point, 2.6) || f.Marks[ropeActive] != 0 || f.Marks["ropewalk:two_hooks"] != 0 {
		t.Fatal("unprotected hook did not cut cable")
	}
}
