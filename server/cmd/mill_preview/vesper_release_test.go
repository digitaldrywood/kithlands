package main

import (
	"slices"
	"testing"
)

func TestVesperRelease(t *testing.T) {
	for _, tc := range []struct {
		name, cast, label string
		hp, impactHP      int
	}{
		{"briar", "Briar circle", "briar", 100, 100},
		{"fire", "Wildfire", "briar_fire", 50, 50},
		{"frost", "Snap of winter", "briar_frost", 20, 20},
		{"briar_to_fire", "Briar circle", "briar", 100, 50},
		{"fire_to_frost", "Wildfire", "briar_fire", 50, 20},
		{"escape", "Wildfire", "briar_fire", 50, 50},
		{"interrupt", "Snap of winter", "", 20, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			f.unlock("mira")
			f.Progress.XP = f.rules.Levels[9]
			f.rest(&f.Progress)
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.Kind == "warden_hound" })
			if i < 0 {
				t.Fatal("missing Vesper in Amber Court")
			}
			e := &f.Foes[i]
			// The original court encounter is below the resonance threshold.
			// Raise only the encounter level to exercise the follow-up cast.
			e.Level = f.rules.Resonance.Level
			f.warp(e.point)
			for j := range f.Members {
				f.Members[j] = e.add(point{0, 1})
			}
			e.Chasing, e.Hits, e.Timer = true, 1, 0
			e.HP = e.MaxHP * tc.hp / 100
			f.advanceFoe(i, .01)
			if !liveBlast(e) || e.Cast != tc.cast {
				t.Fatalf("expected %s warning, got %+v", tc.cast, e)
			}
			resolve := func(label string, evade bool) {
				t.Helper()
				duration := e.Remaining
				want := fieldEvent{Actor: e.ID, Kind: "rupture", Label: label, X: e.AOEX, Z: e.AOEZ, Radius: e.Radius}
				hp := f.Progress.HP
				if evade {
					for j := range f.Members {
						f.Members[j].X = e.AOEX + e.Radius + 1
					}
				}
				f.events = nil
				if label == "" {
					f.resolveCast("interrupt", e)
				}
				f.advanceFoe(i, duration)
				f.advanceFoe(i, .01)
				var impacts []fieldEvent
				for _, event := range f.events {
					if event.Kind == "rupture" {
						impacts = append(impacts, event)
					}
				}
				if label == "" {
					if len(impacts) != 0 {
						t.Fatalf("interrupted cast released %+v", impacts)
					}
				} else if len(impacts) != 1 || impacts[0] != want {
					t.Fatalf("wanted one %+v, got %+v", want, impacts)
				}
				if (evade || label == "") && (f.Progress.HP != hp || liveBlast(e)) {
					t.Fatal("avoided cast damaged the party or left a warning")
				}
			}
			// Move one ally within the warning. The follow-up should land
			// on a different spot, so swapping the two centers fails.
			f.Members[2].X += 1
			e.HP = e.MaxHP * tc.impactHP / 100
			resolve(tc.label, tc.name == "escape")
			if tc.name == "escape" || tc.name == "interrupt" {
				return
			}
			if !liveBlast(e) || !e.Aftershock {
				t.Fatal("expected a new aftershock warning")
			}
			resolve("briar", true)
		})
	}
}
