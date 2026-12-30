package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEarnedCounterwalk(t *testing.T) {
	root := os.Getenv("KITHLANDS_COUNTERWALK")
	if root == "" {
		t.Skip("requires the earned Sound checkpoints from TestFreshWestRoadMint")
	}
	for _, valve := range []int{1, 2} {
		for _, mode := range []string{"preset", "active", "auto", "handoffs", "solo"} {
			t.Run(fmt.Sprintf("%d/%s", valve, mode), func(t *testing.T) {
				source, size := "1-watch-sound.json", 3
				solo := mode == "solo"
				if solo {
					source, size = "2-depot-sound.json", 1
				}
				path := restSaveCopy(t, filepath.Join(root, source))
				c := ferryCheckpoint(t, path)
				f := c.f
				if c.v.Level != 14 || !f.done("salt_cove") || f.done("salt_tender") || f.Progress.Size != size {
					t.Fatal("expected a level 14 company before the Mint")
				}
				p := &pilgrimage{campaign: c, path: path, continuous: true, skipBunks: true}
				c.provisioned, c.dodgeWarnings = true, true
				c.pressure = &partyPressure{}
				c.roles = &roadRoles{matched: &roadJourney{}}
				c.patrolCasts, c.patrolImpacts, c.patrolStops = map[string]int{}, map[string]int{}, map[string]int{}
				switch mode {
				case "preset", "active":
					p.roadOrders("preset")
				case "auto", "handoffs":
					p.roadOrders("auto")
				}
				c.companionsOnly = mode == "preset" || mode == "auto"
				if mode == "handoffs" {
					h := &trialHandoffs{waitForInjury: true}
					h.swaps[striker].skill = "spark"
					h.swaps[healer].skill = "mend"
					c.handoffs = h
				}
				start := f.Elapsed
				pilotMint(p, valve, false)
				j := c.roles.matched
				j.gap.log(c, "cage")
				t.Logf("COUNTERWALK valve=%d mode=%s elapsed=%.1f L%d episodes=%d damage=%d heal=%d low=%d mana=%.1f downs=%d meals=%d water=%d casts=%v stops=%v impacts=%v", valve, mode, f.Elapsed-start, c.v.Level, j.route.count, j.route.damage, j.route.mending, j.route.low, j.route.mana, c.downs, c.meals, c.waterConsumed, c.patrolCasts, c.patrolStops, c.patrolImpacts)
				if !f.done("salt_wages") || c.v.Level != 15 || c.wipes > 0 || j.route.count < 3 || (!c.companionsOnly && c.downs > 0) {
					t.Fatal("incomplete Mint journey")
				}
				room := []string{mintSludge, mintKite}[valve-1]
				i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == room })
				if i < 0 || f.world.Patrols[i].FollowUp == nil || f.Marks[mintSnag] != 0 {
					t.Fatal("missing or unresolved pressure line", room)
				}
				spill := f.world.Patrols[i].FollowUp.Name
				if (mode == "preset" && c.patrolImpacts[spill] == 0) || (!c.companionsOnly && c.patrolCasts[spill] != 0) {
					t.Fatal("unexpected spill", spill)
				}
				if mode == "handoffs" && c.handoffs.swaps[striker].amount == 0 {
					t.Fatal("no timed handoff")
				}
			})
		}
	}
}

func TestMintSafetyLine(t *testing.T) {
	for _, team := range []bool{false, true} {
		f := mintPilot(t, team).f
		j := f.secondToll.mint.Jam
		if strings.Contains(f.mintStep(0, 0).Line, j.Crew) != team {
			t.Fatal("first approach warning")
		}
		pull := func(id string) (int, *foeState) {
			t.Helper()
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
			if i < 0 {
				t.Fatal(id)
			}
			e := &f.Foes[i]
			f.rest(&f.Progress)
			f.warp(e.point)
			e.Chasing, e.Hits, e.Timer = true, 0, 0
			e.Threat[f.Leader] = 1
			f.advanceFoe(i, .01)
			if !liveBlast(e) {
				t.Fatalf("no windup for %s", id)
			}
			return i, e
		}
		if team {
			leader := striker
			f.step(fieldCommand{Leader: &leader}, time.Unix(2, 0))
			if f.Leader != leader {
				t.Fatal("missing Rook")
			}
		}
		i, e := pull(mintCutter)
		if team && !strings.Contains(f.frame(false).Enemies[i].CastWarning, j.Shear) {
			t.Fatal("no safety line warning", f.frame(false).Enemies[i].CastWarning)
		}
		f.advanceFoe(i, e.Remaining)
		if (f.Marks[mintSnag] == 1) != team {
			t.Fatalf("wrong safety line outcome %t: %v", team, e)
		}
		e.disengage()
		f = reloadOrders(t, f)
		if strings.Contains(f.mintStep(1, 0).Line, j.Fork) != team {
			t.Fatal("lost safety line after reload")
		}
		for k, id := range []string{mintSludge, mintKite} {
			f.Marks[mintValve] = k + 1
			i, e = pull(id)
			p := f.currentPatrol(i)
			if (p.FollowUp != nil) != team {
				t.Fatal("wrong valve", id)
			}
			f.advanceFoe(i, e.Remaining)
			if team {
				if !liveBlast(e) || e.Cast != p.FollowUp.Name || f.frame(false).Enemies[i].CastWarning == "" {
					t.Fatalf("missing spill %s: cast %q HP %v", id, e.Cast, f.Progress.HP)
				}
				if f.stopCast(e) != p.FollowUp.Name || liveBlast(e) {
					t.Fatal("cannot interrupt spill")
				}
			} else if liveBlast(e) {
				t.Fatal("solo triggered spill")
			}
			e.disengage()
			f.Marks[mintValve] = 2 - k
			if f.currentPatrol(i).FollowUp != nil {
				t.Fatal("burst in opposite room")
			}
		}
	}
}
