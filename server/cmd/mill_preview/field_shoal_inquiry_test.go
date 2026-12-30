package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotInquiry(p *pilgrimage, dir string, watch int) {
	c := p.campaign
	start := c.f.Elapsed
	j := c.f.secondToll.shoals.Jobs[8]
	d := c.f.secondToll.shoals.Inquiry
	evidence := d.Evidence[c.f.shoalIndex(shoalEvidence)]
	w := d.Watches[watch]
	pierChoice(c, shoalCoast, ":2:1:0")
	for n, step := range append([]riverStep{evidence, d.Hire}, w.Guide...) {
		mintGuide(p, j.Quest.ID, step.Site, true)
		if c.v.Party[0].HP*4 < c.v.Party[0].MaxHP*3 {
			p.visit("shoal_cod_cot")
		}
		trialCheckpoint(p, dir)
		k := step.Correct
		if n == 1 {
			c.visit(step.Site)
			if c.v.Council == nil || !c.v.Council.Pilots || len(c.v.Council.Replies) != 2 {
				c.fail("missing pilot confirmation")
			}
			k = watch
		} else {
			pierChoice(c, step.Site, fmt.Sprintf(":2:%d:%d", 1-k, n+1))
			if c.v.Council == nil || c.v.Council.Question != step.Retry || c.f.Marks[shoalInquiryStage] != n+1 {
				c.fail("lost retry at " + step.Site)
			}
		}
		pierChoice(c, step.Site, fmt.Sprintf(":2:%d:%d", k, n+1))
		if c.f.Marks[shoalInquiryStage] != n+2 || c.f.progress(j.Quest) != 2 {
			c.fail("bad inquiry at " + step.Site)
		}
	}
	mintGuide(p, j.Quest.ID, shoalCoast, true)
	trialCheckpoint(p, dir)
	if c.f.Marks[shoalWatch] != watch+1 {
		c.fail("lost lookout")
	}
	c.t.Logf("Lookout %d evidence %d in %.1fs", watch, c.f.Marks[shoalEvidence], c.f.Elapsed-start)
}

func pilotQuayRescue(p *pilgrimage, dir string, watch int) {
	c := p.campaign
	d := c.f.secondToll.shoals.Inquiry
	w := d.Watches[watch]
	r := d.Rescue[c.f.shoalIndex(shoalFirst)]
	xp, gold := c.f.Progress.XP, c.f.Gold
	pierChoice(c, lightFerry, fmt.Sprintf(":watch:%d", 1-r.Correct))
	if c.f.Marks[shoreSafe] != 0 || c.v.Council == nil || c.v.Council.Question != r.Retry {
		c.fail("bad rescue retry")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, lightFerry, fmt.Sprintf(":watch:%d", r.Correct))
	report := w.Report
	if cut, fits := c.f.ferryFittings(lightFerry); len(fits) > 0 {
		report += "\n" + c.f.secondToll.shoals.Outfit.Cuts[cut].Terms
	}
	if c.f.Marks[shoreSafe] == 0 || c.v.Council == nil || c.v.Council.Clue != report {
		c.fail("lookout lost")
	}
	c.turn("reply:toll:" + lightFerry + ":watch:0")
	trialCheckpoint(p, dir)
	if dest, _ := c.f.shoalCrossing(lightFerry); dest != lightReturn {
		c.fail("lost drydock passage")
	}
	pierChoice(c, lightFerry, ":watch:sail")
	trialCheckpoint(p, dir)
	if !c.f.near(c.f.place(w.Berth)) || c.f.Progress.XP != xp || c.f.Gold != gold {
		c.fail("bad rescue passage")
	}
}

func TestShoalInquiry(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(4919 - f.Progress.XP)
			f.questItem("done:"+diveFinal, 1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "watch.json"), prepared: true}
			trialCheckpoint(p, dir)
			f = c.f
			d := f.secondToll.shoals
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			for _, j := range d.Jobs[:8] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shoalEvidence, side+1)
			f.warpInFormation(f.place("shoal_keeper").point)
			trialCheckpoint(p, dir)
			watch := 1 - side
			for _, j := range d.Jobs[8:10] {
				q := j.Quest
				p.visit("shoal_cod_cot")
				c.acceptQuest(q.ID)
				for n, s := range j.Steps {
					if q.ID == "shoal_post" && n == 2 {
						pilotLaunch(p, nil)
						continue
					}
					mintGuide(p, q.ID, s.Site, true)
					k, token := s.Correct, 0
					switch {
					case q.ID == "shoal_reef" && n == 2:
						pilotInquiry(p, dir, watch)
						token = 6
					case q.ID == "shoal_post" && n == 1:
						k = side
					}
					pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", n, k, token))
				}
				c.visit(q.NPC)
				xp, gold := c.f.Progress.XP, c.f.Gold
				if q.ID == "shoal_reef" {
					c.tick("talk:" + q.ID)
					c.turn("reply:complete:" + q.ID + ":" + c.v.Council.Errand.Choices[side].ID)
				} else {
					c.claim(q.ID)
				}
				if !c.f.done(q.ID) || c.f.Gold != gold+q.Gold || c.f.Progress.XP-xp+c.f.roadCredit(q.ID) != q.XP {
					c.fail("changed payout " + q.ID)
				}
				trialCheckpoint(p, dir)
			}
			pierChoice(c, shoalCoast, ":cross")
			trialCheckpoint(p, dir)
			pilotQuayRescue(p, dir, watch)
		})
	}
}
