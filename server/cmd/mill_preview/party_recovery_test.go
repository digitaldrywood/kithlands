package main

import (
	"path/filepath"
	"testing"
)

func TestRecallHandoffResume(t *testing.T) {
	for _, companion := range []string{"mira", "rook"} {
		t.Run(companion, func(t *testing.T) {
			f := fresh(t)
			f.addCompanion(companion)
			f, _ = startProfileFight(t, f)
			caster, captain := 1, 0
			pulse(f, fieldCommand{Leader: &caster, Action: "retreat"})
			pulse(f, fieldCommand{Leader: &captain})
			cast := f.Support[1]
			if cast.ID != "retreat" || !cast.Manual || cast.Owner != companion || cast.Remaining <= 0 {
				t.Fatal("recall did not transfer", f.Progress.Message, cast)
			}
			for _, invalid := range []supportCast{
				{Owner: companion, ID: "retreat", fieldCast: cast.fieldCast},
				{Owner: f.Lineup[0], ID: "retreat", Manual: true, fieldCast: cast.fieldCast},
				{Owner: companion, ID: "slash", Manual: true, fieldCast: cast.fieldCast},
			} {
				bad := f.expedition
				bad.Support[1] = invalid
				if err := f.checkExpedition(&bad); err == nil || err.Error() != "invalid companion cast" {
					t.Fatal("expected invalid companion cast", invalid, err)
				}
			}
			path := filepath.Join(t.TempDir(), "duo.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if resumed.Support != f.Support || resumed.Leader != f.Leader || resumed.Cooldowns["retreat"] != f.Cooldowns["retreat"] {
				t.Fatal("recall changed on reload")
			}
			for range 16 {
				pulse(resumed, fieldCommand{})
			}
			if resumed.Support[1].Remaining > 0 || resumed.anchor() != resumed.rules.Spawn || resumed.inBattle() {
				t.Fatal("recall did not return the party to camp")
			}
		})
	}
}

func TestRosterDuringPaidCast(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("oren")
	f.awardXP(300)
	f.Progress.HP[0] = 1
	caster, captain := healer, tank
	pulse(f, fieldCommand{Leader: &caster, Action: "mend"})
	pulse(f, fieldCommand{Leader: &captain})
	paid := f.Support[healer]
	if paid.ID != "mend" || paid.Remaining <= 0 {
		t.Fatal("mend did not transfer", f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "swap:oren"})
	if f.Lineup[healer] != paid.Owner || f.canSwap() {
		t.Fatal("caster was replaced during a paid heal")
	}
	for range 14 {
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[0] <= 1 || !f.canSwap() {
		t.Fatal("heal did not finish at camp")
	}
	pulse(f, fieldCommand{Action: "swap:oren"})
	if f.Lineup[healer] != "oren" {
		t.Fatal("swap stayed locked after the paid heal")
	}
}

func TestDefeatClearsPendingActions(t *testing.T) {
	f, first := profileParty(t)
	// The first foe remains engaged until the second foe downs the last
	// survivor. No pre-wipe ally cast or hostile target should reach camp.
	second := &f.Foes[1]
	second.point, second.Chasing, second.Returning = first.point, true, false
	f.Progress.HP = [3]int{0, 0, 1}
	f.Leader = 2
	f.Support[2] = supportCast{Owner: f.Lineup[2], ID: "mend", fieldCast: fieldCast{Cast: "Mend", Remaining: .7, Duration: 1}}
	f.posts = map[string]point{f.Lineup[1]: first.point}
	f.Attack[2] = 1
	f.markCast(second, "Last ring", .1, 2, f.anchor())
	f.fight(.1)
	if f.anchor() != f.rules.Spawn || f.inBattle() {
		t.Fatal("not at camp", second)
	}
	if f.Target != "" || f.Support != ([3]supportCast{}) || len(f.posts) != 0 || f.Attack != ([3]float64{}) {
		t.Fatal("combat state at camp", f.Target, f.Support, f.posts, f.Attack)
	}
	file := filepath.Join(t.TempDir(), "camp.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	r, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if r.Target != "" || r.Leader != f.Leader || r.Lineup != f.Lineup || r.Support != f.Support || r.Progress.HP != f.Progress.HP {
		t.Fatal("changed on reload")
	}
}
