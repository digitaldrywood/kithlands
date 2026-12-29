package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValeEscape(t *testing.T) {
	proof := os.Getenv("KITHLANDS_ESCAPE")
	if proof == "" {
		t.Skip("Set KITHLANDS_ESCAPE to a new proof directory")
	}
	for _, size := range []int{1, 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			f, path := pilgrimWorld(t, 2048, "alden")
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true}, path: path, prepared: true}
			p.turn("guide:seen")
			if size == 3 {
				p.origins([3]string{"alden", "rook", "mira"})
			} else {
				pilotBakery(p.campaign)
				p.recruit("alden")
			}
			p.refit()
			f = p.f
			for _, dest := range []point{{2, -29}, {11, -36}} {
				for range 400 {
					if p.v.Combat {
						p.fight()
					} else if f.anchor().dist(dest) < .2 {
						break
					} else if len(f.path) == 0 {
						p.input(fieldCommand{Go: true, point: dest})
					} else {
						p.tick("")
					}
				}
				if f.anchor().dist(dest) > .2 {
					p.fail("missed pass")
				}
			}
			out := filepath.Join(proof, fmt.Sprintf("before-%d.json", size))
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("new output folder required")
			}
			if err := f.save(out); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "click"} {
				c := ferryCheckpoint(t, out)
				f := c.f
				first, second := f.foe("slate"), f.foe("mine")
				for range 30 {
					if c.v.Combat {
						break
					}
					c.input(fieldCommand{DX: 1})
				}
				t.Logf("PULL size=%d mode=%s level=%d from=%v hp=%v first=%v %t second=%v %t", size, mode, f.level(), f.anchor(), f.Progress.HP, first.point, first.Chasing, second.point, second.Chasing)
				if !first.Chasing || second.Chasing {
					c.fail("need solo lookout")
				}
				dest := point{21, -36}
				if mode == "click" {
					if err := f.save(filepath.Join(proof, fmt.Sprintf("pull-%d.json", size))); err != nil {
						t.Fatal(err)
					}
				}
				joined := false
				for i := range 150 {
					if mode == "run" {
						delta := dest.sub(f.anchor())
						c.input(fieldCommand{DX: delta.X, DZ: delta.Z})
					} else if i == 0 {
						c.input(fieldCommand{Go: true, point: dest})
					} else {
						c.tick("")
					}
					if !joined && second.Chasing {
						joined = true
						t.Logf("JOIN %.1fs pos=%v path=%v", float64(i+1)/10, f.anchor(), f.path)
					}
					if f.anchor().dist(dest) < .3 || c.wipes > 0 || c.v.Afterlife != nil {
						break
					}
				}
				if !joined || f.anchor().dist(dest) > .3 {
					c.fail("reinforcement cancelled move")
				}
				dest = point{4, -36}
				for i := range 70 {
					if f.anchor().dist(dest) < .3 {
						break
					}
					if mode == "run" {
						c.input(fieldCommand{DX: -1})
					} else if i == 0 {
						c.input(fieldCommand{Go: true, point: dest})
					} else {
						c.tick("")
					}
				}
				for range 90 {
					if !c.v.Combat && f.foe("mine") != nil {
						break
					}
					c.tick("")
				}
				t.Logf("END size=%d mode=%s joined=%v reached=%v pos=%v members=%v hp=%v low=%d%% wipes=%d kill=%d combat=%t path=%v", size, mode, joined, f.anchor().dist(dest) < .3, f.anchor(), f.Members, f.Progress.HP, c.low, c.wipes, c.kills, c.v.Combat, f.path)
				if !joined || f.anchor().dist(dest) > .3 || c.v.Combat || c.wipes > 0 || c.downs > 0 {
					c.fail("could not break away")
				}
				if second.HP != second.MaxHP || second.Threat != [3]float64{} {
					c.fail("rigger did not reset")
				}
				t.Logf("AFTER mine=%v hp=%d/%d threat=%v healer mana=%.1f", second.point, second.HP, second.MaxHP, second.Threat, f.Mana[2])
				for range 90 {
					if second.Chasing {
						break
					}
					c.input(fieldCommand{DX: second.X - f.anchor().X, DZ: second.Z - f.anchor().Z})
				}
				if !second.Chasing {
					c.fail("no second pull")
				}
			}
		})
	}
}

func TestRangedReinforcementMove(t *testing.T) {
	for _, party := range []bool{false, true} {
		f := fresh(t)
		if party {
			f.unlock("rook")
			f.unlock("mira")
		}
		f.awardXP(f.rules.Levels[2])
		f.warpInFormation(point{16, -36})
		a, b := f.foe("slate"), f.foe("mine")
		a.point, b.point = point{20, -36}, point{26, -38}
		pulse(f, fieldCommand{})
		if !a.Chasing || b.Chasing {
			t.Fatal("opening pair")
		}
		goal := point{21, -36}
		pulse(f, fieldCommand{Go: true, point: goal})
		for range 12 {
			if b.Chasing {
				break
			}
			pulse(f, fieldCommand{})
		}
		if !b.Chasing || len(f.path) == 0 || f.path[len(f.path)-1] != goal {
			t.Fatal("second shooter cancelled explicit ground order", f.anchor(), f.path)
		}
		waitFor(t, f, func() bool { return f.anchor() == goal })
		if !f.inBattle() {
			t.Fatal("moving granted immunity")
		}
		if party {
			f.Progress.HP[tank] -= 8
			f.heal(healer, tank, 8)
			if a.Threat[healer] <= 0 || b.Threat[healer] <= 0 {
				t.Fatal("expected both shooters to notice healing")
			}
			exit := point{4, -36}
			pulse(f, fieldCommand{Go: true, point: exit})
			waitFor(t, f, func() bool { return !f.inBattle() && f.anchor() == exit && f.foe(b.ID) != nil })
			if b.Threat != [3]float64{} || b.HP != b.MaxHP || f.Members[healer].dist(exit) > formationTether || f.Progress.HP[healer] <= 0 {
				t.Fatal("party failed to break healing threat", b.Threat, f.Members, f.Progress.HP)
			}
		}
	}
}
