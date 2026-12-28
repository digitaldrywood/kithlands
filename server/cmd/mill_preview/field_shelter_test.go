package main

import (
	"testing"
	"time"
)

func TestShelterBuilds(t *testing.T) {
	for i, home := range []string{"alden", "rook", "brin", "sol"} {
		t.Run(home, func(t *testing.T) { pilotShelter(utilityPilot(t, home, "oath", i-1), i%2) })
	}
}

func pilotShelter(c *campaign, pier int) {
	c.t.Helper()
	id := "pilgrim_rail_" + c.f.Lineup[c.f.Leader]
	start, kills := c.f.Elapsed, c.kills
	c.acceptQuest(id)
	c.utilityUse("utility_shelter_rail", pier)
	for _, i := range []int{pier, 1 - pier} {
		c.utilityUse("utility_shelter_"+[]string{"briar", "pier"}[i], i)
	}
	c.utilityUse("utility_shelter_hollow", 0)
	c.utilityUse("utility_shelter_rail", 1)
	if !c.utilityRow(id).Ready {
		c.fail("bells not returned")
	}
	c.visit("warden")
	c.claim(id)
	site := "utility_shelter_step"
	c.utilityUse(site, 0)
	if c.v.RestArea != c.f.place(site).Name || c.v.Utility[site] != 11 || c.v.CanSwap {
		c.fail("missing or overpowered refuge")
	}
	c.t.Logf("CL12.2 %s %.1fs minHP=%d%% kills=%d pier=%d", id, c.f.Elapsed-start, c.low, c.kills-kills, pier)
}

func TestShelterRest(t *testing.T) {
	f := utilityPilot(t, "alden", "oath", -1).f
	_, q, _ := f.currentUtility()
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_shelter_")
	choose("rail", 1)
	choose("pier", 0)
	f = reloadOrders(t, f)
	choose("pier", 1)
	choose("briar", 1)
	choose("briar", 0)
	choose("hollow", 1)
	choose("hollow", 0)
	choose("rail", 0)
	choose("rail", 1)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	site := f.place("utility_shelter_hill")
	f.warp(site.point)
	if f.restArea() != "" {
		t.Fatal("unopened shelter")
	}
	stale := choose("hill", 0)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.restArea() != site.Name || f.Marks["pilgrim_refuges"] != 1 {
		t.Fatal("lost shelter", f.restArea())
	}
	start := f.RestedAt + 60
	f.settleRest(time.Unix(start, 0))
	before := f.restedView("alden").RestedXP
	f.settleRest(time.Unix(start+86400, 0))
	credit := f.restedView("alden").RestedXP
	if credit <= before {
		t.Fatal("no rested credit", credit, before)
	}
	f.warp(f.place("warden").point)
	f.settleRest(time.Unix(start+172800, 0))
	if f.restedView("alden").RestedXP != credit || f.restArea() != "" {
		t.Fatal("rested after departure")
	}
}

func TestShelterPatrolClearance(t *testing.T) {
	f := fresh(t)
	for _, id := range []string{"utility_shelter_hill", "utility_shelter_step", "utility_shelter_quarry", "utility_shelter_levee"} {
		site := f.place(id)
		for _, patrol := range f.world.Patrols {
			end := point{X: patrol.ToX, Z: patrol.ToZ}
			if e := f.foe(patrol.ID); e != nil {
				near := closestOnSegment(patrol.point, end, site.point)
				distance := site.dist(near)
				radius := f.detectionRange(e.ID, patrol, f.combatSpec(e.fieldEnemy).Aggro) + f.rules.Rested.Radius
				if distance <= radius && f.mesh.clear(near, site.point) {
					t.Errorf("%s inside %s patrol: %.1f m, need >%.1f m", site.Name, e.ID, distance, radius)
				}
			}
		}
	}
}
