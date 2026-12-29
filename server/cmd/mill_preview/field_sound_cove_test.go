package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedCove(t *testing.T) {
	dir := os.Getenv("KITHLANDS_COVE_DIR")
	if dir == "" {
		t.Skip("requires solo and trio earned moth handoffs")
	}
	for i, key := range []string{"boot38150", "bootteam38150"} {
		t.Run(key, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, "moth-"+key+"-paid.json"), "cove-"+key)
			c := p.campaign
			d := &c.f.secondToll.sound
			j := d.Jobs[2]
			if c.f.Progress.Size != 1+2*i || !c.f.done("salt_moth") || c.f.done("salt_cove") || len(c.f.PaidQuests) < 20 || c.v.Level < 13 {
				c.fail("expected earned Saltglass save after moth")
			}
			start := c.f.Elapsed
			c.acceptQuest(j.Quest.ID)
			pierChoice(c, j.Steps[0].Site, ":0:1")
			pilotCoveTow(p, i+1, save)
			p.saltDirection(j.Quest.ID, j.Steps[1].Site, true, false)
			pierChoice(c, j.Steps[1].Site, fmt.Sprintf(":1:%d", 1-i))
			p.saltDirection(j.Quest.ID, j.Quest.NPC, true, true)
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			p.checkpoint("Castaway paid")
			save("paid")
			paid := c.f.PaidQuests[j.Quest.ID]
			if paid.XP != j.Quest.XP || paid.Gold != j.Quest.Gold || c.f.Marks[soundRig] != 2-i || c.f.Marks[coveSide] != i+1 {
				c.fail("rescue changed rig or payoff")
			}
			t.Logf("Cove %s %.1fs path %.1fm combat %d gold %d", key, c.f.Elapsed-start, c.walked, c.kills, c.f.Gold)
			if i == 1 {
				b := d.Press.Bait
				gold, food, water := c.f.Gold, c.f.count(b.Food), c.f.count(b.Water)
				c.acceptQuest(d.Press.Quest.ID)
				c.visit(d.Press.Fork.Site)
				save("tin")
				pierChoice(c, d.Press.Fork.Site, ":press:"+coveBait)
				p.checkpoint("Otta’s tin")
				save("armed")
				if c.f.Gold != gold || c.f.count(b.Food) != food || c.f.count(b.Water) != water || c.f.Marks["bait:"+pressHound] != 1 || c.f.Marks[inkWash] != 1 || c.f.Marks[coveUsed] != 1 || c.f.Marks[pressRoute] != 2 {
					c.fail("wrong charge or lost bait")
				}
			} else if c.f.coveBaitReady() {
				c.fail("extra tin")
			}
		})
	}
}

func pilotCoveTow(p *pilgrimage, route int, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.sound
	a := &d.Cove
	l := a.Landings[route-1]
	q := d.Jobs[2].Quest
	stock, xp, gold := c.f.count(a.Reward), c.f.Progress.XP, c.f.Gold
	walk := func(to point) {
		for range 140 {
			if c.f.anchor().dist(to) < .16 {
				return
			}
			eliteWalk(c, to)
		}
		c.fail(fmt.Sprintf("missed tow at %v with %+v", to, c.v.Cove))
	}
	walk(point{X: a.Hatch.X, Z: l.Turn.Z})
	if c.v.Cove == nil || c.v.Cove.Stage != 1 || c.v.Cove.Second == nil {
		c.fail("missing hitch")
	}
	if save != nil {
		save("line")
		walk(point{X: a.Hatch.X, Z: l.Pull.Z})
		save("loose")
		if c.f.Marks[coveSide] != 0 || c.v.Cove.Stage != 1 || !c.v.Cove.Loose {
			c.fail("hauled through spar")
		}
		walk(point{X: a.Hatch.X, Z: l.Turn.Z})
		walk(point{X: (a.Hatch.X + l.Turn.X) / 2, Z: l.Turn.Z})
		save("side")
		p.checkpoint("Tow sideways")
	}
	walk(l.Turn)
	if c.v.Cove.Stage != 2 || c.v.Cove.Shore != route {
		c.fail(fmt.Sprintf("wrong landing %+v", c.v.Cove))
	}
	if save != nil {
		save("haul")
		walk(point{X: l.Turn.X, Z: (l.Turn.Z + l.Pull.Z) / 2})
		p.checkpoint("Tow midway")
		if c.v.Cove.Progress < .4 || c.v.Cove.Progress > .6 {
			c.fail("lost tow")
		}
		save("mid")
	}
	walk(l.Pull)
	p.saltDirection(q.ID, l.Site, true, false)
	if c.v.Cove.Stage != 3 {
		c.fail("missed bank")
	}
	if save != nil {
		save("tie")
	}
	pierChoice(c, l.Site, ":cove:tie")
	c.turn("reply:toll:" + l.Site + ":cove:tie")
	if route == 1 {
		stock += a.Portions
	}
	if save != nil {
		p.checkpoint("Otta ashore")
		save("safe")
	}
	if c.f.Marks[coveSide] != route || c.f.Marks[coveStage] != 0 || c.v.Cove == nil || c.v.Cove.Stage != 4 || c.f.count(a.Reward) != stock || c.f.Gold != gold || c.f.Progress.XP != xp || c.f.progress(q) != 1 {
		c.fail("wrong shore or duplicate rescue")
	}
}

func TestCoveTow(t *testing.T) {
	f := mountCompany(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.sound
	q := d.Jobs[2].Quest
	for _, j := range d.Jobs[:2] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.warpInFormation(f.place(d.Jobs[2].Steps[1].Site).point)
	f = reloadOrders(t, f)
	if f.coveState() != nil || f.soundStep(2, 1).Site != d.Jobs[2].Steps[1].Site || f.soundBook(nil)[2].Benefit != d.Cove.Legacy {
		t.Fatal("changed old rig step")
	}
	use(t, f, d.Jobs[2].Steps[1].Site)
	f.reply("reply:toll:" + d.Jobs[2].Steps[1].Site + ":1:1")
	f = reloadOrders(t, f)
	if f.progress(q) != 2 || f.Marks[soundRig] != 2 || f.Marks[coveSide] != 0 || f.soundBook(nil)[2].To != q.NPC {
		t.Fatal("lost old turn-in")
	}
	delete(f.Marks, soundRig)
	f.Marks[q.Event] = 1
	f.Marks[coveStage] = 1
	f.Marks["mount:alden"] = 1
	a := &d.Cove
	l := a.Landings[1]
	start := point{a.Hatch.X, l.Turn.Z}
	f.warpInFormation(start)
	if !pulse(f, fieldCommand{Action: "mount:ride:alden"}).Mount.Riding {
		t.Fatal("could not mount")
	}
	walk := func(to point) {
		pulse(f, fieldCommand{Go: true, point: to})
		for range 150 {
			if f.anchor().dist(to) < .15 {
				return
			}
			pulse(f, fieldCommand{})
		}
		t.Fatalf("missed %v", to)
	}
	walk(l.Turn)
	if f.Marks[coveStage] != 2 || f.Marks[coveSide] != 2 {
		t.Fatal("mounted tow lost", f.coveState())
	}
	walk(point{l.Turn.X, (l.Pull.Z + l.Turn.Z) / 2})
	mid := f.coveState()
	f.warpInFormation(f.place("camp").point)
	f = reloadOrders(t, f)
	if v := f.coveState(); !v.Loose || v.Progress != mid.Progress {
		t.Fatal("lost line at camp")
	}
	resume := f.coveState().Goal
	f.warpInFormation(resume)
	f.Afterlife = &fieldRecovery{Stage: "spirit"}
	f.walkCove(resume.add(point{Z: .2}))
	if f.coveState().Progress != mid.Progress {
		t.Fatal("spirit advanced rescue")
	}
	f.Afterlife = nil
	walk(l.Pull)
	if f.Marks[coveStage] != 3 {
		t.Fatal("lost line on return")
	}
	f.warpInFormation(f.place(l.Site).point)
	use(t, f, l.Site)
	f.reply("reply:toll:" + l.Site + ":cove:tie")
	if f.Marks[coveStage] != 0 || f.coveBaitReady() {
		t.Fatal("early bait")
	}
	f.questItem("done:"+q.ID, 1)
	if !d.Press.Bait.arm(f, pressHound, coveBait) {
		t.Fatal("lost tin")
	}
	hound := f.foe(pressHound)
	f.springBait(hound)
	if hound.Stun != d.Press.Bait.Delay || d.Press.Bait.arm(f, pressHound, coveBait) {
		t.Fatal("replayed tin")
	}
}
