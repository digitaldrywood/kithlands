package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTernWatch(t *testing.T) {
	for _, mode := range []string{"legacy", "reeds", "clear"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[4] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:winter_oar", 1)
			f.warpInFormation(f.place("winter_pilot").point)
			if f.foe(cableRat) != nil || f.foe(cableKnife) != nil {
				t.Fatal("unguarded first crossing required")
			}
			c := &campaign{t: t, f: f, v: f.frame(true), walkQuests: true, dodgeWarnings: true, low: 100}
			c.acceptQuest("winter_brake")
			if mode == "clear" {
				g := reloadOrders(t, f)
				e := g.foe(cableRat)
				if e == nil {
					t.Fatal("missing first guard")
				}
				g.hit(e, g.Leader, 2*e.HP, "strike")
				h := reloadOrders(t, g)
				if h.foe(cableRat) != nil || h.foe(cableKnife) == nil || h.cableClear() || h.Marks[ternScreen] != 0 {
					t.Fatal("partial clear lost or rewarded on reload")
				}
			}
			if mode == "legacy" {
				delete(f.Marks, ternTrail)
			}
			f = reloadOrders(t, f)
			c.f, c.v = f, f.frame(true)
			if f.Marks[ternDeadline] != 0 || (f.foe(cableRat) != nil) != (mode != "legacy") || (f.foe(cableKnife) != nil) != (mode != "legacy") {
				t.Fatal("incorrect patrol or deadline after reload")
			}
			challengeTern(c, mode, ternWest, "")
		})
	}
}

func challengeTern(c *campaign, mode, bank, proof string) {
	f := c.f
	snapshot := func(at string) {
		if proof != "" {
			if err := f.save(proof + "-" + at + ".json"); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	sneak := mode == "reeds"
	clear := mode == "clear"
	snapshot("start")
	if sneak {
		valeWalk(c, point{-73.9, 154}, "")
		valeWalk(c, point{-73.9, 135}, "")
	}
	c.visit("toll_pier_ice_reed")
	if f.Marks[ternDeadline] != 0 || f.cableClear() != clear {
		c.fail("wrong patrol result before releasing brake")
	}
	snapshot("release")
	replyPier(c, "toll_pier_ice_reed", ":winter_brake:0:0")
	if sneak {
		valeWalk(c, point{-73.9, 154}, "")
	}
	pierChoice(c, "toll_pier_ice_boat", ":winter_brake:1:0")
	if f.foe(cableRat) != nil || f.foe(cableKnife) != nil || (f.Marks[ternScreen] > 0) != clear || !clear && f.Marks["cleared:"+cableRat]+f.Marks["cleared:"+cableKnife] != 0 {
		c.fail("unexpected cable reward")
	}
	pilotTernLamp(c, bank)
	if (f.patrolReach(f.secondToll.tern.Watch.West, 5) == 0) != (clear && bank == ternWest) || (f.patrolReach(f.secondToll.tern.Watch.East, 5) == 0) != (clear && bank == ternEast) {
		c.fail("wrong bank screened")
	}
	c.visit(bank)
	snapshot("light")
	start := f.Elapsed
	if clear {
		replyPier(c, bank, ":winter_light:1:1")
		if !f.near(f.place(ternBow)) {
			c.fail("missed return ride")
		}
	} else {
		if _, _, step := f.winterAction(bank); len(step.Choices) != 1 {
			c.fail("unearned return ride")
		}
		replyPier(c, bank, ":winter_light:1:0")
	}
	if f.screenWolf(f.secondToll.tern.Watch.West) || f.screenWolf(f.secondToll.tern.Watch.East) {
		c.fail("permanent wolf cover")
	}
	pilotTernFinish(c, bank)
	c.t.Logf("lamp to Nim and both crossings %.1fs", f.Elapsed-start)
	if mode == "clear" {
		g := reloadOrders(c.t, f)
		if g.foe(cableRat) != nil || g.foe(cableKnife) != nil || !g.cableClear() || g.ternLanding() != bank || !g.done("winter_light") {
			c.fail("lost Tern resolution")
		}
	}
}

func TestEarnedTernTrail(t *testing.T) {
	dir := os.Getenv("KITHLANDS_TERN_ROOT")
	if dir == "" {
		t.Skip("set KITHLANDS_TERN_ROOT to earned pre-Tern departures")
	}
	for _, hero := range []string{"alden", "mira", "rook", "trio", "brin", "fenn", "kest", "oren", "sol", "vara"} {
		for _, mode := range []string{"clear", "reeds"} {
			t.Run(hero+"/"+mode, func(t *testing.T) {
				c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(dir, hero+".json")))
				c.dodgeWarnings = true
				c.pressure = &partyPressure{}
				c.patrolCasts = map[string]int{}
				c.patrolStops = map[string]int{}
				bank := ternWest
				if hero == "mira" || hero == "brin" || hero == "sol" || hero == "fenn" {
					bank = ternEast
				}
				start := c.f.Elapsed
				xp := c.f.Progress.XP
				pilotTernStart(c)
				proof := ""
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					proof = filepath.Join(out, hero+"-"+mode)
				}
				challengeTern(c, mode, bank, proof)
				t.Logf("JOURNEY %s %s level%d %d→%d time%.1f combat%.1f low%d downs%d wipes%d kills%d meals%d bandages%d casts%v stops%v", hero, mode, c.v.Level, xp, c.f.Progress.XP, c.f.Elapsed-start, float64(c.combat)*.1, c.low, c.downs, c.wipes, c.kills, c.meals, c.f.count("bandage"), c.patrolCasts, c.patrolStops)
				if c.downs+c.wipes > 0 {
					t.Fatal("failed rescue")
				}
			})
		}
	}
}

func TestTernAttrition(t *testing.T) {
	dir := os.Getenv("KITHLANDS_TERN_CASTS")
	if dir == "" {
		t.Skip("set KITHLANDS_TERN_CASTS to saved approaches from TestEarnedTernTrail")
	}
	for _, hero := range []string{"alden", "mira", "rook", "trio"} {
		for _, mode := range []string{"basic", "rush", "skills", "ration", "bandage"} {
			t.Run(hero+"/"+mode, func(t *testing.T) {
				c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(dir, hero+"-clear-start.json")))
				f := c.f
				dest := f.place("toll_pier_ice_reed")
				c.soloBasics = mode == "basic" || mode == "rush"
				c.pressure = &partyPressure{}
				c.patrolCasts = map[string]int{}
				c.patrolStops = map[string]int{}
				stop, joined := 0., false
				start := f.Elapsed
				for range 650 {
					if c.wipes > 0 || c.v.Afterlife != nil || f.near(dest) && !c.v.Combat {
						break
					}
					a, b := f.foe(cableRat), f.foe(cableKnife)
					if a != nil && b != nil && a.Chasing && b.Chasing {
						joined = true
					}
					switch {
					case c.v.Combat && (mode != "rush" || joined || b == nil || a == nil):
						c.fight()
					case !c.v.Combat && a == nil && b != nil && stop == 0 && (mode == "ration" || mode == "bandage"):
						then := f.Elapsed
						c.tick("consume:" + mode)
						for range 120 {
							if f.supply.Cast == "" || c.v.Combat {
								break
							}
							c.tick("")
						}
						stop = f.Elapsed - then
					case len(f.path) == 0:
						c.input(fieldCommand{Go: true, point: dest.point})
					default:
						c.tick("")
					}
				}
				if c.wipes == 0 && c.v.Afterlife == nil && !f.near(dest) {
					c.fail("stalled on trail")
				}
				t.Logf("ATTRITION %s %s both=%t time=%.1f pause=%.1f low=%d HP=%v kills=%d meals=%d bandages=%d downs=%d wipes=%d", hero, mode, joined, f.Elapsed-start, stop, c.low, f.Progress.HP, c.kills, c.meals, f.count("bandage"), c.downs, c.wipes)
			})
		}
	}
}
