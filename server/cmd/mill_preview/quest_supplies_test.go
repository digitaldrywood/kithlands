package main

import (
	"fmt"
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
	check("use:farmer", true)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:"+id) || f.count("sage") != 0 {
		t.Fatal("could not deliver sage")
	}
}
