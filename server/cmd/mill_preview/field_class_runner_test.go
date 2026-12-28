package main

import (
	"slices"
	"strings"
	"testing"
)

func TestIronboundLesson(t *testing.T) {
	for _, id := range []string{"kest", "fenn"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.unlock(id)
			f.changeClass(id + ":anchor")
			f.swap(id)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			if f.currentClassLesson() != nil {
				t.Fatal("early Ironbound lesson")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.hero != id || l.Mode != "runner" {
				t.Fatal("wrong Ironbound", f.Lineup, f.Progress.Message)
			}
			q := l.Quest
			e := f.foe(l.Target)
			if f.runAlarm(e, combatStep) {
				t.Fatal("runner active before acceptance")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing Ironbound offer")
			}
			e.point = l.Refuge.add(point{Z: 2})
			f.warp(e.point)
			f.Target = e.ID
			e.Chasing = true
			f.hit(e, tank, 1, "attack")
			f.resolveOrderedCast("slash", e, true, "")
			if f.progress(q) != 0 || e.Bind <= 0 {
				t.Fatal("automatic pin gave credit or missed bind")
			}
			start := e.point
			f.advanceFoe(slices.IndexFunc(f.Foes, func(a foeState) bool { return a.ID == e.ID }), combatStep)
			if e.point != start {
				t.Fatal("bound runner moved")
			}
			waitFor(t, f, func() bool { return e.Cast == l.Alarm.Name })
			if !liveBlast(e) || f.progress(q) != 0 {
				t.Fatal("missing alarm")
			}
			f = reloadOrders(t, f)
			e = f.foe(l.Target)
			f.resolveCast("slash", e)
			if f.progress(q) != 0 {
				t.Fatal("late pin counted")
			}
			hp, xp := f.Progress.HP[tank], f.Progress.XP
			waitFor(t, f, func() bool { return !liveBlast(e) })
			if f.Progress.HP[tank] >= hp || f.Progress.XP != xp || f.progress(q) != 0 {
				t.Fatal("unanswered alarm had no cost or gave credit")
			}
			t.Logf("%s alarm HP %d→%d, XP %d→%d", id, hp, f.Progress.HP[tank], xp, f.Progress.XP)
			f.warp(f.place("camp").point)
			waitFor(t, f, func() bool { return !e.Returning && !e.Chasing })
			if e.Hits != 0 || f.progress(q) != 0 {
				t.Fatal("alarm did not reset on retreat")
			}
			gap := e.dist(l.Refuge)
			f.warp(e.point.add(point{Z: 1.5}))
			v := pulse(f, fieldCommand{Target: e.ID})
			if !e.Chasing || e.dist(l.Refuge) >= gap || v.Focus == nil || !strings.Contains(v.Focus.CampCue, f.ability(f.tacticSkill("slash")).Name) {
				t.Fatal("no second chance to stop the wolf", e.point, v.Focus)
			}
			startMana := f.Mana[tank]
			pulse(f, fieldCommand{Action: "slash"})
			if e.Bind <= 0 || f.Mana[tank] >= startMana || f.hostStatus(q) != "ready" {
				t.Fatal("failed to pin runner", e.Bind, f.Progress.Message)
			}
			e.disengage()
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			if !f.openQuestTopic(q.ID) {
				t.Fatal("missing boot turn-in")
			}
			f.reply("reply:complete:" + q.ID)
			f = reloadOrders(t, f)
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || paid.GearHeroID != id || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
				t.Fatal("invalid boot payout", paid)
			}
			pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
			if !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool {
				return g.ID == paid.GearID && g.Equipped && g.OwnerID == id && g.Slot == "feet" && g.ArmorType == "Plate"
			}) {
				t.Fatal("cannot wear boots", f.Progress.Message)
			}
		})
	}
}
