package main

import (
	"strings"
	"testing"
)

func TestOathkeeperLesson(t *testing.T) {
	for _, id := range []string{"alden", "rook", "brin", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":oath")
			f.swap(id)
			f.openSchool()
			f.Leader = f.roleIndex(healer)
			f.Progress.XP = f.rules.Levels[1]
			if f.Leader < 0 || f.currentClassLesson() != nil {
				t.Fatal("early Oathkeeper lesson", f.Lineup)
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Mode != "shelter" || l.hero != id {
				t.Fatal("missing Oathkeeper", f.Lineup)
			}
			q := l.Quest
			if f.questPiece(q.ID, id).ID != "votive_gloves" {
				t.Fatal("wrong gloves")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing pilgrim offer")
			}
			h := l.Hazard
			if h.Seal != f.rules.Apprentice[l.Class].Seconds {
				t.Fatal("timing out of step with Pledge")
			}
			f.Elapsed = h.Burst + h.Lull - h.Seal + .1
			f.warp(l.Actor.point.add(point{X: .5}))
			if a := f.lessonActor(); a == nil || a.CanTend || a.Hint != h.Position {
				t.Fatal("missing position cue", a)
			}
			mana := f.Mana[f.Leader]
			f.cast("mend")
			f.advanceManualCasts(2)
			if f.progress(q) != 0 || f.Mana[f.Leader] >= mana {
				t.Fatal("unshielded pilgrim healed or no cost")
			}
			f.warp(f.place(q.To).point)
			f.Elapsed = h.Burst + h.Lull + .1
			if a := f.lessonActor(); a.CanTend || a.Hint != h.Warning {
				t.Fatal("spray warning missing", a)
			}
			f.castMend(3, false)
			f.Elapsed += h.Burst
			if a := f.lessonActor(); a.CanTend || a.Hint != h.Retry {
				t.Fatal("missing early pledge warning", a)
			}
			f.castMend(3, false)
			f.Elapsed += h.Lull - h.Seal
			f.tickCooldowns(f.Elapsed)
			f = reloadOrders(t, f)
			if a := f.lessonActor(); !a.CanTend || !strings.Contains(a.Hint, f.ability(f.tacticSkill("mend")).Name) {
				t.Fatal("missing cast cue", a)
			}
			f.castMend(3, true)
			if f.progress(q) != 0 {
				t.Fatal("automatic pledge counted")
			}
			f.cast("mend")
			f.advanceManualCasts(2)
			if a := f.lessonActor(); a.HP != a.MaxHP || f.hostStatus(q) != "ready" {
				t.Fatal("pilgrim treatment failed", a, f.Progress.Message)
			}
		})
	}
}
