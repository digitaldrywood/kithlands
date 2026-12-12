package main

import (
	"path/filepath"
	"strconv"
	"testing"
)

func TestTraditionExchanges(t *testing.T) {
	for id, d := range fresh(t).almanac.Traditions.Towns {
		for index, craft := range d.Works {
			pick := strconv.Itoa(index + 1)
			t.Run(id+"/"+pick, func(t *testing.T) {
				f := fresh(t)
				do := func(action string) skyReport { return pulse(f, fieldCommand{Action: "sky:" + action}).Sky }
				at := func(place string) {
					if f.soloID() != "" {
						pulse(f, fieldCommand{Action: "story:leave"})
					}
					if f.hero(place).ID != "" {
						f.warp(f.place("camp").point)
						pulse(f, fieldCommand{Action: "story:" + place})
					} else {
						f.warp(f.almanac.Places[place].center)
					}
				}
				wait := func(w int) skyReport { return do(f.almanac.Watches[w].Name) }
				at(d.Source)
				c := f.almanac.Circles[d.Source]
				wait(c.Begin)
				do("circle:" + d.Source + ":" + pick)
				wait(c.End)
				do("circle:" + d.Source + ":return")
				open := "work:" + id + ":" + pick + ":open"
				do(open)
				at(id)
				wait((d.Watch + 1) % 4)
				do(open)
				now := wait(d.Watch)
				if now.Work == nil || now.Work.Command != open || now.Work.Prize != f.material(craft.Item).Name {
					t.Fatalf("expected %s at watch %d, got %+v / %+v", open, d.Watch, now.Work, now)
				}
				f.Foes[0].Chasing = true
				f.skyAction(open)
				f.Foes[0].Chasing = false
				before := f.count(craft.Item)
				do("work:" + id + ":" + strconv.Itoa(2-index) + ":open")
				do("work:" + id + ":" + pick + ":share")
				if len(f.Openings) > 0 {
					t.Fatal("incorrect opening accepted")
				}
				do(open)
				now = do(open)
				if len(f.Openings) != 1 || f.count(craft.Item) != before+1 || now.Work.Wait <= 0 {
					t.Fatal("reward missing or duplicated")
				}
				file := filepath.Join(t.TempDir(), "town.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				wait((d.Watch + 1) % 4)
				now = wait(d.Watch)
				if len(f.Openings) != 1 || now.Work.Command != "" || f.count(craft.Item) != before+1 {
					t.Fatal("reload or resting reset the supply")
				}
				f.Elapsed += float64(f.almanac.Traditions.Interval)
				now = wait(d.Watch)
				if now.Work.Command != "work:"+id+":"+pick+":share" {
					t.Fatal("failed to renew")
				}
				do(open)
				do(now.Work.Command)
				do(now.Work.Command)
				if f.count(craft.Item) != before+2 {
					t.Fatal("bad second visit")
				}
			})
		}
	}
}

func TestTraditionSaveValidation(t *testing.T) {
	f := fresh(t)
	if !f.validCalendar(calendar{}) {
		t.Fatal("legacy calendar")
	}
	for _, c := range []calendar{
		{Openings: []string{"bad"}},
		{Openings: []string{"vale"}},
		{Openings: []string{"vale"}, Recollections: map[string]int{"vara": 1}},
		{Openings: []string{"vale", "vale"}, Recollections: map[string]int{"vara": -2}},
	} {
		if f.validCalendar(c) {
			t.Fatal(c)
		}
	}
}
