package main

import "testing"

func TestCompanionOrders(t *testing.T) {
	f := fresh(t)
	f.unlock("oren")
	f.unlock("vara")
	id := f.Lineup[1]
	f.command(fieldOrder{Hero: id, Mode: "hold"})
	start := f.Members[1]
	f.move(.2)
	if f.Members[1] != start || f.frame(false).Party[1].Post == nil {
		t.Fatal("did not hold")
	}
	f.command(fieldOrder{Hero: id, Mode: "guard", point: point{1000, 1000}})
	if f.posts[id] != start {
		t.Fatal("accepted distant post")
	}
	f.command(fieldOrder{Mode: "rally"})
	if len(f.posts) != 0 {
		t.Fatal("regroup")
	}
	f.command(fieldOrder{Hero: id, Mode: "wounded"})
	f.command(fieldOrder{Hero: id, Mode: "anything"})
	f.command(fieldOrder{Hero: "unknown", Mode: "nearest"})
	if len(f.Priorities) != 1 || f.Priorities[id] != "wounded" {
		t.Fatal(f.Priorities)
	}
	for i := range 2 {
		e := &f.Foes[i]
		e.point = start
		e.Chasing = true
		e.MaxHP = 20
		e.HP = 20 - i*10
	}
	if f.priorityTarget(1, &f.Foes[0]) != &f.Foes[1] {
		t.Fatal("missed wounded foe")
	}
	f.Foes[1].Chasing = false
	if f.priorityTarget(1, &f.Foes[0]) != &f.Foes[0] {
		t.Fatal("pulled passive foe")
	}
}

func TestOrdersReload(t *testing.T) {
	f := fresh(t)
	f.unlock("oren")
	id := f.Lineup[1]
	pulse(f, fieldCommand{Formation: "spread", Order: &fieldOrder{Hero: id, Mode: "caster"}})
	pulse(f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "hold"}})
	path := t.TempDir() + "/orders.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	m := loaded.frame(true).Party[1]
	if m.Priority != "caster" || m.Post != nil || loaded.Formation != "spread" {
		t.Fatalf("bad reload: %v %v %s", m.Priority, m.Post, loaded.Formation)
	}
}
