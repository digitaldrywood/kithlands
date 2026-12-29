package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestObjectionJourney(t *testing.T) {
	if os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh Veiled Court hearings")
	}
	for i, name := range []string{"founder", "recruit"} {
		t.Run(name, func(t *testing.T) {
			var p *pilgrimage
			if i == 0 {
				p = sideFounder(t, "vara", "frost", pilotTestimonyRoute)
				pilotWhisper(p.campaign)
				returnFromVale(p, "alden", "mira", "vara:hearing_tube_test")
			} else {
				c := pilotFounder(t, "cleave")
				c.collectNearby = true
				p = &pilgrimage{campaign: c, prepared: true, path: filepath.Join(t.TempDir(), "appeal.json")}
				p.visit("camp")
				p.recruit("vara")
				p.visit("camp")
				p.turn("story:visit:vara")
				pilotTestimony(c)
				p.turn("story:leave")
				pilotWhisper(c)
				p.turn("story:leave")
				p.visit("camp")
				p.recruit("mira")
				p.orders()
				p.visit("camp")
				p.route("market", "buy:mint", "buy:flax", "millrace")
				p.vale()
				p.visit("camp")
				pilotToll(c, tollCrew)
				p.turn("story:visit:vara:hearing_tube_test")
			}
			pilotHearing(p.campaign, i+1)
			pilotMasks(p.campaign)
			returnFromCourt(p, "Court hearing")
			appealTrip(p.campaign, i+1, false)
			p.turn("story:leave")
			p.checkpoint("Appeal filed")
			if p.v.Level < 9 {
				p.patrolQuests("")
				p.visit("camp")
			}
			if p.v.Level < 9 {
				p.fail("not ready for objections")
			}
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
			p.checkpoint("Starfall witnesses")
			t.Logf("DEPOSITION %s L%d %d XP %.1fs", name, p.v.Level, p.f.Progress.XP, p.f.Elapsed)
			pilotObjection(p, i+1)
		})
	}
}

func pilotObjection(p *pilgrimage, route int) {
	c := p.campaign
	d := &c.f.secondToll.pier.objection
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	mintGuide(p, q.ID, d.Bench, true)
	say := func(site string, i int) {
		c.t.Helper()
		n := c.f.progress(q)
		pierChoice(c, site, fmt.Sprintf(":stand:%d:%d:%d", n, c.f.Marks[objectionRecess], i))
	}
	say(d.Bench, 2-route)
	if c.v.Council == nil || c.v.Council.Question != d.Opening[route-1].Retry || c.f.progress(q) != 0 {
		c.fail("disregarded court seal")
	}
	say(d.Bench, route-1)
	for n, i := range []int{route - 1, 2 - route} {
		w := d.Witnesses[i]
		if n == 1 {
			mintGuide(p, q.ID, w.Site, true)
		}
		say(w.Site, 1-i)
		if c.v.Council == nil || c.v.Council.Question != w.Retry {
			c.fail("coercion")
		}
		say(w.Site, i)
		if c.f.progress(q) != 2+n || c.v.Council == nil || c.v.Council.Clue != d.Record[i] {
			c.fail("missing record")
		}
	}
	p.checkpoint("Both witnesses")
	say(d.Bench, 0)
	if c.f.progress(q) != 3 {
		c.fail("early objection")
	}
	say(d.Bench, 1)
	if route == 2 {
		say(d.Bench, 1)
		if c.f.progress(q) != 4 || c.f.Marks[objectionRecess] != 1 {
			c.fail("no adjournment")
		}
		p.checkpoint("Pension hearing recessed")
		mintGuide(p, q.ID, d.Witnesses[1].Site, true)
		say(d.Witnesses[1].Site, 0)
		if c.f.progress(q) != 4 || c.f.Marks[objectionRecess] != 0 {
			c.fail("lost place")
		}
	}
	say(d.Bench, 0)
	say(d.Bench, route-1)
	if c.v.Council == nil || c.v.Council.Clue != d.Result[route-1] {
		c.fail("no ruling")
	}
	p.visit(q.NPC)
	before := c.f.Progress.XP
	c.claim(q.ID)
	p.checkpoint("Witness filed")
	if c.f.Progress.XP != before+q.XP || c.f.questAction("quest:"+q.ID) || !c.f.done(q.ID) || c.f.objectionVoice() != route-1 {
		c.fail("missing or repeated hearing")
	}
	p.visit(d.Bench)
	if c.v.Council == nil || c.v.Council.Question != d.News[route-1] {
		c.fail("hospice changed its story")
	}
	c.t.Logf("OBJECTION %d L%d %.1fs %d XP", route, c.v.Level, c.f.Elapsed-start, q.XP)
	p.route("rime_back", "camp", "story:visit:vara", "side_appeal_seal")
	if !strings.Contains(c.f.Progress.Message, d.News[route-1]) {
		c.fail("no word from the hospice")
	}
	c.turn("story:leave")
}

func TestObjectionHearing(t *testing.T) {
	for i := range 2 {
		t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			f := contractParty(t, "vara")
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("load_steward").point)
			if len(f.appendObjection(nil)) != 0 {
				t.Fatal("heard without a court ruling")
			}
			f.questItem("done:hearing_order", 1)
			f.questItem("done:side_appeal", 1)
			f.questItem("side_appeal:seal", i+1)
			f = reloadOrders(t, f)
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "case.json")}
			pilotObjection(p, i+1)
		})
	}
}

func TestObjectionCounter(t *testing.T) {
	for _, name := range []string{"unearned", "interrupt", "dodge", "hit"} {
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			d := &f.secondToll.pier.objection
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			if name != "unearned" {
				f.questItem("done:"+d.Quest.ID, 1)
				f.questItem(objectionFiled, 1)
			}
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == d.Target })
			e := &f.Foes[i]
			f.warp(e.add(point{Z: -3}))
			f.Target = e.ID
			f.advanceFoe(i, .05)
			if e.Cast != d.cast {
				t.Fatal("missing opener", e.Cast)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			v := f.frame(false)
			j := slices.IndexFunc(v.Enemies, func(w fieldEnemy) bool { return w.ID == e.ID })
			if j < 0 || strings.Contains(v.Enemies[j].CastWarning, d.Warning) != (name != "unearned") {
				t.Fatal("wrong objection cue")
			}
			s := f.diveStep(f.secondToll.dive.Jobs[4], 0)
			if strings.Contains(s.Task, d.Before) != (name != "unearned") {
				t.Fatal("missing briefing")
			}
			switch name {
			case "interrupt", "unearned":
				f.stopCast(e)
			case "dodge", "hit":
				if name == "dodge" {
					f.Members[f.Leader].X += e.Radius + 1
				}
				f.advanceFoe(i, e.Remaining+.01)
			}
			if name == "hit" || name == "unearned" {
				if e.Stun > 0 || e.Drill != "" {
					t.Fatal("unearned objection")
				}
				return
			}
			if e.Stun < d.Stun || e.Drill != d.Quest.ID {
				t.Fatal("no opening", e.Stun, e.Drill)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if f.canObject(e, d.cast) {
				t.Fatal("repeated opening")
			}
			e.disengage()
			if !f.canObject(e, d.cast) {
				t.Fatal("permanently lost skill")
			}
		})
	}
}
