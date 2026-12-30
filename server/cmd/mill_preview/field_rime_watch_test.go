package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRidgeWatchApproaches(t *testing.T) {
	f := fresh(t)
	original := 0
	for _, p := range f.world.Patrols {
		if p.Group == "fork_watch" && p.ID != "rime_pack1" && !p.OwnPace {
			t.Errorf("%s should have an independent rhythm", p.ID)
		}
		if p.OwnPace {
			continue
		}
		if strings.HasPrefix(p.ID, rarePrefix) && p.PacePhase != float64(original) {
			t.Errorf("shifted %s rhythm to %.2f, want %d", p.ID, p.PacePhase, original)
		}
		original++
	}
	i, ooze := f.liveFoe("rime_pack1")
	f.awardXP(f.rules.Levels[ooze.Level-1])
	f.rest(&f.Progress)
	r := f.wild.Regions[3]
	for _, clue := range []string{f.huntNotice(r).Description, f.routeClue(r, 2)} {
		for _, word := range []string{"west", "poacher", "hound"} {
			if !strings.Contains(clue, word) {
				t.Fatalf("missing %q in %q", word, clue)
			}
		}
	}
	for _, test := range []struct {
		at   point
		want []string
	}{
		{point{64, 424}, nil},
		{point{69.6, 425}, []string{"fork_hound"}},
		{point{73, 426}, []string{"fork_hound", "fork_slinger"}},
	} {
		f.warpInFormation(test.at)
		ids, _ := f.patrolAssistIDs(i)
		if !slices.Equal(ids, test.want) {
			t.Fatalf("at %v got %v, want %v", test.at, ids, test.want)
		}
	}
	c := &campaign{t: t, f: f, v: f.frame(true), low: 100, dodgeWarnings: true}
	c.tick("")
	c.tick("")
	for _, id := range []string{ooze.ID, "fork_hound", "fork_slinger"} {
		if e := f.foe(id); e == nil || !e.Chasing {
			t.Fatalf("missed %s", id)
		}
	}
	exit := point{66, 404}
	c.input(fieldCommand{Go: true, point: exit})
	for range 160 {
		c.tick("")
	}
	if c.v.Combat || c.wipes != 0 || f.anchor().dist(exit) > .5 {
		t.Fatal("unsafe retreat", f.anchor(), c.wipes)
	}
	for _, id := range []string{ooze.ID, "fork_hound", "fork_slinger"} {
		e := f.foe(id)
		if e == nil || e.Chasing || e.Returning || e.HP != e.MaxHP {
			t.Fatalf("patrol failed to reset %s", id)
		}
	}
	valeWalk(c, point{63, 424}, ooze.ID)
	if !c.v.Combat {
		c.tick("engage:" + ooze.ID)
	}
	for range 300 {
		if c.wipes > 0 || c.kills > 0 {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	if c.v.Combat || c.downs > 0 || ooze.HP > 0 || c.kills != 1 {
		t.Fatal("failed western retry", f.Progress.HP, c.kills)
	}
}

func TestEarnedRidgeWatch(t *testing.T) {
	path := os.Getenv("KITHLANDS_RIDGE_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_RIDGE_REPLAY to an earned pre-hunt Ridge Bell save")
	}
	for lane, at := range []point{{63, 424}, {69.6, 425}, {73, 426}} {
		for _, mode := range []string{"active", "basic", "idle"} {
			t.Run(fmt.Sprintf("%d-%s", lane+1, mode), func(t *testing.T) {
				c := ferryCheckpoint(t, restSaveCopy(t, path))
				f := c.f
				c.pressure = &partyPressure{}
				p := &pilgrimage{campaign: c}
				profile := os.Getenv("KITHLANDS_RIDGE_ORDER")
				if profile != "" && f.Progress.Size > 1 {
					p.roadOrders(profile)
				}
				c.dodgeWarnings = true
				c.visit(ridgeHunt)
				c.turn("reply:accept:" + ridgeHunt)
				valeWalk(c, point{67, 405}, "")
				if c.wipes > 0 || c.v.Council != nil || f.Marks[ridgeHunt] == 0 {
					t.Fatal("could not reach ridge")
				}
				c.low, c.kills = 100, 0
				c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
				start, initial := f.Elapsed, f.Progress.HP
				meals, drinks := f.count("ration"), f.count("water")
				c.dodgeWarnings, c.soloBasics = mode == "active", mode == "basic"
				c.input(fieldCommand{Go: true, point: at})
				peak := 0
				walking := true
				for range 1000 {
					if c.wipes > 0 || c.v.Afterlife != nil {
						break
					}
					if !c.v.Combat {
						if peak > 0 {
							break
						}
						if len(f.path) == 0 {
							c.tick("engage:rime_pack1")
						} else {
							c.tick("")
						}
						continue
					}
					n := 0
					for _, id := range []string{"rime_pack1", "fork_hound", "fork_slinger"} {
						if e := f.foe(id); e != nil && e.Chasing && e.HP > 0 {
							n++
						}
					}
					peak = max(n, peak)
					if walking && peak < lane+1 && f.anchor().dist(at) > .45 {
						if len(f.path) == 0 {
							c.input(fieldCommand{Go: true, point: at})
						} else {
							c.tick("")
						}
						continue
					}
					if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" && walking && mode == "active" {
						name := filepath.Join(dir, fmt.Sprintf("%d-watch-%d.json", f.Progress.Size, lane+1))
						if _, err := os.Lstat(name); !os.IsNotExist(err) {
							t.Fatal(name)
						}
						if err := f.save(name); err != nil {
							t.Fatal(err)
						}
					}
					walking = false
					if mode == "idle" {
						c.tick("")
					} else {
						c.fight()
					}
				}
				t.Logf("profile=%s hp=%v to %v %.1fs damage=%d healing=%d mana=%.0f casts=%v stops=%v hits=%v", profile, initial, f.Progress.HP, f.Elapsed-start, c.pressure.damage, c.pressure.heal, c.pressure.mana, c.patrolCasts, c.patrolStops, c.patrolImpacts)
				t.Logf("heroes=%d peak=%d wins=%d low=%d%% downs=%d wipes=%d", f.Progress.Size, peak, c.kills, c.low, c.downs, c.wipes)
				if peak == 0 || lane == 0 && peak != 1 || c.v.Combat && c.wipes == 0 || mode == "active" && (c.wipes > 0 || f.Marks["sweep:rime_pack1"] == 0) {
					t.Fatal("unresolved ridge approach")
				}
				if plan := os.Getenv("KITHLANDS_RIDGE_CHAIN"); (plan == "press" || plan == "rest") && mode == "basic" && c.downs == 0 {
					ridgeFollow(c, plan)
				}
				if os.Getenv("KITHLANDS_RIDGE_CONTINUE") == "1" && mode == "active" {
					c.provisioned = f.Progress.Size == 1
					c.catchBreath()
					p.completeDistrictHunt(f.wild.Regions[3])
					t.Logf("Return %.1fs kills=%d downs=%d wipes=%d food=%d water=%d hp=%v", f.Elapsed-start, c.kills, c.downs, c.wipes, meals-f.count("ration"), drinks-f.count("water"), f.Progress.HP)
					if c.wipes != 0 || !f.done(ridgeHunt) {
						t.Fatal("hunt incomplete")
					}
				}
			})
		}
	}
}

func ridgeFollow(c *campaign, plan string) {
	c.t.Helper()
	f := c.f
	start, before, meals, drinks := f.Elapsed, c.kills, c.meals, c.waterConsumed
	c.low = 100
	for range 2 {
		if plan == "rest" {
			for i := range c.v.Party {
				m := c.v.Party[i]
				if m.HP*4 < m.MaxHP*3 && f.count("ration") > 0 {
					c.packedBreak(i, "ration")
				}
				if f.Mana[i] < 70 && f.count("water") > 0 {
					c.packedBreak(i, "water")
				}
			}
		}
		foe := strings.TrimSuffix(strings.TrimPrefix(f.huntNotice(f.wild.Regions[3]).Action, "use:"), "_ground")
		if f.foe(foe) == nil {
			c.fail("no ridge lead " + foe)
		}
		kill := c.kills
		for n := 0; n < 1500 && c.downs == 0 && (c.v.Combat || c.kills == kill); n++ {
			switch {
			case c.v.Combat:
				c.fight()
			case len(f.path) > 0 || f.engaging != "":
				c.turn("")
			case f.foe(foe).dist(f.anchor()) <= engageRange:
				c.turn("engage:" + foe)
			default:
				c.input(fieldCommand{Go: true, point: f.place(foe + "_ground").point})
			}
		}
		if c.downs > 0 {
			break
		}
		if c.v.Combat || c.kills <= kill {
			c.fail("no further kill " + foe)
		}
	}
	c.t.Logf("CHAIN %s %.1fs kills=%d downs=%d low=%d%% food=%d drinks=%d hp=%v", plan, f.Elapsed-start, c.kills-before, c.downs, c.low, c.meals-meals, c.waterConsumed-drinks, f.Progress.HP)
}

func TestRidgeSplinters(t *testing.T) {
	for _, id := range []string{"fork_hound", "rime_pack1", "rime_pack3"} {
		for _, response := range []string{"spread", "guard", "interrupt", "escape", "ignore"} {
			t.Run(id+"/"+response, func(t *testing.T) {
				f := fresh(t)
				f.unlock("rook")
				f.unlock("mira")
				i, e := f.liveFoe(id)
				f.awardXP(f.rules.Levels[e.Level-1])
				f.rest(&f.Progress)
				f.warpInFormation(e.add(point{X: -2}))
				f.advanceFoe(i, .05)
				f.advanceFoe(i, .2)
				p := f.currentPatrol(i)
				if e.Cast != p.Opener.Name || p.FollowUp == nil {
					t.Fatal("missing ridge attack", e.fieldCast)
				}
				at := point{e.AOEX, e.AOEZ}
				away := at.add(point{Z: -5})
				f.Members = [3]point{at, at, away}
				if warn := f.frame(false).Enemies[i]; warn.CastWarning != p.Opener.Warning || !warn.PriorityWarning {
					t.Fatal("missing counter", warn.CastWarning)
				}
				switch response {
				case "guard":
					f.Shield = 4
					f.Members[striker] = away
				case "interrupt":
					f.stopCast(e)
				case "spread":
					f.Members[striker] = away
					if id == "fork_hound" {
						f.Members[tank] = away
					}
				}
				f.advanceFoe(i, e.Remaining+.01)
				if response != "escape" && response != "ignore" {
					if liveBlast(e) {
						t.Fatal("counter failed", e.fieldCast)
					}
					return
				}
				if e.Cast != p.FollowUp.Name || e.Remaining < 1.8 || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning {
					t.Fatal("unreadable burst", e.fieldCast)
				}
				if response == "escape" {
					f.Members[tank] = away
				}
				f.advanceFoe(i, e.Remaining+.01)
				if (f.afterWound(tank, 100) < 100) != (response == "ignore") || f.afterWound(healer, 100) < 100 {
					t.Fatal("incorrect injury", f.Progress.HP)
				}
			})
		}
	}
}
