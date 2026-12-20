package main

import (
	"path/filepath"
	"testing"
)

func TestAlmanacClock(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("camp").point)
	if v := f.skyReport(); v.Watch != 1 || !v.Shelter || v.Day != 1 {
		t.Fatal(v)
	}
	before := f.Elapsed
	f.skyAction("night")
	if v := f.skyReport(); v.Minute != 1200 || v.Watch != 3 || f.Elapsed != before {
		t.Fatal(v)
	}
	f.skyAction("night")
	if f.skyReport().Day != 1 {
		t.Fatal("advanced by a day on repeated request")
	}
	f.skyAction("dawn")
	if v := f.skyReport(); v.Minute != 300 || v.Day != 2 || f.Elapsed != before {
		t.Fatal(v)
	}
	for i := range 2880 {
		f.Elapsed = float64(i)
		v := f.skyReport()
		f.Elapsed += float64((v.Change - v.Minute + 1440) % 1440)
		if v.Next != f.skyReport().Weather {
			t.Fatalf("forecast mismatch %+v", v)
		}
	}
	f.Foes[0].Chasing = true
	f.skyAction("dusk")
	if f.skyReport().Shelter || f.skyReport().Watch == 2 {
		t.Fatal("resting in combat")
	}
	f.Foes[0].Chasing = false
	f.warp(point{199, -100})
	f.skyAction("night")
	if f.skyReport().Shelter || f.skyReport().Watch == 3 {
		t.Fatal("resting outside shelter")
	}
}
func TestAlmanacFieldNotes(t *testing.T) {
	for id, h := range fresh(t).almanac.Places {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			if id == "delta" {
				f.warp(f.place("sun_camp").point)
			} else if camp := f.place(id + "_camp"); camp.ID != "" {
				f.warp(camp.point)
			} else if id != "vale" {
				pulse(f, fieldCommand{Action: "story:" + id})
			} else {
				f.warp(f.place("camp").point)
			}
			before := f.Gold
			f.skyAction(f.almanac.Watches[(h.Watch+1)%4].Name)
			f.skyAction("observe:" + id)
			if f.Gold != before {
				t.Fatal("observed before watch")
			}
			v := pulse(f, fieldCommand{Action: "sky:" + f.almanac.Watches[h.Watch].Name})
			if !v.Sky.Present || v.Sky.Place != id {
				t.Fatal(v.Sky)
			}
			f.Foes[0].Chasing = true
			f.skyAction("observe:" + id)
			if f.Gold != before {
				t.Fatal("observed during combat")
			}
			f.Foes[0].Chasing = false
			f.skyAction("observe:other")
			f.skyAction("observe")
			if f.Gold != before || len(f.Sightings) != 0 {
				t.Fatal("recorded a stale or unbound sighting")
			}
			pulse(f, fieldCommand{Action: "sky:observe:" + id})
			f.skyAction("observe:" + id)
			f.skyAction("look:moon")
			if f.Gold != before+f.almanac.Reward {
				t.Fatal("field note did not pay exactly once")
			}
			file := filepath.Join(t.TempDir(), "watch.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			b, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			if b.SkyLook != "moon" || b.RestMinutes != f.RestMinutes || len(b.Sightings) != 1 || b.Sightings[0] != id {
				t.Fatal("sky save lost")
			}
		})
	}
}

func TestAlmanacLegacyAndInvalid(t *testing.T) {
	f := fresh(t)
	file := filepath.Join(t.TempDir(), "watch.json")
	for i, c := range []calendar{{}, {RestMinutes: -600}, {Sightings: []string{"vale", "vale"}}, {Sightings: []string{"unknown"}}, {SkyLook: "hail"}} {
		f.calendar = c
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		if _, err := testGame(t).newField(fieldShared, file); (err == nil) != (i == 0) {
			t.Fatalf("case %d: %v", i, err)
		}
	}
}
