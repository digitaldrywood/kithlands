package main

import (
	"path/filepath"
	"testing"
)

func TestHeroRecovery(t *testing.T) {
	f, e := profileParty(t)
	f.awardXP(f.rules.Levels[5])
	ready := func(id string) fieldSkill { return f.readiness(f.ability(f.tacticSkill(id))) }
	f.cast("rush")
	slash := ready("slash")
	if !slash.Recovering || slash.Remaining <= 0 || slash.Remaining != slash.Recovery || ready("rush").Recovering {
		t.Fatalf("wrong recovery after Rush: %+v", slash)
	}
	mana := f.Mana[tank]
	hp := e.HP
	f.cast("slash")
	if f.Mana[tank] != mana || e.HP != hp || f.Cooldowns["slash"] != 0 {
		t.Fatal("blocked action consumed resources")
	}
	file := filepath.Join(t.TempDir(), "casting.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	other := restored.readiness(restored.ability(restored.tacticSkill("slash")))
	if !other.Recovering || other.Remaining != slash.Remaining {
		t.Fatalf("reload changed timers: %+v", other)
	}
	f.handoff(healer)
	if !ready("slash").Recovering {
		t.Fatal("control switch reset recovery")
	}
	for _, id := range []string{"spark", "mend", "guard", "potion", "interrupt"} {
		if s := ready(id); s.Recovering || s.Remaining > 0 {
			t.Errorf("%s inherited another action's recovery", id)
		}
	}
	f.assist(.01, e)
	if f.Cooldowns["slash"] != 0 {
		t.Fatal("companion skipped recovery")
	}
	f.handoff(tank)
	f.fight(slash.Remaining + .01)
	if s := ready("slash"); s.Recovering || s.Remaining > 0 || ready("rush").Remaining <= 0 {
		t.Fatalf("recovery did not expire independently: %+v", s)
	}
}
