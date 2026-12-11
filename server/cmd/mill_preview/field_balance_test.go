package main

import "testing"

func belfryTrial(t *testing.T, level int) (*fieldSession, *foeState) {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 7
	f.Progress.Battles = 7
	f.Progress.XP = f.rules.Levels[level-1]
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

// Deliberately isolate the boss here. The full campaign test covers walking
// into this room through actual story, vault and navigation commands.
func TestFieldBelfryTeams(t *testing.T) {
	if testing.Short() {
		t.Skip("party matrix")
	}
	heroes := fresh(t).heroes
	var roles [3][]string
	for i, h := range heroes {
		for j, role := range heroes[:3] {
			if h.Role == role.Role {
				roles[j] = append(roles[j], heroes[i].ID)
			}
		}
	}
	for _, relaxed := range []bool{false, true} {
		won, downs, tries := 0, 0, 0
		low := 100
		elapsed := 0.0
		for _, a := range roles[0] {
			for _, b := range roles[1] {
				for _, d := range roles[2] {
					f, e := belfryTrial(t, 6)
					f.warp(f.rules.Spawn)
					for _, id := range []string{a, b, d} {
						f.unlock(id)
						f.swap(id)
					}
					f.warp(e.add(point{-1.4, 0}))
					c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100, relaxed: relaxed}
					for f.Elapsed < 100 && c.v.Combat {
						c.fight()
					}
					tries++
					downs += c.downs
					low = min(low, c.low)
					if e.HP == 0 {
						won++
						elapsed += f.Elapsed
					} else {
						t.Logf("relaxed=%t wipe: %v after %.1fs", relaxed, f.Lineup, f.Elapsed)
					}
				}
			}
		}
		t.Logf("relaxed=%t wins=%d/%d downs=%d min HP %d%% mean winning time %.1fs", relaxed, won, tries, downs, low, elapsed/float64(max(1, won)))
		if !relaxed && won < tries {
			t.Error("an attentive party should succeed")
		}
	}
}

func TestFieldVaultPacks(t *testing.T) {
	f := fresh(t)
	count := 0
	for i, p := range f.world.Patrols {
		if p.Group == "" || p.Group != p.ID {
			continue
		}
		count++
		f.warp(p.add(point{2.8, 0}))
		pulse(f, fieldCommand{})
		if !f.Foes[i].Chasing || !f.Foes[i+1].Chasing {
			t.Fatalf("%s pack failed to engage", p.ID)
		}
		for _, member := range f.world.Patrols[i : i+2] {
			if !f.mesh.clear(member.point, point{member.ToX, member.ToZ}) {
				t.Fatal("blocked patrol", member.ID)
			}
		}
		f.recall()
	}
	if count != 2 {
		t.Fatal("expected two vault packs", count)
	}
}
