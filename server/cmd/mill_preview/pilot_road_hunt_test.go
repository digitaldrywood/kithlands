package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedRoadHunts(t *testing.T) {
	source := os.Getenv("KITHLANDS_ROAD_HUNTS")
	if source == "" {
		t.Skip("set KITHLANDS_ROAD_HUNTS to earned solo183 and trio183 Mint saves")
	}
	dir := trialBandDir(t)
	out := os.Getenv("KITHLANDS_DRILL_SAVES")
	if out == "" {
		out = t.TempDir()
	}
	for _, road := range []string{"yard", "quay"} {
		for _, size := range []int{3, 1} {
			side, label := 1, "trio"
			if size == 1 {
				side, label = 0, "solo"
			}
			key := road + "-" + label
			t.Run(key, func(t *testing.T) {
				file := func(stage string) string { return filepath.Join(out, key+"-"+stage+".json") }
				save := func(t *testing.T, p *pilgrimage, stage string) {
					t.Helper()
					if err := p.f.writeSave(file(stage), os.Link); err != nil {
						t.Fatal(err)
					}
				}
				p := trialMintRoad(t, filepath.Join(source, label+"183.json"), dir, size)
				p.continuous, p.skipBunks = true, true
				if size == 3 {
					p.roadOrders("preset")
					p.fittings = roadFittings(road == "quay")
				}
				if road == "quay" {
					pilotShoalRoute(p, dir, side, nil, "", "shoal_tow")
				} else {
					approachYard(p, side)
					pilotYardRoute(p, dir, false, 1, false, nil, true)
				}
				var hunt roadHunt
				for _, h := range p.f.secondToll.hunts.Hunts {
					if h.Quest.ID == road+"_warrant" {
						hunt = h
					}
				}
				q := hunt.Quest
				if q.ID == "" || !p.f.done(q.After) || p.v.Level < q.Level || p.wipes != 0 {
					p.fail("unavailable " + q.ID)
				}
				p.visit(q.NPC)
				save(t, p, "offer")
				t.Logf("arrived at %s L%d XP %d after %d encounters", q.NPC, p.v.Level, p.f.Progress.XP, p.encounters)
				for i, scout := range hunt.Scouts {
					name := []string{"west", "east"}[i]
					t.Run(name, func(t *testing.T) {
						s := trialMintRoad(t, file("offer"), dir, size)
						s.acceptQuest(q.ID)
						if road == "yard" && name == "east" {
							s.approachQuest("use:yard_sage")
						}
						(&homelandPilot{c: s.campaign}).recover()
						s.huntFight(scout, "", true, nil)
						if s.wipes != 0 || s.f.progress(q) != 1 || s.f.Marks[q.Event+":first"] != i+1 {
							s.fail("wrong scout " + scout)
						}
						(&homelandPilot{c: s.campaign}).recover()
						if road == "yard" {
							if name == "west" {
								s.approachQuest("use:toll_pier_coal_yard_pawl")
							} else {
								s.approachQuest("use:toll_pier_coal_yard_silver")
							}
							(&homelandPilot{c: s.campaign}).recover()
						}
						if s.wipes != 0 || s.v.Combat || s.f.progress(q) != 1 {
							s.fail("lost approach " + name)
						}
						save(t, s, name+"-pair")
						for _, mode := range []string{"active", "idle"} {
							t.Run(mode, func(t *testing.T) {
								pair := trialMintRoad(t, file(name+"-pair"), dir, size)
								pair.huntFight(hunt.Partners[1-i], hunt.Captain, mode == "active", func() { save(t, pair, name+"-"+mode+"-cast") })
								if pair.wipes != 0 && mode == "idle" {
									return
								}
								if pair.wipes != 0 || pair.f.progress(q) != q.Goal {
									pair.fail("lost hunt " + q.ID)
								}
								pair.visit(q.NPC)
								xp := pair.f.Progress.XP
								pair.claim(q.ID)
								if pair.f.Progress.XP-xp != q.XP || pair.f.PaidQuests[q.ID].XP != q.XP {
									pair.fail("incorrect " + q.ID + " pay")
								}
								t.Logf("returned to %s L%d +%d XP, hunt %.1fs", q.NPC, pair.v.Level, q.XP, pair.f.Elapsed-p.f.Elapsed)
							})
						}
					})
				}
			})
		}
	}
}

func (p *pilgrimage) huntFight(target, chief string, active bool, save func()) {
	p.t.Helper()
	combat := p.combat
	p.pressure = &partyPressure{}
	e := p.f.foe(target)
	if e == nil {
		p.fail("absent " + target)
	}
	p.input(fieldCommand{Go: true, point: e.point})
	for range 500 {
		if p.v.Combat {
			break
		}
		p.tick("")
	}
	if !p.v.Combat {
		p.fail("could not reach " + target)
	}
	both := chief == ""
	p.tick("engage:" + target)
	for range 1000 {
		if !p.v.Combat || p.wipes > 0 {
			break
		}
		a := p.f.foe(target)
		b := p.f.foe(chief)
		if b != nil && b.Chasing && a != nil && a.Chasing {
			both = true
			if save != nil && (a.Cast != "" || b.Cast != "") {
				save()
				save = nil
			}
		}
		if active {
			p.fight()
		} else {
			p.tick("")
		}
	}
	if !both || p.v.Combat {
		p.fail(fmt.Sprintf("incomplete pull %s %s linked=%t", target, chief, both))
	}
	r := p.pressure
	low := r.low
	if p.wipes != 0 {
		low = 0
	}
	p.t.Logf("hunt %s %.1fs low=%d%% damage=%d healing=%d downs=%d wipes=%d", target, float64(p.combat-combat)*fieldPulse.Seconds(), low, r.damage, r.heal, p.downs, p.wipes)
}
