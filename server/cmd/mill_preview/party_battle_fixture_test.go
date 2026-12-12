package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Only fixture creation is synthetic. A regular field save supplies a late
// encounter with Scrip and his scribe already engaged. Offset the first swing
// so the browser can render the initial selection before the first hit.
func TestPartyBattleFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_BATTLE_FIXTURE")
	f := lockCampaign(t).f
	f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
	f.rest(&f.Progress)
	f.wakeLock("captain")
	f.wakeLock("scribe")
	boss, bat := f.foe("lock_captain"), f.foe("lock_scribe")
	f.warp(boss.point.add(point{1.5, 1.5}))
	boss.HP = 124
	boss.Chasing, bat.Chasing = true, true
	boss.Threat[tank], bat.Threat[tank] = 400, 400
	boss.Phase = 3
	boss.Timer, bat.Timer = 8.0, 2.4
	f.Target = bat.ID
	f.Attack = [3]float64{4, 4, 1}
	for i := range f.Progress.Size {
		pair := f.profilePair(i)
		normal, elite := pair.Normal, pair.Boss
		normal.Target, elite.Target = "focus", "wounded"
		for _, p := range []*tacticProfile{&normal, &elite} {
			p.Damage = i != healer
			p.Evade = true
			if i == tank {
				p.Moves = []string{"interrupt", "guard"}
			}
			if i == striker {
				p.Moves = []string{}
			}
		}
		setProfile(t, f, i, "normal", normal)
		setProfile(t, f, i, "boss", elite)
	}
	dir := t.TempDir()
	if path != "" {
		dir = filepath.Dir(path)
	}
	work, err := os.MkdirTemp(dir, ".battle-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	candidate := filepath.Join(work, "battle.json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	initial := pulse(g, fieldCommand{Init: true})
	if initial.Creating || !initial.Combat || initial.Party[striker].Priority != "wounded" || initial.Target != "lock_scribe" {
		t.Fatal("invalid combat", initial.Creating, initial.Combat, initial.Target, initial.Party[striker].Priority, g.foe("lock_scribe"), g.foe("lock_captain"), g.anchor())
	}
	handoffs := map[int]int{10: healer, 25: tank, 49: striker, 70: tank}
	stage := 0
	for j := 0; j < 350; j++ {
		cmd := fieldCommand{}
		if who, ok := handoffs[j]; ok {
			cmd.Leader = &who
		}
		v := pulse(g, cmd)
		for _, e := range v.Events {
			if e.Actor != "1" || e.Kind != "spark" {
				continue
			}
			t.Log(j, v.Leader, v.Party[striker].Tactic.Active, e.Target, e.Amount)
			switch {
			case stage == 0 && e.Target == "lock_captain" && v.Leader == tank:
				stage++
			case stage == 1 && e.Target == "lock_scribe" && v.Leader == striker:
				stage++
			case stage == 2 && e.Target == "lock_captain" && v.Leader == tank:
				stage++
			case stage == 3 && e.Target == "lock_scribe" && v.Party[striker].Tactic.Active == "normal":
				stage++
			}
		}
		if stage == 4 {
			break
		}
	}
	if stage != 4 {
		t.Fatal("combat rehearsal", stage, g.Progress.Message, g.Progress.HP, g.Target, g.foe("lock_scribe"), g.foe("lock_captain"))
	}
	if path != "" {
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNinthLockDefenders(t *testing.T) {
	f := lockCampaign(t).f
	f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
	site := f.place(steward)
	f.warp(site.point)
	for _, id := range []string{"captain", "scribe", "hound"} {
		f.wakeLock(id)
	}
	check := func(want string) {
		t.Helper()
		var frame fieldFrame
		f.lockFrame(&frame)
		if len(frame.Quests) != 1 || frame.Quests[0].Objective != want {
			t.Fatal("wrong counterweight order", frame.Quests)
		}
	}
	check("Defeat the Iron Steward")
	f.foe("lock_captain").HP = 0
	for _, id := range []string{"lock_scribe", "lock_hound"} {
		e := f.foe(id)
		check("Defeat " + e.Name)
		f.visitLock(site)
		if f.Lock.Phase != "steward" || f.Progress.Message != "Defeat "+e.Name+" before releasing the counterweight." {
			t.Fatal("escort bypass", f.Progress.Message)
		}
		e.HP = 0
	}
	check("Release the counterweight")
}
