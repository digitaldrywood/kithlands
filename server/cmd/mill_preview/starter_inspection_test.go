package main

import "testing"

func TestVeteranOpeningReward(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	for _, d := range f.storyDefs {
		if f.unlocked(d.ID) {
			continue
		}
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		first := d.stepID(0)
		f.warp(f.place(first).point)
		f.advanceStory(first, false)
		card := f.conversation()
		if f.activeLevel() != 1 || card == nil || card.Errand == nil || card.Errand.XP != 2 {
			t.Fatal("expected company reward for a new recruit", f.activeLevel(), card)
		}
		f.HideObjective = true
		f.reply("reply:opening:" + d.ID)
		if f.Progress.Message != "Quest accepted • "+d.Name {
			t.Fatal("hidden objective should confirm only the quest name", f.Progress.Message)
		}
		return
	}
	t.Fatal("missing recruit with an opening conversation")
}

func checkStandClearance(t *testing.T, f *fieldSession, id string, s fieldSite) *fieldSession {
	t.Helper()
	b := s.Solid
	if b == nil || b.inside(s.point) {
		t.Fatal("missing obstacle or obstructed interaction point", s)
	}
	a, z := b.point.add(point{-1.5, 0}), b.point.add(point{1.5, 0})
	for _, rider := range []string{"", id} {
		f.rider = rider
		m := f.travelMesh()
		if m.clear(a, z) || m.slide(a, z.sub(a)) != a {
			t.Fatal("can cross solid prop", rider)
		}
		path := m.route(a, z)
		last := a
		for _, next := range path {
			if !m.clear(last, next) {
				t.Fatal("obstructed detour", path)
			}
			last = next
		}
		if last != z {
			t.Fatal("detour did not reach destination", path)
		}
	}
	f.rider = ""
	for _, at := range []point{a, z, s.point, b.point.add(point{0, -1.4})} {
		f.Members[f.Leader] = at
		if !f.near(s) {
			t.Fatal("unreachable face", at, b)
		}
	}
	f.Members[f.Leader] = b.point
	restored := reloadOrders(t, f)
	if restored.anchor() == b.point || !restored.mesh.clear(restored.anchor(), restored.anchor()) || !restored.near(s) {
		t.Fatal("old save trapped inside prop", restored.anchor(), b)
	}
	return restored
}

func TestHomecomingStandClearance(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Chronicle.Route[homecoming-fieldwork] != 0 {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			s := f.place(d.stepID(homecoming))
			checkStandClearance(t, f, d.ID, s)
			if !f.mesh.clear(d.Start, s.point) {
				t.Fatal("arrival cannot reach hand-in directly", d.Start, s.point)
			}
		})
	}
}

func TestOpeningClearance(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Opening.Clearance == nil {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			s := f.place(d.stepID(0))
			restored := checkStandClearance(t, f, d.ID, s)
			if !restored.frame(false).Story.Offer {
				t.Fatal("opening offer missing after reload")
			}
			use(t, restored, s.ID)
			if card := restored.conversation(); card == nil || card.Name != s.Name {
				t.Fatal("missing inspection after reload", card)
			}
		})
	}
}

func TestStarterInspection(t *testing.T) {
	for _, story := range fresh(t).storyDefs {
		t.Run(story.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + story.ID})
			f.events = nil
			f.advanceStory(story.stepID(2), false)
			if len(f.events) != 0 {
				t.Fatalf("out-of-order inspection %+v", f.events)
			}
			first := story.stepID(0)
			if !f.frame(false).Story.Offer {
				t.Fatal("origin must begin with an offer")
			}
			s := f.place(first)
			if s.Landmark == "" || s.Landmark != story.Opening.Landmark || f.place(story.stepID(2)).Landmark != "" {
				t.Fatal("opening landmark must identify only the first site", s)
			}
			f.warp(s.point)
			f.reply("reply:opening:" + story.ID)
			if f.Chapters[story.ID] != 0 || f.questHosts()[first] != "offer" {
				t.Fatal("opening advanced without a meeting")
			}
			f.advanceStory(first, false)
			card := f.conversation()
			if card == nil || card.Name != story.Opening.Speaker || card.Clue != story.Opening.Request || card.Errand == nil || card.Errand.Status != "offer" || len(f.events) != 1 || f.events[0].Kind != "council" {
				t.Fatal("missing opening offer", card)
			}
			f.reply("reply:" + card.Dismiss)
			f.reply("reply:opening:" + story.ID)
			if f.Chapters[story.ID] != 0 || f.conversation() != nil {
				t.Fatal("closed opening still active")
			}
			f.advanceStory(first, false)
			f.events = nil
			f.reply("reply:opening:unknown")
			if f.Chapters[story.ID] != 0 {
				t.Fatal("accepted another hero's offer")
			}
			f.reply("reply:opening:" + story.ID)
			f.reply("reply:opening:" + story.ID)
			if f.Progress.Message != "Quest accepted • "+card.Question || card.Question != f.currentStoryCard().Objective {
				t.Fatal("opening confirmation does not match the hunt", f.Progress.Message, card.Question)
			}
			if f.Chapters[story.ID] != 1 {
				t.Fatal("opening did not advance exactly once")
			}
			wantMarker := ""
			if story.Steps[0][0] == "npc" {
				wantMarker = "active"
			}
			if got := f.questHosts()[first]; got != wantMarker {
				t.Fatalf("opening marker after acceptance = %q, want %q", got, wantMarker)
			}
			if len(f.events) != 1 || f.events[0] != (fieldEvent{Kind: "inspect", Actor: "0", Target: first}) {
				t.Fatalf("expected a single cue at %s, got %+v", first, f.events)
			}
			f.events = nil
			f.advanceStory(first, false)
			f.advanceStory(story.stepID(1), true)
			for _, event := range f.events {
				if event.Kind == "inspect" {
					t.Fatalf("repeated site or combat emitted %+v", event)
				}
			}
		})
	}
}
