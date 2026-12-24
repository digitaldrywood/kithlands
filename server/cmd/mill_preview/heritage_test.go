package main

import (
	"os"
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

func TestHeritageClearance(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			h := d.Heritage.point
			room := f.place(d.heritageID(3)).add(h.mul(4.35)).sub(point{-h.Z, h.X}.mul(.94))
			at := func(x, z float64) point { return room.add(point{-h.Z, h.X}.mul(x)).sub(h.mul(z)) }
			previous := room
			for i, old := range []point{at(-4.85, .9), at(0, -3.85), at(4.85, .9)} {
				site := f.place(d.heritageID(i))
				f.warp(room)
				if site.Handle == nil || f.near(site) {
					t.Fatalf("control %d reachable from room center or missing its handle", i)
				}
				edge, _ := f.mesh.project(old)
				if old.dist(edge) < .5 || f.mesh.clear(room, old) {
					t.Fatalf("can enter pedestal %d at %v", i, old)
				}
				for _, next := range f.mesh.route(previous, site.point) {
					if !f.mesh.clear(previous, next) {
						t.Fatalf("route crosses furniture %v to %v", previous, next)
					}
					previous = next
				}
				if previous.dist(site.point) > .001 {
					t.Fatalf("cannot stand at control %d", i)
				}
				f.warp(previous)
				pathToHandle := f.groundRoute(*site.Handle)
				if len(pathToHandle) == 0 || pathToHandle[len(pathToHandle)-1].dist(site.point) > .1 {
					t.Fatalf("ground route misses console %d at %v", i, pathToHandle)
				}
				f.warp(old)
				if dir := os.Getenv("KITHLANDS_PEDESTAL_SAVES"); dir != "" && i == 1 {
					if err := f.save(filepath.Join(dir, d.ID+".json")); err != nil {
						t.Fatal(err)
					}
				}
				path := filepath.Join(t.TempDir(), "inside.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				b, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				for _, member := range b.Members {
					if member.dist(edge) > .001 {
						t.Fatalf("old save still inside control %d at %v", i, member)
					}
				}
				if !b.near(site) {
					t.Fatalf("cannot reach control %d after reload", i)
				}
			}
			for _, x := range []float64{-3.59, 3.59} {
				if f.mesh.clear(at(x, 0), at(x, -3.95)) {
					t.Fatal("walked through relic shelf")
				}
			}
			for _, x := range []float64{-.76, 0, .76} {
				if f.mesh.clear(at(x, 0), at(x, -2.97)) {
					t.Fatal("walked through moving machinery")
				}
			}
		})
	}
}
