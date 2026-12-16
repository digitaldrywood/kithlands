package main

import (
	"slices"
	"strings"
	"testing"
)

func checkTurnInGear(t *testing.T, f *fieldSession, offer *errandDetails, id string, awarded fieldItem) {
	t.Helper()
	hero := f.hero(id)
	gear := f.fittedFor(awarded, hero)
	kit := f.rewardLoadout(hero)
	if offer.Slot != gear.Slot || offer.ArmorType != gear.ArmorType || offer.Form != gear.Form || offer.Role != gear.Role {
		t.Fatal("preview doesn't match awarded gear type", offer.Item)
	}
	if gear.Affix == "" || offer.Item != gear.Rarity+" "+gear.Name || offer.Icon != gear.Icon {
		t.Fatalf("preview %q differs from awarded %s %s", offer.Item, gear.Rarity, gear.Name)
	}
	for _, detail := range []string{hero.Name, f.slotLabel(gear.Slot), rewardComparison(f.comparison(gear, &kit))} {
		if !strings.Contains(offer.Bonus, detail) {
			t.Fatalf("missing %q in %q", detail, offer.Bonus)
		}
	}
}

func TestNinthDockCompass(t *testing.T) {
	f := partyAtLift(t)
	f.questItem("bells", 2)
	f.Lock = &lockRun{Phase: "return", Leg: 3, Captains: f.Lineup, PreviousPin: "nettle"}
	f.Pinned = lockQuest
	at := f.place(dock).point
	f.warp(at)
	if !slices.ContainsFunc(f.frame(false).Quests, func(q journalEntry) bool {
		return q.ID == lockQuest && q.Ready && q.TurnIn == f.court.Dock.Captain && q.Action == "use:"+dock
	}) {
		t.Fatal("journal missing captain at final turn-in")
	}
	serial, count := f.Serial, len(f.Equipment)
	original := f.lockCard()
	leader := (f.Leader + 1) % f.Progress.Size
	pulse(f, fieldCommand{Leader: &leader})
	ready := f.lockCard()
	if original == nil || original.Errand == nil || ready == nil || ready.Errand == nil || f.Leader != leader || ready.Errand.Item == original.Errand.Item || f.Serial != serial || len(f.Equipment) != count {
		t.Fatal("changing leaders must update the dock preview without rolling loot")
	}
	piece := f.questPiece(lockQuest, "")
	if f.questHosts()[dock] != "ready" || ready == nil || ready.Errand == nil || ready.Errand.Status != "ready" || ready.Errand.Icon != piece.Icon || !strings.Contains(ready.Errand.Item, piece.Name) {
		t.Fatalf("missing dock reward preview %+v", ready)
	}
	gold := f.Gold
	v := pulse(f, fieldCommand{Action: "reply:lock:claim"})
	if !f.done(lockQuest) || v.Pinned != "nettle" || f.anchor() != at || !f.inLock() {
		t.Fatal("claim must restore the previous pin and leave the party at the dock")
	}
	if f.Serial != serial+1 || len(f.Equipment) != count+1 {
		t.Fatal("expected one dock prize")
	}
	checkTurnInGear(t, f, ready.Errand, f.Lineup[leader], f.Equipment[count])
	next := f.court.Dock.Homecoming[0]
	card := v.Council
	if card == nil || !card.Solved || card.Selected != lockQuest || card.Errand == nil || card.Errand.Status != "done" || !strings.Contains(card.Errand.Work, next.Name) || len(card.Replies) != 1 || card.Replies[0].ID != "track:"+next.ID {
		t.Fatalf("missing next quest on receipt %+v", card)
	}
	v = pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID})
	if v.Council != nil {
		t.Fatal("tracking should dismiss the receipt")
	}
	check := func(dest string) {
		t.Helper()
		if v.Pinned != next.ID || f.Marks["accepted:"+next.ID] != 0 || f.pending != "" || len(v.Path) != 0 {
			t.Fatal("tracking changed movement or accepted the offer", v.Pinned)
		}
		for _, q := range v.Quests {
			if q.ID == next.ID {
				if !q.Offer || q.Action != "use:"+dest || !strings.Contains(q.Objective, f.place(next.NPC).Name) {
					t.Fatalf("wrong homecoming destination %+v", q)
				}
				return
			}
		}
		t.Fatal("missing homecoming offer")
	}
	check(surface)
	f.reply("reply:lock:claim")
	if f.Gold != gold+ready.Errand.Gold || f.questHosts()[dock] == "ready" {
		t.Fatal("dock must pay exactly once and clear the turn-in marker")
	}
	if f.anchor() != at || !slices.Contains(v.Available, surface) || !f.remoteQuestAction("use:"+surface) {
		t.Fatal("expected manual return lift from the dock")
	}
	if v.Flotilla == nil || v.Flotilla.Phase != "done" || v.Flotilla.Arrived != 3 || v.Flotilla.Site != surface {
		t.Fatalf("missing returned crews %+v", v.Flotilla)
	}
	for _, q := range v.Quests {
		if !q.Done && (q.Action != "use:"+surface || q.Label != f.court.Dock.Exit) {
			t.Fatalf("unreachable journal target %+v", q)
		}
	}
	pulse(f, fieldCommand{Go: true, point: f.place(surface).point})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if f.remoteQuestAction("use:" + surface) {
		t.Fatal("local lift unavailable")
	}
	v = pulse(f, fieldCommand{Action: "use:" + surface})
	if f.anchor() != f.quarryLanding.point || v.Combat || v.Flotilla != nil || f.inLock() {
		t.Fatal("manual exit did not return to the quarry")
	}
	check(next.NPC)
}
