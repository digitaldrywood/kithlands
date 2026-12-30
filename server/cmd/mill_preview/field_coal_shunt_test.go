package main

import (
	"os"
	"strings"
	"testing"
)

func TestEarnedPost(t *testing.T) {
	path := os.Getenv("KITHLANDS_POST")
	if path == "" {
		t.Skip("set KITHLANDS_POST to a completed draft at Beryl")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, path, "wallow")
	c := p.campaign
	d := c.f.secondToll.coal.Sounding
	if !c.f.done(draftQuest) {
		q := d.Jobs[2].Quest
		c.visit(q.NPC)
		p.turnInFitting(q, 1)
		c.fitBandWeapon(q)
	}
	p.bunk("sow_camp")
	c.acceptQuest(sowFinish)
	j := d.Jobs[3]
	pierChoice(c, j.Steps[0].Site, ":0:1")
	save("east")
	pierChoice(c, j.Reverse[0].Site, ":1:0")
	save("gate")
	c.input(fieldCommand{Formation: "spread"})
	post := c.f.place(sowPost).point
	e := c.f.foe(sowBoss)
	if e == nil {
		c.fail("no sow after gong")
	}
	c.input(fieldCommand{Go: true, point: post})
	for n := 0; n < 120 && e.Remaining == 0; n++ {
		if c.f.anchor().dist(post) < .5 && !c.v.Combat {
			c.turn("engage:" + sowBoss)
		} else {
			c.tick("")
		}
	}
	if !liveBlast(e) {
		c.fail("no charge")
	}
	mark := point{e.AOEX, e.AOEZ}
	t.Logf("Bait %s %.1fs to post %.2fm, party %v", e.Cast, e.Remaining, mark.dist(post), c.f.Members)
	save("charge")
	c.input(fieldCommand{Go: true, point: mark.add(point{Z: -5})})
	for n := 0; n < 45 && liveBlast(e); n++ {
		c.tick("")
	}
	if !e.PostStruck {
		c.fail("bait missed")
	}
	save("hit")
	trialCheckpoint(p, dir)
	if e := c.f.foe(sowBoss); e == nil || !e.PostStruck {
		c.fail("missed strike after reload")
	}
	pilotSowFight(p)
	if c.f.Marks[shuntRing] != 1 {
		c.fail("post missed")
	}
	trialCheckpoint(p, dir)
	s := c.f.sowStep(&j, 3)
	pierChoice(c, s.Site, ":3:0")
	c.visit(j.Quest.NPC)
	c.claim(sowFinish)
	if !c.f.done(sowFinish) {
		c.fail("gate closed")
	}
	q := c.f.secondToll.coal.Choir.Jobs[0]
	c.acceptQuest(q.Quest.ID)
	pierChoice(c, choirHoist, ":sink")
	c.visit(q.Steps[0].Site)
	save("bench")
	trialCheckpoint(p, dir)
	for _, plan := range []string{"keep", "catch", "split"} {
		t.Run(plan, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, p.path, plan)
			c := p.campaign
			amber := c.f.count(d.Bonus)
			c.visit(q.Steps[0].Site)
			choice := ":shunt:" + plan
			cost := 1
			if plan == "keep" {
				choice = ":0:0"
				cost = 0
			}
			replyPier(c, q.Steps[0].Site, choice)
			trialCheckpoint(p, dir)
			if c.f.count(d.Bonus) != amber-cost {
				c.fail("amber debit")
			}
			c.pressure = &partyPressure{}
			pilotLamps(p, dir, plan != "catch", save)
			pierChoice(c, q.Steps[1].Site, ":1:1")
			pierChoice(c, choirReturn, ":rise")
			c.visit(q.Quest.NPC)
			c.claim(q.Quest.ID)
			trialCheckpoint(p, dir)
			if !c.f.done(q.Quest.ID) || c.f.count(d.Bonus) != amber-cost {
				c.fail("did not complete")
			}
			save("paid")
		})
	}
}

func TestPostShunt(t *testing.T) {
	dir := trialBandDir(t)
	for _, plan := range []string{"legacy", "empty", "catch", "split"} {
		t.Run(plan, func(t *testing.T) {
			p := choirPilot(t, dir, true)
			c := p.campaign
			d := c.f.secondToll.coal.Choir
			j := d.Jobs[0]
			bench := j.Steps[0].Site
			amber := c.f.secondToll.coal.Sounding.Bonus
			if plan != "legacy" {
				c.f.questItem(shuntRing, 1)
			}
			c.f.questItem("accepted:"+j.Quest.ID, 1)
			c.f.setCount(amber, 2)
			c.f.warpInFormation(c.f.place(bench).point)
			c.visit(bench)
			if plan == "empty" {
				c.f.setCount(amber, 0)
			}
			if plan == "legacy" || plan == "empty" {
				c.f.kilnChoirReply(bench, "shunt:catch")
				if c.f.Marks[shuntFit] != 0 || c.f.Marks[lampPhase] != 0 {
					c.fail("unauthorized fitting")
				}
				replyPier(c, bench, ":0:0")
				if c.f.Marks[lampPhase] != lampChoice {
					c.fail("base route missing")
				}
				return
			}
			if !strings.Contains(c.v.Council.Clue, d.Shunt.Bench) {
				c.fail("missing shunt preview")
			}
			replyPier(c, bench, ":shunt:"+plan)
			c.f.kilnChoirReply(bench, "shunt:catch")
			trialCheckpoint(p, dir)
			if c.f.count(amber) != 1 {
				c.fail("repeat fitting")
			}
			if plan == "catch" {
				if c.f.returnSeconds() != d.Lamps.Back+d.Shunt.Extra {
					c.fail("wrong relief")
				}
				pilotLamps(p, dir, false, func(string) {
					if v := c.v.Lamps; v != nil && v.Phase == lampReturn {
						if v.Duration != d.Lamps.Back+d.Shunt.Extra || v.Seconds <= float64(d.Lamps.Back) {
							c.fail("no extra time shown")
						}
						for range d.Lamps.Back * 10 {
							c.tick("")
						}
						if c.f.Marks[lampPhase] != lampReturn {
							c.fail("return catch sprang early")
						}
					}
				})
				return
			}
			gauge := j.Steps[1].Site
			pierChoice(c, gauge, ":air:1")
			c.input(fieldCommand{Go: true, point: c.f.place(choirReturn).point})
			for k := 0; k < 170 && c.f.Marks[lampPhase] == lampDefend; k++ {
				c.tick("")
			}
			if c.f.Marks[lampPhase] != lampChoice || c.f.Marks[shuntFit] != splitFlank || c.f.count(amber) != 1 {
				c.fail("lost fitting on retreat")
			}
			pierChoice(c, gauge, ":air:1")
			c.f.clearInlet(inletCaller)
			trialCheckpoint(p, dir)
			if c.f.foe(inletRunner) != nil || c.f.foe(inletHound) == nil || c.f.inletCue() != d.Shunt.Pen {
				c.fail("escaped gate")
			}
			c.f.clearInlet(inletHound)
			if c.f.foe(inletRunner) == nil || c.f.inletCue() != d.Shunt.Runner {
				c.fail("missing runner")
			}
		})
	}
}

func TestPostWithdrawal(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.coal.Sounding
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.awardXP(f.rules.Levels[17])
	f.questItem("accepted:"+sowFinish, 1)
	f.questItem(d.Jobs[3].Quest.Event, 2)
	f.questItem(sowRoute, 2)
	f.questItem(sowActive, 1)
	f.revivePatrol(sowBoss)
	e := f.foe(sowBoss)
	f.sowImpact(e, d.Phases[0].Name, f.place(sowPost).point, 0)
	if !e.PostStruck {
		t.Fatal("missed post")
	}
	e.disengage()
	if e.PostStruck {
		t.Fatal("carried strike to next attempt")
	}
	f.revivePatrol(sowBoss)
	pile := &lootPile{}
	f.sowDrop(f.foe(sowBoss), pile)
	if len(pile.Items) != 1 || f.Marks[shuntRing] != 0 {
		t.Fatal("wrong payout after retreat", pile.Items)
	}
}
