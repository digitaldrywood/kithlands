package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Start from a real return voyage warning after the wardens have fallen.
func tideWindup(t *testing.T, kind string) (*fieldSession, int) {
	t.Helper()
	f := tideParty(t)
	f.frontierAction("frontier:accept:voyage")
	f.frontierAction("frontier:reckoning")
	for ; f.Rescue.Index < len(f.rescue.Stages); f.Rescue.Index++ {
		stage := f.frontierStage()
		if len(stage.Spawn) == 0 || stage.Spawn[0] != kind {
			continue
		}
		for _, id := range stage.Wardens {
			f.Rescue.Secured[id] = true
		}
		f.deployFrontier()
		i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == stage.Patrol })
		e := &f.Foes[i]
		f.Facing = point{Z: -1}
		f.warpInFormation(e.add(point{0, 1}))
		f.Target = e.ID
		e.Chasing, e.Hits = true, 1
		f.advanceFoe(i, .01)
		if !liveBlast(e) {
			t.Fatal("expected opening warning", e)
		}
		for j := range f.Progress.Size {
			if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				t.Fatal("party outside opening attack", j)
			}
			for k := 0; k < j; k++ {
				if f.Members[j].dist(f.Members[k]) < .7 {
					t.Fatal("overlapping drill positions", j, k)
				}
			}
		}
		return f, i
	}
	t.Fatal("missing tide boss", kind)
	return nil, 0
}

func TestReckoningRelease(t *testing.T) {
	for kind, label := range map[string]string{"wake_lord": "keel", "wake_singer": "choir", "wake_forger": "forge"} {
		t.Run(kind, func(t *testing.T) {
			f, i := tideWindup(t, kind)
			e := &f.Foes[i]
			checkMarker := func(want bool) {
				t.Helper()
				enemies := f.frame(false).Enemies
				idx := slices.IndexFunc(enemies, func(enemy fieldEnemy) bool { return enemy.ID == e.ID })
				if idx < 0 || enemies[idx].FollowUp != want || e.FollowUp {
					t.Fatalf("want follow-up marker %v only in the outgoing frame for %s", want, e.ID)
				}
			}
			checkMarker(false)
			resolve := func() {
				t.Helper()
				want := fieldEvent{Actor: e.ID, Kind: "rupture", Label: label, X: e.AOEX, Z: e.AOEZ, Radius: e.Radius}
				f.events = nil
				f.advanceFoe(i, e.Remaining)
				f.advanceFoe(i, .01)
				var waves []fieldEvent
				for _, event := range f.events {
					if event.Kind == "rupture" {
						waves = append(waves, event)
					}
				}
				if len(waves) != 1 || waves[0] != want {
					t.Fatalf("expected a single %+v, got %+v", want, waves)
				}
			}
			resolve()
			if !e.Aftershock || !liveBlast(e) {
				t.Fatal("missing second warning")
			}
			checkMarker(true)
			hp := f.Progress.HP
			for j := range f.Members {
				f.Members[j].X += e.Radius + 1
			}
			resolve()
			checkMarker(false)
			if f.Progress.HP != hp || liveBlast(e) {
				t.Fatal("dodge failed")
			}
		})
	}
}

// TestReckoningDrillSave publishes a disposable, verified in-combat save.
func TestReckoningDrillSave(t *testing.T) {
	path := os.Getenv("FIELD_RECKONING_SAVE")
	if path == "" {
		t.Skip("set FIELD_RECKONING_SAVE to a fresh file")
	}
	kind := os.Getenv("FIELD_RECKONING_BOSS")
	if kind == "" {
		kind = "wake_lord"
	}
	f, i := tideWindup(t, kind)
	work, err := os.MkdirTemp(filepath.Dir(path), ".tide-fixture-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	candidate := filepath.Join(work, "tide.json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	reloaded, err := testGame(t).newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	if !liveBlast(&reloaded.Foes[i]) || reloaded.Foes[i].Kind != kind {
		t.Fatal("lost boss warning on reload")
	}
	if err := os.Link(candidate, path); err != nil {
		t.Fatal(err)
	}
}

func TestFrontierEngagePrompt(t *testing.T) {
	f, i := tideWindup(t, "wake_lord")
	e := &f.Foes[i]
	site := f.frontierStage().ID
	check := func(want bool) {
		t.Helper()
		frame := f.frame(false)
		shown := slices.ContainsFunc(frame.Nearby, func(a fieldOption) bool { return a.ID == site })
		if shown != want || !slices.Contains(frame.Available, site) {
			t.Fatalf("want prompt %v and map pin, got nearby %v, site %s, focus %+v", want, frame.Nearby, site, frame.Focus)
		}
	}
	check(false)
	f.Target = ""
	check(true)
	f.Target = e.ID
	e.Chasing = false
	check(true)
	e.Chasing = true
	e.X += 5
	check(true)
	e.X -= 5
	check(false)
	f.Rescue.Secured[e.ID] = true
	check(true)
	f.Rescue.Channel = 1
	check(false)
}
