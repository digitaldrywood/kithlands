package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestJournalPreferences(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "adventure.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	view := act("create:kest:chain")
	if !view.FirstSteps || view.Creating || len(view.Quests) == 0 {
		t.Fatal("missing field orientation")
	}
	id := view.Quests[0].ID
	if act("pin:"+id).Pinned != id || act("pin:unknown").Pinned != id || act("pin:confluence").Pinned != id {
		t.Fatal("accepted invalid pin or rejected an available quest")
	}
	if act("guide:seen").FirstSteps {
		t.Fatal("guide dismissal lost")
	}
	if !act("tracking:off").HideObjective {
		t.Fatal("tracker still visible")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	view = act("")
	if view.FirstSteps || view.Pinned != id || !view.HideObjective {
		t.Fatal("preferences lost on reload")
	}
	view = act("tracking:on")
	if view.HideObjective || view.Pinned != id || act("pin:auto").Pinned != "" {
		t.Fatal("tracking toggle")
	}
	f.questItem("done:"+id, 1)
	if act("pin:"+id).Pinned != "" {
		t.Fatal("pinned completed quest")
	}
}

func TestRecruitmentGuide(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "company.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	if act("create:kest:chain").RecruitGuide || act("guide:companions").RecruitSeen {
		t.Fatal("prompt before origin")
	}
	f.endSolo()
	f.warp(f.rules.Spawn)
	if act("").RecruitGuide {
		t.Fatal("abandoned origin")
	}
	f.Chapters["kest"] = len(f.story("kest").Steps)
	if !act("").RecruitGuide {
		t.Fatal("missing invitation at camp")
	}
	f.Foes[0].Chasing = true
	if f.frame(false).RecruitGuide {
		t.Fatal("invitation during combat")
	}
	f.Foes[0].Chasing = false
	if v := act("guide:companions"); v.RecruitGuide || v.FirstSteps || !v.RecruitSeen {
		t.Fatal("dismissal failed")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if v := act(""); v.RecruitGuide || !v.RecruitSeen {
		t.Fatal("dismissal lost on reload")
	}
}
