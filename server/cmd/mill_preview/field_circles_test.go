package main

import (
	"path/filepath"
	"strconv"
	"testing"
)

func TestCircleWatches(t *testing.T) {
	for id, c := range fresh(t).almanac.Circles {
		t.Run(id, func(t *testing.T) {
			for pick := 1; pick <= 2; pick++ {
				f := fresh(t)
				center := f.almanac.Places[id].center
				for _, offset := range []float64{-1.15, 0, 1.15} {
					p := center.add(c.point).add(point{offset, 0})
					if !f.mesh.clear(center, p) {
						t.Fatalf("blocked gathering %s %v from %v", id, p, center)
					}
				}
				if f.hero(id).ID != "" {
					pulse(f, fieldCommand{Action: "story:" + id})
				} else {
					f.warp(center)
				}
				command := func(s string) skyReport { return pulse(f, fieldCommand{Action: "sky:" + s}).Sky }
				visit := "circle:" + id + ":"
				now := command(f.almanac.Watches[c.Begin].Name)
				if now.Place != id || !now.Gather || now.Watch != c.Begin {
					t.Fatalf("missing neighbours %+v", now)
				}
				if f.almanac.Places[id].Meeting == "" {
					t.Fatal("missing return location")
				}
				f.path = []point{center.add(point{4, 0})}
				pulse(f, fieldCommand{TalkPlace: "other"})
				if len(f.path) == 0 {
					t.Fatal("stale conversation cancelled the current route")
				}
				f.pending = "bench"
				at := f.anchor()
				pulse(f, fieldCommand{TalkPlace: id})
				if len(f.path) != 0 || f.pending != "" || f.anchor() != at {
					t.Fatal("kept walking through the conversation")
				}
				before := f.Gold
				command("circle:other:1")
				command(visit + "3")
				f.Foes[0].Chasing = true
				f.skyAction(visit + "1")
				f.Foes[0].Chasing = false
				if f.Recollections[id] != 0 {
					t.Fatal("accepted invalid offer")
				}
				command(visit + strconv.Itoa(pick))
				command(visit + strconv.Itoa(3-pick))
				command(visit + "return")
				if f.Recollections[id] != pick || f.Gold != before {
					t.Fatal("changed choice or early reward")
				}
				file := filepath.Join(t.TempDir(), "circle.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				command(f.almanac.Watches[c.End].Name)
				command(visit + "return")
				command(visit + "return")
				if f.Recollections[id] != -pick || f.Gold != before+f.almanac.Reward {
					t.Fatalf("bad return %+v", f.skyReport())
				}
				f.warp(point{199, -100})
				if f.skyReport().Gather {
					t.Fatal("remote access")
				}
			}
		})
	}
}
func TestCircleSaveValidation(t *testing.T) {
	f := fresh(t)
	for _, id := range []string{"", "vale", "nobody"} {
		for i := -3; i <= 3; i++ {
			ok := f.validCalendar(calendar{Recollections: map[string]int{id: i}})
			if ok != (id == "vale" && i != 0 && i >= -2 && i <= 2) {
				t.Errorf("%s %d", id, i)
			}
		}
	}
}
