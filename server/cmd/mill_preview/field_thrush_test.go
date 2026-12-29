package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestThrushJourney(t *testing.T) {
	if os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh Hartwood song flights")
	}
	for i, name := range []string{"founder", "recruit"} {
		t.Run(name, func(t *testing.T) {
			var p *pilgrimage
			if i == 0 {
				p = sideFounder(t, "oren", "cleave", pilotReedwayRoute)
				pilotSnails(p.campaign)
				returnFromVale(p, "rook", "mira", "oren:grovewalk_roofs")
			} else {
				c := pilotFounder(t, "cleave")
				c.collectNearby = true
				p = &pilgrimage{campaign: c, prepared: true, path: filepath.Join(t.TempDir(), "thrush.json")}
				p.visit("camp")
				p.recruit("oren")
				p.visit("camp")
				p.turn("story:visit:oren")
				pilotReedway(c)
				p.turn("story:leave")
				pilotSnails(c)
				p.turn("story:leave")
				p.visit("camp")
				p.recruit("rook")
				p.orders()
				p.visit("camp")
				p.route("market", "buy:mint", "buy:flax", "millrace")
				p.vale()
				p.visit("camp")
				pilotToll(c, tollCrew)
				p.turn("story:visit:oren:grovewalk_roofs")
			}
			pilotGrovewalk(p.campaign, i+1)
			chairTrip(p.campaign, false)
			returnFromCourt(p, "Shingle Row")
			winterTrip(p.campaign, i+1, i+1, false)
			p.turn("story:leave")
			p.checkpoint("Moss returned")
			if p.v.Level < 9 {
				p.patrolQuests("")
				p.visit("camp")
			}
			if p.v.Level < 9 {
				p.fail("not ready for the thrush")
			}
			p.route("camp", "roads", "brine_down", "rowan_camp")
			p.checkpoint("Hind’s Rest")
			t.Logf("THRUSH %s L%d %d XP %.1fs", name, p.v.Level, p.f.Progress.XP, p.f.Elapsed)
			pilotThrush(p, i+1)
			if os.Getenv("KITHLANDS_HOUSE") == "1" {
				p.visit("camp")
				p.refit()
				grazerFight(p.campaign, false)
				p.turn("story:leave")
				p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp", "sun_road")
				pilotSaltArrival(p, 1)
				pilotSaltDive(p, i+1, i+1)
				p.visit("salt_camp")
				pilotSaltWorks(p, false, 1)
				p.visit("salt_camp")
				pilotRoostSong(p, i+1)
				before := p.kills
				pilotSaltWorks(p, false, 2)
				if p.kills != before {
					p.fail("peaceful access required a kill")
				}
			}
		})
	}
}

func pilotThrush(p *pilgrimage, route int) {
	c := p.campaign
	d := &c.f.secondToll.works.thrush
	q := d.Quest
	clock := c.f.Elapsed
	c.acceptQuest(q.ID)
	for i := range 2 {
		mintGuide(p, q.ID, d.Stations[i].Site, true)
		singPerch(p, i, route)
		if c.f.progress(q) != i+1 {
			c.fail("song not heard")
		}
	}
	p.visit(q.NPC)
	before := p.f.Progress.XP
	c.claim(q.ID)
	p.checkpoint("Both thrushes")
	if p.f.Progress.XP != before+q.XP || p.f.questAction("quest:"+q.ID) || !p.f.done(q.ID) {
		p.fail("missing or duplicate flight")
	}
	c.t.Logf("SONG %d L%d %.1fs %d XP", route, c.v.Level, c.f.Elapsed-clock, q.XP)
	p.route("rowan_back", "camp", "story:visit:oren", []string{"side_winter_willow", "side_winter_shingle"}[route-1])
	if !strings.Contains(p.f.Progress.Message, d.News[route-1]) {
		p.fail("Moss never heard the thrush")
	}
	p.turn("story:leave")
}

func singPerch(p *pilgrimage, i, route int) {
	p.t.Helper()
	c := p.campaign
	d := &c.f.secondToll.works.thrush
	s := d.Stations[i]
	call := s.Calls[route-1]
	response := [][]string{{"HL-", "L-HH", "LH-LL"}, {"L-H", "H-LL", "HLH-L"}}[route-1][i]
	c.visit(s.Site)
	serial := c.v.ThrushSerial
	if serial == 0 || c.v.ThrushCall != call || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.notation(call)) {
		c.fail("no call or muted text")
	}
	say := func(v string) { c.turn("reply:toll:" + s.Site + ":" + v) }
	say("replay")
	if c.v.ThrushSerial == serial || c.v.ThrushCall != call {
		c.fail("replay absent")
	}
	wrong := (strings.IndexByte(thrushKeys, response[0]) + 1) % 3
	say(fmt.Sprintf("note:0:%d", wrong))
	if c.v.Council == nil || c.v.Council.Question != fmt.Sprintf(d.Retry, 1, d.notation(response[:1])) || c.f.Marks[thrushNote] != 0 {
		c.fail("missing coaching")
	}
	for j := range len(response) {
		key := fmt.Sprintf("note:%d:%d", j, strings.IndexByte(thrushKeys, response[j]))
		say(key)
		expected := response[j : j+1]
		if j+1 == len(response) {
			expected = response
		}
		if c.v.ThrushCall != expected {
			c.fail("wrong whistle " + c.v.ThrushCall)
		}
		if j == 0 {
			serial = c.v.ThrushSerial
			say(key)
			if c.v.ThrushSerial != serial || c.f.Marks[thrushNote] != 1 {
				c.fail("repeated stale note")
			}
			if i == 1 {
				p.checkpoint("A note on the wind")
				c.visit(s.Site)
				if c.f.Marks[thrushNote] != 1 {
					c.fail("lost rhythm")
				}
			}
		}
	}
}

func TestThrushRoost(t *testing.T) {
	for i := range 2 {
		t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			f := contractParty(t, "oren")
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.works.thrush
			f.warp(f.place(d.Quest.NPC).point)
			if len(f.appendThrush(nil)) != 0 {
				t.Fatal("missing migration")
			}
			f.questItem("done:grovewalk_hinges", 1)
			f.questItem("done:side_winter", 1)
			f.questItem("side_winter:nest", i+1)
			f = reloadOrders(t, f)
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "nest.json")}
			pilotThrush(p, i+1)
			f = c.f
			s := d.Stations[2].Site
			f.warp(f.place(s).point)
			c.visit(s)
			if c.v.ThrushCall != "" || c.v.Council == nil || c.v.Council.Question != d.Stations[2].Task {
				c.fail("early shelter")
			}
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			c.tick("")
			pilotRoostSong(p, i+1)
			f = c.f
			id := f.Lineup[f.Leader]
			before := f.restedView(id).RestedXP
			f.settleRest(time.Unix(f.RestedAt, 0).Add(24 * time.Hour))
			if f.restedView(id).RestedXP <= before {
				t.Fatal("refuge gave no rested credit")
			}
			f.warp(f.place("salt_ren").point)
			if f.restArea() == d.Roost {
				t.Fatal("rest extended beyond the perch")
			}
		})
	}
}

func pilotRoostSong(p *pilgrimage, route int) {
	c := p.campaign
	d := &c.f.secondToll.works.thrush
	site := d.Stations[2].Site
	singPerch(p, 2, route)
	if c.v.Council == nil || c.v.Council.Question != d.Choice {
		c.fail("no warning before peace")
	}
	c.turn("reply:toll:" + site + ":decline")
	if c.f.foe(d.Wing) == nil || c.f.restArea() == d.Roost {
		c.fail("peace without consent")
	}
	xp, gold := c.f.Progress.XP, c.f.Gold
	pierChoice(c, site, ":protect")
	if c.f.foe(d.Wing) != nil || c.f.restArea() != d.Roost || c.f.Progress.XP != xp || c.f.Gold != gold {
		c.fail("bad ceasefire")
	}
	p.checkpoint("Saltwing refuge")
	pierChoice(c, site, ":rest")
	if c.f.Progress.HP[0] != c.f.member(c.f.Progress, 0).MaxHP || c.f.foe(d.Wing) != nil || c.f.restArea() != d.Roost {
		c.fail("unsafe shelter")
	}
}
