package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRigReturn(t *testing.T) {
	if os.Getenv("KITHLANDS_RIG") != "1" {
		t.Skip("set KITHLANDS_RIG=1 for two fresh return journeys")
	}
	for i, name := range []string{"solo", "recruit"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sling.json")
			var c *campaign
			if i == 0 {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
				c.tick("create:kest:chain:Dara")
				pilotRoostRoute(c, true)
				if c.v.Visiting == "kest" {
					c.turn("story:leave")
				}
				if !c.f.completedOrigin("kest") {
					p := pilgrimage{campaign: c, path: path}
					p.recruit("kest")
				}
			} else {
				c = pilotFounder(t, "cleave")
				p := pilgrimage{campaign: c, path: path, bonds: 1}
				c.visit("camp")
				p.recruit("kest")
				c.visit("camp")
				c.turn("story:visit:kest")
				pilotRoost(c)
				c.turn("story:leave")
			}
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			p.visit("camp")
			homecomingVale(p, false)
			if len(c.f.appendRig(nil)) != 0 {
				c.fail("rescue without a tariff")
			}
			c.turn("story:visit:kest")
			pilotLift(c, i+1)
			c.visit("lift_board")
			if c.v.Council == nil || c.v.Council.Question != c.f.secondToll.cargo.rig.Lead {
				c.fail("missing Sen referral")
			}
			c.turn("story:leave")
			p.refit()
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_camp")
			pilotRig(p, i+1)
			p.route("clinker_back", "camp", "story:visit:kest", "lift_board")
			if c.v.Council == nil || c.v.Council.Question != c.f.secondToll.cargo.rig.News {
				c.fail("missing reunion")
			}
			c.turn("story:leave")
			t.Logf("RIG %s party=%d level=%d elapsed=%.1f deaths=%d", name, len(c.v.Party), c.v.Level, c.f.Elapsed, c.wipes)
		})
	}
}

func pilotRig(p *pilgrimage, tariff int) {
	c := p.campaign
	d := &c.f.secondToll.cargo.rig
	q, site := d.Quest, d.Fare.Site
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	mintGuide(p, q.ID, site, true)
	pierChoice(c, site, ":fare:3")
	if c.v.Council == nil || c.v.Council.Question != d.Fare.Retry {
		c.fail("charged a passenger")
	}
	pierChoice(c, site, fmt.Sprintf(":fare:%d", tariff))
	if c.f.progress(q) != 1 {
		c.fail("posted tariff rejected")
	}
	pick := func(n int) { c.t.Helper(); pierChoice(c, site, fmt.Sprintf(":%d", n)) }
	pick(3)
	pick(2)
	pick(2)
	pick(1)
	pick(4)
	if c.v.Council == nil || c.v.Council.Clue != d.Stuck {
		c.fail("no hint on short line")
	}
	pierChoice(c, site, ":erase")
	pick(2)
	pick(4)
	pick(2)
	p.checkpoint("Pell and Joss on the roof")
	pick(1)
	pick(3)
	pick(4)
	pick(2)
	pick(4)
	if c.v.RigRescued || c.f.Marks[rigSpent] != d.Turns || c.f.Marks[rigDown] != 15 {
		c.fail("wrong line used")
	}
	pierChoice(c, site, ":launch")
	c.visit(q.NPC)
	xp := c.f.Progress.XP
	c.claim(q.ID)
	if !c.f.done(q.ID) || c.f.Progress.XP != xp+q.XP || c.f.questAction("quest:"+q.ID) {
		c.fail("missing or duplicate rescue")
	}
	p.checkpoint("Brake certificate")
	if !c.f.frame(true).RigRescued {
		c.fail("lost Joss’s scarf")
	}
	c.t.Logf("RIG rescue %.1fs XP %d", c.f.Elapsed-start, q.XP)
	p.visit("clinker_camp")
	j := c.f.secondToll.cargo.Jobs[0]
	c.acceptQuest(j.Quest.ID)
	pierChoice(c, j.Step.Site, ":0:2")
	if c.f.foe(j.Foes[0]) == nil || c.f.foe(j.Foes[1]) != nil {
		c.fail("both guards arrived")
	}
	seen := false
	clock := c.f.Elapsed
	for tick := 0; tick < 420 && c.f.Marks[cargoDefense] != 0; tick++ {
		c.fight()
		if c.f.foe(j.Foes[1]) != nil {
			seen = true
		}
	}
	c.t.Logf("RIG combat %.1fs HP %v", c.f.Elapsed-clock, c.f.Progress.HP)
	if !seen || c.f.progress(j.Quest) != 1 {
		c.fail("incomplete escort")
	}
	pierChoice(c, j.Step.Site, fmt.Sprintf(":1:%d", j.Finish.Correct))
	c.visit(q.NPC)
	before := c.f.count(j.Item)
	c.claim(j.Quest.ID)
	if c.f.count(j.Item) != before+2 {
		c.fail("missing supplies")
	}
	p.checkpoint("Full load delivered")
}

func TestRigWithdrawal(t *testing.T) {
	for n := range 4 {
		t.Run(fmt.Sprint(n+6), func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			j := f.secondToll.cargo.Jobs[n]
			q := j.Quest
			f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			for _, p := range f.secondToll.cargo.Jobs[:n] {
				f.questItem("done:"+p.Quest.ID, 1)
			}
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("cargo unavailable")
			}
			f.warp(f.place(j.Step.Site).point)
			use(t, f, j.Step.Site)
			action := fieldCommand{Action: "reply:toll:" + j.Step.Site + ":0:2"}
			pulse(f, action)
			if f.cargoEngaged() {
				t.Fatal("no certificate")
			}
			f.questItem("done:winter_rig", 1)
			xp := f.Progress.XP
			for exit := 0; exit < 3; exit++ {
				f.warp(f.place(j.Step.Site).point)
				use(t, f, j.Step.Site)
				pulse(f, action)
				if f.Marks[rigWave] != n+1 || !f.cargoEngaged() {
					t.Fatal("missing first wave")
				}
				for i := 0; i < exit; i++ {
					f = reloadOrders(t, f)
					f.checkCargoDefense()
					e := f.foe(j.Foes[i])
					if e == nil || f.foe(j.Foes[1-i]) != nil || !e.Chasing {
						t.Fatal("wave changed after reload")
					}
					f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
					if f.Progress.XP != xp || f.progress(q) != i {
						t.Fatal("wrong payout or premature credit")
					}
				}
				f.warp(f.place(q.NPC).point)
				f.checkCargoDefense()
				if f.Marks[rigWave] != 0 || f.Marks[cargoDefense] != 0 || f.cargoEngaged() || f.progress(q) != exit/2 {
					t.Fatal("unsafe withdrawal")
				}
			}
		})
	}
}
