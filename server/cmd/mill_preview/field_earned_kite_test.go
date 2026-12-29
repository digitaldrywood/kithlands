package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestEarnedKiteRoute(t *testing.T) {
	source := os.Getenv("KITHLANDS_KITE_FILE")
	if source == "" {
		t.Skip("Set KITHLANDS_KITE_FILE to an earned L20 save after Lightship")
	}
	dir := trialBandDir(t)
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, source)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "kite.json"), trialDir: dir}
	if c.v.Level != 20 || f.Progress.Size != 3 {
		t.Fatal("expected L20 trio")
	}
	mintGuide(p, "shelf_parallax", "salt_out", false)
	p.route("salt_out")
	pilotShelf(p, dir, 0)
	pierChoice(c, shelfSail, ":cross")
	trialCheckpoint(p, dir)
	pilotShelfKite(p, dir, 1)
}

func TestEarnedKiteControls(t *testing.T) {
	source := os.Getenv("KITHLANDS_KITE_WHISTLE")
	if source == "" {
		t.Skip("Set KITHLANDS_KITE_WHISTLE to an earned whistle.json")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"long", "short"} {
		for leader, role := range []string{"tank", "damage", "healer"} {
			for _, control := range []string{"active", "idle"} {
				t.Run(name+"-"+role+"-"+control, func(t *testing.T) {
					g := testGame(t)
					g.chooseFounder = true
					f, err := g.newField(dir, source)
					if err != nil {
						t.Fatal(err)
					}
					c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, patrolCasts: map[string]int{}, patrolImpacts: map[string]int{}, patrolStops: map[string]int{}}
					if c.v.Level != 20 || f.Progress.Size != 3 {
						t.Fatal("expected L20 trio")
					}
					s := f.shelfStep(kiteHunt, 0)
					pierChoice(c, s.Site, ":"+f.shelfToken(kiteHunt, 0)+strconv.Itoa(side))
					c.input(fieldCommand{Formation: "spread"})
					c.input(fieldCommand{Leader: &leader})
					e := f.foe(kiteBoss)
					if e == nil || f.Marks[kiteActive] != side+1 || f.Leader != leader {
						c.fail("lost call or leader")
					}
					start := f.Elapsed
					c.turn("engage:" + kiteBoss)
					for k := 0; k < 1100 && f.Marks[kiteActive] != 0 && c.wipes == 0 && c.v.Afterlife == nil; k++ {
						if k > 30 && !c.v.Combat && len(f.path) == 0 {
							c.fail("lost fight")
						}
						if control == "idle" {
							c.tick("")
							continue
						}
						for i, skill := range c.v.Skills {
							if skill.Owner != f.Leader {
								c.v.Skills[i].Locked = true
							}
						}
						c.fight()
					}
					t.Logf("KITE %s %.1fs low=%d%% downs=%d wipes=%d HP=%v boss=%d mana=%.1f interrupted=%v hits=%v", t.Name(), f.Elapsed-start, c.low, c.downs, c.wipes, f.Progress.HP, e.HP, f.Mana, c.patrolStops, c.patrolImpacts)
					if c.wipes == 0 && f.Marks[kiteActive] != 0 && c.v.Afterlife == nil {
						c.fail("unresolved Kite")
					}
					if control == "active" && (f.Marks[kiteActive] != 0 || c.wipes != 0 || e.LootID == "") {
						c.fail("active party lost")
					}
				})
			}
		}
	}
}

func TestKiteSnare(t *testing.T) {
	dir := trialBandDir(t)
	for _, response := range []string{"block", "dodge", "opening"} {
		t.Run(response, func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.unlock("rook")
			f.unlock("mira")
			f.rest(&f.Progress)
			f.questItem(kiteActive, 1)
			f.revivePatrol(kiteBoss)
			f.Leader = healer
			i, e := f.liveFoe(kiteBoss)
			if e == nil {
				t.Fatal("missing Kite")
			}
			f.warpInFormation(e.point)
			f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			f.Shield = 8
			f.Mana[healer] = 100
			f.Target = kiteBoss
			e.Chasing = true
			phase := f.secondToll.shelf.Kite.Phases[1]
			if response == "opening" {
				phase = f.secondToll.shelf.Kite.Phases[0]
			}
			f.markLevy(e, phase, tank)
			v := f.frame(false)
			m := v.Party[healer]
			if !m.ImpactGuarded || v.Enemies[i].CastWarning != phase.Levy.Warning {
				t.Fatal("missing shield or wrong warning", m.ImpactGuarded, v.Enemies[i].CastWarning)
			}
			want := 100.0
			if response == "opening" {
				if m.DodgeExit != nil {
					t.Fatal("opening block no longer safe")
				}
			} else {
				if m.DodgeExit == nil || v.Enemies[i].ExposedSlots&(1<<healer) == 0 {
					t.Fatal("no escape hint under guard")
				}
				if response == "dodge" {
					f.Members[healer] = *m.DodgeExit
				} else {
					want -= float64(phase.Levy.Mana)
				}
			}
			f.advanceFoe(i, e.Remaining)
			if f.Mana[healer] != want {
				t.Fatalf("%s mana %.1f want %.1f", response, f.Mana[healer], want)
			}
		})
	}
}
