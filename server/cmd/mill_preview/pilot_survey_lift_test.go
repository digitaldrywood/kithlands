package main

import (
	"fmt"
	"strings"
)

func pilotSurveyLift(p *pilgrimage) {
	c := p.campaign
	d := c.f.secondToll.survey
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	before, win := c.f.Replays, c.f.Progress.BossWins
	for i, j := range d.Jobs {
		q := j.Quest
		c.acceptQuest(q.ID)
		if i > 0 {
			pierChoice(c, surveyChain, ":ride")
			if i == 2 {
				pierChoice(c, surveyLift, ":descend")
			}
		}
		for n, s := range j.Steps {
			if i == 2 && n == 1 {
				clears, clock := c.wipes, c.f.Elapsed
				peak := 1
				c.turn("engage:" + surveyGuardian)
				for tick := 0; tick < 500 && c.f.Marks["survey:keeper"] == 0 && c.wipes == clears; tick++ {
					c.fight()
					peak = max(peak, c.f.surveyKeeper().Phase)
				}
				if c.f.Marks["survey:keeper"] != 1 {
					c.fail("keeper survived")
				}
				c.t.Logf("Keeper %.1fs, level %d, HP %v, phase %d", c.f.Elapsed-clock, c.v.Level, c.f.Progress.HP, peak)
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d", s.Correct))
			if c.f.progress(q) != n+1 {
				c.fail("survey credit " + s.Site)
			}
			if s.Site == surveyLift {
				p.checkpoint("Below the old lift")
			}
		}
		if i > 0 {
			c.visit("vault_exit")
			pierChoice(c, surveyLift, ":return")
		}
		c.visit(q.NPC)
		if i < 2 {
			c.claim(q.ID)
		} else {
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("missing compass settings")
			}
			c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[0].ID)
			p.checkpoint("Compass setting")
			if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
				c.fail("no compass receipt")
			}
			found := false
			for _, g := range c.f.Equipment {
				if g.ID == c.f.PaidQuests[q.ID].GearID && strings.Contains(g.Name, q.Keepsake.Name) {
					found = true
				}
			}
			if !found {
				c.fail("lost compass")
			}
		}
		p.checkpoint(q.Name)
	}
	if c.f.Replays != before || c.f.Progress.BossWins != win {
		c.fail("survey altered original vault")
	}
	c.visit("camp")
	p.checkpoint("Survey returned")
	c.t.Logf("Survey expedition %.1fs, XP %d to %d, %d kills", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}
