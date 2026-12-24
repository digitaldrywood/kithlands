package main

import (
	"strconv"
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
			if hero.Trait == "leech" {
				power, _, _ := f.bonus(0)
				f.Equipment = append(f.Equipment, fieldItem{OwnerID: hero.ID, Equipped: true, Power: 20 - (8 + f.power() + power)})
			}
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
					if target.HP != 70 {
						t.Fatal("expected a 20 damage strike", target.HP)
					}
					want := 5
					if choice == 1 {
						want = 6
						if !strings.Contains(description, "28%") {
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

func apprenticeTarget(t *testing.T, f *fieldSession) *foeState {
	t.Helper()
	target := &f.Foes[0]
	target.point = f.Members[0]
	if f.hero(f.Lineup[0]).Trait != "chain" {
		return target
	}
	for _, d := range []point{{6, 0}, {0, 6}, {-6, 0}, {0, -6}} {
		if p := f.Members[0].add(d); f.mesh.clear(f.Members[0], p) {
			target.point = p
			return target
		}
	}
	t.Fatal("could not place the Longshot target six metres away")
	return nil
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
			target := apprenticeTarget(t, f)
			target.HP, target.MaxHP = 90, 200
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
				if 90-target.HP != (140*(8+f.power()+power)+50)/100 {
					t.Fatal(target.HP)
				}
			case "ward":
				if f.Shield != rank.Seconds {
					t.Fatal(f.Shield)
				}
			case "leech":
				if f.Progress.HP[0] != 1+(25*(90-target.HP)+50)/100 {
					t.Fatal(f.Progress.HP)
				}
			case "chain", "flame":
				rate := 125
				if hero.Trait == "flame" {
					rate = 135
				}
				if 90-target.HP != (rate*(14+2*f.level()+power)+50)/100 {
					t.Fatal(target.HP, target.point, f.Members[0])
				}
			case "frost":
				if target.Bind != rank.Seconds {
					t.Fatal(target.Bind)
				}
			case "barrier":
				if f.Mana[0] != 25 || !strings.Contains(rank.Description, "5%") {
					t.Fatal(f.Mana)
				}
			case "bloom":
				if f.Attack[0] != 1.4-rank.Seconds {
					t.Fatal(f.Attack)
				}
			case "spring":
				if f.Progress.HP[0] != 1+(150*(10+f.level()+power/2+hero.Passive.Healing)+50)/100 {
					t.Fatal(f.Progress.HP)
				}
			}
		})
	}
}

func TestApprenticeScaling(t *testing.T) {
	for _, tc := range []struct {
		hero, class, action string
		percent             int
	}{
		{"alden", "cleave", "slash", 40},
		{"rook", "flame", "spark", 35},
		{"kest", "chain", "spark", 25},
		{"mira", "spring", "mend", 50},
		{"sol", "leech", "slash", 25},
	} {
		t.Run(tc.class, func(t *testing.T) {
			f := fresh(t)
			f.creating = true
			f.creationStep(fieldCommand{Action: "create:" + tc.hero + ":" + tc.class})
			target := apprenticeTarget(t, f)
			unarmed, _, _ := f.bonus(0)
			for _, level := range []int{1, len(f.rules.Levels)} {
				if level > 1 {
					f.awardXP(f.rules.Levels[level-1])
					f.Equipment = append(f.Equipment, fieldItem{OwnerID: tc.hero, Equipped: true, Power: 20})
				}
				if f.activeLevel() != level || f.signatures() {
					t.Fatal("expected a solo hero at level", level)
				}
				power, _, _ := f.bonus(0)
				if level > 1 && power <= unarmed {
					t.Fatal("gear missing")
				}
				row := roadmapEntry(t, f.abilityRoadmap(tc.hero), "apprentice")
				if row.Learned != (level > 1) || !strings.Contains(row.Detail, strconv.Itoa(tc.percent)+"%") {
					t.Fatal(row)
				}
				f.Progress.HP[0], f.Shield = 1, 1
				target.HP, target.MaxHP = 200, 500
				f.resolveCast(tc.action, target)
				base := 8 + f.power() + power
				if tc.action == "spark" {
					base = 14 + 2*level + power
				}
				got := 200 - target.HP
				if tc.class == "spring" {
					base = 10 + level + power/2 + f.hero(tc.hero).Passive.Healing
					got = f.Progress.HP[0] - 1
				}
				want := base
				if tc.class == "leech" {
					if got != base {
						t.Fatal("incorrect drain strike", got, base)
					}
					got, want = f.Progress.HP[0]-1, 0
				}
				if level > 1 {
					want += (base*tc.percent + 50) / 100
				}
				if got != want {
					t.Fatalf("level %d base %d got %d want %d", level, base, got, want)
				}
				if level > 1 && tc.action != "mend" && tc.class != "leech" {
					f.Shield = 0
					target.HP, target.MaxHP = 200, 400
					target.point = f.Members[0].toward(target.point, 5.99)
					f.resolveCast(tc.action, target)
					if 200-target.HP != base {
						t.Fatalf("ineligible strike dealt %d instead of %d", 200-target.HP, base)
					}
				}
			}
			if tc.class == "leech" {
				f.Progress.HP[0], target.HP = 1, 8
				f.resolveCast(tc.action, target)
				if target.HP != 0 || f.Progress.HP[0] != 3 {
					t.Fatalf("overkill restored %d health, want 2", f.Progress.HP[0]-1)
				}
			}
		})
	}
}

func TestLifeDrainEvents(t *testing.T) {
	for _, tc := range []struct {
		name      string
		signature bool
		overkill  int
	}{{"Dusk draw", false, 3}, {"Eclipse", true, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			if tc.signature {
				f.unlock("rook")
				f.unlock("mira")
				f.unlock("sol")
				f.swap("sol")
				f.awardXP(f.rules.Levels[f.rules.SignatureLevel-1])
			} else {
				f.creating = true
				f.creationStep(fieldCommand{Action: "create:sol:leech"})
				f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
			}
			if f.Lineup[tank] != "sol" || f.signatures() != tc.signature {
				t.Fatal(f.Lineup, f.signatures())
			}
			target := apprenticeTarget(t, f)
			target.HP, target.MaxHP = 500, 500
			check := func(want int) {
				t.Helper()
				before := f.Progress.HP[tank]
				f.events = nil
				f.resolveCast("slash", target)
				if got := f.Progress.HP[tank] - before; got != want {
					t.Fatalf("restored %d health, want %d", got, want)
				}
				found := 0
				for _, e := range f.events {
					if e.Kind != "mend" && e.DrainedFrom == "" {
						continue
					}
					if !e.Passive || e.Kind != "mend" || e.DrainedFrom != target.ID || e.Actor != "0" || e.Target != "0" || e.Amount != -want {
						t.Fatal(e)
					}
					found++
				}
				if found != min(1, want) {
					t.Fatal("unexpected drain count", f.events)
				}
			}
			maxHP := f.member(f.Progress, tank).MaxHP
			f.Progress.HP[tank] = maxHP
			check(0)
			f.Progress.HP[tank]--
			check(1)
			f.Progress.HP[tank] = 1
			target.Returning = true
			hp := target.HP
			check(0)
			if !target.Returning || target.HP != hp {
				t.Fatal("drained a returning foe")
			}
			target.Returning = false
			target.HP = 12
			check(tc.overkill)
			if target.HP != 0 || target.Chasing || target.Status != "Defeated" {
				t.Fatal("drain disturbed defeat", target.HP, target.Status)
			}
		})
	}
}

func TestEclipseFractions(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("sol")
	f.swap("sol")
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	if f.Lineup[tank] != "sol" || !f.signatures() {
		t.Fatal(f.Lineup, f.signatures())
	}
	f.Progress.HP[tank] = 1
	foe := *apprenticeTarget(t, f)
	foe.HP = 1
	maxHP := f.member(f.Progress, tank).MaxHP
	for i := 1; i <= 12; i++ {
		if i == 2 {
			balance := f.talentBalance(tank)[drainHealing]
			f.Progress.HP[tank] = maxHP
			full := foe
			f.resolveCast("slash", &full)
			if full.HP != 0 || f.talentBalance(tank)[drainHealing] != balance {
				t.Fatal("a strike at full health changed pending drain healing")
			}
			f.Progress.HP[tank] = 1
		}
		target := foe
		f.events = nil
		f.resolveCast("slash", &target)
		if target.HP != 0 || f.Progress.HP[tank] != 1+(i+1)/3 {
			t.Fatalf("strike %d, damage %d, total drain %d", i, 1-target.HP, f.Progress.HP[tank]-1)
		}
		for _, event := range f.events {
			if event.DrainedFrom != "" && (i%3 != 2 || event.Amount != -1) {
				t.Fatalf("strike %d, unexpected healing %+v", i, event)
			}
		}
	}
}
