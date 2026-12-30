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
				c.dodgeWarnings = true
				c.visit(ridgeHunt)
				c.turn("reply:accept:" + ridgeHunt)
				valeWalk(c, point{67, 405}, "")
				if c.wipes > 0 || c.v.Council != nil || f.Marks[ridgeHunt] == 0 {
					t.Fatal("could not reach ridge")
				}
				c.low, c.kills = 100, 0
				c.dodgeWarnings, c.soloBasics = mode == "active", mode == "basic"
				c.input(fieldCommand{Go: true, point: at})
				peak := 0
				walking := true
				for range 550 {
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
				t.Logf("heroes=%d peak=%d wins=%d low=%d%% downs=%d wipes=%d", f.Progress.Size, peak, c.kills, c.low, c.downs, c.wipes)
				if peak == 0 || lane == 0 && peak != 1 || c.v.Combat && c.wipes == 0 || mode == "active" && (c.wipes > 0 || f.Marks["sweep:rime_pack1"] == 0) {
					t.Fatal("unresolved ridge approach")
				}
			})
		}
	}
}
