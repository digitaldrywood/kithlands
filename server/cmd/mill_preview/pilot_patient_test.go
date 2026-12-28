package main

import "testing"

func TestPilotPatient(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.changeClass("alden:spring")
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	l := f.currentClassLesson()
	if l == nil || l.Mode != "triage" || f.lessonActor() != nil {
		t.Fatal("expected an unaccepted triage lesson without a patient")
	}
	q := l.Quest
	spring := f.place(q.To).point
	check := func() *lessonActor {
		t.Helper()
		a := f.lessonActor()
		if a == nil || a.Name != "Bess" || a.Role != "Clerk" || a.dist(spring) > l.Distance {
			t.Fatalf("missing tender at Lower spring: %+v", a)
		}
		return a
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("triage lesson unavailable", f.Progress.Message)
	}
	initial := *check()
	if initial.HP <= 0 || initial.HP >= initial.MaxHP {
		t.Fatal("tender must start alive and injured", initial)
	}
	f.Progress.HP[0] /= 2
	f.heal(0, 0, 1)
	f.warp(spring)
	f.restoreHealth(0, 0, 1, true, "")
	f = reloadOrders(t, f)
	if a := check(); a.HP != initial.HP || a.MaxHP != initial.MaxHP || f.progress(q) != 0 {
		t.Fatal("off-site heal, passive recovery or reload changed the injury", a)
	}
	before := f.Progress.HP[0]
	f.cast("mend")
	f.advanceManualCasts(2)
	if a := check(); a.HP != initial.MaxHP || f.Progress.HP[0] <= before || f.hostStatus(q) != "ready" {
		t.Fatal("Mend must heal both the hero and Bess", a, f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(q.NPC).point)
	if a := check(); a.HP != initial.MaxHP || f.hostStatus(q) != "ready" {
		t.Fatal("lost the healed patient before turn-in", a)
	}
	if !f.openQuestTopic(q.ID) {
		t.Fatal("missing Warden turn-in")
	}
	f.reply("reply:complete:" + q.ID)
	if !f.done(q.ID) || f.lessonActor() != nil || reloadOrders(t, f).lessonActor() != nil {
		t.Fatal("Bess must leave after turn-in")
	}
}

func TestPilotPatientTriage(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.Leader = healer
	l := f.currentClassLesson()
	if l == nil || l.Mode != "triage" {
		t.Fatal("missing triage lesson")
	}
	q := l.Quest
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing healer offer")
	}
	f.warp(f.place(q.To).point)
	f.Progress.HP[tank] = 1
	f.Progress.HP[healer] /= 2
	f.heal(healer, healer, 1)
	f.Leader = tank
	if a := f.lessonActor(); a != nil && a.Name == "Bess" {
		t.Fatal("patient shown to wrong class")
	}
	f.heal(healer, tank, 1)
	f.Leader = healer
	if a := f.lessonActor(); a == nil || a.HP >= a.MaxHP || f.progress(q) != 0 {
		t.Fatal("wrong triage target or companion heal counted", a)
	}
	f.heal(healer, tank, 1)
	if a := f.lessonActor(); a == nil || a.HP != a.MaxHP || f.hostStatus(q) != "ready" {
		t.Fatal("healing the lowest-health member should treat Bess", a)
	}
}
