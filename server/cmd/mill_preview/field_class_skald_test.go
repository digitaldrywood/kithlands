package main

import (
	"strings"
	"testing"
)

func TestSkaldLesson(t *testing.T) {
	for _, id := range []string{"brin", "fenn", "vara", "oren"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":song")
			f.swap(id)
			f.openSchool()
			f.Leader = striker
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Skald lesson")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.hero != id || l.Mode != "beat" {
				t.Fatal("missing Skald lesson", f.Lineup)
			}
			q := l.Quest
			if f.questPiece(q.ID, id).ID != "minstrel_gloves" {
				t.Fatal("wrong lesson reward")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("no offer")
			}
			e := f.foe(l.Target)
			f.warp(f.place(q.To).point)
			e.Chasing = true
			f.Target = e.ID
			e.Hits = 2
			f.markCast(e, l.Guard.Cast, 1, 2, f.anchor())
			if f.guardLessonHint(e) != l.Guard.Ready {
				t.Fatal("missing dodge prompt")
			}
			f.resolveCast("spark", e)
			f.lessonImpact(e, e.Cast, "", 0, 1<<tank)
			if f.progress(q) != 0 || f.Cooldowns[q.Event] > 0 {
				t.Fatal("early shot or another hero dodged")
			}
			f.warp(f.anchor().add(point{Z: 3}))
			if f.guardLessonHint(e) != l.Guard.Hold {
				t.Fatal("missing wait prompt")
			}
			i, _ := f.liveFoe(e.ID)
			for range 20 {
				f.advanceFoe(i, .1)
				if e.Stun > 0 {
					break
				}
			}
			if !f.betweenVolleys(l, e) || !strings.Contains(f.beatHint(l, e), f.ability(f.tacticSkill("spark")).Name) {
				t.Fatal("no opening after dodge", e.Status, e.Cast, e.Stun, f.Progress.Message)
			}
			f.resolveOrderedCast("spark", e, true, "")
			f.hit(e, striker, 1, "spark")
			if f.progress(q) != 0 {
				t.Fatal("automatic shot counted")
			}
			f = reloadOrders(t, f)
			e = f.foe(l.Target)
			if e == nil || !f.betweenVolleys(l, e) {
				t.Fatal("opening lost on reload")
			}
			if id == "oren" {
				for range 20 {
					f.tickCooldowns(.1)
					f.advanceFoe(i, .1)
					if liveBlast(e) {
						break
					}
				}
				if e.Cast != l.Guard.Cast || f.betweenVolleys(l, e) {
					t.Fatal("missing second volley", e.Status, e.Cast)
				}
				f.resolveCast("spark", e)
				if f.progress(q) != 0 {
					t.Fatal("late shot counted")
				}
				return
			}
			f.Target = e.ID
			mana := f.Mana[striker]
			f.cast("spark")
			if f.Mana[striker] >= mana || f.hostStatus(q) != "ready" {
				t.Fatal("timed shot failed", f.Progress.Message)
			}
		})
	}
}
