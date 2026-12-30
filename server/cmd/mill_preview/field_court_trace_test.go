package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedCourtRoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_COURT_ROAD")
	if root == "" {
		t.Skip("requires earned 1-dive and 3-dive arrivals")
	}
	for _, mode := range []string{"active", "passive", "washed", "solo", "solo-dirty", "solo-washed", "witness"} {
		t.Run(mode, func(t *testing.T) {
			size, branch := 3, 1
			if strings.HasPrefix(mode, "solo") {
				size = 1
			}
			if mode == "witness" {
				branch = 2
			}
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, fmt.Sprintf("%d-dive.json", size)), mode)
			c := p.campaign
			f := c.f
			c.pressure = &partyPressure{}
			c.patrolCasts = map[string]int{}
			c.patrolImpacts = map[string]int{}
			c.patrolStops = map[string]int{}
			c.provisioned = true
			if size == 3 {
				c.roles = &roadRoles{}
				c.companionsOnly = mode == "passive" || mode == "washed"
			}
			start := f.Elapsed
			for _, j := range f.secondToll.dive.Jobs {
				q := j.Quest
				if q.ID == diveFinal {
					break
				}
				if q.ID != "salt_flask" {
					c.visit("salt_camp")
				}
				c.acceptQuest(q.ID)
				save(q.ID)
				if strings.HasSuffix(mode, "washed") && f.Marks[courtStain] != 0 {
					stop := f.secondToll.dive.Stops[1]
					c.visit(stop)
					save(q.ID + "-pump")
					stock := f.count("water")
					replyPier(c, stop, ":scrub")
					if f.Marks[courtStain] != 0 || f.count("water") != stock-1 {
						c.fail("failed wash")
					}
				}
				for f.progress(q) < q.Goal {
					n := f.progress(q)
					s := f.diveStep(j, n)
					if s.Cost > f.Marks[diveAir] {
						stop, _ := f.diveDestination(s)
						pierChoice(c, stop, ":air")
					}
					if strings.HasPrefix(mode, "solo-") && (s.Enemy == cageID || s.Enemy == inkID) {
						c.input(fieldCommand{Go: true, point: f.place(s.Site).point})
						for k := 0; k < 130 && c.wipes == 0; k++ {
							i, e := f.liveFoe(s.Enemy)
							if e == nil || e.HP <= 0 || c.patrolImpacts[f.currentPatrol(i).Opener.Name] > 0 {
								break
							}
							if e.Cast == f.currentPatrol(i).Opener.Name {
								c.input(fieldCommand{Go: true, point: point{X: e.AOEX, Z: e.AOEZ}})
								for n := 0; n < 80 && e.Cast == f.currentPatrol(i).Opener.Name; n++ {
									c.tick("")
								}
								break
							} else if c.v.Combat {
								c.tick("")
							} else if len(f.path) > 0 {
								c.turn("")
							} else {
								break
							}
						}
						if s.Enemy == cageID && f.Marks[courtStain] == 0 {
							c.fail("missed Chain drag control")
						}
						if s.Enemy == inkID && mode == "solo-dirty" {
							if c.patrolCasts[f.secondToll.dive.Trace.Echo.Name] == 0 {
								c.fail("missing solo echo")
							}
							save("echo")
						}
					}
					c.visit(s.Site)
					if c.wipes > 0 {
						if mode == "passive" {
							t.Logf("Unattended wipe on %s, downs %d", q.ID, c.downs)
							return
						}
						c.fail("wipe " + q.ID)
					}
					if s.Enemy != "" {
						if e := f.foe(s.Enemy); e != nil && f.Marks["cleared:"+s.Enemy] == 0 {
							c.turn("reply:toll:" + s.Site + ":leave")
							c.turn("engage:" + s.Enemy)
							for k := 0; k < 180 && e.HP > 0 && c.wipes == 0; k++ {
								c.fight()
							}
							c.visit(s.Site)
						}
					}
					choice := s.Correct
					if s.Branch {
						choice = branch - 1
					}
					replyPier(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
					if f.progress(q) == n {
						c.fail("stalled " + s.Site)
					}
				}
				c.visit(q.NPC)
				c.claim(q.ID)
				t.Logf("Court %s %s stain=%d %.1fs low %d%% downs %d hp=%v mana=%.1f casts=%v hits=%v stopped=%v", mode, q.ID, f.Marks[courtStain], f.Elapsed-start, c.low, c.downs, f.Progress.HP, f.Mana[2], c.patrolCasts, c.patrolImpacts, c.patrolStops)
			}
		})
	}
}

func TestCourtTrace(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+saltBell, 1)
	f.questItem("done:salt_flask", 1)
	cutter := f.foe(cutterID)
	if f.pressSpill(cutter, 1) || f.Marks[courtStain] != 0 {
		t.Fatal("early stain")
	}
	f.questItem("accepted:salt_type", 1)
	if f.pressSpill(cutter, 0) || f.Marks[courtStain] != 0 {
		t.Fatal("blocked type left ink")
	}
	if f.pressSpill(cutter, 1) || f.Marks[courtStain] != 1 {
		t.Fatal("missing stain")
	}
	f.questItem("done:salt_type", 1)
	gauge := f.secondToll.dive.Stops[1]
	f.setCount("water", 2)
	card := f.pierCard(f.place(gauge))
	if card == nil || len(card.Replies) < 2 || !strings.HasSuffix(card.Replies[0].ID, ":air") || !strings.HasSuffix(card.Replies[1].ID, ":scrub") {
		t.Fatal("lost cleaning between jobs", card)
	}
	f.questItem("accepted:salt_oath", 1)
	f.Marks[diveBranch] = 1
	f = reloadOrders(t, f)
	d := &f.secondToll.dive
	_, _, step := f.currentDive()
	if !strings.Contains(step.Task, d.Trace.Route) {
		t.Fatal("lost stain clue", step.Task)
	}
	pump := d.Stops[1]
	f.setCount(d.Trace.Item, 1)
	f.diveReply(pump, "scrub")
	if f.count(d.Trace.Item) != 1 || f.Marks[courtStain] != 1 {
		t.Fatal("remote scrub")
	}
	f.warpInFormation(f.place(pump).point)
	f.setCount(d.Trace.Item, 0)
	f.diveReply(pump, "scrub")
	if f.Marks[courtStain] != 1 {
		t.Fatal("free cleaning")
	}
	f.setCount(d.Trace.Item, 2)
	f.diveReply(pump, "air")
	if f.Marks[courtStain] != 1 {
		t.Fatal("free wash on refill")
	}
	f.diveReply(pump, "scrub")
	f.diveReply(pump, "scrub")
	if f.Marks[courtStain] != 0 || f.count(d.Trace.Item) != 1 {
		t.Fatal("wrong wash cost")
	}
	_, hound := f.liveFoe(cageID)
	if f.pressSpill(hound, 1) || f.Marks[courtStain] != 1 {
		t.Fatal("chain drag failed to stain")
	}
	f.questItem("done:salt_oath", 1)
	f.questItem("accepted:salt_wash", 1)
	i, e := f.liveFoe(inkID)
	f.warpInFormation(e.add(point{Z: -2}))
	f.Members[2] = e.add(point{Z: -6})
	e.Chasing = true
	e.Hits = 2
	if !f.pressSpill(e, 0) || e.AOEZ != f.Members[2].Z {
		t.Fatal("missed marked backline")
	}
	f = reloadOrders(t, f)
	e = &f.Foes[i]
	v := f.frame(false).Enemies[i]
	if e.Cast != d.Trace.Echo.Name || !v.PriorityWarning || v.CastWarning != d.Trace.Echo.Warning || v.ImpactSlots&4 == 0 {
		t.Fatal("missing forecast", v.CastWarning, v.ImpactSlots)
	}
	f.resolveCast("interrupt", e)
	if liveBlast(e) {
		t.Fatal("ignored Daze")
	}
	delete(f.Marks, courtStain)
	if f.pressSpill(e, 1) || !f.pressSpill(e, 2) {
		t.Fatal("wrong overlap trigger")
	}
	e.endWindup()
	f.Marks[diveRinse] = 1
	if f.pressSpill(e, 2) {
		t.Fatal("rinse left a second strike")
	}
	f.diveKill(inkID)
	if f.Marks[courtStain] != 0 || f.Marks[diveRinse] != 0 || f.pressSpill(e, 2) {
		t.Fatal("cleared stain persisted")
	}
}
