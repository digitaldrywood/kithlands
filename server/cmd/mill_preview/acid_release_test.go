package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAcidFixture(t *testing.T) {
	releaseFixture(t, os.Getenv("KITHLANDS_ACID_FIXTURE"), "bank", "Acid surge", "acid")
}

func TestSpillFixture(t *testing.T) {
	f, i := patrolWindup(t, "ruin")
	f.journalAction("guide:seen")
	checkSavedReleases(t, f, i, os.Getenv("KITHLANDS_SPILL_FIXTURE"), "acid", 2)
}

func TestRockfallFixture(t *testing.T) {
	releaseFixture(t, os.Getenv("KITHLANDS_ROCKFALL_FIXTURE"), "slate", "Rockfall", "rockfall")
}

func TestDiveFixture(t *testing.T) {
	releaseFixture(t, os.Getenv("KITHLANDS_DIVE_FIXTURE"), "mill_bat", "Diving strike", "dive")
}

func TestHowlFixture(t *testing.T) {
	releaseFixture(t, os.Getenv("KITHLANDS_HOWL_FIXTURE"), "wood_wolf", "Howling leap", "howl")
}

func releaseFixture(t *testing.T, path, patrol, cast, label string) {
	t.Helper()
	f := fresh(t)
	f.journalAction("guide:seen")
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == patrol })
	if i < 0 {
		t.Fatal("missing patrol", patrol)
	}
	e := &f.Foes[i]
	f.warp(e.add(point{Z: min(3, max(1.5, f.basicSpec(e.fieldEnemy).Reach))}))
	f.Target = e.ID
	e.Chasing, e.Hits, e.Timer = true, 1, 0
	f.advanceFoe(i, .01)
	if e.Cast != cast || !liveBlast(e) {
		t.Fatal("missing warning", e)
	}
	checkSavedReleases(t, f, i, path, label, 1)
}

func checkSavedReleases(t *testing.T, f *fieldSession, i int, path, label string, want int) {
	t.Helper()
	e := &f.Foes[i]
	dir := t.TempDir()
	if path != "" {
		dir = filepath.Dir(path)
	}
	work, err := os.MkdirTemp(dir, "."+label+"-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	candidate := filepath.Join(work, label+".json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	initial := pulse(g, fieldCommand{Init: true})
	if initial.Creating || !initial.Combat || g.FirstSteps || !liveBlast(g.foe(e.ID)) {
		t.Fatal("lost warning after reload", g.foe(e.ID))
	}
	releases := 0
	duration := e.Remaining
	if trap := f.world.Patrols[i].Trap; trap != nil {
		duration += trap.FollowUp.Windup
	}
	for range int(duration/fieldPulse.Seconds()) + 3 {
		for _, ev := range pulse(g, fieldCommand{}).Events {
			if ev.Actor == e.ID && ev.Kind == "rupture" && ev.Label == label {
				releases++
			}
		}
	}
	if releases != want {
		t.Fatalf("expected %d %s releases after reload, got %d", want, e.Cast, releases)
	}
	if path != "" {
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAcidRelease(t *testing.T) {
	checkRelease(t, "slime", "Acid surge", "acid")
}

func TestRockfallRelease(t *testing.T) {
	checkRelease(t, "goblin", "Rockfall", "rockfall")
}

func TestDiveRelease(t *testing.T) {
	checkRelease(t, "bat", "Diving strike", "dive")
}

func TestHowlRelease(t *testing.T) {
	checkRelease(t, "wolf", "Howling leap", "howl")
}

func checkRelease(t *testing.T, kind, cast, label string) {
	t.Helper()
	for _, mode := range []string{"hit", "dodge", "interrupt", "tempest"} {
		t.Run(mode, func(t *testing.T) {
			distance := 3.
			if kind == "bat" || kind == "wolf" {
				distance = 1.5
			}
			f, e := enemyLane(t, kind, point{X: distance})
			f.advanceFoe(0, .1)
			if e.Hits != 1 || slices.ContainsFunc(f.events, func(ev fieldEvent) bool { return ev.Kind == "rupture" }) {
				t.Fatal("unexpected basic attack", f.events)
			}
			f.events = nil
			e.Timer = 0
			f.advanceFoe(0, .1)
			if !liveBlast(e) || e.Cast != cast {
				t.Fatal("missing warning", cast, e)
			}
			want := fieldEvent{Actor: e.ID, Kind: "rupture", Label: label, X: e.AOEX, Z: e.AOEZ, Radius: e.Radius}
			hp := f.Progress.HP
			switch mode {
			case "dodge":
				f.Members[0].Z += e.Radius + .5
			case "interrupt":
				f.resolveCast("interrupt", e)
				if liveBlast(e) || e.Stun == 0 {
					t.Fatal("failed interrupt")
				}
			case "tempest":
				r := f.rules.Tempest.Opening
				f.markCast(e, r.Name, r.Windup, r.Radius, f.anchor())
			}
			f.advanceFoe(0, e.Remaining)
			f.advanceFoe(0, .1)
			var releases []fieldEvent
			for _, ev := range f.events {
				if ev.Kind == "rupture" {
					releases = append(releases, ev)
				}
			}
			if mode == "hit" || mode == "dodge" {
				if len(releases) != 1 || releases[0] != want || (hp != f.Progress.HP) != (mode == "hit") {
					t.Fatal("wrong impact or damage", releases, want, hp, f.Progress.HP)
				}
			} else if len(releases) != 0 {
				t.Fatal("unexpected impact", cast, releases)
			}
		})
	}
}

func TestStunFrames(t *testing.T) {
	for _, tc := range []struct {
		name     string
		phase    int
		duration float64
	}{{"normal", 1, 2}, {"enraged", 2, .8}} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			e := &f.Foes[0]
			f.warp(e.point)
			e.Chasing = true
			e.Phase = tc.phase
			f.Target = e.ID
			check := func(want float64) {
				t.Helper()
				data, err := json.Marshal(f.frame(false).Enemies[0])
				if err != nil {
					t.Fatal(err)
				}
				var wire map[string]any
				if err := json.Unmarshal(data, &wire); err != nil {
					t.Fatal(err)
				}
				if got, exists := wire["stun_left"]; exists != (want > 0) || exists && got != want {
					t.Fatalf("stun_left = %v, wanted %v (zero omitted)", got, want)
				}
			}
			check(0)
			f.resolveCast("interrupt", e)
			check(tc.duration)
			f.advanceFoe(0, .1)
			check(tc.duration - .1)
			path := filepath.Join(t.TempDir(), "stun.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil || bytes.Contains(data, []byte(`"stun_left"`)) {
				t.Fatalf("expected save without frame timer, read error %v", err)
			}
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			e = &f.Foes[0]
			check(tc.duration - .1)
			e.Chasing = false
			check(0)
			e.Chasing = true
			e.Returning = true
			check(0)
			e.Returning = false
			hp := e.HP
			e.HP = 0
			check(0)
			e.HP = hp
			f.advanceFoe(0, tc.duration)
			check(0)
		})
	}
}
