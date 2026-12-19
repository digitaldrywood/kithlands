package main

import (
	"maps"
	"strings"
	"testing"
	"time"
)

// Poll every 100 ms, just as campaign.tick does. Delay starts at the first
// observed warning, not the server's internal mark time. Negative means
// continue the offensive rotation without manually countering.
type warningClock struct {
	delay, first, warnings, unavailable int
	target, cast                        string
	remaining                           float64
	answered, tried, single             bool
}

func (w *warningClock) counter(v fieldFrame, tick int) string {
	var mark fieldEnemy
	for _, e := range v.Enemies {
		if e.ID == v.Target && e.Remaining > 0 {
			mark = e
			break
		}
	}
	if mark.Cast == "" {
		w.cast = ""
		return ""
	}
	// Consecutive warnings can replace one another without an idle frame.
	if mark.ID != w.target || mark.Cast != w.cast || mark.Remaining > w.remaining {
		w.first, w.answered, w.tried = tick, false, false
		w.warnings++
	}
	w.target, w.cast, w.remaining = mark.ID, mark.Cast, mark.Remaining
	if w.delay < 0 || w.answered || tick-w.first < w.delay {
		return ""
	}
	if w.single {
		w.answered = true
		for _, s := range v.Skills {
			if s.Counter {
				return s.ID
			}
		}
		w.unavailable++
		return ""
	}
	for _, slot := range []int{4, 1} {
		s := v.Skills[slot]
		if v.Remaining == 0 && !s.Locked && s.Reason == "" {
			w.answered = true
			return s.ID
		}
	}
	// Count a blocked first attempt once. Retry on later snapshots only
	// while that same warning is still active.
	if !w.tried {
		w.tried = true
		w.unavailable++
	}
	return ""
}

// Same non-counter choices as campaign.fight, at a fixed 900 ms cadence.
// If a counter coincides with a routine decision it takes that input slot.
func rotationWithoutCounters(v fieldFrame) string {
	if v.Remaining > 0 {
		return ""
	}
	urgent := false
	for _, m := range v.Party {
		if m.HP > 0 && m.HP*2 < m.MaxHP {
			urgent = true
		}
	}
	for _, slot := range []int{3, 6, 8, 0, 2, 5} {
		s := v.Skills[slot]
		if !s.Locked && s.Reason == "" && (urgent || slot != 3 && slot != 6) {
			return s.ID
		}
	}
	return ""
}

// KITHLANDS_WARNING_DELAYS=1 KITHLANDS_PILGRIMAGE=2048/profiles-archivist,9107/profiles-archivist go test . -run '^TestPilgrimage$' -count=1 -v
func (p *pilgrimage) warningDelays(single bool) {
	p.replayWarnings("cf_boss", "", single, false)
}

func (p *pilgrimage) replayWarnings(boss, formation string, single, autoHealer bool) {
	if formation != "" {
		p.t.Logf("Boss %s, formation %s, healer auto override %t", boss, formation, autoHealer)
	}
	if single {
		p.t.Log("SINGLE seed,team,delay_ms,warnings,no_hint,interrupts,guards,during_cast,damage,low_pct,downs,wipes,won,late")
	} else {
		p.t.Log("REACTION seed,team,delay_ms,warnings,first_blocked,interrupts,guards,aftershocks,hits,damage,low_pct,downs,wipes,won,seconds,late")
	}
	for _, delay := range []int{-1, 0, 3, 7, 11, 15, 19, 23} {
		g := testGame(p.t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, p.path)
		if err != nil {
			p.t.Fatal(err)
		}
		if f.Progress.HP != p.f.Progress.HP || f.Members != p.f.Members || f.Elapsed != p.f.Elapsed || f.Mana != p.f.Mana || !maps.Equal(f.Cooldowns, p.f.Cooldowns) {
			p.t.Fatal("unmatched warning replay")
		}
		if autoHealer {
			f.updateProfile(healer, fieldOrder{Mode: "switch", Switch: "auto"})
			if f.selected(f.profilePair(healer).Switch) != "boss" {
				p.t.Fatal("healer did not select the boss profile")
			}
		}
		c := campaign{t: p.t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
		if formation != "" {
			c.input(fieldCommand{Formation: formation})
			if c.v.Formation != formation {
				c.fail("formation change failed")
			}
		}
		w := warningClock{delay: delay, single: single}
		interrupts, guards, overlapping, late := 0, 0, 0, 0
		for c.ticks < 3600 && c.wipes == 0 && f.foe(boss) != nil {
			action := w.counter(c.v, c.ticks)
			if action != "" && c.v.Remaining > 0 {
				overlapping++
			}
			if action == "" {
				if c.ticks%9 == 0 {
					action = rotationWithoutCounters(c.v)
				}
				c.tick(action)
				continue
			}
			before := c.counters
			expired := f.expiredCounter(action, fieldPulse.Seconds())
			c.tick(action)
			if expired && c.counters == before {
				late++
				continue
			}
			if c.counters != before+1 {
				c.fail("unconfirmed " + action)
			}
			switch action {
			case "interrupt":
				interrupts++
			case "guard":
				guards++
			default:
				c.fail("unexpected counter")
			}
		}
		won := c.wipes == 0 && f.Rescue.Secured[boss]
		if single {
			p.t.Logf("SINGLE %d,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%t,%d", f.Seed, strings.Join(f.Lineup[:], "-"), delay*100, w.warnings, w.unavailable, interrupts, guards, overlapping, c.guardianDamage, c.low, c.downs, c.wipes, won, late)
		} else {
			p.t.Logf("REACTION %d,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%t,%.1f,%d", f.Seed, strings.Join(f.Lineup[:], "-"), delay*100, w.warnings, w.unavailable, interrupts, guards, c.aftershocks, c.guardianHits, c.guardianDamage, c.low, c.downs, c.wipes, won, f.Elapsed-p.f.Elapsed, late)
		}
		if !won && c.wipes == 0 || w.warnings == 0 || c.counters != interrupts+guards {
			c.fail("incomplete warning replay or unconfirmed input")
		}
	}
}

func TestWarningClock(t *testing.T) {
	v := fieldFrame{Target: "boss", Skills: make([]fieldSkill, 5), Enemies: []fieldEnemy{{ID: "boss", fieldCast: fieldCast{Cast: "Primary", Remaining: 2}}}}
	v.Skills[4].ID = "interrupt"
	v.Skills[1].ID = "guard"
	w := warningClock{delay: 3}
	for i, want := range []string{"", "", "", "interrupt", "", "", "", "", "", "", "guard", ""} {
		switch i {
		case 5:
			v.Enemies[0].Cast = "Echo"
		case 8:
			v.Remaining = .2
		case 10:
			v.Remaining = 0
			v.Skills[4].Locked = true
		}
		if got := w.counter(v, i); got != want {
			t.Fatalf("tick %d sent %q, want %q", i, got, want)
		}
	}
	if w.warnings != 2 || w.unavailable != 1 {
		t.Fatal(w)
	}
}

func TestWarningExpired(t *testing.T) {
	v := fieldFrame{Target: "boss", Skills: make([]fieldSkill, 5), Enemies: []fieldEnemy{{ID: "boss", fieldCast: fieldCast{Cast: "Primary", Remaining: .2}}}}
	v.Skills[4].ID = "interrupt"
	for _, delay := range []int{-1, 2} {
		w := warningClock{delay: delay}
		for tick, remaining := range []float64{.2, .1, 0, .2, .1, .2, .1, 0} {
			v.Enemies[0].Remaining = remaining
			if got := w.counter(v, tick); got != "" {
				t.Fatalf("delay %d tick %d sent late %q", delay, tick, got)
			}
		}
		if w.warnings != 3 || w.unavailable != 0 {
			t.Fatal(w)
		}
	}
}

// Respond to the second circle from a stationary start after a guarded
// primary. Keep holding right, as in the browser joystick exercise.
func TestAftershockDelay(t *testing.T) {
	for _, kind := range []string{"wake_lord", "wake_singer", "wake_forger"} {
		t.Run(kind, func(t *testing.T) {
			escaped, hit := false, false
			for _, delay := range []int{0, 3, 5, 7, 9, 11, 13, 15, 17} {
				f, i := tideWindup(t, kind)
				e := &f.Foes[i]
				v := pulse(f, fieldCommand{Action: "guard"})
				for j := 0; j < 40 && !e.Aftershock; j++ {
					v = pulse(f, fieldCommand{})
				}
				if !e.Aftershock || !liveBlast(e) || f.Shield <= 0 {
					t.Fatal("missing guarded follow-up")
				}
				hp := v.Party[0].HP
				duration := e.Remaining
				center := point{e.AOEX, e.AOEZ}
				radius := e.Radius
				for j := 0; j < 30 && liveBlast(e); j++ {
					var cmd fieldCommand
					if j >= delay {
						cmd.DX = 1
					}
					v = pulse(f, cmd)
				}
				damaged := false
				released := false
				for _, event := range v.Events {
					if event.Actor != e.ID {
						continue
					}
					released = released || event.Kind == "rupture"
					damaged = damaged || event.Kind == "hit" && event.Target == "0"
				}
				if !released || liveBlast(e) {
					t.Fatal("did not observe release")
				}
				escaped = escaped || !damaged
				hit = hit || damaged
				t.Logf("ECHO %s,%d,%.2f,%.2f,%.2f,%d,%d,%t", kind, delay*100, duration, radius, f.anchor().dist(center), hp, v.Party[0].HP, damaged)
			}
			if !escaped || !hit {
				t.Fatal("expected both avoidable and late responses")
			}
		})
	}
}

func TestSingleWarningPress(t *testing.T) {
	v := fieldFrame{Target: "boss", Skills: []fieldSkill{{ID: "interrupt"}}, Enemies: []fieldEnemy{{ID: "boss", fieldCast: fieldCast{Cast: "Primary", Remaining: 2}}}}
	w := warningClock{single: true, delay: 1}
	for tick, want := range []string{"", "", "", "", "interrupt", ""} {
		switch tick {
		case 2:
			v.Skills[0].Counter = true
		case 3:
			v.Enemies[0].Cast = "Echo"
			v.Remaining = .5
		}
		if got := w.counter(v, tick); got != want {
			t.Fatalf("tick %d got %q, want %q", tick, got, want)
		}
	}
	if w.warnings != 2 || w.unavailable != 1 {
		t.Fatal(w)
	}
}
