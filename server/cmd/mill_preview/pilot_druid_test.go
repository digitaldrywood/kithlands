package main

import "slices"

func pilotDruid(c *campaign) {
	c.t.Helper()
	pilotTreatment(c, "thorns")
}

func pilotTreatment(c *campaign, mode string) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || l.Mode != mode || f.hostStatus(l.Quest) != "offer" {
		c.fail("missing treatment assignment")
	}
	start, downs := f.Elapsed, c.downs
	xp, hp, mana := f.Progress.XP, f.Progress.HP[f.Leader], f.Mana[f.Leader]
	q := l.Quest
	c.acceptQuest(q.ID)
	for range 900 {
		a := c.v.LessonActor
		if a == nil || c.v.Afterlife != nil || c.downs != downs {
			c.fail("lost the patient")
		}
		if a.HP == a.MaxHP {
			break
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		goal, radius := a.point, l.Distance-.5
		if mode == "shelter" {
			goal, radius = f.place(q.To).point, .5
		}
		if f.anchor().dist(goal) > radius || !f.mesh.clear(f.anchor(), a.point) {
			if len(f.path) == 0 {
				c.input(fieldCommand{Go: true, point: goal})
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
			c.fail("missing healer skill")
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
		c.fail("unhealed patient")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if c.downs != downs || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.Equipped && g.OwnerID == l.hero && g.Slot == l.Slot && g.ArmorType == f.hero(l.hero).ArmorType
	}) {
		c.fail("failed to equip treatment reward")
	}
	c.t.Logf("%s completed in %.1fs, equipped %s, XP %d→%d, HP %d→%d, mana %.1f→%.1f", q.ID, f.Elapsed-start, paid.GearID, xp, f.Progress.XP, hp, f.Progress.HP[f.Leader], mana, f.Mana[f.Leader])
}
