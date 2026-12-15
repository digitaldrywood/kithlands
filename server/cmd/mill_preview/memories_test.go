package main

import (
	"path/filepath"
	"slices"
	"strings"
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
					work := func() {
						switch {
						case len(q.Patrols) > 0:
							for i := range q.Goal {
								f.questKill(f.foe(q.Patrols[i%2]))
							}
						case q.Event != "":
							f.questItem(q.Event, q.Goal)
						default:
							f.give(q.Item, q.Goal)
						}
					}
					work()
					f.warp(f.place(q.NPC).point)
					if f.progress(q) != 0 || f.questAction("quest:"+id) || !f.openQuestHost(q.NPC) {
						t.Fatal("credited before acceptance or missing host", id)
					}
					f.reply("reply:topic:" + id)
					offer := f.conversation()
					if offer == nil || offer.Selected != id || offer.Errand.Status != "offer" || !strings.Contains(offer.Clue, h.Name) {
						t.Fatal("missing companion offer", id, offer)
					}
					f.reply("reply:accept:" + id)
					if f.Pinned != id || f.questAction("quest:accept:"+id) {
						t.Fatal("acceptance failed or repeated", id)
					}
					if q.Event != "" {
						f.Lineup[0] = ""
						work()
						if f.progress(q) != 0 {
							t.Fatal("credited absent companion")
						}
						f.Lineup[0] = h.ID
						if len(q.Patrols) > 0 {
							f.questItem(q.Event, q.Goal)
							if f.progress(q) != 0 {
								t.Fatal("credited generic kill", id)
							}
						}
						work()
					}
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
					f.reply("reply:complete:" + id)
					card := f.conversation()
					if card == nil || !card.Solved || !strings.Contains(card.Clue, q.Coda) || card.Errand.Item != f.Recent[0].Loot || f.questAction(row.Action) || f.Pinned != "" {
						t.Fatal("claim or duplicate", id)
					}
					if chapter == 3 {
						if card.Errand.Work != "" || len(card.Replies) != 0 {
							t.Fatal("unexpected follow-up after last chapter")
						}
					} else {
						book := f.openBook()
						next := book[len(book)-1]
						if !strings.Contains(card.Errand.Work, next.Name) || !strings.Contains(card.Errand.Work, f.place(next.NPC).Name) || f.hostStatus(next) != "offer" {
							t.Fatal("missing or auto-accepted follow-up", id, card.Errand.Work)
						}
						start := f.anchor()
						f.reply("reply:track:" + next.ID)
						if f.Pinned != next.ID || f.hostStatus(next) != "offer" || f.conversation() != nil || f.anchor() != start || len(f.path) > 0 {
							t.Fatal("tracking must only pin the next lead", id)
						}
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
	if !f.questAction("quest:accept:bond_alden_0") || !f.questAction("quest:bond_alden_0") {
		t.Fatal("first claim")
	}
	f.Marks["memory:bond_alden_2"] = 2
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
	q := book[len(book)-1]
	g.questKill(g.foe(q.Patrols[1]))
	g.questKill(g.foe(q.Patrols[1]))
	if g.progress(q) != 3 || g.hostStatus(q) != "active" {
		t.Fatal("legacy progress lost or quota exceeded")
	}
	g.questKill(g.foe(q.Patrols[0]))
	g.questKill(g.foe(q.Patrols[0]))
	if g.hostStatus(q) != "ready" {
		t.Fatal("could not finish migrated hunt")
	}
}
