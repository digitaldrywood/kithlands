package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func signatureCues(frame fieldFrame) []fieldEvent {
	var cues []fieldEvent
	for _, event := range frame.Events {
		if event.Kind == "signature" {
			cues = append(cues, event)
		}
	}
	return cues
}

func TestHybridEffectFrames(t *testing.T) {
	f := mixedParty(t)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.HP, e.MaxHP, e.Timer = 900, 900, 60
	f.Progress.HP[striker] = 1
	f.castMend(f.level(), false)
	f.castSpark(e, f.level(), false)
	f.castSlash(e)
	var want []fieldEvent
	for _, i := range []int{healer, striker, tank} {
		target := e.ID
		if i == healer {
			target = strconv.Itoa(striker)
		}
		want = append(want, fieldEvent{Kind: "signature", Label: []string{"anchor", "song", "oath"}[i], Actor: strconv.Itoa(i), Target: target, X: f.Members[i].X, Z: f.Members[i].Z})
	}
	if got := signatureCues(f.frame(false)); !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	file := filepath.Join(t.TempDir(), "effects.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	frame := g.frame(true)
	if got := signatureCues(frame); len(got) != 0 {
		t.Fatalf("replayed cast on resume: %+v", got)
	}
	for i, m := range frame.Party {
		expected := 0.0
		if i == striker {
			expected = 5
		}
		if m.Intercede != expected || m.Quickstep != 3 {
			t.Fatalf("slot %d intercede %g, quickstep %g", i, m.Intercede, m.Quickstep)
		}
	}
	if frame.Enemies[0].Lockdown != 2.5 {
		t.Fatalf("missing pin on reload %+v", frame.Enemies[0])
	}
	g.absorbIntercede(striker, 13)
	if g.frame(false).Party[striker].Intercede != 0 {
		t.Fatal("consumed Intercede still active")
	}
}

func TestHybridIndependentExpiry(t *testing.T) {
	f := mixedParty(t)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.HP, e.MaxHP, e.Timer = 900, 900, 60
	f.Attack = [3]float64{99, 99, 99}
	f.Haste, e.Bind = 8, 8
	check := func(wantHaste, wantPin float64) {
		t.Helper()
		frame := f.frame(false)
		if frame.Party[tank].Quickstep != wantHaste || frame.Enemies[0].Lockdown != wantPin {
			t.Fatalf("Quickstep %g Lockdown %g, want %g and %g", frame.Party[tank].Quickstep, frame.Enemies[0].Lockdown, wantHaste, wantPin)
		}
	}
	check(0, 0)
	f.castSpark(e, f.level(), false)
	f.castSlash(e)
	check(3, 2.5)
	f.fight(.25)
	check(2.75, 2.25)
	f.castSpark(e, f.level(), false)
	f.castSlash(e)
	check(3, 2.5)
	f.fight(3.25)
	check(0, 0)
	if f.Haste <= 0 || e.Bind <= 0 {
		t.Fatal("longer unrelated buffs lost")
	}
}

func TestHybridPledgeFrame(t *testing.T) {
	f := marchingTrio(t)
	equipMixedParty(t, f)
	f.Progress.HP[tank] = 2
	f.castMend(f.rules.ApprenticeLevel, false)
	frame := f.frame(false)
	if frame.Party[tank].Intercede != f.rules.Apprentice["oath"].Seconds || len(signatureCues(frame)) != 0 {
		t.Fatalf("Pledge timer %g, cues %+v", frame.Party[tank].Intercede, frame.Events)
	}
}

func TestHybridFailedCasts(t *testing.T) {
	f := mixedParty(t)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Returning = true
	f.castSlash(e)
	f.castSpark(e, f.level(), false)
	frame := f.frame(false)
	if len(signatureCues(frame)) != 0 || frame.Enemies[0].Lockdown != 0 || frame.Party[striker].Quickstep != 0 {
		t.Fatal("invalid target triggered signature")
	}
}
