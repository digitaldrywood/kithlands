package main

import "slices"

func pilotDruid(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != "thorns" || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing Fen Druid assignment")
	}
	start, downs := f.Elapsed, c.downs
	q := l.Quest
	c.acceptQuest(q.ID)
	for range 900 {
		a := c.v.LessonActor
		if a == nil || c.v.Afterlife != nil || c.downs != downs {
			c.fail("lost the reed cutter")
		}
		if a.HP == a.MaxHP {
			break
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		if f.anchor().dist(a.point) > l.Distance-.5 || !f.mesh.clear(f.anchor(), a.point) {
			if len(f.path) == 0 {
				c.input(fieldCommand{Go: true, point: a.point})
			} else {
				c.tick("")
			}
			continue
		}
		if len(f.path) > 0 {
			c.input(fieldCommand{Go: true, point: f.anchor()})
			continue
		}
		i := slices.IndexFunc(c.v.Skills, func(s fieldSkill) bool { return s.ID == "mend" })
		if i < 0 {
			c.fail("missing druid heal")
		}
		s := c.v.Skills[i]
		if a.CanTend && s.Reason == "" && a.Seconds > s.Duration+.2 {
			c.t.Logf("%s %s at %.1fs, %.1fs clear, HP %d/%d, mana %.1f", q.ID, s.Name, f.Elapsed, a.Seconds, a.HP, a.MaxHP, f.Mana[f.Leader])
			c.tick(s.ID)
		} else {
			c.tick("")
		}
	}
	if f.hostStatus(q) != "ready" {
		c.fail("unhealed cutter")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.Equipped && g.OwnerID == l.hero && g.Slot == l.Slot && g.ArmorType == "Leather"
	}) {
		c.fail("failed to equip cutter wraps")
	}
	c.t.Logf("%s completed in %.1fs, equipped %s", q.ID, f.Elapsed-start, paid.GearID)
}
