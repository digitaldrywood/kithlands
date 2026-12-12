package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestMemoryBranches(t *testing.T) {
	for _, h := range fresh(t).heroes {
		for branch := range 2 {
			t.Run(memoryID(h.ID, branch), func(t *testing.T) {
				f := fresh(t)
				f.Lineup[0] = h.ID
				f.Unlocked[h.ID] = true
				if len(f.openBook()) != len(f.questBook) {
					t.Fatal("premature memory")
				}
				f.Chapters = map[string]int{h.ID: len(f.story(h.ID).Steps)}
				f.questItem("pledge:"+h.ID+":"+string(rune('0'+branch)), 1)
				gift := f.memoryGift(h.ID)
				start := f.count(gift)
				previous := ""
				for _, chapter := range []int{branch, 2, 3} {
					id := memoryID(h.ID, chapter)
					book := f.openBook()
					q := book[len(book)-1]
					if q.ID != id {
						t.Fatal("incorrect branch", id, q.ID)
					}
					f.journalAction("pin:" + id)
					if f.Pinned != id {
						t.Fatal("pin failed")
					}
					if q.Event != "" {
						f.Lineup[0] = ""
						f.questItem(q.Event, q.Goal)
						if f.progress(q) != 0 {
							t.Fatal("credited absent companion")
						}
						f.Lineup[0] = h.ID
						f.questItem(q.Event, q.Goal)
					} else {
						f.give(q.Item, q.Goal)
					}
					f.warp(f.place(q.NPC).point)
					var frame fieldFrame
					f.questFrame(&frame)
					// Brin's boss objective also unlocks the Ninth Lock in this frame.
					pos := slices.IndexFunc(frame.Quests, func(e journalEntry) bool { return e.ID == id })
					if pos < 0 {
						t.Fatal("missing memory", id)
					}
					if q.Event == "kill:boss" && !slices.ContainsFunc(frame.Quests, func(e journalEntry) bool { return e.ID == lockQuest }) {
						t.Fatal("boss reward did not open the Ninth Lock")
					}
					row := frame.Quests[pos]
					if row.Previous != previous {
						t.Fatal("wrong personal story link", row.ID, row.Previous, previous)
					}
					previous = id
					if row.Action != "quest:"+id || row.Companion != h.ID || !row.Ready {
						t.Fatal("missing claim", row)
					}
					f.Lineup[0] = ""
					if f.questAction(row.Action) {
						t.Fatal("claimed without companion")
					}
					f.Lineup[0] = h.ID
					if !f.questAction(row.Action) || f.questAction(row.Action) || f.Pinned != "" {
						t.Fatal("claim or duplicate", id)
					}
				}
				if f.count(gift) != start+3 || len(f.Equipment) == 0 {
					t.Fatal("gift or gear", gift)
				}
			})
		}
	}
}

func TestMemoryResume(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.give("sage", 3)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:bond_alden_0") {
		t.Fatal("first claim")
	}
	f.questItem("kill:goblin", 2)
	f.journalAction("pin:bond_alden_2")
	path := filepath.Join(t.TempDir(), "mid.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	book := g.openBook()
	if g.progress(book[len(book)-1]) != 2 || g.Pinned != "bond_alden_2" {
		t.Fatal("missing chapter progress")
	}
}
