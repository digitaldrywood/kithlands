package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotHouse(p *pilgrimage) {
	pilotBerth(p, false)
}

func pilotBerth(p *pilgrimage, alarm bool) {
	c := p.campaign
	j := c.f.secondToll.house.Jobs[0]
	q := j.Quest
	xp := c.f.Progress.XP
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		s := c.f.houseStep(j, n)
		p.saltDirection(q.ID, s.Site, true, false)
		if alarm && n == 2 {
			pierChoice(c, s.Site, fmt.Sprintf(":2:%d", 1-s.Correct))
			if c.f.progress(q) != 2 || c.f.Marks[houseAlarm] != 1 {
				c.fail("wrong bunk failed to raise the alarm")
			}
			p.checkpoint("Guard awake")
			c.f.houseReply(s.Site, fmt.Sprintf("2:%d", s.Correct))
			s = c.f.secondToll.house.Hideout
			p.saltDirection(q.ID, s.Site, true, false)
			pierChoice(c, s.Site, fmt.Sprintf(":2:%d", 1-s.Correct))
			if c.f.progress(q) != 2 {
				c.fail("calling out exposed the ferryhand")
			}
		}
		pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
		if c.f.progress(q) != n+1 {
			c.fail("missing trail " + s.Site)
		}
		if n == 1 {
			p.checkpoint("Cradle cloth")
		}
	}
	p.saltDirection(q.ID, q.NPC, true, true)
	c.visit(q.NPC)
	c.claim(q.ID)
	if !c.f.done(q.ID) || c.f.Progress.XP < xp+q.XP || c.f.Marks[houseAlarm] != 0 {
		c.fail("missing berth payment")
	}
	p.checkpoint(q.Name)
}

func TestSaltHouse(t *testing.T) {
	for _, seed := range []int{1, 9, 2, 10} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[10] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("salt_netkeeper").point)
			f.questItem("done:salt_type", 1)
			f.Seed = int64(seed)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "loft.json")}
			pilotBerth(p, seed%2 == 0)
		})
	}
}

func pilotNight(p *pilgrimage, limit, route int) {
	c := p.campaign
	wipes := c.wipes
	for i, j := range c.f.secondToll.house.Jobs[:limit] {
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("Lanternhook needs %d for %s, XP %d", q.Level, q.ID, c.f.Progress.XP))
		}
		if i == 0 {
			pilotHouse(p)
			continue
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.houseStop(j, n)
			p.saltDirection(q.ID, s.Site, true, false)
			if enemy := c.f.houseGuard(q, n); enemy != "" {
				c.visit(s.Site)
				if c.f.houseGuard(q, n) != "" {
					c.turn("reply:toll:" + s.Site + ":leave")
					c.turn("engage:" + enemy)
					for k := 0; k < 210 && c.wipes == wipes && c.f.houseGuard(q, n) != ""; k++ {
						c.fight()
					}
				}
				if c.wipes != wipes || c.f.houseGuard(q, n) != "" {
					c.fail("guard held " + s.Site)
				}
			}
			choice := s.Correct
			if q.ID == houseRoute && n == 0 {
				choice = route - 1
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if c.f.progress(q) != n+1 {
				c.fail("lost fire " + s.Site)
			}
			if n == 0 && (q.ID == houseRoute || q.ID == houseCoal) {
				p.checkpoint("Chosen signal")
			}
		}
		if q.ID == "salt_oar" && len(c.v.Party) == 1 {
			before := c.f.count("ration")
			(&homelandPilot{c: c}).recover()
			c.t.Logf("Return to Dory at %d HP, %d of %d rations left", c.v.Party[0].HP, c.f.count("ration"), before)
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		if q.ID == houseRoute {
			p.claimSaltFitting(q)
		} else {
			c.claim(q.ID)
		}
		p.checkpoint(q.Name)
	}
	if limit == 5 {
		dest := housePrefix + c.f.secondToll.house.Lanes[route-1]
		pierChoice(c, housePrefix+"winch", ":ride")
		if !c.f.near(c.f.place(dest)) {
			c.fail("wrong night boat")
		}
		pierChoice(c, dest, ":ride")
		if !c.f.near(c.f.place(housePrefix + "winch")) {
			c.fail("no return crossing")
		}
	}
}

func TestSaltNight(t *testing.T) {
	for _, route := range []int{1, 2} {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			factory := fresh
			if route == 2 {
				factory = marchingTrio
			}
			f := factory(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("salt_netkeeper").point)
			f.questItem("done:salt_type", 1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "night.json")}
			if route == 1 {
				f.questItem("done:salt_flask", 1)
				pilotHouse(p)
				c.visit(courtLarder)
				if c.v.Council == nil || len(c.v.Council.Replies) == 0 {
					c.fail("no supplies for Lanternhook")
				}
				c.turn("reply:" + c.v.Council.Replies[0].ID)
				if c.f.count("ration") != 4 || c.f.Gold != 8 {
					c.fail("failed to provision from berth wages")
				}
			}
			pilotNight(p, 5, route)
			t.Logf("Lanternhook route %d used %d rations, low %d%%, %d downs", route, c.meals, c.low, c.downs)
		})
	}
}

func TestLanternhookFlasks(t *testing.T) {
	for _, response := range []string{"close", "interrupt", "outrange", "dodge", "wait"} {
		t.Run(response, func(t *testing.T) {
			f, i := patrolWindup(t, "hook_wick")
			f.Progress.XP = f.rules.Levels[11]
			f.rest(&f.Progress)
			e := &f.Foes[i]
			p := f.currentPatrol(i)
			hp := f.Progress.HP[0]
			switch response {
			case "close":
				f.Members[0] = e.add(point{Z: p.Opener.VolleyBeyond})
			case "interrupt":
				f.stopCast(e)
			case "outrange":
				f.Members[0] = e.add(point{Z: -p.Opener.Reach - 1})
			case "dodge":
				f.Members[0] = e.add(point{Z: -6})
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response != "wait" && f.Progress.HP[0] != hp {
				t.Fatal("hit beyond the first splash")
			}
			if response != "dodge" && response != "wait" {
				if liveBlast(e) {
					t.Fatal("unexpected second throw", e.fieldCast)
				}
				return
			}
			if response == "wait" && f.Progress.HP[0] >= hp {
				t.Fatal("unanswered throw missed")
			}
			target := f.anchor()
			second := e.fieldCast
			if e.Cast != p.FollowUp.Name || e.Remaining != p.FollowUp.Windup || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning {
				t.Fatal("second throw missing", e.fieldCast)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if e.fieldCast != second || (point{e.AOEX, e.AOEZ}) != target {
				t.Fatal("reload moved the second flask")
			}
			hp = f.Progress.HP[0]
			if response == "dodge" {
				f.Members[0] = e.point
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || (hp > f.Progress.HP[0]) != (response == "wait") {
				t.Fatal("wrong second splash", hp, f.Progress.HP[0], e.fieldCast)
			}
		})
	}
}

func TestLanternhookBackLine(t *testing.T) {
	f := marchingTrio(t)
	i, e := f.liveFoe("hook_wick")
	if e == nil {
		t.Fatal("missing oil yard guard")
	}
	s := f.currentPatrol(i).Opener
	f.Members = [3]point{e.add(point{Z: -3}), e.add(point{Z: -6}), e.add(point{Z: -5})}
	if f.volleyTarget(e, s) != 1 {
		t.Fatal("missed the farthest traveler")
	}
	f.Members[0] = e.point
	if f.volleyTarget(e, s) != -1 {
		t.Fatal("ignored the tank at hand")
	}
	f.Progress.HP[0] = 0
	f.Members[1] = e.add(point{Z: -9})
	if f.volleyTarget(e, s) != 2 {
		t.Fatal("downed guard or distant archer prevented the throw")
	}
}

func TestLanternhookGuardReturning(t *testing.T) {
	for _, index := range []int{1, 3} {
		f := fresh(t)
		j := f.secondToll.house.Jobs[index]
		q, step := j.Quest, j.Steps[1]
		t.Run(q.ID, func(t *testing.T) {
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			id := f.secondToll.house.Enemies[q.ID]
			e := f.foe(id)
			e.disengage()
			reply := fmt.Sprintf("1:%d", step.Correct)
			f.houseReply(step.Site, reply)
			if f.progress(q) != 1 || f.houseGuard(q, 1) != id {
				t.Fatal("returning guard counted as defeated")
			}
			e.Returning = false
			f.hit(e, tank, e.MaxHP, "link")
			if e.HP != 0 || f.Marks["cleared:"+id] == 0 {
				t.Fatal("missing guard credit")
			}
			f.revivePatrol(id)
			f.houseReply(step.Site, reply)
			if f.progress(q) != q.Goal {
				t.Fatal("respawn erased earned clearance")
			}
		})
	}
}

func TestSaltCoal(t *testing.T) {
	f := fresh(t)
	j := f.secondToll.house.Jobs[2]
	q := j.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.houseReply(j.Steps[0].Site, "0:1")
	f.houseReply(j.Steps[1].Site, "1:0")
	if f.progress(q) != 2 {
		t.Fatal("missing fire")
	}
	f.Elapsed += float64(f.secondToll.house.Fuel) + 1
	f.houseReply(j.Steps[2].Site, "2:1")
	if f.progress(q) != 2 || f.houseStop(j, 2).Site != j.Steps[0].Site {
		t.Fatal("expired coal advanced")
	}
	f.houseReply(j.Steps[0].Site, "2:1")
	if f.progress(q) != 1 || f.houseRemaining() <= 0 {
		t.Fatal("failed to replace coal")
	}
}
