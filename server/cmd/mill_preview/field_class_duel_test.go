package main

import (
	"strings"
	"testing"
)

func TestDuskKnightLesson(t *testing.T) {
	for _, id := range []string{"rook", "vara", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":leech")
			f.swap(id)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Dusk Knight offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Mode != "duel" || l.hero != id {
				t.Fatal("missing duel lesson", f.Lineup)
			}
			q := l.Quest
			if f.questPiece(q.ID, id).ID != "moonsteel_gauntlets" {
				t.Fatal("wrong gauntlets")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing duel offer")
			}
			e := f.foe(l.Target)
			e.Chasing = true
			f.warp(e.point)
			f.Target = e.ID
			if !strings.Contains(f.focusReadout().CampCue, "full health") {
				t.Fatal("missing hold cue")
			}
			mana := f.Mana[tank]
			f.cast("slash")
			if f.Mana[tank] >= mana || e.LessonDuel != "" || f.progress(q) != 0 {
				t.Fatal("overhealing credited or free attack")
			}
			f.Progress.HP[tank] /= 2
			hp := f.Progress.HP[tank]
			f.resolveOrderedCast("slash", e, true, "")
			if f.Progress.HP[tank] <= hp || e.LessonDuel != "" {
				t.Fatal("automatic drain credited or failed to heal")
			}
			e.HP = e.MaxHP
			other := f.foe("mill_bat")
			other.Chasing = true
			f.resolveCast("slash", e)
			if e.LessonDuel != "" || f.progress(q) != 0 {
				t.Fatal("linked fight counted as duel")
			}
			other.disengage()
			f.tickCooldowns(10)
			f.Progress.HP[tank] /= 2
			if !strings.Contains(f.focusReadout().CampCue, "Drain now") {
				t.Fatal("missing drain cue", f.focusReadout())
			}
			if id == "sol" {
				e.HP = 12
			}
			hp = f.Progress.HP[tank]
			f.cast("slash")
			if f.Progress.HP[tank] <= hp {
				t.Fatal("no life restored", f.Progress.Message)
			}
			if id == "sol" {
				if e.HP != 0 || f.hostStatus(q) != "ready" {
					t.Fatal("killing drain missed", f.Progress.Message)
				}
				return
			}
			if e.LessonDuel != q.ID || f.progress(q) != 0 {
				t.Fatal("duel must still be won")
			}
			f = reloadOrders(t, f)
			e = f.foe(l.Target)
			if e == nil || e.LessonDuel != q.ID {
				t.Fatal("drain lost on reload")
			}
			if id == "rook" {
				e.disengage()
				if e.LessonDuel != "" || f.progress(q) != 0 {
					t.Fatal("retreat left duel active")
				}
				return
			}
			f.hit(e, tank, e.HP, "attack")
			if e.HP != 0 || f.hostStatus(q) != "ready" {
				t.Fatal("missing victory after drain")
			}
		})
	}
}
