package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func preparedTrail(t *testing.T, party bool) (*fieldSession, questDef) {
	t.Helper()
	f := fresh(t)
	f.openSchool()
	f.changeClass("alden:chain")
	if party {
		f.unlock("brin")
		f.unlock("mira")
	}
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	_, q, ok := f.currentUtility()
	if !ok || q.ID != "wool_hart_alden" {
		t.Fatal("hunter unavailable", f.Lineup, f.Leader)
	}
	if _, ok := f.utilityOption(f.place("utility_stag_glen")); ok {
		t.Fatal("unearned tracks")
	}
	f.questItem("done:"+q.ID, 1)
	return f, q
}

func TestStagHunterFailures(t *testing.T) {
	f, _ := preparedTrail(t, false)
	choose := localResponder(t, &f, "utility_stag_")
	mark := choose("glen", 1)
	const id = "wood_wolf"
	if f.TrailHunt == nil || f.TrailHunt.Quarry != id {
		t.Fatal("missing trail")
	}
	f = reloadOrders(t, f)
	if f.TrailHunt == nil || f.TrailHunt.Quarry != id {
		t.Fatal("lost trail on reload")
	}
	choose("glen", 4)
	f.reply(mark)
	if f.TrailHunt != nil {
		t.Fatal("stale choice revived trail")
	}
	choose("glen", 1)
	e := f.foe(id)
	f.warp(e.point)
	if r := f.focusCredit(e); r == nil || !strings.Contains(r.Name, "Back up") {
		t.Fatal("no range warning", r)
	}
	f.hit(e, 0, 1, "attack")
	if f.TrailHunt != nil || f.Marks[trailClaim("alden", "utility_stag_glen")] != 0 {
		t.Fatal("melee credited")
	}
	e.Chasing = false
	choose("glen", 1)
	if f.TrailHunt == nil || f.TrailHunt.Quarry != "stalker" {
		t.Fatal("wounded quarry offered")
	}
	enemy := f.foe("stalker")
	f.warp(enemy.point.sub(point{X: 6}))
	if r := f.focusCredit(enemy, "bank"); r == nil || !strings.Contains(r.Name, "pack") {
		t.Fatal("missing assist hint")
	}
	f.hit(enemy, 0, 1, "attack")
	if f.TrailHunt == nil || !f.TrailHunt.Opened {
		t.Fatal("clean pull rejected")
	}
	f.foe("bank").Chasing = true
	f.checkTrail()
	if f.TrailHunt != nil || !strings.Contains(f.Progress.Message, "second enemy") {
		t.Fatal("add ignored")
	}
}

func TestStagHuntParty(t *testing.T) {
	f, _ := preparedTrail(t, true)
	choose := localResponder(t, &f, "utility_stag_")
	choose("stair", 1)
	const id = "rime_pack0"
	e := f.foe(id)
	if f.TrailHunt == nil || f.TrailHunt.Quarry != id || f.Lineup[striker] != "alden" || f.Leader != striker {
		t.Fatal("wrong party", f.Lineup, f.Leader)
	}
	f.warp(e.point.sub(point{X: 6}))
	f.Target = id
	f.Members[tank] = e.point.sub(point{X: 1})
	f.hit(e, tank, 1, "attack")
	if f.TrailHunt == nil || !f.TrailHunt.Opened {
		t.Fatal("ally opener on selected quarry failed", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	e = f.foe(id)
	if r := f.focusCredit(e); r == nil || r.Count != 1 {
		t.Fatal("opening lost after reload", r)
	}
	f.Leader = tank
	f.hit(e, tank, 999, "attack")
	key := trailClaim("alden", "utility_stag_stair")
	if f.Marks[key] != 1 || f.TrailHunt != nil || len(f.Drops) == 0 || f.count("bat_wing") != 0 {
		t.Fatal("bad delayed reward", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	pile := f.Drops[len(f.Drops)-1]
	f.warp(pile.point)
	pulse(f, fieldCommand{Action: "loot:" + pile.ID + ":all"})
	n := f.count("bat_wing")
	if n < 1 || f.Marks[key] != 1 {
		t.Fatal("missing cut", pile)
	}
	pulse(f, fieldCommand{Action: "loot:" + pile.ID + ":all"})
	if f.count("bat_wing") != n {
		t.Fatal("duplicated cut")
	}
	f.Leader = striker
	f.revivePatrol(id)
	_, _, s, ok := f.utilityAt(f.place("utility_stag_stair"))
	if !ok || len(s.Choices) != 1 {
		t.Fatal("duplicate offer", s)
	}
}

func TestStagHuntDistantHunter(t *testing.T) {
	f, _ := preparedTrail(t, true)
	choose := localResponder(t, &f, "utility_stag_")
	choose("spill", 1)
	if f.TrailHunt == nil {
		t.Fatal("no spillway trail")
	}
	e := f.foe(f.TrailHunt.Quarry)
	f.Target = e.ID
	f.Members[tank] = e.point.sub(point{X: 1})
	f.Members[striker] = e.point.sub(point{X: 15})
	f.hit(e, tank, 1, "attack")
	if f.TrailHunt != nil {
		t.Fatal("remote opener counted")
	}
}

func TestEarnedPineHunt(t *testing.T) {
	if os.Getenv("KITHLANDS_PINE_HUNT") != "1" {
		t.Skip("set KITHLANDS_PINE_HUNT=1 for the earned hunter trail")
	}
	f, _ := pilgrimWorld(t, 101, "alden")
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true, provisioned: true}
	pilotFirstWatch(c)
	p := pilotWinterLoads(c, "solo")
	p.route("camp", "story:visit:alden:shift_signs")
	pilotVote(c, 1)
	p.route("story:leave", "camp", "class:alden:chain")
	pilotStag(c)
	p.checkpoint("Fresh prints")
	c.collectNearby = false
	c.utilityUse("utility_stag_glen", 1)
	if c.f.TrailHunt == nil {
		c.fail("no live trail")
	}
	id := c.f.TrailHunt.Quarry
	cut := c.f.economy.Drops.CookingCuts[c.f.foe(id).Kind].Item
	before := c.f.count(cut)
	c.tick("engage:" + id)
	for range 300 {
		if c.f.foe(id) == nil {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	if c.f.Marks[trailClaim("alden", "utility_stag_glen")] != 1 || len(c.f.Drops) == 0 {
		c.fail("hunt incomplete")
	}
	pile := c.f.Drops[len(c.f.Drops)-1]
	for range 80 {
		if c.f.inReach(pile.point) {
			break
		}
		eliteWalk(c, pile.point)
	}
	c.turn("loot:" + pile.ID + ":all")
	if c.f.count(cut) <= before || c.downs != 0 {
		c.fail("missing hunt reward")
	}
	p.checkpoint("Hunt complete")
}
