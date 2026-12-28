package main

import (
	"strings"
	"testing"
)

func TestAlchemistLesson(t *testing.T) {
	for _, id := range []string{"fenn", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":barrier")
			f.swap(id)
			f.openSchool()
			f.Leader = f.roleIndex(healer)
			f.Progress.XP = f.rules.Levels[1]
			if f.Leader < 0 || f.currentClassLesson() != nil {
				t.Fatal("wrong role or early offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Mode != "volley" || l.hero != id || f.lessonActor() != nil {
				t.Fatal("wrong courier offer")
			}
			q := l.Quest
			if item := f.questPiece(q.ID, id); item.ID != "waxed_apron" || item.ArmorType != "Leather" {
				t.Fatal("wrong apron", item)
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.lessonPatientInReach(f.Leader) {
				t.Fatal("courier reachable from town")
			}
			f.warp(l.Actor.point)
			f.Elapsed = l.Hazard.Burst + .1
			a := f.lessonActor()
			if a == nil || a.CanTend || a.Hint != l.Hazard.Retry {
				t.Fatal("missing cooling cue", a)
			}
			mana := f.Mana[f.Leader]
			f.cast("mend")
			f.advanceManualCasts(2)
			if f.Mana[f.Leader] >= mana || f.progress(q) != 0 {
				t.Fatal("premature treatment should consume mana without sealing the burn")
			}
			f.Elapsed = l.Hazard.Burst + l.Hazard.Lull + .1
			if a = f.lessonActor(); a.CanTend || a.Hint != l.Hazard.Warning {
				t.Fatal("missing volley warning", a)
			}
			f.castMend(3, false)
			if f.progress(q) != 0 {
				t.Fatal("healed during volley")
			}
			f.Elapsed = 2*(l.Hazard.Burst+l.Hazard.Lull) - l.Hazard.Seal + .1
			f.tickCooldowns(f.Elapsed)
			f.castMend(3, true)
			f.castMendFor(3, false, id)
			f = reloadOrders(t, f)
			if a = f.lessonActor(); !a.CanTend || !strings.Contains(a.Hint, f.ability(f.tacticSkill("mend")).Name) || f.progress(q) != 0 {
				t.Fatal("automatic or directed heal counted or cast cue lost", a)
			}
			f.cast("mend")
			f.advanceManualCasts(2)
			if a = f.lessonActor(); a.HP != a.MaxHP || f.hostStatus(q) != "ready" {
				t.Fatal("timed salve failed", a, f.Progress.Message)
			}
		})
	}
}
