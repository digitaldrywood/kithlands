package main

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"
)

func TestWaysideWalk(t *testing.T) {
	base := fresh(t)
	var world struct{ Trails []trailCard }
	if err := json.Unmarshal(base.raw, &world); err != nil || len(world.Trails) != len(base.storyDefs) {
		t.Fatal("missing trail guides", err)
	}
	for _, card := range world.Trails {
		t.Run(card.ID, func(t *testing.T) {
			f := fresh(t)
			d := f.story(card.ID)
			w := d.Wayside
			if len(card.Stops) != len(w.stops) {
				t.Fatal("missing notes")
			}
			before := f.practiceXP(w.Trade, 2)
			key := "trail:" + d.ID
			cmd := func(index int) fieldFrame { return pulse(f, fieldCommand{Action: key + ":" + strconv.Itoa(index)}) }
			cmd(w.Correct)
			if f.Marks[key] != 0 || f.manualBonus(w.Trade) != 0 {
				t.Fatal("remote guess opened a trail")
			}
			reload := func() {
				path := filepath.Join(t.TempDir(), "expedition.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if g.Marks[key] != f.Marks[key] {
					t.Fatal("clues lost on reload")
				}
				f = g
			}
			pulse(f, fieldCommand{Action: "story:" + card.ID})
			// Move using the same route and movement tick as regular play, in reverse
			// journal order. Do not run unrelated combat during the navigation check.
			for step := range card.Stops {
				i := len(card.Stops) - 1 - step
				// The last Sol stop lies directly behind both others. Start at the nearer one.
				if card.ID == "sol" {
					i = step
				}
				dest := card.Stops[i].point
				f.path = f.mesh.route(f.anchor(), dest)
				for n := 0; n < 1000 && len(f.path) > 0; n++ {
					f.move(.05)
				}
				if f.anchor().dist(dest) > .01 || f.Marks[key]&(1<<i) == 0 {
					t.Fatalf("missed %s at %v, ended at %v", card.Stops[i].Name, dest, f.anchor())
				}
				seen := f.Marks[key]
				f.direction = point{1, 0}
				f.move(.05)
				f.direction = point{}
				if seen != f.Marks[key] {
					t.Fatal("duplicate visit")
				}
				if step == 0 {
					cmd(w.Correct)
					if f.manualBonus(w.Trade) != 0 || f.Marks["manual:"+card.ID] != 0 {
						t.Fatal("partial set read")
					}
					reload()
				}
			}
			if f.Chapters[card.ID] != 0 || f.Marks[key] != w.full() {
				t.Fatal("unexpected story progress")
			}
			pulse(f, fieldCommand{Action: "story:leave"})
			cmd(0)
			wrong := cmd(3 - w.Correct).Trails[card.ID]
			if wrong.Solved || wrong.Reply != w.Hint || f.practiceXP(w.Trade, 2) != before {
				t.Fatal("wrong answer", wrong)
			}
			correct := cmd(w.Correct).Trails[card.ID]
			if !correct.Solved || correct.Reply != w.Finish {
				t.Fatal("no conclusion", correct)
			}
			reload()
			n := len(f.Recent)
			cmd(w.Correct)
			if len(f.Recent) != n || n == 0 || f.Recent[0].Name != w.Title || f.practice(w.Trade, 2) != before+1 {
				t.Fatal("manual changed after reload or repeated claim")
			}
		})
	}
}
