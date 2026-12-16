package main

import (
	"strings"
	"testing"
)

func TestNinthLiftGuidance(t *testing.T) {
	for _, companion := range []string{"", "rook", "mira"} {
		name, size := "alden", 1
		if companion != "" {
			name += "_" + companion
			size++
		}
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			if companion != "" {
				f.unlock(companion)
			}
			if f.Progress.Size != size {
				t.Fatal("expected an incomplete company", f.Lineup)
			}
			f.questItem("kill:boss", 1)
			f.Progress.BossWins = 1
			f.journalAction("pin:nettle")
			gate := f.place(lift)
			f.warp(gate.point)
			if e := f.foe("drowned"); e != nil {
				e.HP, e.Respawn = 0, 600
			}
			step := func(action string) *councilCard {
				t.Helper()
				at := f.anchor()
				v := pulse(f, fieldCommand{Action: action})
				if f.Lock != nil || f.inLock() || f.Pinned != "nettle" || f.anchor() != at || len(v.Path) != 0 || f.pending != "" {
					t.Fatalf("%s changed the rescue, tracking or position", action)
				}
				return v.Council
			}
			if _, ok := f.lockOption(gate); !ok {
				t.Fatal("cannot review rescue with a short party")
			}
			card := step("use:" + lift)
			if card == nil || card.Errand == nil || card.Quest != f.court.Dock.Name {
				t.Fatalf("missing lift review: %+v", card)
			}
			checkRoles := func(work string) {
				t.Helper()
				for i, h := range f.heroes[:3] {
					if strings.Contains(work, h.Role) != (f.roleIndex(i) < 0) {
						t.Fatalf("incorrect %s guidance for %v in %q", h.Role, f.Lineup, work)
					}
				}
			}
			checkRoles(card.Errand.Work)
			if len(card.Replies) != 1 || card.Replies[0].ID != "lock:decline" || card.Replies[0].Label != "Not now" {
				t.Fatalf("expected only Not now, got %+v", card.Replies)
			}
			step("reply:lock:accept")
			if step("reply:lock:decline") != nil {
				t.Fatal("lift review stayed open after declining")
			}
			step("reply:lock:accept")
			f.warp(f.place("warden").point)
			f.questItem("done:bells", 1)
			f.questItem("accepted:queen", 1)
			step("use:warden")
			receipt := step("reply:complete:queen")
			if !f.done("queen") || receipt == nil || receipt.Errand == nil || receipt.Errand.Status != "done" || len(receipt.Replies) != 0 {
				t.Fatalf("short party should receive recruitment guidance without tracking: %+v", receipt)
			}
			checkRoles(receipt.Errand.Work)
			step("reply:track:" + lockQuest)
		})
	}
}

func TestNinthQueenReceipt(t *testing.T) {
	f := partyAtLift(t)
	gate := f.anchor()
	f.warp(f.place("warden").point)
	f.questItem("done:bells", 1)
	f.questItem("accepted:queen", 1)
	f.journalAction("pin:nettle")
	step := func(action, pin string) *councilCard {
		t.Helper()
		at := f.anchor()
		v := pulse(f, fieldCommand{Action: action})
		if f.Pinned != pin || f.Lock != nil || f.anchor() != at || len(v.Path) != 0 || f.pending != "" {
			t.Fatalf("%s expected pin %q without acceptance or travel, got %q at %v", action, pin, f.Pinned, f.anchor())
		}
		return v.Council
	}
	card := step("use:warden", "nettle")
	if card == nil || card.Selected != "queen" || card.Errand == nil || card.Errand.Status != "ready" {
		t.Fatalf("missing Queen turn-in: %+v", card)
	}
	card = step("reply:complete:queen", "nettle")
	if !f.done("queen") || card == nil || card.Selected != "queen" || card.Errand == nil || card.Errand.Status != "done" || len(card.Replies) != 1 || card.Replies[0].ID != "track:"+lockQuest {
		t.Fatalf("missing optional lift tracking: %+v", card)
	}
	if step("reply:track:"+lockQuest, lockQuest) != nil {
		t.Fatal("tracking left receipt open")
	}
	f.warp(gate)
	openLiftOffer(t, f)
	step("pin:nettle", "nettle")
	if step("reply:lock:decline", "nettle") != nil {
		t.Fatal("decline left offer open")
	}
	step("reply:lock:accept", "nettle")
	acceptLiftOffer(t, f)
	run := *f.Lock
	pulse(f, fieldCommand{Action: "reply:lock:decline"})
	if f.Lock == nil || *f.Lock != run || run.PreviousPin != "nettle" || f.Pinned != lockQuest || f.anchor() != gate || f.inLock() {
		t.Fatal("late decline changed the accepted rescue")
	}
}
