package main

import "testing"

func partyMeal(t *testing.T, id string) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	f.awardXP(5020)
	f.rest(&f.Progress)
	f.Progress.HP[tank] = 1
	f.Mana[healer] = fieldMaxMana
	f.Attack[healer] = 0
	f.Trades["First Aid"] = 1
	f.give(id, 1)
	if id == "water" {
		f.Mana[tank] = 0
	}
	f.step(fieldCommand{Action: "consume:" + id}, f.last)
	if f.supply.id != id {
		t.Fatal("missing supply", id, f.Progress.Message)
	}
	return f
}

func TestPartyMealRecovery(t *testing.T) {
	for _, id := range []string{"ration", "brook_skewer", "bandage"} {
		t.Run(id, func(t *testing.T) {
			f := partyMeal(t, id)
			seconds := f.rules.Supplies[id].Seconds
			for range seconds * 10 {
				pulse(f, fieldCommand{})
			}
			hp := f.Progress.HP[tank]
			want := 1 + (f.member(f.Progress, tank).MaxHP*f.rules.Supplies[id].Percent+50)/100
			if hp != want || f.Attack[healer] > 0 || f.Mana[healer] != fieldMaxMana || f.supply.Cast != "" {
				t.Fatalf("after %s: HP %d want %d, mana %.1f attack %.2f", id, hp, want, f.Mana[healer], f.Attack[healer])
			}
			t.Logf("After %s: HP 1 → %d. Healer mana %.1f", id, hp, f.Mana[healer])
			pulse(f, fieldCommand{})
			if f.Mana[healer] >= fieldMaxMana || f.Progress.HP[tank] <= hp {
				t.Fatal("healing did not resume")
			}
		})
	}
}

func TestPartyMealTriage(t *testing.T) {
	f := partyMeal(t, "ration")
	f.Progress.HP[striker] -= 9
	hp := f.Progress.HP[striker]
	pulse(f, fieldCommand{})
	if f.Progress.HP[striker] <= hp || f.Progress.HP[tank] != 1 || f.Mana[healer] >= fieldMaxMana || f.supply.Cast == "" {
		t.Fatal("missed other patient", f.Progress.HP, f.Mana)
	}
	f = partyMeal(t, "water")
	pulse(f, fieldCommand{})
	if f.Progress.HP[tank] <= 1 || f.Mana[healer] >= fieldMaxMana {
		t.Fatal("water blocked health recovery")
	}
}

func TestPartyMealInterrupted(t *testing.T) {
	f := partyMeal(t, "ration")
	pulse(f, fieldCommand{})
	f = reloadOrders(t, f)
	f.step(fieldCommand{Init: true}, f.last)
	pulse(f, fieldCommand{})
	if f.supply.id != "ration" || f.Mana[healer] != fieldMaxMana {
		t.Fatal("lost recovery on reload", f.supply, f.Mana)
	}
	pulse(f, fieldCommand{DX: 1})
	if f.supply.Cast != "" || f.Progress.HP[tank] <= 1 || f.Mana[healer] >= fieldMaxMana {
		t.Fatal("moving did not resume recovery")
	}
	f = partyMeal(t, "ration")
	f.step(fieldCommand{Action: "mend:" + f.Lineup[tank]}, f.last)
	for range 40 {
		if !f.channeling(healer) {
			break
		}
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[tank] <= 1 || f.Mana[healer] >= fieldMaxMana || f.Cooldowns["mend"] <= 0 {
		t.Fatal("explicit mend blocked", f.Progress.Message)
	}
	f = partyMeal(t, "bandage")
	f.supply.patient = true
	if f.automaticPatient(healer, nil, 100) != tank {
		t.Fatal("dressing an NPC blocked a party heal")
	}
	f.supply.patient = false
	f.Foes[0].Chasing = true
	if f.automaticPatient(healer, nil, 100) != tank {
		t.Fatal("bandage blocked emergency heal")
	}
}
