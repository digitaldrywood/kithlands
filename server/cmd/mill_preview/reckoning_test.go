package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestVeteranRanks(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	f.awardXP(f.rules.Levels[9])
	before := f.member(f.Progress, 1).MaxHP
	f.unlock("kest")
	f.swap("kest")
	f.awardXP(f.rules.Levels[10] - f.rules.Levels[9])
	if f.level() != 11 || f.heroLevel("alden") != 11 || f.heroLevel("kest") != 10 || f.heroLevel("rook") != 10 {
		t.Fatal("reserve gained veteran XP")
	}
	f.swap("rook")
	if f.member(f.Progress, 1).MaxHP != before {
		t.Fatal("inactive hero gained health")
	}
	f.awardXP(f.rules.Levels[10] - f.rules.Levels[9])
	if f.member(f.Progress, 1).MaxHP != before+hpPerLevel {
		t.Fatal("no veteran health")
	}
	f.awardXP(9000)
	f.rest(&f.Progress)
	path := filepath.Join(t.TempDir(), "veteran.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.level() != 15 || g.nextLevelXP() != 0 || g.Progress.HP != f.Progress.HP {
		t.Fatal("veteran save failed")
	}
	if g.heroLevel("kest") != f.rules.Mastery.Mentoring.Ceiling || g.Masteries["kest"] != f.Masteries["kest"] {
		t.Fatal("reserve mentoring changed on reload")
	}
	if g.Progress.level() != 10 {
		t.Fatal("legacy level cap changed")
	}
}

func tideParty(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 3
	f.Progress.Battles = 3
	f.Progress.BossWins = 1
	f.awardXP(1510)
	f.Progress.Weave = 2
	f.rest(&f.Progress)
	f.Rescue = rescueState{Index: f.rescue.Boundary, Secured: map[string]bool{}}
	f.give(f.rescue.Reward.ID, 1)
	return f
}

func TestReturnVoyage(t *testing.T) {
	if testing.Short() {
		t.Skip("three complete voyages")
	}
	f := tideParty(t)
	// Thinly equipped at level ten. Isolate the marked hero on the wings
	// rather than soaking consecutive guardian blasts with the whole party.
	c := campaign{t: t, f: f, v: pulse(f, fieldCommand{Formation: "spread"}), low: 100}
	path := filepath.Join(t.TempDir(), "voyage.json")
	for tier := range f.rescue.Return.Tiers {
		if !c.v.Frontier.Done || !c.v.Frontier.NextExpedition || c.v.Frontier.Action != "frontier:reckoning" {
			c.fail("no return voyage")
		}
		prize := f.rescue.Return.Rewards[tier]
		c.turn(c.v.Frontier.Action)
		if !c.f.Rescue.Active || !c.f.Rescue.Reckoning || c.v.Frontier.Stage != 1 {
			c.fail("did not set out")
		}
		resumed := false
		for tick := 0; tick < 1200 && c.f.Rescue.Active; tick++ {
			if c.v.Combat {
				if !resumed && c.f.frontierStage().ID == "cf13" {
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
					g, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					id := c.f.frontierStage().Patrol
					if g.foe(id) == nil || g.foe(id).HP != c.f.foe(id).HP || g.foe(id).MaxHP != c.f.foe(id).MaxHP || !g.Rescue.Reckoning {
						t.Fatal("changed boss on reload")
					}
					c.f = g
					resumed = true
				}
				c.fight()
			} else if c.v.Remaining > 0 || c.f.pending != "" || c.f.engaging != "" {
				c.turn("")
			} else {
				c.turn(c.v.Frontier.Action)
			}
		}
		if !resumed || c.f.Rescue.Clears != tier+1 || c.f.Rescue.Active || c.f.Rescue.Reckoning || c.f.count("reefglass") != 1 {
			c.fail("unfinished return voyage")
		}
		item := c.f.Equipment[len(c.f.Equipment)-1]
		if !strings.HasPrefix(item.Name, prize.Name) || item.TemplateID != prize.Base {
			t.Fatal("wrong return prize", item)
		}
		c.turn("equip:" + item.ID)
		c.report(c.f.rescue.Return.TierNames[tier])
	}
}

func TestTideTactics(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "frontier:reckoning"})
	if f.Rescue.Active {
		t.Fatal("early voyage")
	}
	f = tideParty(t)
	f.frontierAction("frontier:reckoning")
	f.Rescue.Index += 3
	f.deployFrontier()
	e := f.foe(f.frontierStage().Patrol)
	f.warp(e.point)
	f.Members[2].X += 2
	if f.windupPoint(e, "Hollow note", e.point) != f.Members[2] {
		t.Fatal("did not target farthest")
	}
	f.tideImpact(e, "Hollow note", 2, 5)
	if f.Mana[2] != 72 {
		t.Fatal("no mana drain")
	}
	f.Shield = 1
	f.tideImpact(e, "Hollow note", 2, 5)
	if f.Mana[2] != 72 {
		t.Fatal("guard failed")
	}
	f.Shield = 0
	e.HP -= 20
	f.tideImpact(e, "Ebb of years", 1, 5)
	if e.HP != e.MaxHP-5 {
		t.Fatal("missing life steal")
	}
	f.tideImpact(e, "Rivet quake", 0, 10)
	if f.Attack[0] < 1 {
		t.Fatal("missing quake delay")
	}
	f.frontierAction("frontier:leave")
	if f.Rescue.Active || !f.Rescue.Reckoning {
		t.Fatal("lost return checkpoint")
	}
	f.frontierAction("frontier:reckoning")
	if !f.Rescue.Active || f.frontierStage().ID != "cf13" || !f.near(f.place("cf17")) {
		t.Fatal("wrong checkpoint")
	}
}
