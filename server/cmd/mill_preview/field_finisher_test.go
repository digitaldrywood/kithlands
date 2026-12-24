package main

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestTalentFinishers(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			book := f.rules.Mastery.Trees
			f.awardXP(book.Steps[len(book.Steps)-1])
			slot := book.Classes[hero.Trait].Slot
			member := f.roleOrder(hero.Role)
			if f.Lineup[member] != hero.ID || !f.signatures() {
				t.Fatal("invalid team")
			}
			f.warp(point{})
			f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
			f.Foes = f.Foes[:1]
			foe := &f.Foes[0]
			foe.point = point{X: 1}
			foe.HP, foe.MaxHP, foe.Chasing, foe.Returning = 9000, 9000, true, false
			skill := [3]string{"slash", "spark", "mend"}[member]
			base := f.Masteries[hero.ID]
			for tree := range 3 {
				track := base
				for local, count := range []int{5, 3, 2, 5, 3, 5, 2, 5, 3, 0, 1, 1} {
					for range count {
						track.advanceTalent(slot, talentIndex(tree, local))
					}
				}
				if !book.validBuild(&track, slot) {
					t.Fatal("invalid path", tree)
				}
				f.Masteries[hero.ID] = track
				node := talentIndex(tree, finisherLocal)
				name := book.Classes[hero.ClassID].tree[node].Name
				choice := f.talentFrame(hero.ID).Choices[node]
				if !choice.Learned || !strings.Contains(choice.Detail, book.Finishers[hero.ClassID][tree].Detail) {
					t.Fatal("missing final skill", choice.Detail)
				}
				for i := range f.Progress.Size {
					f.Progress.HP[i] = f.member(f.Progress, i).MaxHP / 2
					f.Attack[i] = 1
					f.Mana[i] = 50
				}
				f.Cooldowns["interrupt"], f.Cooldowns["guard"] = 3, 3
				f.events = nil
				f.triggerFinisher(skill, nil, foe, nil)
				if len(f.events) > 0 {
					t.Fatal("triggered on miss")
				}
				f.resolveCast(skill, foe)
				if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool {
					return ev.Kind == "technique" && ev.Label == name && ev.Finisher == book.Finishers[hero.ClassID][tree].Effect && ev.Actor == ev.Target
				}) {
					t.Fatal("no activation", name, f.events)
				}
				f.Masteries[hero.ID] = base
				impacts := f.events
				f.events = nil
				f.triggerFinisher(skill, impacts, foe, nil)
				if len(f.events) > 0 {
					t.Fatal("triggered without final rank")
				}
			}
		})
	}
}

func TestTalentFinisherRates(t *testing.T) {
	f := marchingTrio(t)
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	book := f.rules.Mastery.Trees.Finishers
	recovery, shelter, echo := book["cleave"][0], book["ward"][2], book["flame"][1]
	if !strings.Contains(recovery.Detail, "5%") || !strings.Contains(shelter.Detail, "5%") || !strings.Contains(echo.Detail, "12%") {
		t.Fatal("keystone tooltips", recovery, shelter, echo)
	}
	foe := &f.Foes[0]
	foe.point = point{X: 1}
	foe.HP, foe.MaxHP, foe.Chasing, foe.Returning = 9999, 9999, true, false
	for _, xp := range []int{510, 3000} {
		f.awardXP(xp)
		f.rest(&f.Progress)
		for i, bonus := range []finisher{recovery, shelter} {
			capacity := f.member(f.Progress, i).MaxHP
			total := 0
			for range 20 {
				f.Progress.HP[i] = 1
				bonus.apply(f, tank, foe, nil)
				total += f.Progress.HP[i] - 1
			}
			if total != capacity {
				t.Fatalf("%s restored %d over twenty casts, expected %d", bonus.Effect, total, capacity)
			}
		}
		before := partyFractions(f)
		if echo.apply(f, striker, foe, &tacticProfile{}) || before != partyFractions(f) {
			t.Fatal("denied echo changed the next hit")
		}
		f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: 30}
		power, _, _ := f.bonus(striker)
		base := f.sparkPower(striker, f.heroLevel(f.Lineup[striker])) + power
		hp := foe.HP
		for range 25 {
			echo.apply(f, striker, foe, nil)
		}
		expected := 0
		for n := 1; n <= 25; n++ {
			strike := math.Round(float64(n*base)*.12) - math.Round(float64((n-1)*base)*.12)
			expected += f.damageAfterWeakness(int(strike))
		}
		if hp-foe.HP != expected {
			t.Fatal("echo scaled damage twice", hp-foe.HP, expected)
		}
		f.Afterlife = nil
	}
}

func TestTalentFinisherMana(t *testing.T) {
	f := marchingTrio(t)
	skills := f.rules.Mastery.Trees.Finishers["spring"]
	chorus, well := skills[0], skills[1]
	if !strings.Contains(chorus.Detail, "4% of max mana") || !strings.Contains(well.Detail, "3% of max mana") {
		t.Fatal("mana keystone tooltips", chorus, well)
	}
	f.Mana = [3]float64{fieldMaxMana - 1, 10, 0}
	if !chorus.apply(f, healer, nil, nil) || f.Mana != [3]float64{fieldMaxMana - 1, 10 + .04*fieldMaxMana, 0} {
		t.Fatal("chorus should restore only the lowest companion", f.Mana)
	}
	if !well.apply(f, healer, nil, nil) || f.Mana != [3]float64{fieldMaxMana, 10 + .07*fieldMaxMana, 0} {
		t.Fatal("well should restore both companions up to their cap", f.Mana)
	}
	f.Progress.HP[striker] = 0
	if chorus.apply(f, healer, nil, nil) || well.apply(f, healer, nil, nil) {
		t.Fatal("no living companion needs mana", f.Mana)
	}
}
