package main

import (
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
				if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool { return ev.Kind == "technique" && ev.Label == name }) {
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
