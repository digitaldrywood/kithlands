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
