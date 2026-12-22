package main

import "testing"

func TestFieldRoleUnlocks(t *testing.T) {
	f := fresh(t)
	for level := 1; level <= 6; level++ {
		f.Progress.XP = f.rules.Levels[level-1]
		v := f.frame(false)
		for index, unlock := range map[int]int{0: 1, 1: 2, 4: 3, 5: 5} {
			if v.Skills[index].Learned != (level >= unlock) {
				t.Fatalf("level %d: %+v", level, v.Skills[index])
			}
		}
		if !v.Skills[0].Basic || v.Skills[0].AOE || v.Skills[8].Learned {
			t.Fatal("solo area skill", level)
		}
	}
	f.unlock("rook")
	f.Leader = 1
	f.cast("caldera")
	if f.Cooldowns["caldera"] > 0 || f.Mana[1] != 100 {
		t.Fatal("ancestry with only two heroes")
	}
	f.unlock("mira")
	for level := 1; level <= 6; level++ {
		f.Progress.XP = f.rules.Levels[level-1]
		v := f.frame(false)
		for _, index := range []int{0, 2, 3} {
			s := v.Skills[index]
			if !s.Learned || s.Basic != (level < 4) || s.Upgraded != (level >= 4) || s.UpgradeName == "" || s.UpgradeParty != 3 || s.UpgradeLevel != 4 {
				t.Fatal("role milestone", s)
			}
		}
		if v.Skills[8].Learned != (level >= 6) {
			t.Fatal("ancestry milestone", level)
		}
		if level < 6 {
			f.cast("caldera")
			if f.Cooldowns["caldera"] != 0 {
				t.Fatal("early ancestry cast")
			}
		}
	}
}
func TestFieldSingleTargetBeforeSignature(t *testing.T) {
	for _, level := range []int{1, 3, 4} {
		f := fresh(t)
		f.unlock("kest")
		f.unlock("oren")
		f.Progress.XP = f.rules.Levels[level-1]
		for i := range 2 {
			e := &f.Foes[i]
			e.Chasing = true
			e.HP = 200
			e.MaxHP = 200
			e.point = f.anchor().add(point{1, float64(i)})
		}
		f.Target = f.Foes[0].ID
		for _, id := range []string{"slash", "spark", "mend"} {
			f.Progress.HP[0] = 10
			f.Progress.HP[1] = 11
			before := f.Foes[1].HP
			f.cast(id)
			if f.Casting.Remaining > 0 {
				f.finishCast()
			}
			if f.Cooldowns[id] <= 0 {
				t.Fatal("no cast", id)
			}
			if changed := f.Foes[1].HP < before; changed != (level >= 4) {
				t.Fatalf("%s area effect at level %d: %t", id, level, changed)
			}
			if id == "mend" && level < 4 && f.Progress.HP[1] != 11 {
				t.Fatal("Mend healed multiple allies")
			}
		}
	}
}
func TestFieldHighLevelSoloStillBasic(t *testing.T) {
	f := fresh(t)
	f.unlock("mira")
	f.unlock("rook")
	f.awardXP(2000)
	for _, h := range f.heroes {
		if !f.beginSolo(h.ID) {
			t.Fatal(h.ID)
		}
		v := f.frame(false)
		n := 0
		missing := 0
		for _, s := range v.Skills {
			if s.Owner >= len(v.Party) {
				missing++
				if !s.SoloLocked || !s.Locked || s.Reason != "Finish this solo story to rejoin your party." {
					t.Fatal("misleading solo guidance", h.ID, s.ID, s.Reason)
				}
			} else if s.SoloLocked {
				t.Fatal("active hero treated as absent", h.ID, s.ID)
			}
			if s.Learned && s.AOE {
				t.Fatal("area effect in solo", h.ID, s.ID)
			}
			if s.Basic && s.Learned {
				n++
			}
		}
		if missing == 0 {
			t.Fatal("no absent role to verify", h.ID)
		}
		if n != 1 {
			t.Fatal("expected one basic skill", h.ID, n)
		}
		f.cast(v.Skills[8].ID)
		if f.Cooldowns[v.Skills[8].ID] != 0 {
			t.Fatal("solo ancestry bypass", h.ID)
		}
		f.endSolo()
	}
}

// An origin must be playable as the very first adventure, including after
// choosing another career before recruiting the hero.
func TestFieldAlternateCareerOrigins(t *testing.T) {
	if testing.Short() {
		t.Skip("alternate career playthroughs")
	}
	for _, hero := range fresh(t).heroes {
		for _, option := range hero.Classes {
			if option.ID == hero.Trait {
				continue
			}
			t.Run(hero.ID+"_"+option.ID, func(t *testing.T) {
				f := fresh(t)
				v := pulse(f, fieldCommand{Action: "class:" + hero.ID + ":" + option.ID})
				if f.hero(hero.ID).ClassID != option.ID {
					t.Fatal("career change rejected", v.Message)
				}
				c := campaign{t: t, f: f, v: v, low: 100, relaxed: true}
				c.mission("story", hero.ID)
				if !f.unlocked(hero.ID) || f.soloID() != "" {
					t.Fatal("failed to return with hero")
				}
				t.Logf("%.1fs • minimum health %d%%", f.Elapsed, c.low)
			})
		}
	}
}
