package main

import "testing"

func TestPilotRecoveryComparison(t *testing.T) {
	fixture := fresh(t)
	fixture.Progress.Size = 1
	fixture.Progress.XP = fixture.rules.Levels[2]
	fixture.Trades["First Aid"] = 1
	fixture.Progress.HP[0] = fixture.member(fixture.Progress, 0).MaxHP * 45 / 100
	fixture.Mana[0] = fieldMaxMana / 5
	for _, id := range []string{"ration", "bandage", "water"} {
		fixture.give(id, 1)
	}
	var idleHP, idleMana float64
	for _, id := range []string{"wait", "ration", "bandage", "water"} {
		f := reloadOrders(t, fixture)
		first := pulse(f, fieldCommand{Init: true})
		if first.Level != 3 || len(first.Party) != 1 || f.Progress.HP[0] != fixture.Progress.HP[0] || f.Mana[0] != fixture.Mana[0] {
			t.Fatal("inconsistent solo recovery fixture", id, first.Level, f.Progress.HP[0], f.Mana[0])
		}
		before := f.count(id)
		var hpAt, manaAt float64
		for i := 1; i <= 600; i++ {
			var cmd fieldCommand
			if i == 1 && id != "wait" {
				cmd.Action = "consume:" + id
			}
			v := pulse(f, cmd)
			if v.Combat || v.Afterlife != nil || i == 1 && id != "wait" && f.supply.id != id {
				t.Fatal(id, "invalid isolation or failed supply", v.Message)
			}
			seconds := float64(i) * fieldPulse.Seconds()
			if hpAt == 0 && f.Progress.HP[0]*5 >= first.Party[0].MaxHP*4 {
				hpAt = seconds
			}
			if manaAt == 0 && f.Mana[0] >= fieldMaxMana*0.8 {
				manaAt = seconds
			}
			if hpAt > 0 && manaAt > 0 && f.supply.id == "" {
				break
			}
		}
		if hpAt == 0 || manaAt == 0 || f.supply.id != "" || id != "wait" && before-f.count(id) != 1 {
			t.Fatal(id, "incomplete recovery", hpAt, manaAt)
		}
		t.Logf("Staged solo Lv %d %s, initial HP %d/%d mana %.1f, time to 80%% HP %.1fs mana %.1fs, consumed %d", first.Level, id, fixture.Progress.HP[0], first.Party[0].MaxHP, fixture.Mana[0], hpAt, manaAt, before-f.count(id))
		switch id {
		case "wait":
			idleHP, idleMana = hpAt, manaAt
		case "water":
			if manaAt >= idleMana {
				t.Fatal("drinking failed to improve mana recovery")
			}
		default:
			if hpAt >= idleHP {
				t.Fatal(id, "failed to improve health recovery")
			}
		}
	}
}
