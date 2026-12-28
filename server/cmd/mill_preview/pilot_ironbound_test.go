package main

import (
	"slices"
	"testing"
)

func TestPilotIronboundFenn(t *testing.T) {
	p := lessonFounder(t, "fenn", "anchor")
	p.report("Fenn before Pine Trail")
	pilotIronbound(p.campaign)
	verifyLessonReturn(p, "fenn", "feet")
}

func pilotIronbound(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "runner" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing Ironbound assignment")
	}
	q := l.Quest
	start, downs := f.Elapsed, c.downs
	xp, hp, mana := f.Progress.XP, f.Progress.HP[tank], f.Mana[tank]
	low := hp
	c.acceptQuest(q.ID)
	c.visit("camp")
	c.input(fieldCommand{Go: true, point: f.place(q.To).point})
	for range 800 {
		low = min(low, f.Progress.HP[tank])
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat during Ironbound lesson")
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		e := f.foe(l.Target)
		switch {
		case c.v.Combat && (e == nil || !e.Chasing):
			c.fight()
		case e != nil && e.Chasing:
			if e.Hits > 0 {
				c.fail("missed the alarm")
			}
			if e.dist(f.anchor()) <= f.attackReach(tank) {
				c.t.Logf("%s interception %.1f m from ridge at %.1fs, HP %d, mana %.1f", q.ID, e.dist(l.Refuge), f.Elapsed, f.Progress.HP[tank], f.Mana[tank])
				c.input(fieldCommand{Action: "slash", Target: e.ID})
			} else if f.engaging != e.ID {
				c.tick("engage:" + e.ID)
			} else {
				c.tick("")
			}
		case len(f.path) > 0:
			c.tick("")
		default:
			c.input(fieldCommand{Go: true, point: f.place(q.To).point})
		}
	}
	e := f.foe(l.Target)
	if f.hostStatus(q) != "ready" || e == nil || e.Bind <= 0 {
		c.fail("runner escaped the pin")
	}
	for i := 0; i < 140 && c.v.Combat; i++ {
		if i == 0 || len(f.path) == 0 {
			c.input(fieldCommand{Go: true, point: f.place("camp").point})
		} else {
			c.tick("")
		}
		low = min(low, f.Progress.HP[tank])
	}
	if c.v.Combat || c.downs != downs {
		c.fail("failed to disengage south")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot && g.ArmorType == "Plate"
	}) {
		c.fail("failed to equip Ironbound boots")
	}
	c.t.Logf("%s %.1fs equipped %s, XP %d→%d, HP %d→%d low %d, mana %.1f→%.1f", q.ID, f.Elapsed-start, paid.GearID, xp, f.Progress.XP, hp, f.Progress.HP[tank], low, mana, f.Mana[tank])
}
