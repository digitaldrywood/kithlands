package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestWinterClaims(t *testing.T) {
	for _, berth := range []string{ternHart, ternForge} {
		t.Run(berth, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[7] - f.Progress.XP)
			f.rest(&f.Progress)
			for _, j := range f.secondToll.tern.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.Marks[ternBank] = 2
			if berth == ternForge {
				f.Marks[ternBank] = 1
			}
			f.warp(f.place("winter_wright").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "claims.json")}
			pilotClaims(p, berth, berth == ternForge)
			pilotRescue(p, berth == ternHart)
		})
	}
}
func pilotClaims(p *pilgrimage, berth string, pay bool) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for _, j := range c.f.secondToll.tern.Jobs[3:] {
		q := j.Quest
		switch q.ID {
		case "winter_chain":
			c.visit("rowan_down")
		}
		if q.ID == "winter_shelter" && c.v.Level < 8 {
			for _, r := range c.f.wild.Regions {
				if !c.f.inHuntDistrict(r, c.f.anchor()) {
					continue
				}
				p.visit(r.ID + "_camp")
				p.refit()
				p.visit(r.Hunt.Host)
				p.turn("reply:accept:" + r.Hunt.Host)
				if p.f.huntStatus(r.Hunt) != "active" {
					p.fail("missed district contract " + r.ID)
				}
				p.completeDistrictHunt(r)
				p.checkpoint(r.Name + " hunt")
				p.refit()
				break
			}
		}
		if q.ID == "winter_shelter" {
			c.visit("clinker_down")
		}
		c.t.Logf("Start %s level %d XP %d", q.ID, c.v.Level, c.f.Progress.XP)
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.winterStation(j, n)
			i := s.Correct
			if q.ID == "winter_spar" && n == 0 && pay {
				c.visit(s.Site)
				action := "reply:toll:" + s.Site + ":winter_spar:0:1"
				c.f.Gold = c.f.secondToll.tern.Fee - 1
				c.turn(action)
				if c.f.progress(q) != 0 || c.f.Gold != c.f.secondToll.tern.Fee-1 {
					c.fail("unfunded copy issued")
				}
				c.f.Gold++
				before := c.f.Gold
				c.visit(s.Site)
				c.turn(action)
				c.turn(action)
				if c.f.Gold != before-c.f.secondToll.tern.Fee || c.f.progress(q) != q.Goal {
					c.fail("stamped copy cost or credit")
				}
				break
			}
			if q.ID == "winter_verdict" {
				if n == 0 && berth == ternForge {
					i = 1
				}
				if n == 1 {
					p.checkpoint("Key signed")
					if s.Site != berth || c.f.winterBerth() != berth || c.v.WinterBerth != "" || c.utilityRow(q.ID).Local {
						c.fail("wrong remote berth")
					}
					c.visit("rime_up")
					if berth == ternHart {
						c.visit("clinker_up")
					}
					if !c.utilityRow(q.ID).Local {
						c.fail("wrong district")
					}
				}
			}
			if n == 1 && s.Retry != "" {
				pierChoice(c, s.Site, fmt.Sprintf(":%s:%d:%d", q.ID, n, 1-i))
				if c.f.progress(q) != n {
					c.fail("incorrect reading accepted")
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%s:%d:%d", q.ID, n, i))
			if c.f.progress(q) != n+1 {
				c.fail("missing credit at " + s.Site)
			}
		}
		if q.ID == "winter_verdict" {
			if berth == ternHart {
				c.visit("rowan_down")
			}
			c.visit("clinker_down")
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	p.checkpoint("Winter service")
	if c.v.WinterBerth != berth || !c.f.done("winter_verdict") {
		c.fail("lost winter service")
	}
	c.visit("rime_up")
	if berth == ternHart {
		c.visit("clinker_up")
	}
	pierChoice(c, berth, ":winter")
	if !c.f.near(c.f.place(ternBow)) {
		c.fail("wrong return quay")
	}
	pierChoice(c, ternBow, ":sail")
	pierChoice(c, c.f.ternLanding(), ":sail")
	pierChoice(c, ternBow, ":winter")
	if !c.f.near(c.f.place(berth)) {
		c.fail("wrong outbound berth")
	}
	c.t.Logf("Winter claims %s %.1fs XP %d to %d kills %d downs %d", berth, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs)
}
