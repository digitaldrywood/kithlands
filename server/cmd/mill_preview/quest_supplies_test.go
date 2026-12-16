package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompanionSupplyDirections(t *testing.T) {
	f := fresh(t)
	leader := f.Lineup[f.Leader]
	for _, q := range f.memories {
		if q.Item == "" {
			continue
		}
		f.Studies = map[string]heroStudy{}
		f.setCount(q.Item, 0)
		node, gather := f.economy.Nodes[q.To]
		if !gather || len(q.Salvage) > 0 || f.hasProfession(node.Profession) {
			if got := f.supplyDirections(q); got.To != q.To || got.Objective != q.Objective {
				t.Fatalf("%s replaced an available route with %s", q.ID, got.To)
			}
			continue
		}
		f.Studies[leader] = heroStudy{Primaries: []string{node.Profession}}
		if got := f.supplyDirections(q); got.To != q.To || got.Objective != q.Objective {
			t.Fatalf("%s lost its trained route", q.ID)
		}
		delete(f.Studies, leader)
		f.give(q.Item, q.Goal-1)
		got := f.supplyDirections(q)
		f.warp(f.place(got.To).point)
		f.Gold = 100
		f.commerce("buy:" + q.Item)
		if f.count(q.Item) != q.Goal || !strings.Contains(got.Objective, fmt.Sprintf("×1 at %s for %d gold", f.place(got.To).Name, 100-f.Gold)) {
			t.Fatalf("%s incorrect shop guidance %q, bought %d", q.ID, got.Objective, f.count(q.Item))
		}
		if prepared := f.supplyDirections(q); prepared.To != q.To || prepared.Objective != q.Objective {
			t.Fatalf("%s still needs supplies", q.ID)
		}
	}
}

func TestCompanionSharedField(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{}
	f.Progress.Size = 2
	f.Lineup[0], f.Lineup[1] = "kest", "vara"
	f.setCount("flax", 5)
	for _, hero := range f.Lineup[:2] {
		f.Chapters[hero] = len(f.story(hero).Steps)
		id := memoryID(hero, 0)
		f.questItem("accepted:"+id, 1)
		f.questItem("investigate:"+id, 1)
		f.Pinned = id
	}
	f.warp(f.place("farm").point)
	q := f.investigationAt("farm")
	if q == nil || q.ID != f.Pinned {
		t.Fatal("did not prioritize the pinned investigation")
	}
	f.useSite("farm")
	f.interact()
	next := f.investigationAt("farm")
	if next == nil || next.Companion != "kest" || f.hostStatus(*q) != "ready" || f.hostStatus(*next) != "active" {
		t.Fatal("one interaction should only complete one inspection")
	}
	f.setCount("flax", 0)
	if f.investigationAt("farm") != nil || f.hostStatus(*q) != "active" {
		t.Fatal("spent supplies still available for investigation or turn-in")
	}
}

func TestCompanionSupplyJournal(t *testing.T) {
	f := fresh(t)
	f.Studies = map[string]heroStudy{}
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.setCount("sage", 1)
	f.warp(f.place("farmer").point)
	id := memoryID("alden", 0)
	if !f.questAction("quest:accept:" + id) {
		t.Fatal("missing sage offer")
	}
	check := func(action string, ready bool) {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == id {
				if row.Action != action || row.Ready != ready || !ready && (row.Supply != "sage" || !strings.Contains(row.Objective, "×2")) || ready && row.Supply != "" {
					t.Fatalf("unexpected sage objective %+v", row)
				}
				return
			}
		}
		t.Fatal("missing sage quest")
	}
	check("use:market", false)
	f.warp(f.place("market").point)
	f.Gold = 100
	f.commerce("buy:sage")
	f.commerce("buy:sage")
	book := f.openBook()
	q := book[len(book)-1]
	var frame fieldFrame
	f.questRows(&frame)
	found := false
	for _, row := range frame.Quests {
		if row.ID == id {
			found = row.Action == "use:well" && row.Progress == "0 / 1" && !row.Ready && row.Supply == "" && strings.Contains(row.Objective, q.Investigate)
		}
	}
	if !found {
		t.Fatal("missing well inspection")
	}
	reload := func() {
		t.Helper()
		path := filepath.Join(t.TempDir(), "investigation.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
	}
	reload()
	investigateMemory(t, f, q)
	reload()
	if f.questDirections(q).Description != q.Finding || f.investigationAt(q.To) != nil {
		t.Fatal("lost the finding on reload")
	}
	check("use:farmer", true)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:"+id) || f.count("sage") != 0 {
		t.Fatal("could not deliver sage")
	}
}
