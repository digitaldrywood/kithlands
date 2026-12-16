package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestWaysideWalk(t *testing.T) {
	base := fresh(t)
	var world struct{ Trails []trailCard }
	if err := json.Unmarshal(base.raw, &world); err != nil || len(world.Trails) != len(base.storyDefs) {
		t.Fatal("missing trail guides", err)
	}
	for region, card := range world.Trails {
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
			other := world.Trails[(region+1)%len(world.Trails)]
			for step := range card.Stops {
				i := len(card.Stops) - 1 - step
				if card.ID == "sol" {
					i = step
				}
				stop := card.Stops[i]
				action := fieldCommand{Action: "examine:" + card.ID + ":" + strconv.Itoa(i)}
				seen := f.Marks[key]
				if f.anchor().dist(stop.point) <= 1.9 {
					t.Fatalf("expected to start away from %s", stop.Name)
				}
				pulse(f, action)
				if f.Marks[key] != seen || len(f.path) != 0 {
					t.Fatalf("remote inspection awarded credit or started travel to %s", stop.Name)
				}
				f.path = f.mesh.route(f.anchor(), stop.point)
				for n := 0; n < 1000 && len(f.path) > 0; n++ {
					f.move(.05)
				}
				if f.anchor().dist(stop.point) > .01 || f.Marks[key] != seen {
					t.Fatalf("expected to reach %s without credit, at %v with mask %b", stop.Name, f.anchor(), f.Marks[key])
				}
				near := func() bool {
					return slices.ContainsFunc(f.frame(false).Nearby, func(o fieldOption) bool {
						return o.ID == action.Action && o.Mark != nil && *o.Mark == stop.point && o.Label == "Examine "+stop.Name
					})
				}
				if !near() {
					t.Fatalf("no Examine prompt at %s", stop.Name)
				}
				pulse(f, fieldCommand{Action: "examine:" + other.ID + ":0"})
				if f.Marks[key] != seen || f.Marks["trail:"+other.ID] != 0 {
					t.Fatalf("wrong homeland accepted at %s", stop.Name)
				}
				foe := f.Foes[0]
				f.Foes[0].Chasing = true
				if near() {
					t.Fatalf("combat prompt at %s", stop.Name)
				}
				pulse(f, action)
				f.Foes[0] = foe
				if f.Marks[key] != seen {
					t.Fatalf("examined %s during combat", stop.Name)
				}
				want := seen | (1 << i)
				if got := pulse(f, action).Trails[card.ID].Seen; got != want {
					t.Fatalf("examining %s gave mask %b, want %b", stop.Name, got, want)
				}
				pulse(f, action)
				if f.Marks[key] != want || near() {
					t.Fatalf("duplicate examination at %s changed clues", stop.Name)
				}
				reload()
				if step == 0 {
					cmd(w.Correct)
					if f.manualBonus(w.Trade) != 0 || f.Marks["manual:"+card.ID] != 0 {
						t.Fatal("partial set read")
					}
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
