package main

import (
	"slices"
	"testing"
)

func TestPilotDuskKnightFounders(t *testing.T) {
	for _, id := range []string{"sol", "vara", "rook"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "leech")
			p.report(id + " before Wolf rise")
			pilotDuskKnight(p.campaign)
			verifyLessonReturn(p, id, "hands")
		})
	}
}

func pilotDuskKnight(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "duel" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing Dusk Knight lesson")
	}
	q := l.Quest
	start, downs := f.Elapsed, c.downs
	xp, hp := f.Progress.XP, f.Progress.HP[tank]
	low, lowMana := hp, f.Mana[tank]
	c.acceptQuest(q.ID)
	pulled := false
	c.input(fieldCommand{Go: true, point: f.place(q.To).point})
	for range 800 {
		low = min(low, f.Progress.HP[tank])
		lowMana = min(lowMana, f.Mana[tank])
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat approaching Wolf rise")
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		e := f.foe(l.Target)
		if pulled && (e == nil || !e.Chasing) {
			c.fail("lost credit in first duel")
		}
		switch {
		case c.v.Combat && (e == nil || !e.Chasing):
			c.fight()
		case e != nil && e.Chasing:
			pulled = true
			if exit := c.v.Party[tank].DodgeExit; exit != nil {
				if len(f.path) == 0 {
					c.input(fieldCommand{Go: true, point: *exit})
				} else {
					c.tick("")
				}
			} else if f.Progress.HP[tank] < c.v.Party[tank].MaxHP && f.Cooldowns["slash"] <= 0 && e.dist(f.anchor()) <= f.attackReach(tank) {
				before := f.Progress.HP[tank]
				c.input(fieldCommand{Action: "slash", Target: e.ID})
				c.t.Logf("%s drain at %.1fs, HP %d→%d, mana %.1f", q.ID, f.Elapsed, before, f.Progress.HP[tank], f.Mana[tank])
			} else if c.v.Target != e.ID {
				c.input(fieldCommand{Target: e.ID})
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
		c.fail("failed to recover and finish duel")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot && g.ArmorType == "Plate"
	}) {
		c.fail("failed to wear moonsteel")
	}
	c.t.Logf("%s %.1fs equipped %s, XP %d→%d, HP %d→%d low %d, lowest mana %.1f", q.ID, f.Elapsed-start, paid.GearID, xp, f.Progress.XP, hp, f.Progress.HP[tank], low, lowMana)
}
