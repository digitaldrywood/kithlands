package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotChainThieves(p *pilgrimage, action string, save func(string)) {
	p.t.Helper()
	f := p.f
	d := &f.secondToll.coal.Choir
	q := d.Jobs[2].Quest
	at := d.Jobs[2].Steps[0].Site
	p.visit(at)
	if save != nil {
		save("bridge")
	}
	start, xp, gold, wins, downs := f.Elapsed, f.Progress.XP, f.Gold, p.kills, p.downs
	water := f.count(d.Lamps.Inlet.Item)
	drinks := p.waterConsumed
	if action == "fill" {
		water--
	}
	replyPier(p.campaign, at, ":bridge:"+action)
	want := bridgeBoth
	if action == "awning" && f.Marks[coalWater] == 1 {
		want = bridgeShot
	} else if action != "fight" {
		want = bridgeHook
	} else if f.Marks[grateResult] == grateWon {
		want = bridgeHook | bridgeSplit
	}
	if f.Marks[grateWave] != want || !p.v.Combat || f.choirTime() != 0 {
		p.fail("wrong bridge opening")
	}
	if save != nil {
		save("fight")
	}
	low, mana := 100, fieldMaxMana
	bound := false
	for range 180 {
		if !p.v.Combat {
			break
		}
		p.haulTurn()
		if want&bridgeSplit != 0 && !bound && f.Marks[grateWave] == bridgeShot {
			e := f.foe(bridgeCrew[1])
			if e == nil || e.Stun <= 0 {
				p.fail("fitters missed the snare")
			}
			bound = true
		}
		for i := range f.Progress.Size {
			low = min(low, f.Progress.HP[i]*100/f.member(f.Progress, i).MaxHP)
			mana = min(mana, int(f.Mana[i]))
		}
	}
	p.t.Logf("bridge %s opening=%d %.1fs low=%d%% mana=%d downs=%d", action, want, f.Elapsed-start, low, mana, p.downs-downs)
	if want&bridgeSplit != 0 && !bound {
		p.fail("lost second thief")
	}
	if d.Lamps.Inlet.Item == "water" {
		water -= p.waterConsumed - drinks
	}
	if f.Marks[grateWave] != 0 || f.Marks[bridgeAlarm] != bridgeClear || f.count(d.Lamps.Inlet.Item) != water || f.choirTime() != 0 || f.progress(q) != 0 || f.Progress.XP != xp || f.Gold != gold || p.kills != wins || p.wipes != 0 || p.v.Combat {
		p.fail("lost crossing or extra payout")
	}
}

func TestBridgeRetreat(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	d := &f.secondToll.coal.Choir
	j := d.Jobs[2]
	q := j.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.Marks[lampCrew] = crewBelow
	site := j.Steps[0].Site
	f.warpInFormation(f.place(site).point)
	p.visit(site)
	if f.bridgeThreat() || p.v.Council == nil || len(p.v.Council.Replies) != 1 {
		p.fail("legacy bridge blocked")
	}
	f.Marks[bridgeAlarm] = bridgeWet
	pierChoice(p.campaign, site, ":bridge:hose")
	trialCheckpoint(p, dir)
	f = p.f
	if f.Marks[grateWave] != bridgeHook || f.Marks[bridgeAlarm] != bridgeDry || f.foe(bridgeCrew[1]) != nil {
		p.fail("hose lost")
	}
	p.input(fieldCommand{Go: true, point: f.place(choirReturn).point})
	for range 170 {
		p.tick("")
		if !p.v.Combat {
			break
		}
	}
	if f.Marks[grateWave] != 0 || !f.bridgeThreat() || f.progress(q) != 0 || f.choirTime() != 0 {
		p.fail("retreat failed")
	}
	delete(f.Goods, d.Lamps.Inlet.Item)
	f.warpInFormation(f.place(site).point)
	f.kilnChoirReply(site, "bridge:hose")
	f.kilnChoirReply(site, "bridge:fill")
	if f.Marks[grateWave] != 0 {
		p.fail("free second hose")
	}
	f.give(d.Lamps.Inlet.Item, 1)
	pilotChainThieves(p, "fill", nil)
	trialCheckpoint(p, dir)
	pierChoice(p.campaign, site, ":0:0")
	if p.f.progress(q) != 1 || p.f.Marks[bridgeAlarm] != bridgeClear {
		p.fail("lost clear")
	}
}

func TestEarnedBridgeCrew(t *testing.T) {
	root := os.Getenv("KITHLANDS_BRIDGE_SAVES")
	if root == "" {
		t.Skip("requires fresh solo and trio Beryl arrivals")
	}
	dir := trialBandDir(t)
	for side, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			source := filepath.Join(root, team+"-gate.json")
			if _, err := os.Stat(source); os.IsNotExist(err) {
				p := wireCrewPilot(t, dir, filepath.Join(root, team+"-beryl.json"), side)
				if side == 1 {
					p.roadOrders("auto")
				}
				j := p.f.secondToll.coal.Sounding.Jobs[0]
				if p.f.Marks["accepted:"+j.Quest.ID] != 1 || p.f.progress(j.Quest) != 0 {
					p.fail("not at Beryl")
				}
				for n := range j.Steps {
					s := p.f.sowStep(&j, n)
					pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
				}
				p.visit(j.Quest.NPC)
				p.claim(j.Quest.ID)
				pilotSounding(p, dir, side == 1)
				if p.wipes != 0 {
					p.fail("failed gate")
				}
				p.saveMintGuide(team + "-gate")
				trialCheckpoint(p, dir)
				source = p.path
			}
			modes := []string{"quiet"}
			if side == 1 {
				modes = append(modes, "pair", "split", "rinse")
			}
			for _, mode := range modes {
				t.Run(mode, func(t *testing.T) {
					p := wireCrewPilot(t, dir, source, side)
					c, f := p.campaign, p.f
					d := &f.secondToll.coal.Choir
					lamp, draw, interval := d.Jobs[0], d.Jobs[1], d.Jobs[2]
					start := f.Elapsed
					water := f.count(d.Lamps.Inlet.Item)
					c.acceptQuest(lamp.Quest.ID)
					pierChoice(c, choirHoist, ":sink")
					pierChoice(c, lamp.Steps[0].Site, ":0:0")
					t.Setenv("KITHLANDS_MATCHED_SURGE", "")
					if mode == "rinse" {
						t.Setenv("KITHLANDS_MATCHED_SURGE", "prime")
						water--
					}
					save := func(stage string) { p.saveMintGuide(team + "-" + mode + "-" + stage) }
					pilotLamps(p, dir, mode != "quiet", save)
					pierChoice(c, lamp.Steps[1].Site, ":1:1")
					pierChoice(c, choirReturn, ":rise")
					c.visit(lamp.Quest.NPC)
					c.claim(lamp.Quest.ID)
					pierChoice(c, choirHoist, ":sink")
					c.acceptQuest(draw.Quest.ID)
					s := f.choirStep(1, 0)
					pierChoice(c, s.Site, fmt.Sprintf(":0:%d", s.Correct))
					valve := f.choirStep(1, 1).Site
					c.visit(valve)
					save("valve")
					if mode == "split" {
						pilotGrate(c, valve, "lift", nil)
					} else {
						replyPier(c, valve, ":1:0")
					}
					pierChoice(c, draw.Steps[2].Site, ":2:0")
					c.visit(draw.Quest.NPC)
					c.claim(draw.Quest.ID)
					c.acceptQuest(interval.Quest.ID)
					if mode != "quiet" {
						action := "fight"
						if mode == "rinse" {
							action = "hose"
						}
						pilotChainThieves(p, action, save)
					} else if f.bridgeThreat() {
						p.fail("quiet alarm")
					}
					for n := range interval.Steps {
						s := f.choirStep(2, n)
						pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
					}
					c.visit(interval.Quest.NPC)
					c.claim(interval.Quest.ID)
					if !f.done(interval.Quest.ID) || f.count(d.Lamps.Inlet.Item) != water || p.wipes != 0 || p.f != f {
						p.fail("lost chord or payment")
					}
					t.Logf("three jobs %.1fs combat %.1fs low=%d%% downs=%d water=%d XP=%d", f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.low, p.downs, water, f.Progress.XP)
					p.continuous = false
					p.checkpoint("Choir crossing")
				})
			}
		})
	}
}
