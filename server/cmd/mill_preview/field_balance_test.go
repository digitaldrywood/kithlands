package main

import "testing"

func belfryTrial(t *testing.T, level int) (*fieldSession, *foeState) {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 7
	f.Progress.Battles = 7
	f.Progress.XP = (level - 1) * 24
	f.Seed = 100
	f.rollGear("stonecut", 1)
	f.Equipment[0].Equipped = true
	f.Progress.Weave = 2
	f.rest(&f.Progress)
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.rules.Foes[e.Kind].Boss {
			f.warp(e.add(point{-1.4, 0}))
			return f, e
		}
	}
	t.Fatal("No boss")
	return nil, nil
}

func TestFieldTelegraphDodge(t *testing.T) {
	for _, dodge := range []bool{true, false} {
		f, e := belfryTrial(t, 8)
		e.Hits = 1
		e.Chasing = true
		pulse(f, fieldCommand{})
		if e.Radius <= 0 || e.Remaining <= 0 {
			t.Fatal("missing telegraph")
		}
		before := f.Progress.HP
		center := point{e.AOEX, e.AOEZ}
		for e.Remaining > 0 {
			if (point{e.AOEX, e.AOEZ}) != center {
				t.Fatal("telegraph moved")
			}
			cmd := fieldCommand{}
			if dodge && f.anchor().dist(center) < 5 {
				cmd.DX = -1
			}
			pulse(f, cmd)
		}
		if dodge != (before == f.Progress.HP) {
			t.Fatalf("dodge=%t, before=%v, after=%v", dodge, before, f.Progress.HP)
		}
	}
}

func TestFieldBelfryBalance(t *testing.T) {
	for _, level := range []int{6, 8, 10} {
		for _, active := range []bool{false, true} {
			f, e := belfryTrial(t, level)
			phase := 0
			elapsed := 0
			for ; elapsed < 1200 && e.HP > 0 && !e.Returning && f.anchor() != f.rules.Spawn; elapsed++ {
				skill := ""
				if active && elapsed%8 == 0 && e.Chasing && f.Casting.Remaining <= 0 {
					switch {
					case e.Remaining > .1 && f.Cooldowns["interrupt"] == 0 && f.Mana[tank] >= 8:
						skill = "interrupt"
					case e.Remaining > .1 && f.Cooldowns["guard"] == 0 && f.Mana[tank] >= 12:
						skill = "guard"
					case f.Progress.HP[tank] < 40 && f.Cooldowns["mend"] == 0 && f.Mana[healer] >= 23:
						skill = "mend"
					case f.Cooldowns["slash"] == 0 && f.Mana[tank] > 20:
						skill = "slash"
					case e.Remaining <= 0 && f.Cooldowns["spark"] == 0 && f.Mana[striker] >= 18:
						skill = "spark"
					}
				}
				pulse(f, fieldCommand{Action: skill})
				phase = max(phase, e.Phase)
			}
			t.Logf("Lv%d active=%t %.1fs phase=%d boss=%d party=%v", level, active, float64(elapsed)*.1, phase, e.HP, f.Progress.HP)
			if active && level >= 8 && (phase < 3 || e.HP > 0) {
				t.Error("active level 8+ party should defeat the boss")
			}
			if !active && level <= 8 && e.HP == 0 {
				t.Error("idle low-level party should struggle")
			}
		}
	}
}
