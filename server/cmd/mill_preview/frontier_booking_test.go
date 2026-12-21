package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFrontierPrompts(t *testing.T) {
	f := tideParty(t)
	f.Rescue = rescueState{Active: true, Secured: map[string]bool{}}
	for i, stage := range f.rescue.Stages[:f.rescue.Boundary] {
		f.Rescue.Index = i
		view := func(near bool) rescueView {
			var frame fieldFrame
			if near {
				frame.Nearby = []fieldOption{{ID: stage.ID}}
			}
			f.frontierFrame(&frame)
			return frame.Frontier
		}
		if got := view(false).Label; got != "Track objective" {
			t.Fatal(stage.ID, "distant prompt", got)
		}
		for _, id := range append(slices.Clone(stage.Wardens), stage.Patrol) {
			if id == "" {
				continue
			}
			if got := view(true).Label; !strings.HasPrefix(got, "Engage ") {
				t.Fatal(stage.ID, "guarded prompt", got)
			}
			f.Rescue.Secured[id] = true
		}
		if got := view(true); got.Label != stage.Prompt || got.Action != "use:"+stage.ID || stage.Prompt == "" {
			t.Fatal(stage.ID, "cleared prompt", got.Label, got.Action)
		}
	}
	f.Rescue.Ready = true
	if got := f.frontierPrompt(f.frontierStage()); got != "Review reward" {
		t.Fatal("turn-in prompt", got)
	}
}

func TestFrontierWork(t *testing.T) {
	f := tideParty(t)
	f.Rescue = rescueState{Active: true, Secured: map[string]bool{}}
	work := map[string]string{"cf06": "mine", "cf10": "mine", "cf12": "forge", "cf17": "craft"}
	for i, stage := range f.rescue.Stages[:f.rescue.Boundary] {
		if stage.Seconds == 0 {
			continue
		}
		f.Rescue.Index = i
		f.Rescue.Channel = stage.Seconds
		var active, idle fieldFrame
		f.frontierFrame(&active)
		f.Rescue.Channel = 0
		f.frontierFrame(&idle)
		if active.Frontier.Work != work[stage.ID] || active.Gathering != stage.ID || idle.Frontier.Work != "" {
			t.Fatalf("%s work while active %q, while idle %q", stage.ID, active.Frontier.Work, idle.Frontier.Work)
		}
		if active.Frontier.Work != "" {
			f.warp(f.place(stage.ID).point)
			f.Rescue.Channel = .05
			f.events = nil
			f.frontierTick(.1)
			if len(f.events) == 0 || f.events[0].Target != stage.ID || f.events[0].Label != active.Frontier.Work {
				t.Fatalf("%s completion did not match %s", stage.ID, active.Frontier.Work)
			}
		}
		delete(work, stage.ID)
	}
	if len(work) != 0 {
		t.Fatal("missing timed work", work)
	}
}

func TestFrontierRepeatedUse(t *testing.T) {
	f := tideParty(t)
	f.Rescue = rescueState{Active: true, Index: 1, Secured: map[string]bool{}}
	stage := f.frontierStage()
	f.Rescue.Secured[stage.Patrol] = true
	checkRepeatedUse(t, f, f.place(stage.ID))
	if f.Rescue.Index != 2 || f.Rescue.Channel != 0 {
		t.Fatal("repeated input should sound the horn once", f.Rescue)
	}
}

func TestFrontierBooking(t *testing.T) {
	for _, trip := range []struct {
		name, depart, other, wrongDeparture string
	}{
		{"rescue", "frontier:go", "voyage", "frontier:reckoning"},
		{"voyage", "frontier:reckoning", "rescue", "frontier:go"},
	} {
		t.Run(trip.name, func(t *testing.T) {
			f := tideParty(t)
			voyage := trip.name == "voyage"
			if !voyage {
				f.Rescue = rescueState{}
				f.take(f.rescue.Reward.ID, 1)
			}
			index, camp := f.Rescue.Index, f.anchor()
			accept, cancel := "frontier:accept:"+trip.name, "frontier:cancel:"+trip.name
			stay := func(action string) rescueView {
				t.Helper()
				before := f.anchor()
				v := pulse(f, fieldCommand{Action: action})
				if f.Rescue.Active || f.Rescue.Reckoning || f.Rescue.Index != index || f.anchor() != before || len(v.Path) != 0 || len(f.path) != 0 || f.pending != "" {
					t.Fatalf("%q changed the expedition or started travel at %v: %+v", action, before, f.Rescue)
				}
				return v.Frontier
			}
			preview := func(action, want string) {
				t.Helper()
				view := stay(action)
				if !strings.Contains(view.Objective, "Rescue tab") || strings.Contains(view.Objective, "to accept") != (want == accept) || strings.Contains(view.Objective, "to depart") != (want == trip.depart) {
					t.Fatalf("wrong next step at camp: %s", view.Objective)
				}
				wantCancel := ""
				if want == trip.depart {
					wantCancel = cancel
				}
				if !view.Available || view.Level != 10 || view.Action != want || view.Offer != (want == accept) || view.Accepted != (want == trip.depart) || view.Cancel != wantCancel {
					t.Fatalf("%q expected %q at camp, got %+v", action, want, view)
				}
			}
			preview("", accept)
			preview(trip.depart, accept)
			preview(cancel, accept)
			preview("frontier:accept:"+trip.other, accept)
			f.Progress.BossWins = 0
			if stay(accept).Available {
				t.Fatal("offered an expedition before defeating the Queen")
			}
			f.Progress.BossWins = 1
			f.Progress.Size = 2
			if stay(accept).Available {
				t.Fatal("offered an expedition to a short party")
			}
			f.Progress.Size = 3
			outside := f.place("warden").point
			f.warp(outside)
			if view := stay(accept); !strings.Contains(view.Objective, "Return to camp") {
				t.Fatal("missing camp directions", view.Objective)
			}
			f.warp(camp)
			preview("", accept)
			preview(accept, trip.depart)
			preview(accept, trip.depart)
			preview("frontier:cancel:"+trip.other, trip.depart)
			preview(trip.wrongDeparture, trip.depart)
			preview(cancel, accept)
			preview(trip.depart, accept)
			preview(accept, trip.depart)
			file := filepath.Join(t.TempDir(), "expedition.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			preview("", trip.depart)
			f.warp(outside)
			if v := stay(trip.depart); !v.Accepted || v.Cancel != cancel {
				t.Fatal("remote departure lost the booking")
			}
			if v := stay(cancel); v.Accepted || v.Cancel != "" {
				t.Fatal("remote cancellation retained the booking")
			}
			f.warp(camp)
			preview("", accept)
			preview(accept, trip.depart)
			f.Progress.BossWins = 0
			stay(trip.depart)
			f.Progress.BossWins = 1
			preview("", trip.depart)
			pulse(f, fieldCommand{Action: trip.depart})
			for _, action := range []string{"", accept, cancel, trip.depart} {
				v := pulse(f, fieldCommand{Action: action})
				if !f.Rescue.Active || f.Rescue.Booked || f.Rescue.Index != index || f.Rescue.Reckoning != voyage || !f.near(f.place(f.frontierCheckpoint())) || v.Frontier.Offer {
					t.Fatalf("invalid expedition after departure and %q: %+v", action, f.Rescue)
				}
			}
		})
	}
}

func TestFrontierResumeWithoutBooking(t *testing.T) {
	for _, depart := range []string{"frontier:go", "frontier:reckoning"} {
		t.Run(depart, func(t *testing.T) {
			f := tideParty(t)
			if depart == "frontier:go" {
				f.Rescue.Index = 1
				f.take(f.rescue.Reward.ID, 1)
			} else {
				f.Rescue.Reckoning = true
			}
			index, voyage := f.Rescue.Index, f.Rescue.Reckoning
			for _, action := range []string{"", "frontier:cancel:rescue", "frontier:cancel:voyage"} {
				v := pulse(f, fieldCommand{Action: action})
				if v.Frontier.Offer || !v.Frontier.Accepted || v.Frontier.Cancel != "" || v.Frontier.Action != depart || f.Rescue.Active || f.Rescue.Index != index || f.Rescue.Reckoning != voyage {
					t.Fatalf("lost suspended expedition after %q: %+v", action, v.Frontier)
				}
			}
			pulse(f, fieldCommand{Action: depart})
			if !f.Rescue.Active || f.Rescue.Index != index || f.Rescue.Reckoning != voyage || !f.near(f.place(f.frontierCheckpoint())) {
				t.Fatalf("failed to resume at checkpoint: %+v", f.Rescue)
			}
		})
	}
}
