package main

import (
	"slices"
	"testing"
)

func TestPilotFrostbladeFounders(t *testing.T) {
	for _, id := range []string{"vara", "kest", "fenn"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "frost")
			p.report(id + " before East road")
			pilotFrostblade(p.campaign)
			verifyLessonReturn(p, id, "wrists")
		})
	}
}

func pilotFrostblade(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "pursuit" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing Frostblade lesson")
	}
	q := l.Quest
	start, downs := f.Elapsed, c.downs
	xp, hp := f.Progress.XP, f.Progress.HP[f.Leader]
	low, lowMana := hp, f.Mana[f.Leader]
	c.acceptQuest(q.ID)
	c.input(fieldCommand{Go: true, point: f.place(q.To).point})
	for range 800 {
		low = min(low, f.Progress.HP[f.Leader])
		lowMana = min(lowMana, f.Mana[f.Leader])
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat on the East road")
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		e := f.foe(l.Target)
		switch {
		case c.v.Combat && (e == nil || !e.Chasing):
			c.fight()
		case e != nil && e.Chasing:
			if e.Hits != 0 {
				c.fail("thief reached cover")
			}
			if e.dist(f.anchor()) <= f.attackReach(f.Leader) {
				if e.LessonGuard == "" && f.Cooldowns["spark"] <= 0 {
					c.t.Logf("%s freeze %.1f m from cover at %.1fs, foe HP %d, mana %.1f", q.ID, e.dist(l.Refuge), f.Elapsed, e.HP, f.Mana[f.Leader])
					c.input(fieldCommand{Action: "spark", Target: e.ID})
				} else {
					c.tick("")
				}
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
	if f.hostStatus(q) != "ready" || f.foe(l.Target) != nil {
		c.fail("missing silver clasp")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot && g.ArmorType == "Leather"
	}) {
		c.fail("failed to wear sealskin")
	}
	c.t.Logf("%s %.1fs equipped %s, XP %d→%d, HP %d→%d low %d, lowest mana %.1f", q.ID, f.Elapsed-start, paid.GearID, xp, f.Progress.XP, hp, f.Progress.HP[f.Leader], low, lowMana)
}
