package main

import "testing"

func TestHomelandCombatPressure(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, trial := range []struct {
		hero, path string
		xp         int
		step       int
		size       int
		double     bool
	}{
		{"alden", "cleave", 101, 3, 1, false},
		{"alden", "cleave", 101, 3, 1, true},
		{"alden", "cleave", 101, 3, 3, false},
		{"alden", "cleave", 101, sentinel, 1, false},
		{"sol", "flame", 36, sentinel, 1, false},
	} {
		var passiveHP, passiveTicks int
		for _, active := range []bool{false, true} {
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{Action: "create:" + trial.hero + ":" + trial.path})
			f.Chapters[trial.hero] = trial.step
			if trial.size == 3 {
				f.endSolo()
				f.unlock("rook")
				f.unlock("mira")
			}
			f.Progress.XP = trial.xp
			f.rest(&f.Progress)
			id := f.story(trial.hero).stepID(trial.step)
			idx, e := f.liveFoe(id)
			if e == nil || f.Progress.Size != trial.size || f.activeLevel() != f.level() {
				t.Fatal("bad pressure fixture", id)
			}
			if trial.double {
				enemy, patrol := *e, f.world.Patrols[idx]
				enemy.ID += "_extra"
				patrol.ID = enemy.ID
				f.Foes = append(f.Foes, enemy)
				f.world.Patrols = append(f.world.Patrols, patrol)
				e = &f.Foes[idx]
			}
			f.warp(e.add(point{-1.5, 0}))
			f.Target = e.ID
			startHP := f.Progress.HP[0]
			low := startHP
			v := pulse(f, fieldCommand{})
			ticks := 1
			for ; ticks < 400 && v.Combat; ticks++ {
				c := fieldCommand{}
				if active && ticks%4 == 1 && f.Casting.Remaining <= 0 {
					c.Action = founderBasic(v)
					for _, s := range v.Skills {
						if s.Counter && !s.Locked && s.Remaining == 0 {
							c.Action = s.ID
							break
						}
					}
				}
				v = pulse(f, c)
				low = min(low, f.Progress.HP[0])
				if trial.size == 1 && f.Home == nil {
					low = 0
					break
				}
			}
			t.Logf("%s step=%d size=%d double=%t active=%t elapsed=%.1fs low HP=%d wins=%d left=%d", trial.hero, trial.step, trial.size, trial.double, active, .1*float64(ticks), low, f.Progress.Wins, e.HP)
			if !active {
				passiveHP, passiveTicks = low, ticks
				if trial.step == sentinel && 2*low > startHP {
					t.Errorf("%s can ignore the guardian and retain %d/%d HP", trial.hero, low, startHP)
				}
				if trial.double && 3*low > startHP {
					t.Errorf("double pull left %d/%d HP without using skills", low, startHP)
				}
			} else if low <= passiveHP || (passiveHP > 0 && ticks >= passiveTicks) || f.Progress.Wins == 0 || v.Combat || trial.double && f.Progress.Wins != 2 {
				t.Error("active skills should clear faster with less damage")
			}
		}
	}
}

func TestHomelandAttrition(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, together := range []bool{false, true} {
		f, err := g.newField(fieldShared, "")
		if err != nil {
			t.Fatal(err)
		}
		pulse(f, fieldCommand{Action: "create:alden:cleave"})
		f.Chapters["alden"] = 3
		f.Progress.XP = 101
		f.rest(&f.Progress)
		id := f.story("alden").stepID(3)
		idx, e := f.liveFoe(id)
		enemy, patrol := *e, f.world.Patrols[idx]
		f.warp(e.add(point{-1.5, 0}))
		for pull := range 3 {
			if together && pull > 0 {
				break
			}
			for n := range 3 {
				if !together && n > 0 {
					break
				}
				if n == 0 && pull == 0 {
					continue
				}
				clone, p := enemy, patrol
				clone.ID += string(rune('a' + pull + n))
				p.ID = clone.ID
				f.Foes = append(f.Foes, clone)
				f.world.Patrols = append(f.world.Patrols, p)
			}
			f.Target = f.Foes[len(f.Foes)-1].ID
			if pull == 0 {
				f.Target = id
			}
			v := pulse(f, fieldCommand{})
			for tick := 0; tick < 400 && v.Combat && f.Home != nil; tick++ {
				c := fieldCommand{}
				if together && tick%4 == 0 && f.Casting.Remaining <= 0 {
					c.Action = founderBasic(v)
					for _, s := range v.Skills {
						if s.Counter && !s.Locked && s.Remaining == 0 {
							c.Action = s.ID
							break
						}
					}
				}
				v = pulse(f, c)
			}
			t.Logf("together=%t pull=%d HP=%d wins=%d defeated=%t", together, pull+1, f.Progress.HP[0], f.Progress.Wins, f.Home == nil || f.departed())
			if f.Home == nil || f.departed() {
				if !together && pull < 2 {
					t.Fatal("single pulls should allow two fights")
				}
				break
			}
			if together && (f.Progress.Wins != 3 || f.Progress.HP[0] > 12) {
				t.Fatal("triple pull should leave very little health")
			}
			if !together && pull == 2 {
				t.Fatal("three passive fights should require recovery")
			}
			if !together && f.Progress.Wins != pull+1 {
				t.Fatal("expected one kill per pull")
			}
			for range 20 {
				pulse(f, fieldCommand{})
			}
		}
	}
}
