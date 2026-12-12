package main

import (
	"path/filepath"
	"testing"
)

func TestSunwashLocks(t *testing.T) {
	f := fresh(t)
	for seed := range 3 {
		f.Seed = int64(seed)
		for state := range 27 {
			f.Marks = map[string]int{deltaStart: 1}
			f.visitDelta("sun_sun")
			if f.Marks[deltaTurns] != 0 {
				t.Fatal("unsealed intake")
			}
			for i, c := range f.wild.Delta.Tale.Sections {
				f.questItem(c.Site, 1)
				f.questItem(deltaLocks[i], state%3)
				state /= 3
			}
			for n := 0; n < 7; n++ {
				d := f.deltaState()
				if d.Settings == d.Goal {
					break
				}
				if n == 6 || d.hint() < 0 {
					t.Fatal("unreachable target", d)
				}
				f.visitDelta(deltaLocks[d.hint()])
				if f.Marks[deltaTurns] != n+1 {
					t.Fatal("missed a turn")
				}
			}
		}
	}
}
func TestSunwashJourney(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[7])
	f.rest(&f.Progress)
	c := campaign{t: t, f: f, low: 100}
	for _, id := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "sun_home"} {
		c.visit(id)
	}
	if f.Marks[deltaStart] == 0 {
		c.fail("no chart")
	}
	f.journalAction("pin:sunwash")
	if f.Pinned != "sunwash" {
		c.fail("no pin")
	}
	for _, i := range []int{1, 0, 2} {
		s := f.wild.Delta.Tale.Sections[i]
		c.visit(s.Source)
		c.visit(s.Site)
		if f.Marks[s.Site] == 0 {
			c.fail("intake " + s.Site)
		}
		c.visit("sun_camp")
	}
	c.visit("sun_heart")
	if !f.deltaState().ready() {
		c.fail("lost keys")
	}
	for i := 0; i < 7 && !f.deltaState().Flowing; i++ {
		if i == 1 {
			file := filepath.Join(t.TempDir(), "lock.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			loaded, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.deltaState() != f.deltaState() || loaded.Pinned != "sunwash" {
				t.Fatal("lost locks or pin")
			}
		}
		c.visit(deltaLocks[f.deltaState().hint()])
	}
	c.visit("sun_gate")
	if f.Marks[deltaDone] == 0 {
		c.visit("sun_gate")
	}
	if f.Marks[deltaDone] != 1 || f.Pinned != "" {
		c.fail("did not unseal grate")
	}
	gold := f.Gold
	c.visit("sun_gate")
	if gold != f.Gold {
		c.fail("paid twice")
	}
	c.visit("sun_hive")
	if !f.near(f.place("rowan_home")) {
		c.fail("no ferry")
	}
	c.report("sunwash")
}

func TestSunwashGates(t *testing.T) {
	f := fresh(t)
	f.warp(f.wild.Delta.Sunwash.Landing)
	var v fieldFrame
	v.Quests = []journalEntry{{ID: "remote"}}
	f.wildFrame(&v)
	if v.Delta == nil || v.Quests[0].Action != "use:sun_home" {
		t.Fatal("lost local quest")
	}
	for _, q := range v.Quests {
		if q.ID == "remote" && q.Action != "use:sun_back" {
			t.Fatal("didn't offer the local return boat")
		}
	}
	here := f.anchor()
	f.visitDelta("sun_home")
	for _, s := range f.wild.Delta.Tale.Sections {
		f.visitDelta(s.Site)
		if f.Marks[s.Site] > 0 {
			t.Fatal("bypassed intake", s.Site)
		}
	}
	f.visitDelta("sun_coast")
	if f.anchor() != here {
		t.Fatal("took the packet boat before restoring the river")
	}
	f.questItem(deltaFlow, 1)
	f.visitDelta("sun_gate")
	if f.Marks[deltaDone] > 0 {
		t.Fatal("bypassed Lockjaw")
	}
}
