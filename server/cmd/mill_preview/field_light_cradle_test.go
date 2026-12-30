package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pilotDockRig(c *campaign, site string) {
	if c.f.Marks[dockRigPlan] != 0 {
		return
	}
	pierChoice(c, site, ":dockRig:tie")
	replyPier(c, site, []string{":dockRig:port", ":dockRig:starboard"}[c.f.dockRigEnd()])
	if c.f.Marks[dockRigPlan] != dockRigSlow {
		c.fail("brake not pinned")
	}
}

func TestCradlePlan(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "dockRig.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	j := f.secondToll.shoals.Jobs[12]
	site := j.Steps[2].Site
	f.questItem("done:"+j.Quest.After, 1)
	f.questItem("accepted:"+j.Quest.ID, 1)
	f.questItem(j.Quest.Event, 2)
	f.warpInFormation(f.place(site).point)
	trialCheckpoint(p, dir)
	c.visit(site)
	if card := c.v.Council; card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, "feed") {
		c.fail("no winch plan")
	}
	replyPier(c, site, ":dockRig:run")
	replyPier(c, site, ":dockRig:back")
	replyPier(c, site, ":dockRig:tie")
	pins := []string{":dockRig:port", ":dockRig:starboard"}
	replyPier(c, site, pins[1-c.f.dockRigEnd()])
	if c.f.Marks[dockRigRetry] != 1 || c.f.shoalToken() != 0 {
		c.fail("wrong brake")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, site, pins[c.f.dockRigEnd()])
	if c.f.Marks[dockRigPlan] != dockRigSlow || c.f.Marks[dockRigRetry] != 0 {
		c.fail("lost pin")
	}
	f = c.f
	f.Marks[dockRigPlan] = dockRigRun
	f.Marks[belayFirst] = 2
	e := f.foe("shoal_rat")
	e.HP = e.MaxHP / 2
	f.finishRigFeed(e, patrol{}, f.rigFeed(e.ID), e.point, 1)
	f.clearRigGuard(e.ID)
	f.clearRigGuard("shoal_bloom")
	trialCheckpoint(p, dir)
	if c.f.Marks[dockRigSaved] != 3 || c.f.Marks[dockRigMiss] != 1 || c.f.dockRigAssist() {
		c.fail("broken line restored")
	}
}

func TestCradleVoyage(t *testing.T) {
	root := os.Getenv("KITHLANDS_CRADLE")
	if root == "" {
		t.Skip("earned 1-winch and 3-winch fixtures")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"active", "basic", "solo", "west", "fallback", "respond"} {
		t.Run(mode, func(t *testing.T) {
			size := "3"
			if mode == "solo" {
				size = "1"
			}
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, size+"-winch.json"), mode)
			p.continuous = true
			c, f := p.campaign, p.f
			d := &f.secondToll.shoals
			j := d.Jobs[12]
			winch := j.Steps[2].Site
			start := f.Elapsed
			defer func() {
				t.Logf("Launch %s L%d %.1fs combat %.1fs kills %d low %d%% downs %d wipes %d crew %d missed %d", mode, c.v.Level, f.Elapsed-start, float64(c.combat)*fieldPulse.Seconds(), c.kills, c.low, c.downs, c.wipes, f.Marks[dockRigSaved], f.Marks[dockRigMiss])
			}()
			if size == "3" {
				p.roadOrders("preset")
			}
			c.visit(winch)
			save("choice")
			if mode == "solo" {
				pilotDockRig(c, winch)
			} else {
				replyPier(c, winch, ":dockRig:run")
			}
			side := 0
			if mode == "west" || mode == "solo" {
				side = 1
			}
			for range d.Lightship.Tension {
				for _, turn := range []int{side, 1 - side} {
					s := f.shoalStep(12, 2)
					pierChoice(c, winch, ":"+f.shoalAnswer(12, 2, turn, s))
				}
			}
			save("tied")
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			if mode == "fallback" {
				c.acceptQuest(d.Jobs[13].Quest.ID)
				pierChoice(c, winch, []string{":dockRig:port", ":dockRig:starboard"}[f.dockRigEnd()])
				p.continuous = false
				trialCheckpoint(p, dir)
				if c.f.Marks[dockRigPlan] != dockRigSlow || c.f.dockRigAssist() || c.f.rigGuard(14, 0) == nil {
					c.fail("fallback did not restore the safe route")
				}
				return
			}
			if mode == "basic" || mode == "respond" {
				c.acceptQuest(d.Jobs[13].Quest.ID)
				s := f.shoalStep(13, 0)
				pierChoice(c, s.Site, ":"+f.shoalAnswer(13, 0, s.Correct, s))
				c.input(fieldCommand{Go: true, point: f.place(d.Jobs[13].Steps[1].Site).point})
				for k := 0; k < 600 && !c.v.Combat; k++ {
					c.tick("")
				}
				if !c.v.Combat {
					c.fail("no guard")
				}
				save("attack")
				if mode == "respond" {
					for range 10 {
						c.tick("")
					}
					for k := 0; k < 900 && c.v.Combat && c.wipes == 0; k++ {
						c.haulTurn()
					}
					if c.wipes != 0 || c.kills != 2 {
						c.fail("late response failed")
					}
					return
				}
				for k := 0; k < 900 && c.v.Combat && c.wipes == 0; k++ {
					c.tick("")
				}
				if c.wipes == 0 {
					c.fail("idle crew escaped")
				}
				return
			}
			pilotLightshipEnd(p, dir, 0, nil)
			if c.v.Level != 20 || c.wipes != 0 || f.dockRigAssist() != (mode != "solo") {
				c.fail("unfinished voyage")
			}
			save("home")
		})
	}
}
