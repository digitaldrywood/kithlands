package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestYardArrival(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	to := os.Getenv("KITHLANDS_YARD_DIR")
	if root == "" || to == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR and an empty KITHLANDS_YARD_DIR")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(to, name+".json")
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("choose an empty output directory")
			}
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			approachYard(p, side)
			pilotYardLeg(p, dir, false, 4, true)
			f := p.f
			if f.progress(f.secondToll.coal.Yard.Jobs[3].Quest) != 2 || f.foe("yard_cowl") == nil || f.foe("yard_cowl").HP <= 0 || p.v.Combat {
				p.fail("unsafe arrival")
			}
			t.Logf("Approach %v HP %v Mana %v low %d%%", f.anchor(), f.Progress.HP, f.Mana, p.low)
			if err := f.save(out); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func yardProof(t *testing.T, f *fieldSession, name string) {
	t.Helper()
	if dir := os.Getenv("KITHLANDS_YARD_PROOF"); dir != "" {
		out := filepath.Join(dir, name)
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("choose an empty proof directory")
		}
		if err := f.save(out); err != nil {
			t.Fatal(err)
		}
		t.Logf("Proof %s at %v", out, f.anchor())
	}
}

func yardKite(t *testing.T, dir, source, mode string) *campaign {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, source)
	if err != nil {
		t.Fatal(err)
	}
	e := f.foe("yard_cowl")
	if e == nil || e.HP != e.MaxHP || f.progress(f.secondToll.coal.Yard.Jobs[3].Quest) != 2 {
		t.Fatal("expected the kiln crossing")
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, pressure: &partyPressure{}, patrolCasts: map[string]int{}, patrolStops: map[string]int{}, patrolImpacts: map[string]int{}}
	if f.Progress.Size == 3 && mode != "earned" {
		formation := "wedge"
		if mode == "spread" {
			formation = "spread"
		}
		c.input(fieldCommand{Formation: formation})
		for i := 1; i < 3; i++ {
			c.input(fieldCommand{Order: &fieldOrder{Mode: "use_profile", Hero: f.Lineup[i]}})
		}
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[0], Switch: "auto"}})
		if !f.allAutomatic() {
			c.fail("missing default companion profiles")
		}
	}
	c.soloBasics = mode == "basic"
	c.dodgeWarnings = mode != "basic"
	hp := f.Progress.HP
	c.input(fieldCommand{Go: true, point: f.place(yardPrefix + "kiln").point})
	proof := mode == "rest" || mode == "earned"
	for range 1080 {
		if proof && !c.v.Combat && e.dist(f.anchor()) <= 9 {
			yardProof(t, f, "approach-"+filepath.Base(source))
			proof = false
		}

		if c.wipes > 0 || !c.v.Combat && e.HP <= 0 {
			break
		}
		if c.v.Combat {
			c.fight()
		} else if f.pending == "" && len(f.path) == 0 {
			c.input(fieldCommand{Go: true, point: f.place(yardPrefix + "kiln").point})
		} else {
			c.turn("")
		}
	}
	t.Logf("Kiln %d %s HP %v to %v low %d%% in %.1fs, downs %d, casts %v stopped %v hits %v healer %.1f mana", f.Progress.Size, mode, hp, f.Progress.HP, c.low, float64(c.combat)/10, c.downs, c.patrolCasts, c.patrolStops, c.patrolImpacts, c.pressure.mana)
	if c.encounters == 0 || c.wipes == 0 && e.HP > 0 {
		c.fail("did not settle kiln fight")
	}
	if mode != "basic" && c.wipes == 0 {
		j := f.secondToll.coal.Yard.Jobs[3]
		pierChoice(c, j.Steps[2].Site, ":2:0")
		pierChoice(c, j.Steps[3].Site, ":3:1")
		pierChoice(c, j.Steps[3].Site, ":3:0")
		if mode == "rest" || mode == "earned" {
			yardProof(t, f, "cradle-"+filepath.Base(source))
		}
		if mode == "supper" {
			pilotConsume(c, f.secondToll.coal.Yard.Pay[0])
		}
		if mode == "rest" || c.v.Party[0].HP*2 < c.v.Party[0].MaxHP {
			c.visit("coal_dorm")
			if mode == "rest" && c.v.Party[0].HP != c.v.Party[0].MaxHP {
				c.fail("toolroom did not heal")
			}
		}
		c.visit(j.Quest.NPC)
		t.Logf("Cradle %d %s HP %v low %d%% after %d fights and %.1fs combat", f.Progress.Size, mode, f.Progress.HP, c.low, c.encounters, float64(c.combat)/10)
	}
	return c
}

func TestYardPressure(t *testing.T) {
	root := os.Getenv("KITHLANDS_YARD_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_YARD_DIR to the earned yard approach directory")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		modes := []string{"basic", "active", "spread", "earned"}
		if name == "solo" {
			modes = []string{"basic", "active", "supper", "rest"}
		}
		for _, mode := range modes {
			t.Run(name+"/"+mode, func(t *testing.T) {
				c := yardKite(t, dir, filepath.Join(root, name+".json"), mode)
				if mode == "basic" && name == "solo" && c.wipes == 0 {
					c.fail("unattended founder survived")
				}
				if mode == "basic" && name == "trio" && c.downs == 0 && c.pressure.mana == 100 {
					c.fail("ignored kite without paying for healing")
				}
				if mode != "basic" && c.downs > 0 {
					c.fail("active response failed")
				}
			})
		}
	}
}
