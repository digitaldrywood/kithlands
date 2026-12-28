package main

import (
	"slices"
	"strings"
	"testing"
)

func TestEmberLesson(t *testing.T) {
	for _, id := range []string{"rook", "brin", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":flame")
			f.swap(id)
			f.openSchool()
			f.Leader = striker
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Ember offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.hero != id || l.Mode != "moving" {
				t.Fatal("missing Ember Mage lesson", f.Lineup, f.Progress.Message)
			}
			q := l.Quest
			if !slices.ContainsFunc(f.openBook(), func(row questDef) bool {
				return row.ID == q.ID && strings.Contains(row.Objective, f.ability(f.tacticSkill("spark")).Name)
			}) {
				t.Fatal("missing current spell in objective")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing offer", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			e := f.foe(l.Target)
			if e == nil || f.hostStatus(q) != "active" {
				t.Fatal("missing active lesson")
			}
			f.warp(e.point.add(point{X: 8}))
			f.Target = e.ID
			if f.focusReadout().CampCue == "" {
				t.Fatal("no aim hint")
			}
			f.lessonHit(e, striker, "spark", 1)
			if f.progress(q) != 0 {
				t.Fatal("stationary target counted")
			}
			f.fight(combatStep)
			if !e.Moved {
				t.Fatal("bat did not move")
			}
			f.lessonHit(e, striker, "attack", 1)
			f.Leader = tank
			f.lessonHit(e, striker, "spark", 1)
			f.Leader = striker
			e.Chasing = true
			f.Members[striker] = e.point.add(point{X: l.Distance - .1})
			f.lessonHit(e, striker, "spark", 1)
			if f.progress(q) != 0 || !f.lessonSparks(e, f.anchor()) || !liveBlast(e) || !f.insideImpact(striker, point{e.AOEX, e.AOEZ}, e.Radius) {
				t.Fatal("unsafe, automatic or basic credit, or no sparks")
			}
			e.endWindup()
			f.warp(e.point.add(point{X: 8.5}))
			f.Target = e.ID
			f.fight(combatStep)
			if !strings.Contains(f.focusReadout().CampCue, f.ability(f.tacticSkill("spark")).Name) {
				t.Fatal("no current spell in aim hint")
			}
			mana := f.Mana[striker]
			f.cast("spark")
			f.advanceManualCasts(2)
			if f.Mana[striker] >= mana || f.hostStatus(q) != "ready" {
				t.Fatal("missing moving hit", f.Progress.Message)
			}
			e.Chasing = false
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(q.ID) {
				t.Fatal("missing hand-in")
			}
			gold := f.Gold
			f.reply("reply:complete:" + q.ID)
			f = reloadOrders(t, f)
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || paid.GearHeroID != id || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
				t.Fatal("invalid payout", paid)
			}
			pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
			if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
				return g.ID == paid.GearID && g.OwnerID == id && g.Equipped && g.Slot == "hands" && g.ArmorType == "Cloth"
			}) {
				t.Fatal("could not wear gloves", f.Progress.Message)
			}
		})
	}
}
