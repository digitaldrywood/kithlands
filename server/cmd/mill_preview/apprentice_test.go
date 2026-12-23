package main

import (
	"strings"
	"testing"
)

func TestApprenticeLessons(t *testing.T) {
	for _, hero := range fresh(t).heroes {
		if hero.Trait != "leech" && hero.Trait != "frost" {
			continue
		}
		t.Run(hero.Trait, func(t *testing.T) {
			f := fresh(t)
			f.creating = true
			f.creationStep(fieldCommand{Action: "create:" + hero.ID + ":" + hero.Trait})
			f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
			base := f.rules.Apprentice[hero.Trait]
			for choice := uint8(0); choice <= 2; choice++ {
				track := f.Masteries[hero.ID]
				track.Lessons[f.rules.Mastery.Trees.Classes[hero.Trait].Slot] = choice
				f.Masteries[hero.ID] = track
				var action, description string
				for _, skill := range f.frame(false).Skills {
					if skill.Basic && skill.Learned && skill.Name == base.Name {
						action, description = skill.ID, skill.Description
					}
				}
				target := &f.Foes[0]
				target.point, target.HP, target.MaxHP, target.Bind = f.Members[0], 90, 200, 0
				f.Progress.HP[0] = 1
				f.resolveCast(action, target)
				if choice != 1 && description != base.Description {
					t.Fatal("unexpected lesson", description)
				}
				if hero.Trait == "frost" {
					want := base.Seconds
					if choice == 1 {
						want += 0.4
						if !strings.Contains(description, "2 s") {
							t.Fatal(description)
						}
					}
					if target.Bind != want || target.Stun != 0 {
						t.Fatal(choice, target.Bind, target.Stun)
					}
				} else {
					want := base.Amount
					if choice == 1 {
						if !strings.Contains(description, "12%") || !strings.Contains(description, "4 health") {
							t.Fatal(description)
						}
					}
					if f.Progress.HP[0] != 1+want {
						t.Fatal(choice, f.Progress.HP[0])
					}
				}
			}
		})
	}
}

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
