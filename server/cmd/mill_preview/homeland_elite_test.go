package main

import "testing"

func eliteFixture(t *testing.T, home, previous string, level int, solo bool) *campaign {
	t.Helper()
	f := contractParty(t, home)
	if solo {
		f.Lineup = [3]string{"alden"}
		f.Leader = 0
		f.Progress.Size = 1
		f.Progress.HP = [3]int{}
		f.Mana[1], f.Mana[2] = 0, 0
	}
	f.Progress.XP = f.rules.Levels[level-1]
	f.rest(&f.Progress)
	f.questItem("done:"+previous, 1)
	f = reloadOrders(t, f)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100, dodgeWarnings: true}
	c.tick("")
	return c
}

func eliteWalk(c *campaign, to point) {
	if c.f.anchor().dist(to) > .15 && (len(c.f.path) == 0 || c.f.path[len(c.f.path)-1].dist(to) > .1) {
		c.input(fieldCommand{Go: true, point: to})
		return
	}
	c.tick("")
}

func eliteClear(c *campaign, id string, aim func(*foeState) point) {
	c.t.Helper()
	d := c.f.homelandElites[id]
	start := c.f.Elapsed
	saved := false
	var opens int
	for range 2200 {
		if c.f.Marks[id] != 0 {
			break
		}
		e := c.f.foe(id)
		if e == nil {
			c.fail("elite missing")
		}
		if e.Trial != nil && e.Trial.Open > 0 {
			opens = max(opens, e.Trial.Hits)
			if !saved && e.HP*3 < e.MaxHP {
				c.f = reloadOrders(c.t, c.f)
				c.tick("")
				saved = true
				continue
			}
			if e.dist(c.f.anchor()) > 1.1 || c.v.Target != id {
				c.tick("engage:" + id)
			} else {
				c.tick("")
			}
			continue
		}
		if e.Remaining > 0 && d.tick == nil {
			center := point{e.AOEX, e.AOEZ}
			target := e.point
			if target.dist(center) < e.Radius+.5 {
				target.X += e.Radius + 1
			}
			eliteWalk(c, target)
			continue
		}
		eliteWalk(c, aim(e))
	}
	if c.f.Marks[id] != 1 || c.f.foe(id) != nil || opens == 0 {
		c.fail("failed elite " + id + " " + d.Warning)
	}
	c.t.Logf("CLEAR %s %.1fs min=%d downs=%d opens=%d reload=%t", id, c.f.Elapsed-start, c.low, c.downs, opens, saved)
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	if len(c.f.Drops) == 0 {
		c.fail("no elite loot")
	}
	pile := c.f.Drops[len(c.f.Drops)-1]
	for range 80 {
		if c.f.inReach(pile.point) {
			break
		}
		eliteWalk(c, pile.point)
	}
	c.tick("loot:" + pile.ID + ":all")
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	for _, drop := range c.f.Drops {
		if drop.ID == pile.ID {
			c.fail("loot persisted after pickup")
		}
	}
	if c.f.foe(id) != nil {
		c.fail("defeated elite returned")
	}
}

func eliteWipe(c *campaign, id string) {
	c.t.Helper()
	c.f.graveyards = true
	c.tick("engage:" + id)
	for range 500 {
		if c.f.departed() {
			break
		}
		c.tick("")
	}
	if !c.f.departed() || c.f.Marks[id] > 0 {
		c.fail("did not wipe against shield")
	}
	c.tick("recovery:release")
	c.tick("recovery:walk")
	for range 400 {
		if c.f.canReclaim() {
			break
		}
		c.tick("")
	}
	c.tick("recovery:reclaim")
	if c.f.departed() || c.f.foe(id) == nil {
		c.fail("elite re-entry failed")
	}
}

func checkEliteAttire(c *campaign, id, form string) {
	c.t.Helper()
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	count := 0
	for _, item := range c.f.Equipment {
		if item.Form == form {
			count++
			if item.ID != c.f.PaidQuests[id].GearID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), item) != "" {
				c.fail("wrong trophy")
			}
		}
	}
	if count != 1 {
		c.fail("expected exactly one trophy")
	}
}
func walkToFerry(c *campaign) {
	c.t.Helper()
	to := point{-6.4, 2.95}
	for range 50 {
		if c.f.anchor().dist(to) < .4 {
			break
		}
		eliteWalk(c, to)
	}
	c.visit("roads")
}

func TestHomelandImpactAfterWindup(t *testing.T) {
	f := contractParty(t, "brin")
	for _, id := range []string{"brass_dissenter", "velvet_queen"} {
		d := f.homelandElites[id]
		center := f.place(d.Marks[0]).point
		e := &foeState{fieldEnemy: fieldEnemy{point: center}, Trial: &eliteAttempt{Last: 2}}
		f.Members[f.Leader] = center.add(point{X: d.Radius * .5})
		f.markCast(e, d.Cast, d.Windup, d.Radius, center)
		e.endWindup()
		d.impact(f, e, center)
		if e.Trial.Open > 0 || (id == "velvet_queen" && e.Trial.Last != 0) {
			t.Fatalf("%s credited dodge inside the blast", id)
		}
		f.Members[f.Leader] = center.add(point{X: d.Radius + .5})
		e.Trial.Last = 2
		d.impact(f, e, center)
		if (id == "brass_dissenter" && e.Trial.Open <= 0) || (id == "velvet_queen" && e.Trial.Last != 2) {
			t.Fatalf("%s failed to honor a clean dodge", id)
		}
	}
}
