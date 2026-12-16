package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

func nativeTrial(t *testing.T, id string) (*fieldSession, int) {
	t.Helper()
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:" + id})
	d := f.story(id)
	playChapter(t, f, d, 0)
	ix := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == d.stepID(1) })
	e := &f.Foes[ix]
	f.warp(e.add(point{-3, 0}))
	f.advanceFoe(ix, .1)
	if !liveBlast(e) || e.Cast != d.Habitat.Encounters[0].Cast || f.Progress.Message != d.Habitat.Warning {
		t.Fatal("missing opening tell", e)
	}
	return f, ix
}

func TestHabitatDodge(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		for _, evade := range []bool{false, true} {
			name := id + "/stay"
			if evade {
				name = id + "/move"
			}
			t.Run(name, func(t *testing.T) {
				f, i := nativeTrial(t, id)
				e := &f.Foes[i]
				start, mark, hp := e.point, f.anchor(), f.Progress.HP[0]
				if evade {
					f.Members[0] = mark.add(point{0, 3})
				}
				f.advanceFoe(i, e.Remaining-.2)
				if mark != (point{e.AOEX, e.AOEZ}) {
					t.Fatal("moving telegraph")
				}
				if id == "fenn" && (e.point == start || e.point == mark) {
					t.Fatal("surge was not gradual")
				}
				resolve := func(at point) {
					t.Helper()
					radius := e.Radius
					first := len(f.events)
					f.advanceFoe(i, e.Remaining)
					count := 0
					for _, event := range f.events[first:] {
						if event.Kind == "rupture" {
							count++
							if event.Actor != e.ID || event.Label != f.story(id).Habitat.Motion || event.Radius != radius || (point{event.X, event.Z}) != at {
								t.Fatal("wrong impact", event)
							}
						}
					}
					if count != 1 {
						t.Fatal("expected one ground impact", count)
					}
				}
				resolve(mark)
				if evade != (hp == f.Progress.HP[0]) {
					t.Fatal("missed opening impact", hp, f.Progress.HP)
				}
				if id == "rook" {
					if !liveBlast(e) || e.Cast != f.story(id).Habitat.Pulse.Name || start != (point{e.AOEX, e.AOEZ}) {
						t.Fatal("no returning heat wave", e)
					}
					if !evade {
						f.Members[0] = start
					}
					hp = f.Progress.HP[0]
					resolve(start)
					if evade != (hp == f.Progress.HP[0]) {
						t.Fatal("wrong heat impact", hp, f.Progress.HP)
					}
				} else if e.dist(mark) > 1 || e.dist(mark) < .65 {
					t.Fatal("incorrect lunge distance", e.dist(mark))
				}
				if liveBlast(e) || evade != (e.Stun > 0) {
					t.Fatal("wrong recovery window", e)
				}
			})
		}
	}
}

func TestHabitatResume(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		f, i := nativeTrial(t, id)
		e := &f.Foes[i]
		if id == "rook" {
			f.advanceFoe(i, e.Remaining)
		}
		f.advanceFoe(i, e.Remaining-.23)
		file := filepath.Join(t.TempDir(), "mark.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		v := g.frame(false).Enemies[i]
		if v.fieldCast != e.fieldCast || v.point != e.point || v.Name != e.Name || v.Variant != "hatchling" || v.Model != f.story(id).Habitat.Model {
			t.Fatal("changed attack on reload", v, e)
		}
		f.advanceFoe(i, .3)
		g.advanceFoe(i, .3)
		if f.Progress.HP != g.Progress.HP || f.Foes[i] != g.Foes[i] {
			t.Fatal("diverged after reload", f.Foes[i], g.Foes[i])
		}
	}
}

func TestHabitatIdentity(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		f := contractParty(t, id)
		d := f.story(id)
		frame := f.frame(false)
		for _, n := range d.Habitat.Encounters {
			i := slices.IndexFunc(frame.Enemies, func(e fieldEnemy) bool { return e.ID == d.stepID(n.Step) })
			e := frame.Enemies[i]
			if e.Model != d.Habitat.Model || e.Variant != n.Variant || e.Name != n.Name || e.Kind != d.Steps[n.Step][0] {
				t.Fatal("wrong local form", e)
			}
		}
		f.contractAction(id)
		contract := f.contract(id)
		f.Contract.Index = slices.IndexFunc(contract.Stages, func(s contractStage) bool { return s.Elite != "" })
		f.warp(f.contractGoal().point)
		f.spawnWave()
		i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
		e := f.frame(false).Enemies[i]
		if e.Model != d.Habitat.Model || e.Variant != "guardian" || e.Name != f.contractStage().Elite {
			t.Fatal("contract lost guardian", e)
		}
		f.Foes[i].Hits = 1
		f.Foes[i].Timer = 0
		f.Members[0] = e.point
		f.advanceFoe(i, .1)
		if f.Foes[i].Cast != contract.Guardian.Phases[0].Name {
			t.Fatal("contract mechanics overwritten", f.Foes[i])
		}
		for _, actor := range frame.Enemies {
			if coat, ok := f.wild.coats[actor.ID]; ok {
				if actor.Variant != "regional" || actor.Livery != coat.Livery || actor.Name != coat.Creature {
					t.Fatal("wrong regional form", actor)
				}
			} else if f.natives[actor.ID] == nil && actor.Variant != "" {
				t.Fatal("leaked variation", actor)
			}
		}
	}
}

// Exercise the same frame payload that drives the danger ring and party HUD.
func TestHabitatWarningFrame(t *testing.T) {
	for _, id := range []string{"fenn", "rook"} {
		f, i := nativeTrial(t, id)
		e := &f.Foes[i]
		check := func(center point, impact float64) {
			t.Helper()
			data, err := json.Marshal(f.frame(false))
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Message string
				Enemies []fieldEnemy
				Party   []struct{ Impact float64 }
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			v := wire.Enemies[i]
			t.Logf("%s %s %s/%s %s %.2fs of %.2fs radius %.2f center (%.2f,%.2f) impact %.2f", id, v.Name, v.Model, v.Variant, v.Cast, v.Remaining, v.Duration, v.Radius, v.AOEX, v.AOEZ, wire.Party[0].Impact)
			if v.fieldCast != e.fieldCast || v.Radius != e.Radius || center != (point{v.AOEX, v.AOEZ}) || wire.Party[0].Impact != impact {
				t.Fatal("warning differs from impact", v)
			}
			if v.Cast != "" && (v.Status != "Casting" || wire.Message != f.story(id).Habitat.Warning) {
				t.Fatal("missing warning", wire.Message, v)
			}
		}
		mark := f.anchor()
		check(mark, e.Remaining)
		f.Members[0] = mark.add(point{0, 3})
		f.advanceFoe(i, e.Remaining-.2)
		check(mark, 0)
		f.advanceFoe(i, e.Remaining)
		if id == "rook" {
			check(e.point, 0)
			f.Members[0] = e.point
			check(e.point, e.Remaining)
			f.advanceFoe(i, e.Remaining)
		}
		check(point{}, 0)
	}
}
