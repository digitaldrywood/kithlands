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
		profiles: true, path: path,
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

func compareCourt(t *testing.T, team [3]string, seed int64) {
	p := arriveAtCourt(t, team, seed)
	for _, mode := range []string{"regular", "relaxed", "no-counter", "basic", "basic-early", "basic-late", "guard", "interrupt"} {
		t.Run(mode, func(t *testing.T) {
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
			q.fightVesper()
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
	p := arriveAtCourt(t, [3]string{"alden", "kest", "oren"}, 7331)
	p.visit("amber_arch")
	if p.v.Combat || p.f.Marks["kill:warden_hound"] != 0 {
		t.Fatal("expected an unengaged boss")
	}
	if err := p.f.save(out); err != nil {
		t.Fatal(err)
	}
}
