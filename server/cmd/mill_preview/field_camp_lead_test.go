package main

import (
	"slices"
	"strings"
	"testing"
)

func TestCampLeadFitting(t *testing.T) {
	for _, stocked := range []bool{false, true} {
		f := marchingTrio(t)
		f.openSchool()
		f.Progress.XP = f.rules.Levels[6]
		f.rest(&f.Progress)
		l := f.campLead
		q := l.Quest
		f.warp(f.place(q.NPC).point)
		if f.openQuestTopic(q.ID) {
			t.Fatal("fitting available before both bells")
		}
		f.questItem("done:"+q.After, 1)
		if !f.openQuestTopic(l.Queen) {
			t.Fatal("preparation blocked Queen")
		}
		if !f.openQuestTopic(q.ID) {
			t.Fatal("missing fitting offer")
		}
		f.reply("reply:accept:" + q.ID)
		if f.hostStatus(q) != "active" {
			t.Fatal("missing accepted fitting")
		}
		if stocked {
			for _, slot := range []string{"feet", "wrists"} {
				item := f.classPiece(f.hero(f.Lineup[0]), slot)
				f.storeGear(f.rollLimitedItem(item.ID, 2, 2, q.Level))
			}
		}
		f.warp(f.place(q.To).point)
		f = reloadOrders(t, f)
		pulse(f, fieldCommand{})
		if stocked {
			for range 2 {
				item, d := f.campUpgrade()
				if d == nil || f.progress(q) != 0 || !slices.ContainsFunc(f.openBook(), func(row questDef) bool { return row.ID == q.ID && strings.Contains(row.Objective, item.Name) }) {
					t.Fatal("missing next upgrade", item.ID, f.progress(q))
				}
				pulse(f, fieldCommand{Action: "equip:" + item.ID})
			}
		}
		if f.hostStatus(q) != "ready" {
			t.Fatal("unfinished fitting", f.Progress.Message)
		}
		f = reloadOrders(t, f)
		f.warp(f.place(q.NPC).point)
		if !f.openQuestTopic(q.ID) {
			t.Fatal("missing fitting handoff")
		}
		gold := f.Gold
		f.reply("reply:complete:" + q.ID)
		f.reply("reply:complete:" + q.ID)
		if !f.done(q.ID) || f.Gold != gold+q.Gold || !f.openQuestTopic(l.Queen) {
			t.Fatal("invalid optional fitting payout")
		}
	}
}

func TestCampLeadLinkedExit(t *testing.T) {
	f := fresh(t)
	l := f.campLead
	lookout, other := f.foe(l.Lookout), f.foe(l.Rigger)
	lookout.point = point{21, -36}
	other.point = point{26, -36}
	f.warp(point{14, -36})
	f.selectTarget("scout:" + lookout.ID)
	v := f.focusReadout()
	if v == nil || v.CampCue != l.WarnWest {
		t.Fatal("missing approach warning", v)
	}
	f.warp(point{22, -36})
	f.selectTarget(lookout.ID)
	lookout.Chasing, other.Chasing = true, true
	if f.focusReadout().CampCue != l.PullWest {
		t.Fatal("missing linked escape")
	}
	f.markCast(lookout, "Sling", 1.6, 2, lookout.point)
	exit := f.dodgeExit(lookout.Remaining)
	if exit == nil || exit.X > f.anchor().X+.01 || exit.dist(lookout.point) <= lookout.Radius {
		t.Fatal("unsafe retreat", exit)
	}
	f.warp(point{26, -36})
	f.selectTarget(other.ID)
	if f.focusReadout().CampCue != l.PullEast {
		t.Fatal("wrong retreat side")
	}
	f.warp(point{14, -36})
	other.Chasing = false
	f.selectTarget(lookout.ID)
	if f.focusReadout().CampCue != "" {
		t.Fatal("stale linked warning")
	}
}

func TestCampLeadRecovery(t *testing.T) {
	f := fresh(t)
	f.graveyards = true
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.warp(f.place("quarry_bend").point)
	pulse(f, fieldCommand{Action: "engage:" + f.campLead.Lookout})
	waitFor(t, f, func() bool { return f.inBattle() })
	waitFor(t, f, f.departed)
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	v := pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if f.departed() || v.Combat || v.Focus != nil || f.ReturningGrace <= 0 {
		t.Fatal("unsafe return after wipe", v.Message)
	}
	pulse(f, fieldCommand{Action: "engage:" + f.campLead.Lookout})
	waitFor(t, f, f.inBattle)
	if f.ReturningGrace > 0 || f.foe(f.campLead.Lookout) == nil {
		t.Fatal("no re-entry after recovery")
	}
}
