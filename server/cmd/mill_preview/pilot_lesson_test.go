package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestFreshMiraTwenty(t *testing.T) {
	pilotSoloTwenty(t, "mira", "spring", pilotApiaryRoute, pilotLesson)
}

func pilotLesson(c *campaign) {
	c.t.Helper()
	f := c.f
	l := f.currentClassLesson()
	if l == nil || f.Progress.Size != 1 || f.Lineup[0] != f.Founder || l.hero != f.Founder || f.hostStatus(l.Quest) != "offer" {
		c.fail("no solo class assignment")
	}
	q := l.Quest
	start, kills, downs := f.Elapsed, c.kills, c.downs
	c.acceptQuest(q.ID)
	target := l.Target
	switch l.Mode {
	case "isolate":
		if !c.v.CanTrackEnemies || len(c.v.AnimalTracks) == 0 || slices.Contains(c.v.Trackable, "mint") || slices.Contains(c.v.Trackable, "iron") {
			c.fail("hunter tracking missed animals or exposed an unlearned trade")
		}
	case "triage":
		target = "bank"
		c.visit("market")
		before, gold := f.count("water"), f.Gold
		c.turn("buy:water")
		if f.count("water") != before+1 || f.Gold >= gold {
			c.fail("spring water purchase")
		}
		c.t.Logf("%s water purchase gold=%d→%d", q.ID, gold, f.Gold)
	}
	site := f.place(q.To).point
	refuge := f.place(q.NPC).point
	if l.Mode == "face" {
		refuge = site.add(point{X: -16})
	}
	c.input(fieldCommand{Go: true, point: site})
	for range 1200 {
		if c.v.Afterlife != nil || c.downs != downs {
			c.fail("defeat during " + q.ID)
		}
		if f.hostStatus(q) == "ready" {
			break
		}
		enemy := f.foe(target)
		if c.v.Combat && (enemy == nil || !enemy.Chasing) {
			c.fight()
			continue
		}
		here := f.anchor()
		if enemy != nil && f.mesh.clear(here, enemy.point) {
			gap := enemy.dist(here)
			switch l.Mode {
			case "face":
				if enemy.Chasing || gap < 6 {
					east := enemy.point.add(point{X: 1.35})
					switch {
					case here.X > enemy.X && gap < l.Distance:
						c.input(fieldCommand{Target: target, Action: "slash"})
					case len(f.path) == 0 || f.path[len(f.path)-1].dist(east) > 0.7:
						c.input(fieldCommand{Go: true, point: east, Target: target})
					default:
						c.tick("")
					}
					continue
				}
			case "isolate":
				if enemy.Chasing && gap < l.Distance+1 {
					c.input(fieldCommand{Go: true, point: refuge, Target: target})
					continue
				}
				if gap <= 8.8 && gap >= l.Distance {
					c.input(fieldCommand{Go: true, point: here, Target: target, Action: "spark"})
					for i := 0; i < 20 && c.v.Remaining > 0; i++ {
						c.tick("")
					}
					continue
				}
			case "triage":
				if here.dist(site) < l.Distance && c.v.Party[0].HP < c.v.Party[0].MaxHP {
					hp := f.Progress.HP[0]
					c.turn("mend")
					for i := 0; i < 20 && c.v.Remaining > 0; i++ {
						c.tick("")
					}
					c.t.Logf("%s triage HP=%d→%d", q.ID, hp, f.Progress.HP[0])
					continue
				}
				if enemy.Chasing && here.dist(site) < l.Distance {
					c.tick("")
					continue
				}
			}
		}
		if len(f.path) == 0 {
			dest := site
			if enemy != nil && here.dist(site) < 5 {
				dest = enemy.point
			}
			c.input(fieldCommand{Go: true, point: dest})
		} else {
			c.tick("")
		}
	}
	if f.hostStatus(q) != "ready" {
		c.fail(fmt.Sprintf("unfinished %s target=%v", q.ID, f.foe(target)))
	}
	c.t.Logf("%s credit after %.1fs hp=%d mana=%.1f position=%v", q.ID, f.Elapsed-start, f.Progress.HP[0], f.Mana[0], f.anchor())
	if l.Mode == "face" || l.Mode == "isolate" {
		for i := 0; i < 140 && c.v.Combat; i++ {
			switch {
			case i == 0 || len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: refuge})
			case l.Mode == "face" && i == 1:
				c.tick("guard")
			case c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && f.Progress.Potions > 0 && f.Cooldowns["potion"] == 0:
				c.tick("potion")
			default:
				c.tick("")
			}
		}
		c.t.Logf("%s broke contact at %v hp=%d", q.ID, f.anchor(), f.Progress.HP[0])
	} else {
		for i := 0; i < 100 && c.v.Combat; i++ {
			c.fight()
		}
	}
	if c.v.Combat || c.v.Afterlife != nil || c.downs != downs {
		c.fail("did not survive " + q.ID)
	}
	if l.Mode == "triage" {
		before, mana := f.count("water"), f.Mana[0]
		c.tick("consume:water")
		for range 110 {
			if f.supply.Cast == "" {
				break
			}
			c.tick("")
		}
		if f.supply.Cast != "" || f.count("water") != before-1 || f.Mana[0] <= mana {
			c.fail("failed to drink after triage")
		}
		c.t.Logf("%s water mana=%.1f→%.1f", q.ID, mana, f.Mana[0])
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	paid := f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	if paid.GearHeroID != l.hero || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.OwnerID == l.hero && g.Equipped && g.Slot == l.Slot
	}) {
		c.fail("did not equip " + paid.GearID)
	}
	c.t.Logf("%s completed in %.1fs kills=%d equipped=%s", q.ID, f.Elapsed-start, c.kills-kills, paid.GearID)
}
