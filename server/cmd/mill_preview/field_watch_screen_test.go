package main

import (
	"encoding/json"
	"math"
	"testing"
)

func TestWatchShiftScreen(t *testing.T) {
	f := fresh(t)
	f.Visiting = "alden"
	f.questItem("done:shift_knots", 1)
	f.questItem("done:shift_green", 1)
	if f.watchScreen() != nil {
		t.Fatal("screen shown before accepting the rescue")
	}
	f.questItem("accepted:shift_signal", 1)
	parked := f.watchScreen()
	if parked == nil || parked.Stage != "parked" || parked.Fen != f.place("shift_screen").point {
		t.Fatal("missing Fen or parked screen", parked)
	}
	q, _ := f.watchCurrent()
	stage := parked.Stage
	for i, step := range q.Steps {
		f.Marks["work:"+q.ID] = i
		s := f.watchScreen()
		if s == nil || s.Fen != parked.Fen {
			t.Fatal("Fen moved before turn-in", i, s)
		}
		if step.Bat != "" {
			f.prepareWatchBats()
			bat := f.foe(step.Bat)
			if bat == nil {
				t.Fatal("missing river bat", step.Bat)
			}
			if s.Stage == stage || s.dist(closestOnSegment(s.Fen, bat.point, s.point)) > .05 {
				t.Fatal("screen did not move between Fen and the bat", s, bat.point)
			}
			normal := point{X: math.Sin(s.Yaw), Z: math.Cos(s.Yaw)}
			if normal.dist(s.Fen.toward(bat.point, 1).sub(s.Fen)) > .01 {
				t.Fatal("screen faces away from the dive", s)
			}
			stage = s.Stage
		} else if stage != s.Stage {
			t.Fatal("screen moved without a placement", i, s)
		}
	}
	f.questItem("done:shift_signal", 1)
	s := f.watchScreen()
	if s == nil || s.Stage != "returned" || s.Fen == parked.Fen || s.Fen.dist(f.place("shift_lantern").point) > 2 || s.point != parked.point {
		t.Fatal("Fen did not return to the lantern", s)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var decoded watchScreen
	if err := json.Unmarshal(raw, &decoded); err != nil || decoded != *s {
		t.Fatalf("watch state lost in transit: %s, %v", raw, err)
	}
	f.Visiting = ""
	if f.watchScreen() != nil {
		t.Fatal("screen leaked outside the Weir")
	}
}
