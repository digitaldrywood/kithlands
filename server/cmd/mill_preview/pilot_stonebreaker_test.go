package main

import (
	"slices"
	"testing"
)

func TestPilotStonebreakers(t *testing.T) {
	for _, id := range []string{"rook", "oren", "sol"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "ward")
			p.report(id + " before Slate pass")
			pilotStonebreaker(p.campaign)
			verifyLessonReturn(p, id, "legs")
		})
	}
}

func pilotStonebreaker(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "guard" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing Stonebreaker assignment")
	}
	q := l.Quest
	start, downs := f.Elapsed, c.downs
	c.acceptQuest(q.ID)
	pass := f.place(q.To).point
	for range 1000 {
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat approaching Slate pass")
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		e := f.foe(l.Target)
		switch {
		case c.v.Combat && (e == nil || !e.Chasing):
			c.fight()
		case e != nil && e.Chasing:
			if e.Cast != l.Guard.Cast {
				c.fail("missed Slate sling")
			}
			if len(f.path) > 0 || c.v.Target != e.ID {
				c.input(fieldCommand{Go: true, point: f.anchor(), Target: e.ID})
			} else if e.Remaining <= 1 && slices.ContainsFunc(c.v.Skills, func(s fieldSkill) bool { return s.ID == "guard" && s.Counter }) {
				c.t.Logf("%s Bulwark %.2fs before impact, HP %d, mana %.1f", q.ID, e.Remaining, f.Progress.HP[f.Leader], f.Mana[f.Leader])
				c.tick("guard")
			} else {
				c.tick("")
			}
		case len(f.path) > 0:
			c.tick("")
		default:
			c.input(fieldCommand{Go: true, point: pass})
		}
	}
	if f.hostStatus(q) != "ready" {
		c.fail("no guarded impact")
	}
	for i := 0; i < 160 && c.v.Combat; i++ {
		if i == 0 || len(f.path) == 0 {
			c.input(fieldCommand{Go: true, point: pass.add(point{X: -16})})
		} else {
			c.tick("")
		}
	}
	if c.v.Combat || c.downs != downs {
		c.fail("failed to disengage west")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot && g.ArmorType == "Plate"
	}) {
		c.fail("failed to equip Stonebreaker plate")
	}
	c.t.Logf("%s completed in %.1fs, equipped %s", q.ID, f.Elapsed-start, paid.GearID)
}
