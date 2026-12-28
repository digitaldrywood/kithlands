package main

import (
	"slices"
	"strings"
	"testing"
)

func TestCutterLesson(t *testing.T) {
	for _, id := range []string{"mira", "kest", "oren"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":bloom")
			f.swap(id)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			f.Leader = f.roleIndex(healer)
			if f.Leader < 0 || f.currentClassLesson() != nil {
				t.Fatal("wrong role or early offer", f.Lineup)
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Mode != "thorns" || l.hero != id || f.lessonActor() != nil {
				t.Fatal("missing cutter lesson", id)
			}
			q := l.Quest
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.lessonPatientInReach(f.Leader) {
				t.Fatal("wrong cutter range or offer")
			}
			f.mendLessonPatient(f.Leader)
			f.warp(l.Actor.point)
			f.Elapsed = .25
			mana := f.Mana[f.Leader]
			f.cast("mend")
			f.advanceManualCasts(2)
			if a := f.lessonActor(); a == nil || !a.Thorns || a.CanTend || f.progress(q) != 0 || f.Mana[f.Leader] >= mana {
				t.Fatal("early cast should cost mana but heal no wounds", a, f.Progress.Message)
			}
			f.Elapsed = l.Hazard.Burst + .1
			if a := f.lessonActor(); !a.CanTend || !strings.Contains(a.Hint, f.ability(f.tacticSkill("mend")).Name) {
				t.Fatal("missing spell hint", a)
			}
			f.castMend(3, true)
			f.castMendFor(3, false, f.Lineup[0])
			f.Leader = tank
			f.mendLessonPatient(f.roleIndex(healer))
			if f.progress(q) != 0 || f.lessonActor() != nil {
				t.Fatal("automatic, directed or companion heal counted")
			}
			f.Leader = f.roleIndex(healer)
			f.castMend(3, false)
			f.castMend(3, false)
			f = reloadOrders(t, f)
			a := f.lessonActor()
			if a == nil || a.HP <= l.Actor.HP || a.HP >= a.MaxHP || a.CanTend || f.progress(q) != 1 {
				t.Fatal("expected one persisted wound healed", a)
			}
			f.Elapsed += l.Hazard.Burst + l.Hazard.Lull
			f.tickCooldowns(l.Hazard.Burst + l.Hazard.Lull)
			f.cast("mend")
			f.advanceManualCasts(2)
			if a := f.lessonActor(); a.HP != a.MaxHP || a.CanTend || f.hostStatus(q) != "ready" {
				t.Fatal("failed to heal both hands", a, f.Progress.Message)
			}
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(q.ID) {
				t.Fatal("missing payout")
			}
			gold := f.Gold
			f.reply("reply:complete:" + q.ID)
			f = reloadOrders(t, f)
			paid := f.PaidQuests[q.ID]
			if paid.GearHeroID != id || f.Gold != gold+q.Gold || f.lessonActor() != nil || f.questAction("quest:"+q.ID) {
				t.Fatal("invalid reward", paid)
			}
			pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
			if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
				return g.ID == paid.GearID && g.OwnerID == id && g.Equipped && g.Slot == "wrists" && g.ArmorType == "Leather"
			}) {
				t.Fatal("could not wear wraps", f.Progress.Message)
			}
		})
	}
}
