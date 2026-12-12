package main

import (
	"path/filepath"
	"testing"
)

func TestHeritageHouses(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			h := d.Heritage
			if f.material(h.Reward).ID == "" {
				t.Fatal("unknown house reward")
			}
			plate := f.place(d.heritageID(3))
			if _, ok := f.heritageOption(plate); ok {
				t.Fatal("accessible outside homeland")
			}
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			if len(f.mesh.route(f.anchor(), plate.point)) == 0 {
				t.Fatal("disconnected")
			}
			// Start beside the branch and physically walk through the opening.
			entry := plate.sub(h.mul(4.2))
			f.warp(entry)
			left := f.place(d.heritageID(0))
			rear := f.place(d.heritageID(1))
			if f.mesh.clear(rear.point, rear.add(h.mul(.96))) {
				t.Fatal("road crosses the rear wall")
			}
			if f.mesh.clear(left.point, entry) {
				t.Fatal("wall leak")
			}
			use(t, f, plate.ID)
			if !f.near(plate) {
				t.Fatal("missed plaque", f.anchor(), f.Progress.Message)
			}
			start := f.count(h.Reward)
			cash := f.Gold
			var moves []int
			switch h.Mode {
			case "sequence":
				use(t, f, d.heritageID(h.Pattern[0]))
				use(t, f, d.heritageID(h.Pattern[2]))
				if f.heritageState(d).Values != [3]int{} {
					t.Fatal("wrong order did not reset")
				}
				moves = h.Pattern[:]
			case "links":
				v := h.Pattern
				for i := range v {
					if v[i] == 0 {
						moves = append(moves, i)
						if i < 2 {
							v[i+1] ^= 1
						}
					}
				}
			case "dials":
				for i, n := range h.Pattern {
					for range n {
						moves = append(moves, i)
					}
				}
			}
			path := filepath.Join(t.TempDir(), "house.json")
			reload := func() {
				before := *f.heritageState(d)
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				b, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if before != *b.heritageState(d) || b.anchor().dist(f.anchor()) > .01 {
					t.Fatal("save drift")
				}
				f = b
			}
			for i, move := range moves {
				use(t, f, d.heritageID(move))
				if !f.near(f.place(d.heritageID(move))) {
					t.Fatal("unreachable control", move, f.anchor(), f.Progress.Message)
				}
				if i == 0 {
					reload()
				}
			}
			reload()
			if !localCard(t, f.frame(false)).Technique.Learned {
				t.Fatal("restored house failed to teach regional technique")
			}
			if !f.heritageState(d).Complete || f.count(h.Reward) != start+2 || f.Gold != cash+8 {
				t.Fatal("reward", f.heritageState(d), f.Progress.Message)
			}
			use(t, f, d.heritageID(moves[len(moves)-1]))
			use(t, f, plate.ID)
			if f.count(h.Reward) != start+2 || f.Gold != cash+8 || f.Chapters[d.ID] != 0 || !f.near(plate) {
				t.Fatal("replay or exit")
			}
		})
	}
}
