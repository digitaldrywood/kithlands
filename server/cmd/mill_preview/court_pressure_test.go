package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Each trio earns its own checkpoint through normal recruitment and crafting.
// Only compare the three drivers within a row. Different parties arrive with
// different timing, gear, health and mana.
func TestCourtPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_COURT_MATRIX") != "1" {
		t.Skip("set KITHLANDS_COURT_MATRIX=1 for complete starter journeys")
	}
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
					compareCourt(t, team)
				})
			}
		}
	}
}

func arriveAtCourt(t *testing.T, team [3]string) *pilgrimage {
	f, path := pilgrimWorld(t, 7331, team[tank])
	p := &pilgrimage{
		campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100},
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

func compareCourt(t *testing.T, team [3]string) {
	p := arriveAtCourt(t, team)
	for _, mode := range []string{"regular", "relaxed", "basic"} {
		t.Run(mode, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			run, err := g.newField(fieldShared, p.path)
			if err != nil {
				t.Fatal(err)
			}
			q := &pilgrimage{campaign: &campaign{
				t: t, f: run, v: run.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100,
				relaxedParty: mode == "relaxed", companionsOnly: mode == "basic",
			}}
			if run.Lineup != team || run.Progress.HP != p.f.Progress.HP || run.Members != p.f.Members || run.Elapsed != p.f.Elapsed || run.Mana != p.f.Mana {
				t.Fatal("checkpoint drift")
			}
			q.fightVesper()
			won := run.Marks["kill:warden_hound"] == 1
			t.Logf("COURT team=%s mode=%s start=%v won=%t downs=%d wipes=%d low=%d seconds=%.1f skipped=%d", strings.Join(team[:], "-"), mode, p.f.Progress.HP, won, q.downs, q.wipes, q.low, run.Elapsed-p.f.Elapsed, q.skippedInterrupts)
			if q.combat == 0 || (!won && q.wipes == 0) || (mode == "regular" && !won) {
				q.fail("unresolved Vesper fight or regular driver loss")
			}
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
	p := arriveAtCourt(t, [3]string{"alden", "kest", "oren"})
	p.visit("amber_arch")
	if p.v.Combat || p.f.Marks["kill:warden_hound"] != 0 {
		t.Fatal("expected an unengaged boss")
	}
	if err := p.f.save(out); err != nil {
		t.Fatal(err)
	}
}
