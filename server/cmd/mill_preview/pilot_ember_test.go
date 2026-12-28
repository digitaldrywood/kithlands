package main

import "slices"

func pilotEmber(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "moving" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing moving Ember lesson")
	}
	q := l.Quest
	start, downs := f.Elapsed, c.downs
	c.acceptQuest(q.ID)
	edge := f.place(q.To).point.add(point{X: 9, Z: 3})
	for range 1200 {
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat during " + q.ID)
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		e := f.foe(l.Target)
		if c.v.Combat && (e == nil || !e.Chasing) {
			c.fight()
			continue
		}
		here := f.anchor()
		if c.v.Remaining > 0 {
			c.tick("")
			continue
		}
		if e != nil && f.mesh.clear(here, e.point) {
			gap := e.dist(here)
			if gap >= 8 && gap <= 9 && e.moved && f.Cooldowns["spark"] == 0 {
				c.t.Logf("%s cast at %.1fm after %.1fs", q.ID, gap, f.Elapsed-start)
				c.input(fieldCommand{Go: true, point: here, Target: e.ID, Action: "spark"})
				continue
			}
			if gap < 8 || e.Chasing {
				c.input(fieldCommand{Go: true, point: here.add(point{X: 4})})
				continue
			}
		}
		if here.dist(edge) > .3 && len(f.path) == 0 {
			c.input(fieldCommand{Go: true, point: edge})
		} else {
			c.tick("")
		}
	}
	if f.hostStatus(q) != "ready" {
		c.fail("no moving cast at Honeyhill")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if paid.GearHeroID != l.hero || c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot && g.ArmorType == "Cloth"
	}) {
		c.fail("incomplete Ember fitting " + paid.GearID)
	}
	c.t.Logf("%s completed in %.1fs, equipped %s", q.ID, f.Elapsed-start, paid.GearID)
}
