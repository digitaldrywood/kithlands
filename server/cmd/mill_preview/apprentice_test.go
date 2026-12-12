package main

import "testing"

func TestApprentice(t *testing.T) {
	for _, hero := range fresh(t).heroes {
		t.Run(hero.Trait, func(t *testing.T) {
			f := fresh(t)
			f.creating = true
			v := f.creationStep(fieldCommand{Action: "create:" + hero.ID + ":" + hero.Trait})
			if v.Creating || v.Level != 1 {
				t.Fatal(v.Message)
			}
			rank := f.rules.Apprentice[hero.Trait]
			for _, s := range v.Skills {
				if s.Learned && s.Name == rank.Name {
					t.Fatal("early unlock")
				}
			}
			f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
			action := ""
			for _, s := range f.frame(false).Skills {
				if s.Basic && s.Learned && s.Name == rank.Name && !s.AOE && s.Description == rank.Description {
					action = s.ID
				}
			}
			if action == "" {
				t.Fatal("missing upgrade", hero.Trait, rank)
			}
			target := &f.Foes[0]
			target.HP, target.MaxHP = 90, 200
			target.point = f.Members[0]
			if hero.Trait == "chain" {
				for _, d := range []point{{6, 0}, {0, 6}, {-6, 0}, {0, -6}} {
					if p := f.Members[0].add(d); f.mesh.clear(f.Members[0], p) {
						target.point = p
						break
					}
				}
			}
			if hero.Trait == "cleave" {
				f.Shield = 1
			}
			f.Progress.HP[0] = 1
			f.Mana[0] = 20
			f.Attack[0] = 1.4
			power, _, _ := f.bonus(0)
			f.resolveCast(action, target)
			switch hero.Trait {
			case "cleave":
				if 90-target.HP != 8+f.power()+power+rank.Amount {
					t.Fatal(target.HP)
				}
			case "ward":
				if f.Shield != rank.Seconds {
					t.Fatal(f.Shield)
				}
			case "leech":
				if f.Progress.HP[0] != 1+rank.Amount {
					t.Fatal(f.Progress.HP)
				}
			case "chain", "flame":
				if 90-target.HP != 14+2*f.level()+power+rank.Amount {
					t.Fatal(target.HP, target.point, f.Members[0])
				}
			case "frost":
				if target.Bind != rank.Seconds {
					t.Fatal(target.Bind)
				}
			case "barrier":
				if f.Mana[0] != 20+float64(rank.Amount) {
					t.Fatal(f.Mana)
				}
			case "bloom":
				if f.Attack[0] != 1.4-rank.Seconds {
					t.Fatal(f.Attack)
				}
			case "spring":
				if f.Progress.HP[0] != 1+10+f.level()+rank.Amount+power/2+hero.Passive.Healing {
					t.Fatal(f.Progress.HP)
				}
			}
		})
	}
}
