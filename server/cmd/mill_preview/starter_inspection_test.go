package main

import "testing"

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
			f.advanceStory(first, false)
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
