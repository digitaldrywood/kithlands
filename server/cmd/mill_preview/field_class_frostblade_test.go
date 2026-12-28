package main

import (
	"strings"
	"testing"
)

func TestFrostbladeLesson(t *testing.T) {
	for _, id := range []string{"kest", "fenn", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":frost")
			f.swap(id)
			f.openSchool()
			f.Leader = striker
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Frostblade offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Mode != "pursuit" || l.hero != id {
				t.Fatal("missing pursuit", f.Lineup)
			}
			q := l.Quest
			if f.questPiece(q.ID, id).ID != "sealskin_bracers" {
				t.Fatal("wrong Frostblade reward")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("failed to accept pursuit")
			}
			e := f.foe(l.Target)
			f.warp(e.point)
			f.Target = e.ID
			e.Chasing = true
			f.Mana[striker] = 0
			if !strings.Contains(f.focusReadout().CampCue, "mana") {
				t.Fatal("missing resource warning")
			}
			f.cast("spark")
			if e.Bind > 0 || e.Stun > 0 || e.LessonGuard != "" {
				t.Fatal("free pin with no mana")
			}
			f.Mana[striker] = 100
			f.resolveOrderedCast("spark", e, true, "")
			f.lessonHit(e, striker, "attack", e.HP)
			if e.LessonGuard != "" || f.progress(q) != 0 {
				t.Fatal("automatic pin earned credit")
			}
			e.point = l.Refuge.add(point{X: -.65})
			f.warp(e.point)
			e.Bind, e.Stun = 0, 0
			if !f.runAlarm(e, .1) || !liveBlast(e) || e.Cast != l.Alarm.Name {
				t.Fatal("failed to reach cover")
			}
			f.resolveCast("spark", e)
			if e.LessonGuard != "" || f.progress(q) != 0 {
				t.Fatal("late freeze earned credit")
			}
			e.disengage()
			e.Returning = false
			e.Chasing = true
			e.point = l.Refuge.add(point{X: -8})
			f.warp(e.point)
			f.Target = e.ID
			if id == "vara" {
				e.HP = 1
				f.cast("spark")
				if e.HP != 0 || f.hostStatus(q) != "ready" {
					t.Fatal("lethal freeze failed", f.Progress.Message)
				}
				return
			}
			f.cast("spark")
			if e.HP <= 0 || e.LessonGuard != q.ID || f.progress(q) != 0 || f.Mana[striker] >= 100 {
				t.Fatal("bad manual freeze", e.HP, e.LessonGuard, f.Progress.Message)
			}
			f = reloadOrders(t, f)
			e = f.foe(l.Target)
			if e == nil || e.LessonGuard != q.ID {
				t.Fatal("lost pursuit on reload")
			}
			if id == "kest" {
				e.disengage()
				if e.LessonGuard != "" || f.progress(q) != 0 {
					t.Fatal("pin carried over after retreat")
				}
				return
			}
			f.lessonHit(e, tank, "attack", e.HP)
			f.warp(l.Refuge)
			f.lessonHit(e, striker, "attack", e.HP)
			if f.progress(q) != 0 {
				t.Fatal("party or ranged finish earned credit")
			}
			f.warp(e.point)
			f.hit(e, striker, e.MaxHP, "attack")
			if f.hostStatus(q) != "ready" || e.HP != 0 {
				t.Fatal("melee finish failed")
			}
		})
	}
}
