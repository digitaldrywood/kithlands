package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRoadXP(t *testing.T) {
	pub := fresh(t)
	pub.questItem("accepted:shoal_snag", 1)
	pub.payRoadXP("shoal_snare")
	if pub.Marks[roadPaid+"shoal_snare"] != 0 || pub.rules.RoadXP["shoal_snag"].job != nil {
		t.Fatal("public cap awarded road credit")
	}
	dir := trialBandDir(t)
	g := testGame(t)
	load := func(path string) *fieldSession {
		t.Helper()
		f, err := g.newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	f := load("")
	pulse(f, fieldCommand{})
	f.openSchool()
	f.awardXP(f.rules.Levels[15] - f.Progress.XP - 50)
	f.rest(&f.Progress)
	q := f.secondToll.shoals.Jobs[1].Quest
	f.warp(f.place(q.NPC).point)
	f.questItem("done:"+diveFinal, 1)
	f.questItem("done:"+shoalPass, 1)
	f.payRoadXP("shoal_snare")
	if f.roadCredit(q.ID) != 0 {
		t.Fatal("unaccepted job gave credit")
	}
	f.questItem("accepted:"+q.ID, 1)
	path := filepath.Join(t.TempDir(), "road.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	quiet := load(path)
	if f.rules.RoadXP[q.ID].job != &f.secondToll.shoals.Jobs[1].Quest || quiet.rules.RoadXP[q.ID].job != &quiet.secondToll.shoals.Jobs[1].Quest {
		t.Fatal("shared quest data across sessions")
	}
	before := f.Progress.XP
	finish := func(f *fieldSession, want int) {
		t.Helper()
		f.questItem(q.Event, q.Goal)
		pulse(f, fieldCommand{Action: "talk:" + q.ID})
		v := f.frame(false)
		if v.Council == nil || v.Council.Errand == nil || v.Council.Errand.XP != want {
			t.Fatalf("hand-in quote %d, got %v: %s", want, v.Council, f.Progress.Message)
		}
		xp := f.Progress.XP
		pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
		if !f.done(q.ID) || f.Progress.XP-xp != want || f.PaidQuests[q.ID].XP != want || f.Recent[0].XP != want {
			t.Fatal("wrong hand-in", want, f.Progress.XP-xp, f.PaidQuests[q.ID])
		}
		f.payRoadXP("shoal_brute")
		pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
		if f.Progress.XP != xp+want {
			t.Fatal("double payment")
		}
	}
	finish(quiet, q.XP)
	e := f.foe("shoal_snare")
	normal := f.companyKillXP(e, f.rules.Foes[e.Kind].XP)
	credit := f.rules.RoadXP[q.ID].Foes[e.ID]
	f.hit(e, f.Leader, e.HP, "attack")
	if f.level() != 16 || f.Progress.XP != before+normal+credit || f.roadCredit(q.ID) != credit || !strings.Contains(f.Progress.Message, "quest XP") {
		t.Fatal("lost credit at level crossing", f.Progress.XP-before, normal, credit, f.Progress.Message)
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f = load(path)
	if f.Progress.XP != before+normal+credit || f.roadCredit(q.ID) != credit {
		t.Fatal("lost first credit on reload")
	}
	f.payRoadXP(e.ID)
	if f.Progress.XP != before+normal+credit {
		t.Fatal("repeated credit")
	}
	finish(f, q.XP-credit)
	if f.Progress.XP != quiet.Progress.XP+normal {
		t.Fatal("lost XP or double counted quest")
	}
}

func TestRoadXPBrackets(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	q := *f.rules.RoadXP["coal_flue"].job
	f.awardXP(f.rules.Levels[19] - f.Progress.XP - 1)
	f.questItem("accepted:"+q.ID, 1)
	xp := f.Progress.XP
	f.payRoadXP("coal_clock")
	if f.Progress.XP != xp {
		t.Fatal("early payment would reduce the full quest reward")
	}
	f.Marks[roadPaid+"coal_clock"] = 40
	f.awardXP(1)
	book := []questDef{q}
	f.previewRoadXP(book)
	if f.remainingQuestXP(book[0])+40 != f.questXP(q.Level, q.XP) {
		t.Fatal("discount changed after partial credit")
	}
	f.questItem("accepted:shoal_master", 1)
	xp = f.Progress.XP
	f.payRoadXP(lightCaptain)
	f.payRoadXP(lightCaptain)
	if f.Progress.XP != xp+125 || f.roadCredit("shoal_master") != 0 {
		t.Fatal("wrong first boss reward")
	}
}
