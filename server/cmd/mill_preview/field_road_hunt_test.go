package main

import (
	"path/filepath"
	"testing"
)

func TestRoadHunts(t *testing.T) {
	if len(fresh(t).secondToll.hunts.Hunts) != 0 {
		t.Fatal("hunt leaked into regular campaign")
	}
	dir := trialBandDir(t)
	load := func(path string) *fieldSession {
		f, err := testGame(t).newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	hunts := load("").secondToll.hunts.Hunts
	if len(hunts) != 2 {
		t.Fatal("missing hunts")
	}
	for _, h := range hunts {
		q := h.Quest
		for first, id := range h.Scouts {
			t.Run(id, func(t *testing.T) {
				f := load("")
				f.openSchool()
				f.awardXP(f.rules.Levels[q.Level-1])
				f.rest(&f.Progress)
				f.warp(f.place(q.NPC).point)
				accept := "quest:accept:" + q.ID
				if f.questAction(accept) {
					t.Fatal("offered before local introduction")
				}
				f.questItem("done:"+q.After, 1)
				pulse(f, fieldCommand{})
				if f.foe(id) != nil || f.foe(h.Captain) != nil || !f.questAction(accept) {
					t.Fatal("bad offer", f.Progress.Message)
				}
				pulse(f, fieldCommand{})
				strike := func(name string) {
					t.Helper()
					e := f.foe(name)
					if e == nil {
						t.Fatal("missing", name)
					}
					f.warp(e.point)
					f.hit(e, f.Leader, e.HP*2, "attack")
					pulse(f, fieldCommand{})
				}
				if f.foe(h.Scouts[1-first]) == nil || f.foe(h.Captain) != nil {
					t.Fatal("no choice")
				}
				other := f.foe(h.Scouts[1-first])
				origin := f.anchor()
				dest := f.foe(id).point
				for _, corner := range f.mesh.route(origin, dest) {
					if closestOnSegment(origin, corner, other.point).dist(other.point) <= other.Aggro {
						t.Fatal("direct route crosses the other scout", origin, corner, other.ID)
					}
					origin = corner
				}
				if origin.dist(dest) > 0.1 {
					t.Fatal("scout unreachable", id, origin, dest)
				}
				strike(id)
				if f.foe(h.Scouts[1-first]) != nil || f.progress(q) != 1 {
					t.Fatal("scout stayed behind", f.progress(q))
				}
				path := filepath.Join(t.TempDir(), "crossing.json")
				reopen := func() {
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					f = load(path)
					pulse(f, fieldCommand{})
				}
				reopen()
				if f.foe(id) != nil || f.foe(h.Partners[first]) != nil || f.foe(h.Captain) == nil || f.foe(h.Partners[1-first]) == nil {
					t.Fatal("wrong pair after reload")
				}
				pair := []string{h.Captain, h.Partners[1-first]}
				strike(pair[first])
				if f.progress(q) != 2 {
					t.Fatal("no partial credit")
				}
				reopen()
				if f.foe(pair[first]) != nil {
					t.Fatal("revived defeated enemy")
				}
				strike(pair[1-first])
				if f.progress(q) != q.Goal {
					t.Fatal("no final credit")
				}
				f.warp(f.place(q.NPC).point)
				xp := f.Progress.XP
				if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.Progress.XP != xp+q.XP {
					t.Fatal("lost reward", f.Progress.Message, f.Progress.XP-xp)
				}
				reopen()
				if f.questAction("quest:"+q.ID) || f.Progress.XP != xp+q.XP || f.foe(h.Captain) != nil {
					t.Fatal("repeat turn-in")
				}
			})
		}
	}
}
