package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func (c *campaign) rescue() {
	c.t.Helper()
	c.visit("camp")
	c.turn("frontier:go")
	if !c.v.Frontier.Active {
		c.fail("Confluence start")
	}
	for range 750 {
		switch {
		case !c.v.Frontier.Active:
			if !c.v.Frontier.Done || len(c.v.Frontier.Rescued) != 3 || len(c.v.Frontier.Repaired) != 3 {
				c.fail("incomplete rescue")
			}
			if c.f.count(c.f.rescue.Reward.ID) != 1 {
				c.fail("no compass")
			}
			return
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0 || c.f.engaging != "":
			c.turn("")
		default:
			c.turn(c.v.Frontier.Action)
		}
	}
	c.fail("Confluence timeout")
}
func TestFieldConfluenceGate(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "frontier:go"})
	if f.Rescue.Active {
		t.Fatal("gate unlocked too soon")
	}
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Battles = 1
	f.Progress.Wins = 1
	f.Progress.BossWins = 1
	f.awardXP(1100)
	v := pulse(f, fieldCommand{Action: "frontier:go"})
	if !v.Frontier.Active || v.Story.ID != "confluence" || !slices.Contains(v.Available, "cf00") {
		t.Fatal(v.Frontier)
	}
	c := campaign{t: t, f: f, v: v, low: 100}
	for range 300 {
		if f.Rescue.Index >= 5 {
			break
		}
		if c.v.Combat {
			c.fight()
		} else if f.pending != "" || c.v.Remaining > 0 {
			c.turn("")
		} else {
			c.turn(c.v.Frontier.Action)
		}
	}
	if f.Rescue.Index != 5 || c.v.Frontier.Checkpoint != "cf05" {
		c.fail("field station")
	}
	tmp := filepath.Join(t.TempDir(), "expedition.json")
	if err := f.save(tmp); err != nil {
		t.Fatal(err)
	}
	b, err := f.newField(fieldShared, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Rescue.Active || b.Rescue.Index != 5 || !b.Rescue.Secured["cf_pat03"] {
		t.Fatal("lost checkpoint")
	}
	b.frontierAction("frontier:leave")
	b.frontierAction("frontier:go")
	if b.anchor() != b.place("cf05").point || b.frontierStage().ID != "cf06" {
		t.Fatal("wrong resume point")
	}
}

func TestFieldArchiveWard(t *testing.T) {
	f := fresh(t)
	f.Rescue = rescueState{Index: 15, Active: true, Secured: map[string]bool{}}
	f.deployFrontier()
	e := f.foe("cf_boss")
	f.hit(e, 0, 100, "attack")
	if e.HP != e.MaxHP {
		t.Fatal("bypassed wardens")
	}
	for _, id := range f.frontierStage().Wardens {
		f.hit(f.foe(id), 0, 5000, "attack")
	}
	f.hit(e, 0, 100, "attack")
	if e.HP >= e.MaxHP {
		t.Fatal("ward failed to drop")
	}
	e.Phase = 2
	hp := e.HP
	f.hurt(e, 0, 5, true)
	if e.HP <= hp {
		t.Fatal("missing memory drain")
	}
}
