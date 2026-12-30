package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeelRoute(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires the earned post-Mint solo183.json and trio183.json")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous = true
			pilotShoalRoute(p, dir, side, nil, "", "shoal_pitch")
			if out := os.Getenv("KITHLANDS_KEEL_SAVES"); out != "" {
				if err := p.f.save(filepath.Join(out, name+".json")); err != nil {
					t.Fatal(err)
				}
			}
			p.pressure = &partyPressure{}
			p.patrolCasts = map[string]int{}
			before, kills := p.f.Elapsed, p.kills
			q := p.f.secondToll.shoals.Jobs[6].Quest
			if q.ID != "shoal_pitch" || p.f.shoalTime() != 0 {
				p.fail("wrong keel arrival")
			}
			for n := range q.Goal {
				s := p.f.shoalStep(6, n)
				mintGuide(p, q.ID, s.Site, true)
				pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d:%d", n, s.Correct, p.f.Marks[shoalClicks]+p.f.Marks[shoalSignal]))
				if p.f.progress(q) != n+1 || p.wipes != 0 {
					p.fail("lost the pitch")
				}
			}
			p.visit(q.NPC)
			p.claim(q.ID)
			p.continuous = false
			trialCheckpoint(p, dir)
			if !p.f.done(q.ID) || p.kills != kills+1 || p.f.PaidQuests[q.ID].XP+p.f.roadCredit(q.ID) != q.XP {
				p.fail("lost keel progress")
			}
			t.Logf("Keel %.1fs casts=%v", p.f.Elapsed-before, p.patrolCasts)
		})
	}
}

func TestKeelReplay(t *testing.T) {
	root := os.Getenv("KITHLANDS_KEEL_REPLAY")
	if root == "" {
		t.Skip("requires TestKeelRoute arrival saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		for _, mode := range []string{"react", "stand", "spread", "interrupt"} {
			if side == 0 && (mode == "spread" || mode == "interrupt") {
				continue
			}
			t.Run(name+"/"+mode, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(dir, restSaveCopy(t, filepath.Join(root, name+".json")))
				if err != nil {
					t.Fatal(err)
				}
				if f.Progress.Size != side*2+1 || f.Marks["accepted:shoal_pitch"] == 0 || f.done("shoal_pitch") {
					t.Fatal("wrong arrival")
				}
				c := &campaign{t: t, f: f, v: f.frame(false), pressure: &partyPressure{}, low: 100, dodgeWarnings: mode == "react" || mode == "spread", ignoreCounters: mode == "stand", patrolCasts: map[string]int{}, patrolStops: map[string]int{}, patrolImpacts: map[string]int{}}
				if mode == "spread" {
					c.input(fieldCommand{Formation: "spread"})
				}
				out := os.Getenv("KITHLANDS_KEEL_SAVES")
				seen := map[string]bool{}
				c.turn("use:" + f.shoalStep(6, 0).Site)
				for c.ticks < 750 && c.wipes == 0 && c.kills == 0 {
					if c.v.Combat {
						if out != "" && mode == "react" {
							if i, e := f.liveFoe("shoal_crab"); e != nil && liveBlast(e) && !seen[e.Cast] {
								seen[e.Cast] = true
								shot := filepath.Join(out, fmt.Sprintf("%s-shot-%d.json", name, len(seen)))
								if err := f.save(shot); err != nil {
									t.Fatal(err)
								}
								t.Logf("Keel shot %s %s %.2fs %s", shot, e.Cast, e.Remaining, c.v.Enemies[i].CastWarning)
							}
						}
						c.fight()
					} else {
						c.turn("")
					}
				}
				t.Logf("Keel %s %s low %d%% casts=%v impacts=%v counters=%v kills=%d downs=%d wipes=%d", name, mode, c.low, c.patrolCasts, c.patrolImpacts, c.patrolStops, c.kills, c.downs, c.wipes)
				trap := f.bracedTraps["shoal_crab"]
				if trap == nil || c.patrolCasts[trap.Opener.Name] != 1 || c.combat == 0 || c.kills != 1 || c.wipes != 0 {
					c.fail("keel encounter")
				}
				if side == 1 {
					if c.patrolCasts[trap.FollowUp.Name] != 1 {
						c.fail("missing deck volley")
					}
					switch mode {
					case "stand":
						if c.pressure.heal == 0 || c.pressure.mana >= 100 || c.patrolImpacts[trap.FollowUp.Name] == 0 {
							c.fail("no consequence for ignoring splinters")
						}
					case "interrupt":
						if c.patrolStops[trap.Opener.Name] == 0 || c.pressure.heal > 0 {
							c.fail("failed to counter the rake")
						}
					default:
						if c.patrolImpacts[trap.FollowUp.Name] > 0 {
							c.fail("no safe dodge at keel")
						}
					}
				}
			})
		}
	}
}

func TestKeelThreatCounter(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.unlock("rook")
	f.unlock("mira")
	i, e := f.liveFoe("shoal_crab")
	trap := f.bracedTraps["shoal_crab"]
	if e == nil || trap == nil {
		t.Fatal("missing hull splitter")
	}
	f.awardXP(f.rules.Levels[e.Level-1])
	f.rest(&f.Progress)
	f.warpInFormation(e.add(point{X: 3}))
	f.Target = e.ID
	f.advanceFoe(i, .05)
	f.advanceFoe(i, .2)
	if e.Cast != trap.Opener.Name || e.Remaining < 1.8 {
		t.Fatal("missing rake", e.fieldCast)
	}
	f.resolveCast("interrupt", e)
	if e.Stun > 0 {
		f.advanceFoe(i, e.Stun+.01)
	}
	e.HP = e.MaxHP / 2
	e.Threat = [3]float64{25, 0, 0}
	f.advanceFoe(i, .05)
	if liveBlast(e) || e.BraceSpent {
		t.Fatal("drew splinters with one attacker")
	}
	e.Threat[striker] = 20
	f.advanceFoe(i, .05)
	if !trap.braced(e) || !e.BraceSpent || e.Remaining < 2 {
		t.Fatal("missing counter", e.fieldCast, e.Stun, e.Status, e.Threat, f.Progress.HP)
	}
	p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "keel.json")}
	trialCheckpoint(p, dir)
	f = p.f
	e = &f.Foes[i]
	if !strings.Contains(p.v.Enemies[i].CastWarning, fmt.Sprintf("%d%%", trap.BracePercent)) || p.v.Party[tank].DodgeExit == nil || !trap.braced(e) {
		t.Fatal("lost the volley or the dodge on reload", p.v.Enemies[i].CastWarning)
	}
	f.resolveCast("interrupt", e)
	if liveBlast(e) || trap.braced(e) || trap.counterReady(e, f.Progress.HP) {
		t.Fatal("volley persisted or repeated after interrupt")
	}
}

func TestEarnedKeelPatch(t *testing.T) {
	root := os.Getenv("KITHLANDS_KEEL_REPLAY")
	if root == "" {
		t.Skip("requires solo and trio saves from TestKeelRoute")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+".json"), name)
			q := p.f.secondToll.shoals.Jobs[6].Quest
			start := p.f.Elapsed
			site := p.f.shoalStep(6, 0).Site
			if p.f.Marks[shoalFreight] != side+1 {
				t.Fatal("missing cargo")
			}
			p.visit(site)
			if p.f.shoalStep(6, 0).Task != p.f.secondToll.shoals.Patch.Inspect {
				p.fail("stale combat instruction")
			}
			save("keel")
			for n := range q.Goal {
				s := p.f.shoalStep(6, n)
				if s.Site != site {
					t.Fatal("sent to pitch pot")
				}
				answer := func(k int) { pierChoice(p.campaign, site, fmt.Sprintf(":%d:%d:%d", n, k, p.f.shoalToken())) }
				if n == 0 {
					answer(1)
				} else {
					answer(1 - s.Correct)
					if p.f.progress(q) != n || p.f.Marks["retry:"+site] != 1 {
						p.fail("incorrect repair accepted")
					}
					answer(s.Correct)
				}
				trialCheckpoint(p, dir)
				if p.f.progress(q) != n+1 || p.f.Marks[shoalPatch] != side+1 || p.f.shoalTime() != 0 {
					p.fail("lost local repair")
				}
			}
			p.visit(q.NPC)
			p.claim(q.ID)
			trialCheckpoint(p, dir)
			if !p.f.done(q.ID) || p.f.PaidQuests[q.ID].XP+p.f.roadCredit(q.ID) != q.XP || p.kills != 1 || p.wipes != 0 {
				p.fail("keel handoff")
			}
			t.Logf("repair %s %.1fs", name, p.f.Elapsed-start)
		})
	}
}
