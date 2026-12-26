package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Each trio earns its own checkpoint through normal recruitment and crafting.
// Only compare the drivers within a row. Different parties arrive with
// different timing, gear, health and mana.
func TestCourtPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_COURT_MATRIX") != "1" {
		t.Skip("set KITHLANDS_COURT_MATRIX=1 for complete starter journeys")
	}
	seed := int64(7331)
	if raw := os.Getenv("KITHLANDS_COURT_SEED"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 || n > 1<<52 {
			t.Fatalf("invalid world seed %q", raw)
		}
		seed = n
	}
	eachDefaultTrio(t, func(t *testing.T, team [3]string) {
		compareCourt(t, team, seed)
	})
}

func eachDefaultTrio(t *testing.T, run func(*testing.T, [3]string)) {
	heroes := fresh(t).heroes
	var byRole [3][]string
	for _, h := range heroes {
		for i, def := range heroes[:3] {
			if h.Role == def.Role {
				byRole[i] = append(byRole[i], h.ID)
			}
		}
	}
	for _, a := range byRole[tank] {
		for _, b := range byRole[striker] {
			for _, c := range byRole[healer] {
				team := [3]string{a, b, c}
				t.Run(strings.Join(team[:], "-"), func(t *testing.T) {
					t.Parallel()
					run(t, team)
				})
			}
		}
	}
}

func arriveAtCourt(t *testing.T, team [3]string, seed int64) *pilgrimage {
	f, path := pilgrimWorld(t, seed, team[tank])
	p := &pilgrimage{
		campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true},
		prepared: true, profiles: true, path: path,
	}
	p.turn("guide:seen")
	p.origins(team)
	p.vale()
	p.reachCourt()
	if p.f.Lineup != team || p.f.Marks["kill:warden_hound"] != 0 {
		t.Fatal("invalid checkpoint")
	}
	return p
}

func courtReplay(t *testing.T, p *pilgrimage, mode string) *pilgrimage {
	team := p.f.Lineup
	g := testGame(t)
	g.chooseFounder = true
	run, err := g.newField(fieldShared, p.path)
	if err != nil {
		t.Fatal(err)
	}
	run.graveyards = true
	q := &pilgrimage{campaign: &campaign{
		t: t, f: run, v: run.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100,
		skipCounters: mode == "no-counter", relaxedParty: mode == "relaxed", companionsOnly: strings.HasPrefix(mode, "basic"),
	}}
	if run.Lineup != team || run.Progress.HP != p.f.Progress.HP || run.Members != p.f.Members || run.Elapsed != p.f.Elapsed || run.Mana != p.f.Mana {
		t.Fatal("checkpoint drift")
	}
	// Change just the healer's Boss threshold before the first tick.
	boss := run.profilePair(healer).Boss
	switch mode {
	case "basic-early":
		boss.Heal = 90
	case "basic-late":
		boss.Heal = 60
	}
	if strings.HasPrefix(mode, "basic-") {
		run.updateProfile(healer, fieldOrder{Mode: "profile", Slot: "boss", Hero: team[healer], Profile: &boss})
	}
	if pair := run.profilePair(healer); pair.Switch != "auto" || pair.Boss.Heal != boss.Heal {
		t.Fatal("inactive healer profile")
	}
	if mode == "guard" || mode == "interrupt" {
		q.onlySkill = mode
	}
	return q
}

func (w *warningClock) wildfireCounter(v fieldFrame, tick int) string {
	for _, e := range v.Enemies {
		if e.ID == "vault_hound" && e.ID == v.Target && e.Cast == "Wildfire" && e.Remaining > 0 {
			return w.counter(v, tick)
		}
	}
	w.cast = ""
	return ""
}

func TestOrchardBurn(t *testing.T) {
	for _, tc := range []struct {
		name, cast  string
		hp, exposed int
		guard, echo bool
	}{
		{"stacked", "Wildfire", 50, 3, false, true},
		{"pair", "Wildfire", 50, 2, false, true},
		{"spread", "Wildfire", 50, 1, false, false},
		{"clear", "Wildfire", 50, 0, false, false},
		{"guarded", "Wildfire", 50, 3, true, false},
		{"earlier warning", "Briar circle", 90, 3, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, i := bossWindup(t, "warden_hound", releaseCase{cast: tc.cast, hp: tc.hp})
			e := &f.Foes[i]
			e.Level = f.court.Throne.Level
			e.HP = e.MaxHP / 2
			if tc.guard {
				f.Shield = e.Remaining + 1
			}
			for j := tc.exposed; j < 3; j++ {
				f.Members[j].X = e.AOEX + e.Radius + 1
			}
			f.advanceFoe(i, e.Remaining+.01)
			if e.Aftershock != tc.echo || liveBlast(e) != tc.echo {
				t.Fatalf("unexpected follow-up %+v", e.fieldCast)
			}
			if tc.echo {
				if warning := f.frame(false).Enemies[i].CastWarning; !strings.Contains(warning, "mana lost") {
					t.Fatalf("missing mana loss during aftershock: %q", warning)
				}
				e.endWindup()
				frame := f.frame(false)
				if frame.Enemies[i].CastWarning != "" || strings.Contains(frame.Message, "Aftershock") {
					t.Fatal("stale aftershock after interrupt")
				}
			}
			for j, m := range f.frame(false).Party {
				wounded := tc.cast == "Wildfire" && !tc.guard && j < tc.exposed
				if (m.Wound > 0) != wounded || (m.HealLoss > 0) != wounded {
					t.Fatalf("member %d, wound %.1f, heal loss %d", j, m.Wound, m.HealLoss)
				}
				if wounded {
					before := f.Progress.HP[j]
					f.aid(&f.Progress, healer, j, 10)
					if f.Progress.HP[j]-before != 7 {
						t.Fatal("expected a 30% healing penalty")
					}
				}
			}
		})
	}
}

func TestVesperWildfireMana(t *testing.T) {
	for _, response := range []string{"stay", "guard", "move"} {
		t.Run(response, func(t *testing.T) {
			f, i := bossWindup(t, "warden_hound", releaseCase{cast: "Wildfire", hp: 50})
			e := &f.Foes[i]
			if !strings.Contains(f.Progress.Message, "12 mana") {
				t.Fatal(f.Progress.Message)
			}
			f.Progress.Message = "Recharging"
			warning := ""
			for _, enemy := range f.frame(false).Enemies {
				if enemy.ID == e.ID {
					warning = enemy.CastWarning
				}
			}
			if !strings.Contains(warning, "12 mana") {
				t.Fatal("lost cast warning during cooldown")
			}
			f.Mana = [3]float64{45, 6, 80}
			want := f.Mana
			switch response {
			case "stay":
				want = [3]float64{33, 0, 68}
			case "guard":
				f.Shield = e.Remaining + 1
			case "move":
				f.Members[healer].X = e.AOEX + e.Radius + 1
				want = [3]float64{33, 0, 80}
			}
			f.advanceFoe(i, e.Remaining+.01)
			if f.Mana != want {
				t.Fatalf("mana %v, want %v", f.Mana, want)
			}
		})
	}
}

func TestVesperWildfireDelay(t *testing.T) {
	if os.Getenv("KITHLANDS_WILDFIRE_DELAYS") != "1" {
		t.Skip("set KITHLANDS_WILDFIRE_DELAYS=1 for matched court replays")
	}
	for _, team := range [][3]string{
		{"alden", "kest", "oren"}, {"alden", "rook", "oren"},
		{"sol", "kest", "oren"}, {"sol", "rook", "oren"},
		{"brin", "kest", "mira"}, {"brin", "rook", "mira"},
	} {
		t.Run(strings.Join(team[:], "-"), func(t *testing.T) {
			p := arriveAtCourt(t, team, 9107)
			type outcome struct {
				warnings, ticks, downs, wipes, damage, healing, low int
			}
			var control outcome
			for _, delay := range []int{-1, 0, 7, 15, 23, 27} {
				name := "none"
				if delay >= 0 {
					name = strconv.Itoa(delay*100) + "ms"
				}
				t.Run(name, func(t *testing.T) {
					q := courtReplay(t, p, "basic-late")
					q.route("amber_arch", "engage:vault_hound")
					w := warningClock{delay: delay, single: true}
					interrupts, guards := 0, 0
					for stop := q.ticks + 2700; q.ticks < stop && q.wipes == 0 && q.f.Marks["kill:warden_hound"] == 0; {
						action := w.wildfireCounter(q.v, q.ticks)
						switch action {
						case "interrupt":
							interrupts++
						case "guard":
							guards++
						case "":
						default:
							q.fail("unexpected Wildfire counter")
						}
						q.tick(action)
					}
					won := q.f.Marks["kill:warden_hound"] == 1
					result := outcome{w.warnings, q.ticks, q.downs, q.wipes, q.tankHits, q.tankHeals, q.low}
					t.Logf("WILDFIRE team=%s delay=%s warnings=%d unavailable=%d interrupts=%d guards=%d won=%t downs=%d wipes=%d tank_damage=%d tank_healing=%d low=%d seconds=%.1f", strings.Join(team[:], "-"), name, w.warnings, w.unavailable, interrupts, guards, won, q.downs, q.wipes, q.tankHits, q.tankHeals, q.low, q.f.Elapsed-p.f.Elapsed)
					if w.warnings == 0 || !won && q.wipes == 0 || q.counters != interrupts+guards || q.counters+w.unavailable > w.warnings {
						q.fail("missing Wildfire, unresolved fight or unconfirmed press")
					}
					if delay < 0 {
						control = result
					}
					if delay < 0 || delay == 27 {
						if q.counters+w.unavailable != 0 || control.warnings > 0 && result != control {
							t.Fatalf("late or disabled input changed the fight: got %+v, control %+v", result, control)
						}
					} else if delay == 0 && q.counters+w.unavailable != w.warnings {
						q.fail("missed immediate Wildfire response")
					}
				})
			}
		})
	}
}

func (p *pilgrimage) relayVesper() {
	check := func(mode string) {
		p.t.Helper()
		for i, m := range p.v.Party {
			if m.Tactic.Active != mode || m.Tactic.Switch != "auto" || p.f.roleIndex(i) != i {
				p.fail("incorrect " + mode + " orders for " + m.HeroID)
			}
		}
	}
	check("normal")
	p.route("amber_arch", "engage:vault_hound")
	leads := []int{healer, striker, tank}
	switches := 0
	for i := 0; i < 300 && p.f.Marks["kill:warden_hound"] == 0 && p.wipes == 0; i++ {
		if p.f.bossEngaged() {
			check("boss")
			if switches < len(leads) && p.f.Progress.HP[leads[switches]] > 0 {
				next := leads[switches]
				previous := p.f.Leader
				target := p.f.Target
				p.input(fieldCommand{Leader: &next})
				if p.f.Leader != next || previous == next || p.f.Target != target && p.f.foe(target) != nil {
					p.fail("lost control or active target")
				}
				switches++
			}
		}
		p.fight()
	}
	if switches != len(leads) || p.f.Progress.BossWins < 1 || p.f.Marks["kill:warden_hound"] == 0 || p.wipes > 0 {
		p.fail("failed handoffs against Vesper")
	}
	check("normal")
}

func compareCourt(t *testing.T, team [3]string, seed int64) {
	p := arriveAtCourt(t, team, seed)
	for _, mode := range []string{"regular", "relay", "relaxed", "no-counter", "basic", "basic-early", "basic-late", "guard", "interrupt"} {
		t.Run(mode, func(t *testing.T) {
			q := courtReplay(t, p, mode)
			run := q.f
			boss := run.profilePair(healer).Boss
			if mode == "relay" {
				q.relayVesper()
			} else {
				q.fightVesper()
			}
			if q.skipCounters && (q.skippedCounters == 0 || q.counters != 0) {
				q.fail("expected counter opportunities without player counters")
			}
			if q.onlySkill != "" && q.counters == 0 {
				q.fail("no counter resolved")
			}
			won := run.Marks["kill:warden_hound"] == 1
			t.Logf("COURT team=%s mode=%s start=%v won=%t downs=%d wipes=%d low=%d seconds=%.1f skipped=%d seed=%d heal=%d received=%d restored=%d counters=%d withheld=%d", strings.Join(team[:], "-"), mode, p.f.Progress.HP, won, q.downs, q.wipes, q.low, run.Elapsed-p.f.Elapsed, q.skippedInterrupts, seed, boss.Heal, q.tankHits, q.tankHeals, q.counters, q.skippedCounters)
			if q.combat == 0 || (!won && q.wipes == 0) || (mode == "regular" && !won) {
				q.fail("unresolved Vesper fight or regular driver loss")
			}
			if !won {
				q.retryCourt()
			}
		})
	}
}

func (p *pilgrimage) retryCourt() {
	if p.v.Afterlife == nil || p.v.Afterlife.Stage != "fallen" || len(p.v.Afterlife.Hits) == 0 || p.wipes != 1 {
		p.fail("missing graveyard choice or damage history")
	}
	path := filepath.Join(p.t.TempDir(), "fallen.json")
	if err := p.f.save(path); err != nil {
		p.t.Fatal(err)
	}
	for _, choice := range []string{"release", "revive"} {
		p.t.Run(choice, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if delta := archiveDelta(p.f, f); delta != "" {
				t.Fatal("fallen party reload changed", delta)
			}
			f.graveyards = true
			r := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}}
			if a := r.v.Afterlife; a == nil || a.Stage != "fallen" || len(a.Hits) == 0 {
				r.fail("lost defeat on reload")
			}
			r.tick("recovery:" + choice)
			if choice == "release" {
				if a := r.v.Afterlife; a == nil || a.Stage != "spirit" {
					r.fail("missing spirit")
				}
				r.tick("recovery:walk")
				for range 300 {
					if r.v.Afterlife == nil || r.v.Afterlife.CanReclaim {
						break
					}
					r.tick("")
				}
				r.tick("recovery:reclaim")
				if r.v.Afterlife != nil || f.ReturningGrace <= 0 {
					r.fail("could not reclaim at Vesper")
				}
			} else if a := r.v.Afterlife; a == nil || a.Stage != "weak" || a.Remaining <= 0 {
				r.fail("missing graveyard weakness")
			}
			leader := tank
			r.input(fieldCommand{Leader: &leader})
			r.fightVesper()
			if f.Marks["kill:warden_hound"] != 1 || r.wipes != 0 {
				r.fail("Vesper rematch failed")
			}
			t.Logf("REMATCH choice=%s downs=%d elapsed=%.1f", choice, r.downs, f.Elapsed-p.f.Elapsed)
		})
	}
}

// Provide a reproducible browser fight at the arch with only earned gear.
// The first engage command and every cast belong to the live client.
func TestCourtFixture(t *testing.T) {
	out := os.Getenv("KITHLANDS_COURT_FIXTURE")
	if out == "" {
		t.Skip("browser fixture only")
	}
	var f *fieldSession
	want := os.Getenv("KITHLANDS_PREVIEW_TARGET")
	switch want {
	case "vault_belfry":
		f = marchingTrio(t)
		f.awardXP(f.rules.Levels[6])
		f.questItem("bells", 2)
		f.warp(f.place("vault_return").point.add(point{7, 1.5}))
	case "lock_captain":
		f = lockCampaign(t).f
		f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
		f.wakeLock("captain")
		f.warp(f.place(steward).point.add(point{Z: -10.8}))
	case "", "vault_hound":
		team := [3]string{"alden", "kest", "oren"}
		heritage := os.Getenv("KITHLANDS_COURT_HERITAGE") == "1"
		if heritage {
			team[tank] = "sol"
		}
		p := arriveAtCourt(t, team, 7331)
		p.visit("amber_arch")
		if p.v.Combat || p.f.Marks["kill:warden_hound"] != 0 {
			t.Fatal("expected an unengaged boss")
		}
		f = p.f
		if heritage {
			f.Cooldowns["interrupt"], f.Cooldowns["guard"] = 20, 20
			f.Mana[tank] = 100
		}
	default:
		t.Fatal("unknown preview target", want)
	}
	if want != "" {
		f.FirstSteps = false
		if v := f.frame(false); v.ScoutID != want || v.Combat || v.Target != "" {
			t.Fatalf("wanted idle %s, got scout %q, target %q, combat %t", want, v.ScoutID, v.Target, v.Combat)
		}
	}
	if err := f.save(out); err != nil {
		t.Fatal(err)
	}
}
