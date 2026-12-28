package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotCradle(p *pilgrimage, side int) {
	c := p.campaign
	d := c.f.secondToll.dive.Cradle
	q := d.Quest
	start, xp := c.f.Elapsed, c.f.Progress.XP
	c.acceptQuest(q.ID)
	p.saltDirection(q.ID, cradleGrate, true, false)
	pierChoice(c, cradleGrate, fmt.Sprintf(":cradle:set:%d", side+1))
	p.saltDirection(q.ID, cradleCoffer, true, false)
	last := 3 - side
	for n, k := range []int{last, 5 - last, last} {
		pierChoice(c, cradleCoffer, fmt.Sprintf(":cradle:pull:%d:%d", c.f.Marks[cradleTeeth], k))
		if n == 0 {
			p.checkpoint("Under tension")
			if c.f.Marks[cradleTeeth] != k || c.f.Marks[cradleHandle] != k {
				c.fail("lost winch setting")
			}
		}
	}
	p.saltDirection(q.ID, q.NPC, true, true)
	c.visit(q.NPC)
	c.claim(q.ID)
	p.checkpoint("Basket pay")
	prize := c.f.PaidQuests[q.ID]
	if !c.f.done(q.ID) || prize.Gold != q.Gold+side*d.Bonus || c.f.Marks[cradleSetting] != side+1 || prize.XP <= 0 {
		c.fail("lost winch payment")
	}
	c.t.Logf("Cradle route %d %.1fs XP %d to %d gold %d L%d", side, c.f.Elapsed-start, xp, c.f.Progress.XP, prize.Gold, c.v.Level)
}

func cradlePilot(t *testing.T, side int) *pilgrimage {
	t.Helper()
	f := fresh(t)
	if side == 1 {
		f = marchingTrio(t)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[11] - 43 - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("salt_jessa").point)
	f.questItem("done:"+saltBell, 1)
	for _, j := range f.secondToll.dive.Jobs[:4] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem(diveBranch, side+1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "basket.json")}
}

func TestSaltCradle(t *testing.T) {
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			p := cradlePilot(t, side)
			p.checkpoint("Before cable offer")
			if p.v.Level != 11 || p.f.questAction("quest:accept:"+diveFinal) {
				t.Fatal("early verdict")
			}
			pilotCradle(p, side)
			if p.v.Level != 12 || p.f.Marks[diveBranch] != side+1 || p.f.Marks[diveRuling] != 0 || p.f.questAction("quest:"+cradleQuest) {
				t.Fatal("lost case or duplicate pay")
			}
			p.acceptQuest(diveFinal)
			pierChoice(p.campaign, cradlePump, ":air")
			if p.f.Marks[diveAir] != p.f.diveCapacity() {
				t.Fatal("blocked court pump")
			}
			if side == 1 {
				p.visit(cradlePump)
				p.turn("reply:toll:" + cradlePump + ":cradle:ride")
				if !p.f.near(p.f.place(cradlePump)) {
					t.Fatal("sold cable still in service")
				}
				return
			}
			pierChoice(p.campaign, cradlePump, ":cradle:ride")
			if !p.f.near(p.f.place(cradleCoffer)) {
				t.Fatal("failed outbound ride")
			}
			p.checkpoint("West cage")
			pierChoice(p.campaign, cradleCoffer, ":cradle:ride")
			if !p.f.near(p.f.place(cradlePump)) {
				t.Fatal("failed return ride")
			}
		})
	}
}

func TestSaltCradleSlip(t *testing.T) {
	p := cradlePilot(t, 0)
	c := p.campaign
	q := c.f.secondToll.dive.Cradle.Quest
	c.acceptQuest(q.ID)
	pierChoice(c, cradleGrate, ":cradle:set:1")
	pierChoice(c, cradleCoffer, ":cradle:pull:0:3")
	if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
		t.Fatal("winch closed before second pull")
	}
	c.turn("reply:toll:" + cradleCoffer + ":cradle:pull:0:3")
	if c.f.Marks[cradleTeeth] != 3 {
		t.Fatal("duplicate pull accepted")
	}
	pierChoice(c, cradleCoffer, ":cradle:pull:3:3")
	if c.f.Marks[cradleTeeth] != 0 || c.f.Marks[cradleSlip] != 1 || c.f.progress(q) != 1 {
		t.Fatal("slipped drum credited")
	}
	pierChoice(c, cradleGrate, ":cradle:set:2")
	if c.f.Marks[cradleSetting] != 2 || c.f.progress(q) != 1 {
		t.Fatal("could not change drum")
	}
}
