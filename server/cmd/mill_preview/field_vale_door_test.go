package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestDoorRescue(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[5] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("winter_pilot").point)
	if f.questAction("quest:accept:"+doorQuest) || f.doorHelp("load_sieve_1") != "" || f.foe(winchKeeper) != nil {
		t.Fatal("premature door")
	}
	f.questItem("done:"+lineQuest, 1)
	if !f.questAction("quest:accept:" + doorQuest) {
		t.Fatal("unavailable")
	}
	f.questItem(doorStep, 2)
	f.warp(f.place(doorCleat).point)
	pull := func(action string) {
		f.detourHost = doorCleat
		f.surveyLiftReply("reply:toll:" + doorCleat + ":" + action)
	}
	pull("hal")
	pull("hal")
	pull("hal")
	if f.Marks[doorFeet] >= 0 || f.Marks[doorStep] != 2 {
		t.Fatal("overshoot did not release")
	}
	pull("ted")
	f = reloadOrders(t, f)
	if f.Marks[doorFeet] != 2 || f.Marks[doorStep] != 2 {
		t.Fatal("lost tension")
	}
	pull("hal")
	pull("hal")
	if f.Marks[doorStep] != 5 || f.foe(winchKeeper) != nil {
		t.Fatal("bad quiet finish")
	}
	f.Marks[doorStep] = 2
	f.Marks[doorHard] = 1
	f.warp(f.place(doorWinch).point)
	f.detourHost = doorWinch
	f.surveyLiftReply("reply:toll:" + doorWinch + ":ring")
	if f.foe(winchKeeper) != nil || f.Marks[doorStep] != 2 {
		t.Fatal("bypassed shrine guards")
	}
	f.surveyLiftReply("reply:toll:" + doorWinch + ":quiet")
	if f.Marks[doorHard] != 0 || f.doorJob().To != doorCleat {
		t.Fatal("lost quiet route")
	}
}

func pilotDoor(c *campaign, hard bool, save func(string)) {
	f := c.f
	start, kills := f.Elapsed, c.kills
	c.visit("winter_pilot")
	c.acceptQuest(doorQuest)
	c.visit("brine_back")
	rig := f.raftRig()
	c.visit(rig.Site)
	save("rig")
	replyPier(c, rig.Site, ":rig")
	c.visit(doorRaft)
	save("raft")
	if hard {
		replyPier(c, doorRaft, ":winch")
		for _, id := range []string{"bog", "shrine_thief"} {
			for range 350 {
				if c.v.Combat {
					c.fight()
					continue
				}
				if !f.saltGuardAlive(id) {
					break
				}
				c.turn("engage:" + id)
			}
			if f.saltGuardAlive(id) {
				c.fail("missed shrine guard " + id)
			}
		}
		c.visit(doorWinch)
		if c.utilityRow(doorQuest).Objective != f.secondToll.survey.Door.Ready {
			c.fail("stale guard instruction")
		}
		save("ring")
		replyPier(c, doorWinch, ":ring")
		save("bale")
		for range 400 {
			if f.Marks[doorStep] >= 4 {
				break
			}
			if c.v.Combat {
				c.fight()
			} else {
				c.turn("engage:" + winchKeeper)
			}
		}
		if f.Marks[doorStep] != 4 {
			c.fail("keeper survived")
		}
		pierChoice(c, doorWinch, ":lower")
	} else {
		replyPier(c, doorRaft, ":cleat")
		before := c.kills
		c.visit(doorCleat)
		save("cleat")
		replyPier(c, doorCleat, ":ted")
		replyPier(c, doorCleat, ":hal")
		replyPier(c, doorCleat, ":ted")
		if c.kills != before || !f.saltGuardAlive("bog") {
			c.fail("quiet return joined combat")
		}
	}
	c.visit(doorRaft)
	save("door")
	replyPier(c, doorRaft, ":carry")
	c.visit("roads")
	c.visit("winter_pilot")
	save("family")
	c.claim(doorQuest)
	if f.doorHelp("load_sieve_1") == "" || (f.doorHelp("load_pump_1") != "") != hard || f.doorHelp("load_rack_1") != "" {
		c.fail("wrong benefit")
	}
	c.t.Logf("Door %s L%d +%.1fs %d kills %d downs", rig.Site, c.v.Level, f.Elapsed-start, c.kills-kills, c.downs)
}

func pilotDoorPayoff(c *campaign, hard bool, save func(string)) {
	f := c.f
	c.visit("rowan_down")
	c.visit("clinker_camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "coke.json"), continuous: true}
	for i := 0; i < 2; i++ {
		j := f.secondToll.cargo.Jobs[i]
		if i == 1 && c.v.Level < j.Quest.Level {
			local := f.wild.Regions[2]
			c.visit(local.Hunt.Host)
			c.turn("reply:accept:" + local.Hunt.Host)
			p.completeDistrictHunt(local)
			c.visit(local.ID + "_camp")
		}
		if !hard {
			p.packWinterMeals(j.Quest.NPC)
		}
		c.acceptQuest(j.Quest.ID)
		c.visit(j.Step.Site)
		save(j.Quest.ID)
		if c.v.Council == nil {
			c.fail("missing load")
		}
		want := i == 0 || hard
		if want && !strings.Contains(c.v.Council.Clue, f.doorHelp(j.Foes[0])) {
			c.fail("missing crew")
		}
		action := ":0:0"
		if hard {
			action = ":0:1"
		}
		replyPier(c, j.Step.Site, action)
		seen := false
		for range 450 {
			if f.Marks[cargoDefense] == 0 {
				break
			}
			if e := f.foe(j.Foes[0]); e != nil && e.Remaining > 0 {
				for _, p := range f.world.Patrols {
					if p.ID != e.ID || p.Opener == nil || e.Cast != p.Opener.Name {
						continue
					}
					wantTime := p.Opener.Windup
					if want {
						wantTime += f.secondToll.survey.Door.Bonus
					}
					if e.Duration != wantTime {
						c.t.Fatalf("%s cast %.2f, expected %.2f", e.Cast, e.Duration, wantTime)
					}
					if !seen {
						c.t.Logf("Crew %s duration %.2f", e.Cast, e.Duration)
					}
					seen = true
				}
			}
			c.fight()
		}
		if !seen || f.progress(j.Quest) != 1 {
			c.fail("unverified opening " + j.Quest.ID)
		}
		pierChoice(c, j.Step.Site, ":1:"+strconv.Itoa(j.Finish.Correct))
		c.visit(j.Quest.NPC)
		c.claim(j.Quest.ID)
	}
}
