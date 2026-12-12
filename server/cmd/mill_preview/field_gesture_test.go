package main

import "testing"

func TestPassiveRecoveryKeepsHealingFeedback(t *testing.T) {
	f := fresh(t)
	f.Progress.HP[0] = 1
	f.Recovery = 4
	f.events = nil
	f.fight(.05)
	if len(f.events) != 1 {
		t.Fatal(f.events)
	}
	e := f.events[0]
	if !e.Passive || e.Kind != "mend" || e.Amount >= 0 || f.Progress.HP[0] != 1-e.Amount {
		t.Fatalf("passive recovery %+v, HP %d", e, f.Progress.HP[0])
	}
	f.heal(0, 0, 2)
	if len(f.events) != 2 || f.events[1].Passive || f.events[1].Kind != "mend" {
		t.Fatal("an explicit cast at the same strength must still animate", f.events)
	}
}

func TestDuskSlashHasOneGesture(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("sol")
	f.swap("sol")
	f.awardXP(350)
	f.Progress.HP[tank] = 1
	f.events = nil
	e := &f.Foes[0]
	e.HP, e.MaxHP = 900, 900
	f.castSlash(e)
	if len(f.events) != 2 || f.events[0].Kind != "slash" || f.events[0].Passive ||
		f.events[1].Kind != "mend" || !f.events[1].Passive || f.Progress.HP[tank] <= 1 {
		t.Fatal(f.Lineup, f.events, f.Progress.HP)
	}
}
