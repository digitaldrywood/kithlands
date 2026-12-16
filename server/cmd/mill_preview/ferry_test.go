package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestFerryPassage(t *testing.T) {
	const id = "passage_roosts"
	f := fresh(t)
	var q questDef
	for _, entry := range f.questBook {
		if entry.ID == id {
			q = entry
			break
		}
	}
	if q.NPC != "farmer" || q.After != "cloth" || q.Level != 4 || q.Goal != 4 || len(q.Patrols) != 2 || !slices.Contains(q.Patrols, "ferry") || !slices.Contains(q.Patrols, "shade") {
		t.Fatalf("wrong ferry quest: %+v", q)
	}
	farmer := f.place(q.NPC)
	weir, sedge := f.place("weir_boat"), f.place("sedge_boat")
	if weir.ID == "" || sedge.ID == "" || weir.point == sedge.point {
		t.Fatal("missing ferry landings")
	}
	board := func(from, want fieldSite) {
		t.Helper()
		gold, xp := f.Gold, f.Progress.XP
		v := pulse(f, fieldCommand{Action: "use:" + from.ID})
		for _, landing := range []string{weir.ID, sedge.ID} {
			if slices.Contains(v.OpenFerries, landing) != f.done(id) {
				t.Fatalf("wrong ferry availability for %s: %v", landing, v.OpenFerries)
			}
		}
		if f.anchor() != want.point || len(v.Path) != 0 || len(f.path) != 0 || f.pending != "" || f.Gold != gold || f.Progress.XP != xp {
			t.Fatalf("using %s expected %s without payment or path, got %v, pending %q, combat %t: %s", from.ID, want.ID, f.anchor(), f.pending, v.Combat, v.Message)
		}
	}
	f.warp(farmer.point)
	if f.questAction("quest:accept:"+id) || !f.questAction("quest:accept:cloth") {
		t.Fatal("wrong offer before cloth")
	}
	f.give("flax", 2)
	weavePatch(t, f)
	if !f.questAction("quest:cloth") {
		t.Fatal("cloth turn-in failed")
	}
	f.questKill(f.foe("ferry"))
	f.questKill(f.foe("shade"))
	talk := func(status string) {
		t.Helper()
		card := pulse(f, fieldCommand{Action: "talk:" + id}).Council
		if card == nil || card.Selected != id || card.Errand == nil || card.Errand.Status != status || card.Errand.Level != 4 || card.Errand.Item != "Free river ferry" {
			t.Fatalf("expected %s from farmer, got %+v", status, card)
		}
	}
	talk("offer")
	if f.Marks["accepted:"+id] != 0 {
		t.Fatal("preview accepted quest")
	}
	pulse(f, fieldCommand{Action: "reply:accept:" + id})
	if f.hostStatus(q) != "active" || f.progress(q) != 0 || f.anchor() != farmer.point || len(f.path) != 0 || f.pending != "" {
		t.Fatal("acceptance moved the party or counted earlier kills")
	}
	for _, step := range []struct {
		enemy string
		count int
	}{{"mill_bat", 0}, {"ferry", 1}, {"ferry", 2}, {"ferry", 2}, {"shade", 3}, {"shade", 4}} {
		if f.questAction("quest:" + id) {
			t.Fatal("premature reward")
		}
		f.questKill(f.foe(step.enemy))
		if got := f.progress(q); got != step.count {
			t.Fatalf("after %s got %d kills, want %d", step.enemy, got, step.count)
		}
	}
	f.warp(weir.point)
	board(weir, weir)
	if f.questAction("quest:" + id) {
		t.Fatal("remote turn-in")
	}
	file := filepath.Join(t.TempDir(), "ferry.json")
	reload := func() {
		t.Helper()
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
	}
	reload()
	f.warp(farmer.point)
	talk("ready")
	gold, xp := f.Gold+q.Gold, f.Progress.XP+f.questXP(q.Level, q.XP)
	for range 2 {
		v := pulse(f, fieldCommand{Action: "reply:complete:" + id})
		if !f.done(id) || f.Recent[0].Loot != q.Benefit || f.Gold != gold || f.Progress.XP != xp || f.anchor() != farmer.point || len(v.Path) != 0 || f.pending != "" {
			t.Fatal("incorrect payment or automatic travel after completion", v.Message)
		}
	}
	reload()
	f.warp(weir.point)
	f.foe("mill_bat").Chasing = true
	board(weir, weir)
	f.foe("mill_bat").Chasing = false
	board(weir, sedge)
	board(sedge, weir)
	f.warp(farmer.point)
	board(weir, farmer)
}
