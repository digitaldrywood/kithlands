package main

import (
	"slices"
	"testing"
)

func TestStonebreakerLesson(t *testing.T) {
	for _, id := range []string{"brin", "rook", "oren", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":ward")
			f.swap(id)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Stonebreaker lesson")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.hero != id || l.Mode != "guard" {
				t.Fatal("wrong Stonebreaker", f.Lineup, f.Progress.Message)
			}
			q := l.Quest
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing Stonebreaker offer")
			}
			f.warp(f.place(q.To).point)
			e := f.foe(l.Target)
			e.Chasing = true
			f.Target = e.ID
			mark := func() { f.markCast(e, l.Guard.Cast, 1.65, 2, f.anchor()) }
			f.resolveCast("guard", e)
			mark()
			if e.LessonGuard != "" {
				t.Fatal("precast counted")
			}
			f.resolveOrderedCast("guard", e, true, "")
			if e.LessonGuard != "" {
				t.Fatal("automatic shield counted")
			}
			f.resolveCast("guard", e)
			f.stopCast(e)
			if e.LessonGuard != "" || f.progress(q) != 0 {
				t.Fatal("interruption preserved credit")
			}
			f.Shield = 0
			mark()
			v := f.frame(false)
			if !slices.ContainsFunc(v.Skills, func(s fieldSkill) bool { return s.ID == "guard" && s.Counter }) || !slices.ContainsFunc(v.Enemies, func(a fieldEnemy) bool { return a.ID == e.ID && a.CastWarning == l.Guard.Ready }) {
				t.Fatal("missing Bulwark prompt")
			}
			f.cast("guard")
			if e.LessonGuard != q.ID || f.guardLessonHint(e) != l.Guard.Hold || f.progress(q) != 0 {
				t.Fatal("missing pending block", f.Progress.Message)
			}
			f.lessonImpact(e, e.Cast, e.LessonGuard, 0, 1)
			if f.progress(q) != 0 {
				t.Fatal("dodging counted")
			}
			f = reloadOrders(t, f)
			waitFor(t, f, func() bool { return f.hostStatus(q) == "ready" })
			e = f.foe(l.Target)
			if e == nil || e.LessonGuard != "" || f.progress(q) != 1 {
				t.Fatal("guarded strike did not resolve once")
			}
			e.disengage()
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			if !f.openQuestTopic(q.ID) {
				t.Fatal("missing plate turn-in")
			}
			f.reply("reply:complete:" + q.ID)
			f = reloadOrders(t, f)
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || paid.GearHeroID != id || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
				t.Fatal("invalid plate payout", paid)
			}
			pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
			if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
				return g.ID == paid.GearID && g.Equipped && g.OwnerID == id && g.Slot == "legs" && g.ArmorType == "Plate"
			}) {
				t.Fatal("cannot wear quarry armor", f.Progress.Message)
			}
		})
	}
}
