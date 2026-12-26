package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type releaseCase struct {
	name, cast, label string
	hp, impactHP      int
}

func TestQueenIsolation(t *testing.T) {
	f := fresh(t)
	queen := f.rules.Foes["boss"].Phases
	for i, stage := range f.rescue.Stages {
		if !stage.Elite {
			continue
		}
		f.Rescue.Active, f.Rescue.Index = true, i
		idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == stage.Patrol })
		if idx < 0 {
			t.Fatal("missing elite", stage.Patrol)
		}
		spec := f.combatSpec(f.Foes[idx].fieldEnemy)
		if len(spec.Phases) != len(queen) {
			t.Fatalf("missing borrowed phases for %s", stage.Patrol)
		}
		for j, original := range queen {
			original.Release = ""
			original.Impact = 0
			original.WoundOnHit = false
			original.Rebound = ""
			if spec.Phases[j] != original {
				t.Fatalf("unexpected elite phase at %s: %+v", stage.Patrol, spec.Phases[j])
			}
		}
	}
	for _, contract := range f.contractBook {
		for _, stage := range contract.Stages {
			if stage.Kind == "boss" || stage.Partner == "boss" {
				t.Fatalf("unexpected Queen in contract %s", contract.ID)
			}
		}
	}
	for _, e := range f.Foes {
		if (e.Kind == "boss") != (e.ID == f.reprise.Boss) {
			t.Fatalf("unexpected Queen placement: %s", e.ID)
		}
	}
}

func TestQueenHealingPenalty(t *testing.T) {
	for _, hp := range []int{100, 50, 20} {
		for _, response := range []string{"stand", "guard", "interrupt", "dodge"} {
			t.Run(fmt.Sprintf("%d_%s", hp, response), func(t *testing.T) {
				f, e := belfryTrial(t, 6)
				i := slices.IndexFunc(f.Foes, func(enemy foeState) bool { return enemy.ID == e.ID })
				e.HP, e.Hits, e.Chasing, e.Timer = e.MaxHP*hp/100, 1, true, 0
				e.Threat[tank] = 100
				f.Target = e.ID
				f.advanceFoe(i, .01)
				if !liveBlast(e) || e.Level >= f.rules.Resonance.Level {
					t.Fatal("expected normal first-visit bell", e)
				}
				warning := f.frame(false).Enemies[i].CastWarning
				if (warning == "Unguarded hit · Healing -30% for 4s") != (hp != 50) {
					t.Fatal("unexpected healing warning", e.Cast, warning)
				}
				if hp == 50 && (warning == "" || f.frame(false).Enemies[i].ReboundTarget == "") {
					t.Fatal("missing echo warning")
				}
				duration := e.Remaining
				if hp == 100 {
					e.HP = e.MaxHP / 2
				}
				switch response {
				case "guard", "interrupt":
					f.resolveCast(response, e)
					if f.frame(false).Enemies[i].CastWarning != "" {
						t.Fatal("healing warning after counter")
					}
				case "dodge":
					f.Members[tank].X = e.AOEX + e.Radius + 1
				}
				f.advanceFoe(i, duration)
				echo := hp == 50 && (response == "stand" || response == "dodge")
				if e.Aftershock != echo || echo && e.Cast != f.rules.Resonance.Name {
					t.Fatal("unexpected echo", e.Aftershock, e.Cast)
				}
				for j, m := range f.frame(false).Party {
					want := hp != 50 && response != "guard" && response != "interrupt" && (response != "dodge" || j != tank)
					if (m.Wound > 0) != want || (m.HealLoss > 0) != want {
						t.Fatal("unexpected bell impact", j, m.Wound, m.HealLoss, e.Aftershock)
					}
				}
			})
		}
	}
}

func TestQueenEchoTransfer(t *testing.T) {
	f, e := belfryTrial(t, 6)
	i := slices.IndexFunc(f.Foes, func(foe foeState) bool { return foe.ID == e.ID })
	f.Members[tank] = e.add(point{X: 1})
	f.Members[striker] = e.add(point{X: -4})
	f.Members[healer] = e.add(point{Z: 5})
	e.HP, e.Hits, e.Chasing, e.Timer = e.MaxHP/2, 1, true, 0
	e.Threat[tank] = 100
	f.Target = e.ID
	f.advanceFoe(i, .01)
	view := f.frame(false).Enemies[i]
	if view.Cast != "Shattered chime" || view.ExposedSlots != 1<<healer || view.ReboundTarget != f.Company[striker].Name {
		t.Fatal("wrong echo prediction", view.Cast, view.ExposedSlots, view.ReboundTarget)
	}
	f.Members[striker] = e.point
	view = f.frame(false).Enemies[i]
	if view.ReboundTarget != f.Company[tank].Name {
		t.Fatal("echo did not follow the farthest hero", view.ReboundTarget)
	}
	spot := f.Members[tank]
	f.advanceFoe(i, e.Remaining)
	if !e.Aftershock || e.Cast != f.rules.Resonance.Name || (point{e.AOEX, e.AOEZ}) != spot {
		t.Fatal("echo missed the announced position", e.fieldCast)
	}
	f = reloadOrders(t, f)
	e = &f.Foes[i]
	if !e.Aftershock || (point{e.AOEX, e.AOEZ}) != spot {
		t.Fatal("lost echo on reload")
	}
	f.Members[striker] = f.Members[healer]
	f.Members[tank] = f.Members[healer]
	hp := f.Progress.HP
	f.advanceFoe(i, e.Remaining)
	if hp != f.Progress.HP || liveBlast(e) {
		t.Fatal("moving out of the echo failed", hp, f.Progress.HP)
	}
}

func TestRepeatedBossExposure(t *testing.T) {
	for _, kind := range []string{"boss", "warden_hound"} {
		for _, response := range []string{"stand", "dodge", "guard", "interrupt"} {
			t.Run(kind+"/"+response, func(t *testing.T) {
				f := fresh(t)
				f.unlock("rook")
				f.unlock("mira")
				f.Progress.XP = f.rules.Levels[9]
				f.rest(&f.Progress)
				i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.Kind == kind })
				e := &f.Foes[i]
				f.warp(e.point)
				f.Target, e.Chasing = e.ID, true
				f.Members[healer].X += 4
				cast := f.combatSpec(e.fieldEnemy).Phases[0].Name
				f.markCast(e, cast, 2, 2.5, e.point)
				f.advanceFoe(i, 2)
				if e.ExposedLast != 3 || e.Aftershock {
					t.Fatal("wrong first strike", e.ExposedLast, e.Aftershock)
				}
				f.Members[striker].X += 4
				f.Members[healer] = e.point
				f.markCast(e, cast, 2, 2.5, e.point)
				if warning := f.frame(false).Enemies[i].CastWarning; warning != "Repeat hit on "+f.impactName(tank)+" · Healing -65% for 6s" {
					t.Fatal("missing repeat warning", warning)
				}
				switch response {
				case "guard", "interrupt":
					f.resolveCast(response, e)
				case "dodge":
					f.Members[tank].X += 4
				}
				if liveBlast(e) {
					f.advanceFoe(i, e.Remaining)
				}
				frame := f.frame(false)
				if frame.Party[healer].HealLoss > 30 || frame.Party[striker].HealLoss > 30 {
					t.Fatal("penalty crossed heroes")
				}
				if response != "stand" {
					if e.ExposedLast&1 != 0 || frame.Party[tank].HealLoss > 30 {
						t.Fatal("defense did not break the sequence")
					}
					return
				}
				if frame.Party[tank].HealLoss != 65 || frame.Party[tank].Wound != 6 {
					t.Fatal("missing deep wound")
				}
				path := filepath.Join(t.TempDir(), "wounded.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				resumed, err := testGame(t).newField(fieldShared, path)
				if err != nil || resumed.Foes[i].ExposedLast != e.ExposedLast || resumed.frame(false).Party[tank].HealLoss != 65 {
					t.Fatal("repeat penalty lost on reload", err)
				}
				if got := f.aid(&f.Progress, healer, tank, 20).Amount; got != -7 {
					t.Fatal("wrong healing", got)
				}
				f.rest(&f.Progress)
				e.disengage()
				if e.ExposedLast != 0 || f.frame(false).Party[tank].Wound > 0 || f.Cooldowns["deep:"+f.Lineup[tank]] > 0 {
					t.Fatal("penalty carried over")
				}
			})
		}
	}
}

func TestQueenRelease(t *testing.T) {
	testBossRelease(t, "boss", "toll", []releaseCase{
		{"dusk", "Bell of dusk", "toll", 100, 100},
		{"shards", "Shattered chime", "toll_shards", 50, 50},
		{"final", "Final toll", "toll_final", 20, 20},
		{"dusk_to_shards", "Bell of dusk", "toll", 100, 50},
		{"shards_to_final", "Shattered chime", "toll_shards", 50, 20},
		{"escape", "Shattered chime", "toll_shards", 50, 50},
		{"interrupt", "Final toll", "", 20, 20},
	})
}

func TestArchivistRelease(t *testing.T) {
	testBossRelease(t, "archivist", "undertow_echo", []releaseCase{
		{"flood", "Flood pulse", "flood", 100, 100},
		{"drain", "Memory drain", "drain", 50, 50},
		{"undertow", "Undertow", "undertow", 20, 20},
		{"flood_to_drain", "Flood pulse", "flood", 100, 50},
		{"drain_to_undertow", "Memory drain", "drain", 50, 20},
		{"escape", "Undertow", "undertow", 20, 20},
		{"interrupt", "Memory drain", "", 50, 50},
	})
}

func TestArchivistDrainKeepsPhase(t *testing.T) {
	for _, tc := range []releaseCase{{cast: "Memory drain", hp: 70}, {cast: "Undertow", hp: 30}} {
		t.Run(tc.cast, func(t *testing.T) {
			f, i := bossWindup(t, "archivist", tc)
			e := &f.Foes[i]
			stage, radius := e.Phase, e.Radius
			for j := 1; j < len(f.Members); j++ {
				f.Members[j].X = e.AOEX + e.Radius + 1
			}
			f.advanceFoe(i, e.Remaining)
			if e.HP*100 <= tc.hp*e.MaxHP || e.Aftershock {
				t.Fatalf("expected a single drain above %d%%, got %+v", tc.hp, e)
			}
			for tick := 0; tick < 150 && !liveBlast(e); tick++ {
				f.advanceFoe(i, .05)
			}
			if !liveBlast(e) || e.Phase != stage || e.Cast != tc.cast || e.Radius != radius {
				t.Fatalf("after healing, phase %d announced %q at radius %.2f, want phase %d %q at %.2f", e.Phase, e.Cast, e.Radius, stage, tc.cast, radius)
			}
			e.disengage()
			if e.Phase != 1 {
				t.Fatalf("disengage left phase %d", e.Phase)
			}
		})
	}
}

func TestVesperRelease(t *testing.T) {
	testBossRelease(t, "warden_hound", "briar", []releaseCase{
		{"briar", "Briar circle", "briar", 100, 100},
		{"fire", "Wildfire", "briar_fire", 50, 50},
		{"frost", "Snap of winter", "briar_frost", 20, 20},
		{"briar_to_fire", "Briar circle", "briar", 100, 50},
		{"fire_to_frost", "Wildfire", "briar_fire", 50, 20},
		{"escape", "Wildfire", "briar_fire", 50, 50},
		{"interrupt", "Snap of winter", "", 20, 20},
	})
}

func testBossRelease(t *testing.T, kind, echo string, cases []releaseCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hp := bossReleaseHP(t, kind, echo, tc)
			if tc.hp != tc.impactHP {
				tc.impactHP = tc.hp
				if want := bossReleaseHP(t, kind, echo, tc); hp != want {
					t.Fatalf("%s changed damage across phase boundary: remaining HP %v, want %v", tc.cast, hp, want)
				}
			}
		})
	}
}

func TestWildfireCounterDeadline(t *testing.T) {
	for _, action := range []string{"interrupt", "guard"} {
		for _, ms := range []int{2300, 2500, 2599, 2600, 2700} {
			for _, gap := range []int{150, 200, 300} {
				t.Run(fmt.Sprintf("%s_%dms_gap%d", action, ms, gap), func(t *testing.T) {
					f, i := bossWindup(t, "warden_hound", releaseCase{cast: "Wildfire", hp: 50})
					e := &f.Foes[i]
					f.Target = e.ID
					f.Attack = [3]float64{10, 10, 10}
					for left := ms - gap; left > 0; left -= 100 {
						f.step(fieldCommand{}, f.last.Add(time.Duration(min(left, 100))*time.Millisecond))
					}
					if e.Cast != "Wildfire" || !liveBlast(e) {
						t.Fatalf("missing warning before input: %+v", e.fieldCast)
					}
					hp, mana := f.Progress.HP, f.Mana[0]
					frame := f.step(fieldCommand{Action: action}, f.last.Add(time.Duration(gap)*time.Millisecond))
					hits := 0
					for _, event := range frame.Events {
						if event.Actor == e.ID && event.Kind == "rupture" && event.Label == "briar_fire" {
							hits++
						}
					}
					_, _, regen, _, _ := f.memberBonuses(0)
					afterBurn := max(0, mana-12)
					if ms < 2600 {
						interrupted := action == "interrupt" && e.Stun > 0 && !liveBlast(e)
						guarded := action == "guard" && f.Shield > 0 && liveBlast(e)
						if (!interrupted && !guarded) || hits != 0 || f.Cooldowns[action] <= 0 || f.Mana[0] >= mana {
							t.Fatalf("early counter failed: hits=%d stun=%v mana=%v message=%q", hits, e.Stun, f.Mana[0], f.Progress.Message)
						}
					} else if hits != 1 || hp == f.Progress.HP || !e.Aftershock || e.Stun > 0 || f.Shield > 0 || f.Cooldowns[action] > 0 || f.Mana[0] < afterBurn || f.Mana[0] > afterBurn+float64(gap*(4+regen))/1000+.001 {
						t.Fatalf("late counter: hits=%d hp=%v -> %v aftershock=%t stun=%v mana=%v", hits, hp, f.Progress.HP, e.Aftershock, e.Stun, f.Mana[0])
					}
				})
			}
		}
	}
}

func bossWindup(t *testing.T, kind string, tc releaseCase) (*fieldSession, int) {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[9]
	f.rest(&f.Progress)
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.Kind == kind })
	if i < 0 {
		t.Fatal("missing encounter", kind)
	}
	e := &f.Foes[i]
	// Raise only the encounter level to exercise the follow-up cast.
	e.Level = max(e.Level, f.rules.Resonance.Level)
	if kind == "archivist" {
		index := slices.IndexFunc(f.rescue.Stages, func(s frontierStep) bool { return s.Patrol == e.ID })
		if index < 0 {
			t.Fatal("missing archive stage")
		}
		f.Rescue = rescueState{Index: index, Active: true, Secured: map[string]bool{}}
		for _, id := range f.frontierStage().Wardens {
			f.Rescue.Secured[id] = true
		}
		f.deployFrontier()
	}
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
	return f, i
}

func bossReleaseHP(t *testing.T, kind, echo string, tc releaseCase) [3]int {
	t.Helper()
	f, i := bossWindup(t, kind, tc)
	e := &f.Foes[i]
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
		enemyHP := e.HP
		f.advanceFoe(i, duration)
		if label == "" && (hp != f.Progress.HP || liveBlast(e)) {
			t.Fatal("interrupted cast survived or dealt damage during stun")
		}
		f.advanceFoe(i, .01)
		var impacts []fieldEvent
		for _, event := range f.events {
			if event.Kind == "rupture" {
				impacts = append(impacts, event)
			}
		}
		if label == "" {
			basics := 0
			for _, event := range f.events {
				if event.Actor != e.ID || event.Kind != "hit" {
					continue
				}
				j, err := strconv.Atoi(event.Target)
				if err != nil || j < 0 || j >= len(hp) || (!event.Melee && event.Projectile == "") || e.Stun > 0 || basics > 0 {
					t.Fatalf("unexpected hit after interrupt: %+v", event)
				}
				hp[j] -= event.Amount
				basics++
			}
			if len(impacts) != 0 {
				t.Fatalf("interrupted cast released %+v", impacts)
			}
		} else if len(impacts) != 1 || impacts[0] != want {
			t.Fatalf("wanted one %+v, got %+v", want, impacts)
		}
		if !evade && label != "" && f.Progress.HP == hp {
			t.Fatal("release missed a party standing inside the mark")
		}
		if (evade || label == "") && (f.Progress.HP != hp || e.HP != enemyHP || liveBlast(e)) {
			t.Fatal("avoided cast damaged the party or left a warning")
		}
	}
	// Move one ally within the warning. The follow-up should land
	// on a different spot, so swapping the two centers fails.
	f.Members[2].X += 1
	e.HP = e.MaxHP * tc.impactHP / 100
	if tc.hp != tc.impactHP {
		before, warning := e.Phase, f.Progress.Message
		f.advanceFoe(i, .05)
		if e.Phase <= before || e.Cast != tc.cast || f.Progress.Message != warning {
			t.Fatalf("phase %d replaced active %q warning with %q", e.Phase, tc.cast, f.Progress.Message)
		}
	}
	if cue := f.frame(false).Enemies[i].WindupCue; cue == "" || (tc.name != "interrupt" && cue != tc.label) {
		t.Fatalf("%s warned for %q instead of %q", tc.cast, cue, tc.label)
	}
	resolve(tc.label, tc.name == "escape")
	if tc.name == "interrupt" && f.frame(false).Enemies[i].WindupCue != "" {
		t.Fatal("interrupted warning persisted")
	}
	if kind == "archivist" && tc.cast == f.rules.Foes[kind].Cast && e.HP != e.MaxHP*tc.impactHP/100 {
		t.Fatal("opening pulse gained life drain from the next phase")
	}
	if tc.name == "escape" || tc.name == "interrupt" {
		return f.Progress.HP
	}
	if !liveBlast(e) || !e.Aftershock {
		t.Fatal("expected a new aftershock warning")
	}
	resolve(echo, true)
	return f.Progress.HP
}
