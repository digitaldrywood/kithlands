package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTunnelRushFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_RUSH_FIXTURE")
	if path == "" {
		t.Skip("no fixture requested")
	}
	hero, step := "brin", 3
	if id := os.Getenv("KITHLANDS_GUARDIAN_RUSH"); id != "" {
		if id != "1" {
			hero = id
		}
		step = sentinel
	}
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:" + hero})
	f.journalAction("guide:seen")
	d := f.story(hero)
	var cast string
	if native := f.natives[d.stepID(step)]; native != nil {
		cast = native.Cast
	} else if opener := d.Openers[step]; opener != nil {
		cast = opener.Name
	} else {
		t.Fatalf("no opening attack for %s at step %d", hero, step)
	}
	f.Chapters[hero] = step
	if step == sentinel {
		f.questItem("approach:"+hero, standWatch)
		pulse(f, fieldCommand{})
	}
	f.Target = d.stepID(step)
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
	if i < 0 {
		t.Fatal("missing attacker", f.Target)
	}
	e := &f.Foes[i]
	f.warp(e.add(point{-3, 0}))
	f.advanceFoe(i, .1)
	if !liveBlast(e) || e.Cast != cast {
		t.Fatal("missing opener", cast, e)
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
}

func TestOriginOpening(t *testing.T) {
	count := 0
	for _, d := range fresh(t).storyDefs {
		for step, s := range d.Openers {
			count++
			for _, mode := range []string{"stay", "dodge", "interrupt"} {
				t.Run(d.ID+"/"+s.Name+"/"+mode, func(t *testing.T) {
					f := fresh(t)
					pulse(f, fieldCommand{Action: "story:" + d.ID})
					f.Chapters[d.ID] = step
					if step == sentinel {
						pulse(f, fieldCommand{})
					}
					i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == d.stepID(step) })
					e := &f.Foes[i]
					start := e.point
					f.warp(e.add(point{-3, 0}))
					mark, hp := f.anchor(), f.Progress.HP[0]
					f.advanceFoe(i, .1)
					if e.Cast != s.Name || e.Remaining != s.Windup || e.Radius != s.Radius {
						t.Fatal("missing opener", e)
					}
					f.advanceFoe(i, .3)
					if mode == "dodge" {
						f = reloadOrders(t, f)
						e = &f.Foes[i]
						f.Members[0] = mark.add(point{0, 3})
					}
					want := s.Warning
					if mode == "dodge" {
						want = f.rules.Origin.Clear
					}
					if !slices.ContainsFunc(f.frame(false).Enemies, func(v fieldEnemy) bool {
						return v.ID == e.ID && v.OpenerTravel == s.Travel && v.OpeningClear == (mode == "dodge") && v.CastWarning == want && v.WindupCue == f.rules.Foes[e.Kind].Release
					}) {
						t.Fatal("missing warning", e)
					}
					if mode == "interrupt" {
						f.stopCast(e)
						f.advanceFoe(i, .1)
						if slices.ContainsFunc(f.frame(false).Enemies, func(v fieldEnemy) bool { return v.ID == e.ID && v.OpenerTravel != 0 }) {
							t.Fatal("interrupted strike kept travel timing")
						}
						if liveBlast(e) || e.Marked != 0 || e.dist(start) > .1*f.rules.Foes[e.Kind].Speed+1e-6 || hp != f.Progress.HP[0] {
							t.Fatal("interrupted strike continued", e)
						}
						return
					}
					f.advanceFoe(i, e.Remaining-.2)
					if mark != (point{e.AOEX, e.AOEZ}) || (s.Travel > 0) != (start != e.point) || e.point == mark {
						t.Fatal("bad approach", start, mark, e)
					}
					before := len(f.events)
					f.advanceFoe(i, .21)
					if e.Kind == "wolf" && s.Travel > 0 {
						if gap := e.dist(mark); gap < 1.44 || gap > foeMeleeReach {
							t.Errorf("%s ended %.3f m from the mark, want muzzle clearance within melee reach", s.Name, gap)
						}
					}
					wantRelease := f.rules.Foes[e.Kind].Release
					if d.ID == "sol" && step == sentinel {
						wantRelease = "lantern"
					}
					hits := 0
					for _, event := range f.events[before:] {
						if event.Kind == "rupture" && event.Actor == e.ID && event.Label == wantRelease {
							hits++
						}
					}
					evade := mode == "dodge"
					if evade && f.Progress.Message != s.Name+" dodged • Strike back!" {
						t.Fatal(f.Progress.Message)
					}
					if hits != 1 || liveBlast(e) || evade != (hp == f.Progress.HP[0]) || evade != (e.Stun == s.Recovery) {
						t.Fatal("wrong impact", hits, hp, f.Progress.HP, e)
					}
				})
			}
		}
	}
	if count != 21 {
		t.Fatal("unexpected opening count", count)
	}
}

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

func TestCombatClickFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_COMBAT_CLICK_FIXTURE")
	if path == "" {
		t.Skip("no fixture requested")
	}
	f, i := nativeTrial(t, "rook")
	f.Target = f.Foes[i].ID
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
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
				resolve := func(at point, label string) {
					t.Helper()
					radius := e.Radius
					first := len(f.events)
					f.advanceFoe(i, e.Remaining)
					count := 0
					for _, event := range f.events[first:] {
						if event.Kind == "rupture" {
							count++
							if event.Actor != e.ID || event.Label != label || event.Radius != radius || (point{event.X, event.Z}) != at {
								t.Fatal("wrong impact", event)
							}
						}
					}
					if count != 1 {
						t.Fatal("expected one ground impact", count)
					}
				}
				resolve(mark, f.story(id).Habitat.Motion)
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
					resolve(start, "vent_pulse")
					if evade != (hp == f.Progress.HP[0]) {
						t.Fatal("wrong heat impact", hp, f.Progress.HP)
					}
				} else if e.dist(mark) > 1 || e.dist(mark) < .65 {
					t.Fatal("incorrect lunge distance", e.dist(mark))
				}
				cast := f.story(id).Habitat.Encounters[0].Cast
				if id == "rook" {
					cast = f.story(id).Habitat.Pulse.Name
				}
				want := cast + " dodged • Strike back!"
				if !evade {
					want = fmt.Sprintf("%s • %d damage", cast, hp-f.Progress.HP[0])
				}
				if f.Progress.Message != want {
					t.Fatalf("impact notice %q, want %q", f.Progress.Message, want)
				}
				if liveBlast(e) || evade != (e.Stun > 0) {
					t.Fatal("wrong recovery window", e)
				}
			})
		}
	}
}

func TestHabitatImpactNotice(t *testing.T) {
	f, i := nativeTrial(t, "fenn")
	e := &f.Foes[i]
	n := f.natives[e.ID]
	for _, tc := range []struct {
		caught, damage int
		want           string
	}{
		{1, 0, "No damage"},
		{2, 7, "2 hit for 7 total"},
	} {
		f.Progress.Message = n.habitat.Warning
		f.finishNative(e, n, n.Cast, tc.caught, tc.damage)
		if f.Progress.Message != n.Cast+" • "+tc.want || e.Stun != 0 {
			t.Fatal("incorrect party impact", f.Progress.Message, e.Stun)
		}
	}
	f.Progress.Message = "Heavy hit interrupted Rally."
	f.finishNative(e, n, n.Cast, 1, 4)
	if f.Progress.Message != "Heavy hit interrupted Rally." {
		t.Fatal("impact replaced a newer notice")
	}
}

func TestHabitatSurgeContact(t *testing.T) {
	for _, offset := range []point{{.85, 0}, {.85, .45}, {1.15, -.3}} {
		f, i := nativeTrial(t, "fenn")
		e := &f.Foes[i]
		mark := f.anchor()
		hp := f.Progress.HP[0]
		here := mark.add(offset)
		f.Members[0] = here
		f.advanceFoe(i, e.Remaining-.21)
		if e.dist(here) < .8499 || e.point == mark || f.Progress.HP[0] != hp {
			t.Fatal("contact before impact", offset, e.point)
		}
		file := filepath.Join(t.TempDir(), "contact.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		restored, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		for _, session := range []*fieldSession{f, restored} {
			foe := &session.Foes[i]
			start := len(session.events)
			session.advanceFoe(i, foe.Remaining)
			if session.anchor() != here || foe.dist(here) < .8499 || foe.dist(here) > .851 || foe.Z != mark.Z {
				t.Fatalf("surge landed at %v against %v, distance %.3f", foe.point, session.anchor(), foe.dist(here))
			}
			if session.Progress.HP[0] >= hp || foe.Stun != 0 || liveBlast(foe) {
				t.Fatal("stopping short changed impact", session.Progress.HP[0], hp)
			}
			impacts := 0
			for _, event := range session.events[start:] {
				if event.Kind == "rupture" {
					impacts++
					if (point{event.X, event.Z}) != mark {
						t.Fatal("impact followed the player")
					}
				}
			}
			if impacts != 1 {
				t.Fatal("unexpected number of impacts", impacts)
			}
		}
	}
}

func TestHabitatSurgeParty(t *testing.T) {
	for _, tc := range []struct {
		name string
		ally point
		hp   int
		stop float64
	}{
		{"nearest ally", point{1.2, 0}, 10, 2.05},
		{"fallen ally", point{1.2, 0}, 0, 1.45},
		{"beside the path", point{1.2, .9}, 10, 1.45},
		{"beyond the warning", point{1.8, 0}, 10, 1.45},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, i := nativeTrial(t, "fenn")
			e := &f.Foes[i]
			mark := f.anchor()
			f.Progress.Size = 3
			f.Progress.HP[1], f.Progress.HP[2] = 10, tc.hp
			f.Members[1] = mark.add(point{.6, 0})
			f.Members[2] = mark.add(tc.ally)
			f.approachMark(e, e.Remaining, e.Remaining, landingClearance)
			if e.dist(mark.add(point{tc.stop, 0})) > .0001 {
				t.Fatalf("stopped %.3f from mark, want %.3f", e.dist(mark), tc.stop)
			}
		})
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
		if id == "rook" && v.WindupCue != "vent_pulse" || id == "fenn" && v.WindupCue != "surge" {
			t.Fatal("changed warning on reload", id, v.WindupCue)
		}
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
		guards := map[string]patrol{}
		wardrobe := map[string]patrol{}
		for _, p := range f.world.Patrols {
			if p.Livery != "" {
				wardrobe[p.ID] = p
			}
			if p.Group == "quarry_hoist" || p.Group == "brokenwatch" {
				guards[p.ID] = p
			}
		}
		outfits := map[string]string{}
		for _, id := range []string{"slate", "mine", "watch", "archer"} {
			coat := guards[id].Livery
			if coat == "" || outfits[coat] != "" {
				t.Fatal("missing or repeated guard outfit", id, outfits[coat])
			}
			outfits[coat] = id
		}
		for _, actor := range frame.Enemies {
			if p, ok := wardrobe[actor.ID]; ok && f.natives[actor.ID] == nil {
				if actor.Variant != "quarry" || actor.Livery != p.Livery || actor.Name != p.Name || p.Name == "" {
					t.Fatal("wrong guard form", actor)
				}
				delete(guards, actor.ID)
			} else if coat, ok := f.wild.coats[actor.ID]; ok {
				if actor.Variant != "regional" || actor.Livery != coat.Livery || actor.Name != coat.Creature {
					t.Fatal("wrong regional form", actor)
				}
			} else if f.natives[actor.ID] == nil && actor.Variant != "" {
				t.Fatal("leaked variation", actor)
			}
		}
		if len(guards) > 0 {
			t.Fatal("missing guard patrols", guards)
		}
	}
}

// Exercise the same frame payload that drives the danger ring and party HUD.
func TestHabitatWarningReentry(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		t.Run(id, func(t *testing.T) {
			f, i := nativeTrial(t, id)
			e := &f.Foes[i]
			f.Target = e.ID
			mark := f.anchor()
			h := f.story(id).Habitat
			outside := f.rules.Origin.Clear
			if h.Motion == "vent" {
				outside = h.Clear
			}
			for _, delta := range []float64{-.05, .05, -.05} {
				f.Members[0] = mark.add(point{Z: e.Radius + delta})
				v := f.frame(false)
				want := h.Warning
				if delta > 0 {
					want = outside
				}
				if v.Enemies[i].OpeningClear != (delta > 0) || v.Enemies[i].CastWarning != want || (v.Party[0].Impact > 0) != (delta < 0) {
					t.Fatal("warning disagreed with impact after crossing the ring", delta, v.Enemies[i].CastWarning)
				}
			}
			f.stopCast(e)
			if v := f.frame(false); v.Enemies[i].OpeningClear || v.Enemies[i].CastWarning != "" || v.Party[0].Impact > 0 {
				t.Fatal("interrupted cast retained an opening prompt")
			}
		})
	}
}

func TestHabitatPartyWarning(t *testing.T) {
	f := contractParty(t, "rook")
	pulse(f, fieldCommand{Action: "story:visit:rook"})
	d := f.story("rook")
	f.Target = d.stepID(1)
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
	e := &f.Foes[i]
	f.warp(e.add(point{-3, 0}))
	f.Leader = tank
	f.Members[healer] = e.add(point{-3, 3})
	f.Members[striker] = e.add(point{-4, -3})
	f.advanceFoe(i, .1)
	if !liveBlast(e) || f.Progress.Size != 3 {
		t.Fatal("expected a three-hero opening")
	}
	f.Members[tank] = e.add(point{0, 1.2})
	if path := os.Getenv("KITHLANDS_PARTY_VENT"); path != "" {
		f.Attack = [3]float64{5, 5, 5}
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	check := func(clear, risk bool, text string) {
		t.Helper()
		v := f.frame(false).Enemies[i]
		if v.OpeningClear != clear || v.PulseRisk != risk || v.CastWarning != text {
			t.Fatalf("clear %v, pulse %v, warning %q, want %v %v %q", v.OpeningClear, v.PulseRisk, v.CastWarning, clear, risk, text)
		}
	}
	h := d.Habitat
	check(true, true, h.Pulse.Approach)
	f.Leader = healer
	check(true, true, h.Pulse.Name+" • "+f.impactName(tank))
	f.Shield = 5
	f.Members[tank] = point{e.AOEX, e.AOEZ}
	check(false, false, h.Warning)
	f.Members[tank] = e.add(point{0, 3})
	check(true, false, h.Clear)
	f.Members[striker] = e.add(point{0, 1})
	f.Progress.HP[striker] = 0
	check(true, false, h.Clear)
	f.advanceFoe(i, e.Remaining)
	check(true, false, f.rules.Origin.Clear)
	f.Members[tank] = e.add(point{0, 1})
	check(false, false, h.Pulse.Warning)
}

func TestHabitatPulseHandoff(t *testing.T) {
	for _, step := range []int{1, 3} {
		f := contractParty(t, "rook")
		pulse(f, fieldCommand{Action: "story:visit:rook"})
		d := f.story("rook")
		id := d.stepID(step)
		e := f.foe(id)
		if e == nil {
			t.Fatal("missing newt on return visit", id)
		}
		f.warp(e.add(point{-3, 0}))
		f.Target = id
		f.Leader = tank
		f.Members[tank] = e.add(point{-3, 0})
		f.Members[healer] = e.add(point{-3, 3})
		f.Members[striker] = e.add(point{-4, -3})
		index := slices.IndexFunc(f.Foes, func(v foeState) bool { return v.ID == id })
		f.advanceFoe(index, .1)
		if f.Visiting != "rook" || f.Progress.Size != 3 || !liveBlast(e) {
			t.Fatal(id, f.Visiting, f.Progress.Size, e.Cast)
		}
		exit := f.frame(false).Party[tank].DodgeExit
		if exit == nil || exit.dist(point{e.AOEX, e.AOEZ}) <= e.Radius || exit.dist(e.point) <= d.Habitat.Pulse.Radius {
			t.Fatal("unsafe manual exit before newt pulse", id, exit)
		}
		f.handoff(healer)
		if got := f.frame(false).Enemies[index].PulseRadius; got != d.Habitat.Pulse.Radius {
			t.Fatalf("%s party pulse preview %.2f, want %.2f", id, got, d.Habitat.Pulse.Radius)
		}
		leader := f.anchor()
		first := point{e.AOEX, e.AOEZ}
		firstRadius := e.Radius
		hp := f.Progress.HP
		for tick := 0; tick < 60 && e.Cast != d.Habitat.Pulse.Name; tick++ {
			before := f.Members[tank]
			f.move(.05)
			if leader != f.anchor() || before.dist(f.Members[tank]) > .05*f.moveSpeed(tank)+1e-6 {
				t.Fatal("lost manual control or exceeded movement budget", id, tick)
			}
			f.advanceFoe(index, .05)
		}
		if e.Cast != d.Habitat.Pulse.Name || f.pendingPulse(e) != 0 || f.frame(false).Enemies[index].PulseRadius != 0 {
			t.Fatal(id, "pulse failed to replace opening blast", e.Cast)
		}
		if f.insideImpact(tank, first, firstRadius) || f.insideImpact(tank, e.point, d.Habitat.Pulse.Radius) {
			t.Fatalf("%s tank exposed after handoff at %.2f from first blast and %.2f from pulse", id, first.dist(f.Members[tank]), e.dist(f.Members[tank]))
		}
		for tick := 0; tick < 60 && liveBlast(e); tick++ {
			f.move(.05)
			if tick > 6 && e.dist(f.Members[tank]) < e.Radius+.35 {
				t.Fatal(id, "tank crowded the pulse rim", e.dist(f.Members[tank]))
			}
			f.advanceFoe(index, .05)
		}
		if e.Stun <= 0 || hp != f.Progress.HP || leader != f.anchor() {
			t.Fatal(id, "failed to dodge both blasts", hp, f.Progress.HP, e.Stun)
		}
	}
}

func TestHabitatPulseApproach(t *testing.T) {
	f, i := nativeTrial(t, "rook")
	e := &f.Foes[i]
	h := f.story("rook").Habitat
	mark := f.anchor()
	for _, step := range []struct {
		pos     point
		warning string
		clear   bool
	}{
		{mark, h.Warning, false},
		{e.point, h.Pulse.Approach, true},
		{e.add(point{Z: h.Pulse.Radius + .1}), h.Clear, true},
		{e.add(point{Z: h.Pulse.Radius - .1}), h.Pulse.Approach, true},
		{mark, h.Warning, false},
	} {
		f.Members[0] = step.pos
		view := f.frame(false)
		if got := view.Enemies[i]; got.CastWarning != step.warning || got.PulseRisk != (step.warning == h.Pulse.Approach) || got.OpeningClear != step.clear || (view.Party[0].Impact == 0) != step.clear {
			t.Fatal(step.pos, got.CastWarning, step.warning, view.Party[0].Impact)
		}
	}
	f.Members[0] = e.point
	f.advanceFoe(i, e.Remaining)
	view := f.frame(false)
	if view.Enemies[i].CastWarning != h.Pulse.Warning || view.Enemies[i].PulseRisk || view.Party[0].Impact <= 0 {
		t.Fatal("pulse did not replace the advance warning")
	}
}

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
			h := f.story(id).Habitat
			want, cue := "", ""
			if v.Cast != "" {
				cue = h.Motion
				want = h.Warning
				if h.Motion == "vent" && v.Cast == h.Pulse.Name {
					want = h.Pulse.Warning
					cue = "vent_pulse"
				}
				if impact == 0 {
					want = f.rules.Origin.Clear
					if h.Motion == "vent" && v.Cast != h.Pulse.Name {
						want = h.Clear
					}
				}
			}
			var radius float64
			if cue == "vent" {
				radius = h.Pulse.Radius
			}
			if v.PulseRadius != radius || bytes.Contains(data, []byte(`"pulse_radius":`)) != (radius > 0) {
				t.Fatalf("%s cast %q pulse preview %.2f, want %.2f and omit when zero", id, v.Cast, v.PulseRadius, radius)
			}
			if v.OpeningClear != (v.Cast != "" && impact == 0) {
				t.Fatalf("unexpected opening clearance for %q at impact %f", v.Cast, impact)
			}
			if v.WindupCue != cue {
				t.Fatalf("cast %q cue %q, want %q", v.Cast, v.WindupCue, cue)
			}
			if v.Cast != "" && v.OpenerTravel != h.Travel || v.Cast == "" && v.OpenerTravel != 0 {
				t.Fatal("cast travel window", v.Cast, v.OpenerTravel)
			}
			if v.CastWarning != want {
				t.Fatalf("cast %q warning %q, want %q", v.Cast, v.CastWarning, want)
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
