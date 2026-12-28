package main

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"testing"
)

func TestShelfHabitat(t *testing.T) {
	dir := trialBandDir(t)
	load := func(t *testing.T, path string) *fieldSession {
		t.Helper()
		f, err := testGame(t).newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		if f.almanac.Places["shelf"].Name != f.secondToll.shelf.Shelf.Name || f.almanac.Circles["shelf"].Title == "" {
			t.Fatal("no signal station")
		}
		return f
	}
	t.Run("square", func(t *testing.T) { checkSquareWorkers(t, load(t, ""), "shelf") })
	t.Run("landings", func(t *testing.T) {
		f := load(t, "")
		f.unlock("kest")
		f.unlock("fenn")
		for _, id := range []string{shelfBack, shelfSail, shelfTable, shelfBoard, shelfPrefix + "line", shelfPrefix + "ladder", "shelf_inn", "shelf_hut"} {
			site := f.place(id)
			for _, shape := range []string{"wedge", "spread", "column"} {
				f.Formation = shape
				for i := range 8 {
					angle := float64(i) * math.Pi / 4
					f.Facing = point{math.Cos(angle), math.Sin(angle)}
					f.Leader = i % 3
					f.warpInFormation(site.point)
					checkLanding(t, f, site.point)
				}
			}
		}
	})
	for i, item := range []string{"sage", "trout"} {
		t.Run(item, func(t *testing.T) {
			f := load(t, "")
			f.warp(f.place("shelf_inn").point)
			act := func(action string) skyReport { return pulse(f, fieldCommand{Action: "sky:" + action}).Sky }
			dawn := act("Dawn")
			if dawn.Place != "shelf" || !dawn.Present || !dawn.Gather || dawn.Weather == "" || dawn.RoadFronts["shelf"] != dawn.Weather {
				t.Fatal("missing wick crab or workers", dawn)
			}
			act("observe:shelf")
			act(fmt.Sprintf("circle:shelf:%d", i+1))
			act("Dusk")
			act("circle:shelf:return")
			day := act("Day")
			if day.Work == nil || day.Work.Command == "" || day.Work.Prize != f.material(item).Name {
				t.Fatal("missing breakfast", day.Work)
			}
			before := f.count(item)
			act(day.Work.Command)
			path := filepath.Join(t.TempDir(), "quay.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f = load(t, path)
			after := act(day.Work.Command)
			if f.count(item) != before+1 || after.Work == nil || after.Work.Wait <= 0 || !slices.Equal(after.Seen, []string{"shelf"}) {
				t.Fatal("lost observation or repeated breakfast")
			}
			f.warp(f.place("shelf_hut").point)
			south := act("Day")
			if south.Place != "shelf" || south.Gather || south.Present {
				t.Fatal("wrong shelf weather or misplaced workers")
			}
		})
	}
}
