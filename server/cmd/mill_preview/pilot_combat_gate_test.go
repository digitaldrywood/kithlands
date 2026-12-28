package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestPilotCombatGateSolo(t *testing.T) {
	for _, start := range []struct {
		home  string
		jobs  []string
		route func(*campaign, bool)
	}{
		{"alden", []string{"cleave", "chain", "spring", "oath"}, nil},
		{"oren", []string{"bloom", "ward"}, pilotReedwayRoute},
		{"vara", []string{"leech", "frost", "song", "barrier"}, pilotTestimonyRoute},
		{"fenn", []string{"anchor"}, pilotConchRoute},
		{"sol", []string{"flame"}, pilotAssayRoute},
	} {
		for _, job := range start.jobs {
			t.Run(job, func(t *testing.T) {
				var c *campaign
				if start.home == "alden" {
					c = pilotFounder(t, job)
				} else {
					g := testGame(t)
					g.chooseFounder = true
					path := filepath.Join(t.TempDir(), "gate.json")
					f, err := g.newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					c = &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
					c.tick("create:" + start.home + ":" + job + ":Dara")
					checkFounderInventory(t, c.v)
					start.route(c, true)
					if c.v.Visiting == start.home {
						c.turn("story:leave")
					}
					if !f.completedOrigin(start.home) {
						p := pilgrimage{campaign: c, path: path}
						p.recruit(start.home)
					}
				}
				c.visit("camp")
				if c.f.hero(start.home).ClassID != job || len(c.v.Party) != 1 || c.v.Level < 3 || c.wipes != 0 {
					c.fail("wrong solo checkpoint")
				}
				runCombatGates(t, c.f, job)
			})
		}
	}
}

func TestPilotCombatGateParty(t *testing.T) {
	c := pilotFounder(t, "cleave")
	p := pilgrimage{campaign: c}
	for _, home := range []string{"rook", "mira"} {
		p.visit("camp")
		p.recruit(home)
	}
	c.visit("camp")
	if len(c.v.Party) != 3 || !c.f.allAutomatic() || c.wipes != 0 {
		c.fail("wrong party checkpoint")
	}
	runCombatGates(t, c.f, "trio")
}

func runCombatGates(t *testing.T, base *fieldSession, job string) {
	for _, scenario := range []string{"chain", "double", "retreat", "respond", "miss", "corner"} {
		t.Run(scenario, func(t *testing.T) {
			f := reloadOrders(t, base)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, dodgeWarnings: true, patrolCasts: map[string]int{}, patrolImpacts: map[string]int{}}
			switch scenario {
			case "double", "retreat":
				gateWalk(c, f.place("slate_pass").point.add(point{X: 6}), "slate")
			case "respond", "miss":
				e := f.foe("stalker")
				if e == nil {
					c.fail("missing roadside bat")
				}
				gateWalk(c, e.point, "stalker")
				if !e.Chasing {
					c.tick("engage:stalker")
					for i := 0; i < 100 && !e.Chasing; i++ {
						c.tick("")
					}
				}
				if !e.Chasing {
					c.fail("bat did not engage")
				}
				c.input(fieldCommand{Go: true, point: f.anchor(), Target: "stalker"})
			case "corner":
				gateWalk(c, point{X: 23.5, Z: -5}, "archer")
			}
			if c.wipes != 0 {
				c.fail("defeated before comparison")
			}
			start := c.v.Party[0]
			level := c.v.Level
			before := *c
			mana, potions := f.Mana, f.count("potion")
			c.low = 100 * start.HP / start.MaxHP
			c.patrolImpacts = map[string]int{}
			switch scenario {
			case "chain":
				c.dodgeWarnings = false
				for _, id := range []string{"pine", "stag", "barley"} {
					if c.wipes > 0 {
						break
					}
					e := f.foe(id)
					if e == nil {
						c.fail("missing " + id)
					}
					if e.dist(f.anchor()) > engageRange {
						gateWalk(c, e.point, id)
					}
					c.tick("engage:" + id)
					gateBattle(c, e)
				}
				if c.encounters < 3 || c.kills < 3 {
					c.fail("missing solo pulls")
				}
			case "double", "retreat":
				a, b := f.foe("slate"), f.foe("mine")
				if a == nil || b == nil || !a.Chasing || !b.Chasing {
					c.fail("missing linked patrol")
				}
				if scenario == "double" {
					gateBattle(c, a, b)
				} else {
					safe := f.place("slate_pass").point.add(point{X: -16})
					for i := 0; i < 120 && c.v.Combat && c.wipes == 0; i++ {
						if i == 0 || len(f.path) == 0 {
							c.input(fieldCommand{Go: true, point: safe, Target: "clear"})
						} else {
							c.tick("")
						}
					}
					if c.v.Combat || a.Chasing || b.Chasing || a.HP == 0 || b.HP == 0 || c.wipes != 0 {
						c.fail("failed to escape")
					}
				}
			case "respond", "miss":
				e := f.foe("stalker")
				if e == nil {
					c.fail("lost roadside bat")
				}
				if scenario == "miss" {
					for i := 0; i < 50 && c.v.Combat; i++ {
						if e.Cast == "Roadside dive" {
							center := point{X: e.AOEX, Z: e.AOEZ}
							if center.dist(f.anchor()) > e.Radius && len(f.path) == 0 {
								c.input(fieldCommand{Go: true, point: center})
								continue
							}
						} else if c.patrolCasts["Roadside dive"] > 0 {
							break
						}
						c.tick("")
					}
					if c.patrolImpacts["Roadside dive"] == 0 {
						c.fail("missed response did not take the dive")
					}
				}
				gateBattle(c, e)
				if c.patrolCasts["Roadside dive"] == 0 {
					c.fail("missing roadside dive")
				}
			case "corner":
				e := f.foe("archer")
				if e == nil || e.dist(f.anchor()) > engageRange || f.mesh.clear(f.anchor(), e.point) {
					c.fail("no corner for archer")
				}
				c.tick("engage:archer")
				gateBattle(c, e)
			}
			if c.wipes > 0 && (scenario != "double" || len(c.v.Party) > 1) {
				t.Errorf("unexpected wipe in %s", scenario)
			}
			t.Logf("GATE job=%s mode=%s level=%d->%d hp=%d/%d->%d/%d low=%d combat=%.1f elapsed=%.1f kills=%d wipes=%d downs=%d damage=%d heals=%d counters=%d mana=%.1f->%.1f potions=%d impacts=%v", job, scenario, level, c.v.Level, start.HP, start.MaxHP, c.v.Party[0].HP, c.v.Party[0].MaxHP, c.low, float64(c.combat-before.combat)*fieldPulse.Seconds(), float64(c.ticks-before.ticks)*fieldPulse.Seconds(), c.kills-before.kills, c.wipes, c.downs, c.tankHits-before.tankHits, c.tankHeals-before.tankHeals, c.counters-before.counters, mana[:len(c.v.Party)], f.Mana[:len(c.v.Party)], potions-f.count("potion"), c.patrolImpacts)
		})
	}
}

func gateWalk(c *campaign, to point, id string) {
	c.input(fieldCommand{Go: true, point: to})
	for range 800 {
		e := c.f.foe(id)
		if e == nil || c.wipes != 0 {
			c.fail("lost route to " + id)
		}
		if id == "slate" && e.Chasing {
			rigger := c.f.foe("mine")
			if rigger == nil {
				c.fail("missing rigger")
			}
			if rigger.Chasing {
				return
			}
			if len(c.f.path) == 0 {
				c.input(fieldCommand{Go: true, point: to, Target: id})
			} else {
				c.tick("")
			}
			continue
		}
		if e.Chasing || c.f.anchor().dist(to) < .05 {
			return
		}
		switch {
		case c.v.Combat:
			c.fight()
		case len(c.f.path) == 0:
			c.input(fieldCommand{Go: true, point: to})
		default:
			c.tick("")
		}
	}
	c.fail("walk timeout " + id)
}

func gateBattle(c *campaign, enemies ...*foeState) {
	for range 400 {
		if c.wipes != 0 {
			return
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		var target string
		for _, e := range enemies {
			if e.HP > 0 {
				target = e.ID
				break
			}
		}
		if target == "" {
			return
		}
		if len(c.f.path) == 0 {
			c.tick("engage:" + target)
		} else {
			c.tick("")
		}
	}
	c.fail("battle timeout " + enemies[0].ID)
}
