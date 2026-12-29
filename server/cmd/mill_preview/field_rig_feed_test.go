package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRigFeed(t *testing.T) {
	dir := trialBandDir(t)
	for i, id := range []string{"shoal_rat", "shoal_bloom"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "guard.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			slot, e := f.liveFoe(id)
			if e == nil || f.rigFeed(id) != nil {
				t.Fatal("guard before rigging")
			}
			patrol := f.currentPatrol(slot)
			f.questItem(belayFirst, 2-i)
			b := f.rigFeed(id)
			if b == nil || f.rigFeed(f.secondToll.shoals.Lightship.Belay.Lines[1-i].Guard) != nil {
				t.Fatal("wrong guard")
			}
			f.warp(e.point)
			e.Chasing = true
			e.Hits = 2
			e.HP = e.MaxHP / 2
			e.Threat[0] = 1
			f.advanceFoe(slot, .1)
			if !e.BraceSpent || e.Cast != b.Name || e.Remaining != b.Windup {
				t.Fatal("missing warning", e.Cast)
			}
			trialCheckpoint(p, dir)
			f = c.f
			slot, e = f.liveFoe(id)
			visible := false
			for _, v := range c.v.Enemies {
				if v.ID == id && v.Cast == b.Name && v.CastWarning == b.Warning {
					visible = true
				}
			}
			if !visible || !e.BraceSpent || e.Remaining <= 0 {
				t.Fatal("lost feed on reload", visible, e.Cast, e.Remaining)
			}
			before := e.HP
			f.advanceFoe(slot, e.Remaining)
			heal := e.MaxHP * b.Heal / 100
			if e.HP != before+heal || e.Cast != patrol.FollowUp.Name {
				t.Fatal("missing heal or second strike", e.HP, before, heal, e.Cast)
			}
			count := 0
			for _, v := range f.events {
				if v.Kind == "mend" && v.Target == id && v.Amount == -heal {
					count++
				}
			}
			if count != 1 {
				t.Fatal("healing cue count", count)
			}
			f.stopCast(e)
			e.HP = before
			f.advanceFoe(slot, .1)
			if e.Cast == b.Name || !e.BraceSpent {
				t.Fatal("repeated feeding")
			}
			f.warp(f.place("shoal_bunk").point)
			f.advanceFoe(slot, .1)
			if e.Chasing || e.HP != e.MaxHP || e.BraceSpent || e.Remaining > 0 {
				t.Fatal("bad retreat", e.Status, e.HP, e.MaxHP)
			}
			for k := 0; e.Returning && k < 100; k++ {
				f.advanceFoe(slot, .1)
			}
			f.warp(e.point)
			f.advanceFoe(slot, .1)
			if !e.Chasing || e.Cast == b.Name {
				t.Fatal("feed on fresh pull")
			}
			f.stopCast(e)
			e.HP = before
			f.advanceFoe(slot, .1)
			if f.stopCast(e) != b.Name || e.HP != before {
				t.Fatal("could not interrupt next attempt", e.Status, e.Hits)
			}
			f.advanceFoe(slot, .1)
			if e.Cast == b.Name || !e.BraceSpent || e.HP != before {
				t.Fatal("repeated after interrupt")
			}
			f.clearRigGuard(id)
			if f.rigFeed(id) != nil {
				t.Fatal("feed on cleared guard")
			}
		})
	}
}

func TestEarnedRigRecovery(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIG_RESCUE")
	if root == "" {
		t.Skip("set KITHLANDS_RIG_RESCUE to a folder with a 3-shoal_rat.json save after the tank fell")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, filepath.Join(root, "3-shoal_rat.json"), "rescue")
	c := p.campaign
	f := c.f
	p.continuous, p.skipBunks = true, true
	if f.Progress.HP[tank] != 0 || f.Leader != striker || f.rigFeed("shoal_rat") == nil || c.v.Party[tank].Aid == nil {
		t.Fatal("expected the weakened trio before the rat")
	}
	save("fallen")
	start := f.Elapsed
	c.tick("help-up:" + f.Lineup[tank])
	for k := 0; k < 200 && f.Progress.HP[tank] == 0; k++ {
		c.tick("")
	}
	if f.Progress.HP[tank] <= 0 {
		c.fail("could not recover tank")
	}
	t.Logf("Aid took %.1fs including walk, HP=%v", f.Elapsed-start, f.Progress.HP)
	lead := tank
	c.input(fieldCommand{Leader: &lead})
	if f.Leader != tank {
		c.fail("lost tank")
	}
	jobs := f.secondToll.shoals.Jobs
	q := jobs[14].Quest
	for n := range jobs[14].Steps {
		s := f.shoalStep(14, n)
		if l := f.rigGuard(14, n); l != nil {
			pilotRigGuard(p, 14, n, s.Site, l)
		}
		pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", n, s.Correct, f.shoalToken()))
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	pilotLightship(p, dir, 0)
	if p.f != f || p.v.Level != 20 || !f.done("shoal_light") || f.done(jobs[16].Quest.ID) || c.downs != 0 || c.wipes != 0 {
		c.fail("could not finish Lightship with recovered tank")
	}
	save("safe")
}
