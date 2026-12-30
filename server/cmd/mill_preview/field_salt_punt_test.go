package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pilotPuntLine(p *pilgrimage, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.salt
	site := d.Cable.Pick.Site
	route := c.f.saltCharter()
	start, gold, xp := c.f.Elapsed, c.f.Gold, c.f.Progress.XP
	if route == 0 {
		c.fail("no charter")
	}
	c.visit(site)
	save("weights")
	replyPier(c, site, ":call-elka")
	if c.f.puntStage() == 0 {
		c.fail("no charter service")
	}
	save("signal")
	wrong := ":pull"
	right := ":pull"
	if route == 1 {
		row := c.f.saltDepth()
		right = fmt.Sprintf(":chart:%d", row)
		wrong = fmt.Sprintf(":chart:%d", 1-row)
	}
	pierChoice(c, site, wrong)
	if c.f.Marks[puntMiss] == 0 || c.f.Marks[saltCable] != cableChoose {
		c.fail("misread the tide")
	}
	p.checkpoint("Missed the towline")
	stage := c.f.puntStage()
	if stage == 0 || c.f.Marks[puntMiss] == 0 {
		c.fail("lost chart on reload")
	}
	if route == 2 {
		side := 1.
		if stage == 3 {
			side = -1
		}
		target := c.f.place(site).point
		target.X += side * 1.2
		for range 30 {
			if c.f.anchor().dist(target) < .2 {
				break
			}
			eliteWalk(c, target)
		}
		if !c.f.near(c.f.place(site)) || c.f.anchor().dist(target) > .2 {
			c.fail("inaccessible edge")
		}
		save("pull")
	}
	pierChoice(c, site, right)
	if c.f.Marks[saltCable] != cableSalvaged || c.f.Marks[puntPaid] != route || c.f.Marks[puntWork] != 0 || c.f.progress(d.Jobs[2].Quest) != 0 || c.f.Marks[saltWeight] != 0 || xp != c.f.Progress.XP || gold != c.f.Gold {
		c.fail("wrong bell payoff")
	}
	p.checkpoint("Six names")
	c.visit(site)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Punt.Caught[route-1]) {
		c.fail("lost rigging credit")
	}
	c.t.Logf("Charter %d rigged in %.1fs with wrong attempt", route, c.f.Elapsed-start)
}

func TestSaltPunt(t *testing.T) {
	for _, route := range []int{1, 2} {
		f := fresh(t)
		f.openSchool()
		d := &f.secondToll.salt
		q := d.Jobs[2].Quest
		f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
		f.rest(&f.Progress)
		f.warp(f.place(q.NPC).point)
		f.questItem("done:"+saltNames, 1)
		f.questItem("done:"+saltWrit, 1)
		if !f.questAction("quest:accept:" + saltBell) {
			t.Fatal("bell unavailable")
		}
		site := d.Cable.Pick.Site
		f.warp(f.place(site).point)
		f.Marks[noonCharter] = route
		f.saltReply(site, "call-elka")
		if f.Marks[puntWork] != 0 {
			t.Fatal("Elka issued an unsigned charter")
		}
		f.questItem("done:"+f.secondToll.hearing.Noon.Jobs[3].ID, 1)
		f.saltReply(site, "call-elka")
		f.saltReply(site, "cable:0:1")
		if f.Marks[saltCable] != cableChoose {
			t.Fatal("stale choice triggered coil")
		}
		f.saltReply(site, "leave-punt")
		if f.Marks[puntWork] != 0 {
			t.Fatal("stranded charter")
		}
		c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
		p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "charter.json")}
		pilotPuntLine(p, func(string) {})
	}
}

func TestEarnedSaltPunt(t *testing.T) {
	root := os.Getenv("KITHLANDS_PUNT_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_PUNT_REPLAY to TestPilotNoon exports")
	}
	for i, name := range []string{"school", "crew"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, fmt.Sprintf("%d-done.json", i)), name)
			c := p.campaign
			p.prepared = true
			c.provisioned = true
			start := c.f.Elapsed
			p.previous = start
			if c.f.saltCharter() != i+1 {
				c.fail("incorrect charter")
			}
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
			if c.v.Level < 10 {
				pilotReed(p, false, false)
			}
			p.route("rime_camp", "sun_road")
			if c.v.Level < 10 {
				c.fail("missed Saltglass level")
			}
			save("quay")
			p.arriveWithLine(i+1, func(q questDef) {
				save("ready")
				c.tick("talk:" + q.ID)
				if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, c.f.secondToll.salt.Punt.Answer[i]) {
					c.fail("Tamsin did not recognize the crew")
				}
				p.claimSaltFitting(q)
			}, func(bool) {
				pilotWinchBaseline(t, c)
				pilotPuntLine(p, save)
			})
			if c.f.Marks[puntPaid] != i+1 || c.wipes != 0 || !c.f.done(saltBell) || c.f.PaidQuests[saltBell].GearID == "" {
				c.fail("lost charter after payment")
			}
			save("paid")
			t.Logf("Mae to Tamsin %.1fs at level %d, %d XP", c.f.Elapsed-start, c.v.Level, c.f.Progress.XP)
		})
	}
}

func pilotWinchBaseline(t *testing.T, c *campaign) {
	path := filepath.Join(t.TempDir(), "bell.json")
	if err := c.f.save(path); err != nil {
		t.Fatal(err)
	}
	p, _ := earnedDrillFrom(t, fieldShared, path, "ordinary")
	r := p.f.secondToll.salt.Cable
	start := p.f.Elapsed
	row := p.f.saltDepth()
	pierChoice(p.campaign, r.Pick.Site, ":cable:0:0")
	pierChoice(p.campaign, r.Winch.Site, fmt.Sprintf(":cable:1:%d", 1-row))
	pierChoice(p.campaign, r.Winch.Site, fmt.Sprintf(":cable:1:%d", row))
	pierChoice(p.campaign, r.Pin.Site, fmt.Sprintf(":cable:2:%d", row))
	p.campaign.visit(r.Pick.Site)
	if p.f.Marks[saltCable] != cableSalvaged || p.f.Marks[puntPaid] != 0 || p.v.Council == nil || !strings.Contains(p.v.Council.Clue, r.Recovered) {
		p.fail("ordinary winch unavailable with charter")
	}
	t.Logf("Ordinary winch %.1fs with wrong attempt", p.f.Elapsed-start)
}

func TestPuntPromise(t *testing.T) {
	f := fresh(t)
	d := &f.secondToll.salt
	if s := f.noonStep(3, 2); s.Line != d.Punt.Charter || s.Choices[0] != d.Punt.Routes[0] || s.Choices[1] != d.Punt.Routes[1] {
		t.Fatal("Elka hid the charter benefits")
	}
	for _, k := range []string{"customs:" + saltBell, "done:" + saltBell, saltCable} {
		f.questItem(k, cableDry)
		if s := f.noonStep(3, 2); s.Line != f.secondToll.hearing.Noon.Charter.Line {
			t.Fatal("offered help after the line was secured", k)
		}
		delete(f.Marks, k)
	}
}
