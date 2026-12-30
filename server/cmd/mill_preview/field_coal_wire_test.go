package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func wireCrewPilot(t *testing.T, dir, source string, side int) *pilgrimage {
	t.Helper()
	path := restSaveCopy(t, source)
	f, err := trialGame20(t).newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.TrialReserveID != "" || f.Progress.Size != 1+2*side || !f.done("salt_wages") {
		t.Fatal("expected a fresh trial from the Mint")
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: true}
	return &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true, skipBunks: true}
}

func TestEarnedWireCrew(t *testing.T) {
	root := os.Getenv("KITHLANDS_WIRE_SAVES")
	if root == "" {
		t.Skip("requires fresh trial departures after the Mint or saved arrivals at Beryl")
	}
	dir := trialBandDir(t)
	for side, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			source := filepath.Join(root, team+"-beryl.json")
			if _, err := os.Stat(source); os.IsNotExist(err) {
				p := wireCrewPilot(t, dir, filepath.Join(root, team+"183.json"), side)
				if p.v.Level != 15 || p.f.done("coal_wind") {
					p.fail("expected level 15 at Mint")
				}
				if side == 1 {
					p.roadOrders("auto")
					p.roadAid = &roadRecovery{packed: true}
					p.fittings = &trialFittings{compare: true, wearers: roadWearers(false)}
				}
				orchardApproach(p, side, 2-side, true)
				pilotYard(p, dir, false, 4)
				pierChoice(p.campaign, coalTram, ":out")
				p.acceptQuest("coal_pitch")
				if p.wipes > 0 {
					p.fail("lost journey to Beryl")
				}
				p.saveMintGuide(team + "-beryl")
				trialCheckpoint(p, dir)
				source = p.path
			}
			var duration, distance [2]float64
			for branch, label := range []string{"walk", "reserve"} {
				p := wireCrewPilot(t, dir, source, side)
				d := &p.f.secondToll.coal.Sounding
				pitch, coil := d.Jobs[0].Quest, d.Jobs[1].Quest
				if !p.f.done(pitch.After) || p.f.Marks["accepted:"+pitch.ID] != 1 || p.f.progress(pitch) != 0 {
					p.fail("expected bowl assignment")
				}
				start, walk, kills := p.f.Elapsed, p.walked, p.kills
				for n := range pitch.Goal {
					s := p.f.sowStep(&d.Jobs[0], n)
					k := s.Correct
					p.visit(s.Site)
					if n == 2 && branch == 1 {
						p.saveMintGuide(team + "-ear")
						k = d.Whistle.Trails[1].Correct + 1
					}
					replyPier(p.campaign, s.Site, fmt.Sprintf(":%d:%d", n, k))
					if p.f.progress(pitch) != n+1 {
						p.fail("lost pitch")
					}
				}
				p.claim(pitch.ID)
				p.acceptQuest(coil.ID)
				p.continuous = false
				p.checkpoint("Wire commission")
				for n := range coil.Goal {
					if n == 2 && p.f.Marks[relayProgress] == relayCall {
						pilotCoilRelay(p, coil, label)
					}
					s := p.f.sowStep(&d.Jobs[1], n)
					coalGuide(p, coil, s.Site, true)
					p.visit(s.Site)
					if branch == 1 {
						p.saveMintGuide(team + "-" + []string{"tongs", "coil", "print", "tune"}[n])
					}
					k := s.Correct
					if n == 2 && branch == 0 {
						k = 1
					}
					replyPier(p.campaign, s.Site, fmt.Sprintf(":%d:%d", n, k))
					if n == 3 && branch == 0 {
						if p.f.progress(coil) != n || p.f.Marks[coilClue] != 1 {
							p.fail("no wire trace")
						}
						s = p.f.sowStep(&d.Jobs[1], n)
						pierChoice(p.campaign, s.Site, fmt.Sprintf(":3:%d", s.Correct))
					}
					if p.f.progress(coil) != n+1 {
						p.fail("lost coil")
					}
				}
				p.claim(coil.ID)
				duration[branch], distance[branch] = p.f.Elapsed-start, p.walked-walk
				t.Logf("%s %.1fs %.1fm %d kills %d downs", label, duration[branch], distance[branch], p.kills-kills, p.downs)
				if p.f.PaidQuests[coil.ID].XP+p.f.roadCredit(coil.ID) != coil.XP || p.f.PaidQuests[pitch.ID].XP != pitch.XP || p.f.Marks[coilTrail] != 2 || p.f.Marks[coilClue] != 1 || p.downs != 0 || p.kills <= kills {
					p.fail("lost robber or changed wages")
				}
				site, item := d.Whistle.Settings[1].Site, d.Stock[1]
				prior := p.f.count(item)
				pierChoice(p.campaign, site, ":collect")
				p.checkpoint("Wire crew paid")
				p.tick("reply:toll:" + site + ":collect")
				if p.f.count(item) != prior+1 || p.f.Marks[sowShift] <= int(p.f.Elapsed) {
					p.fail("wrong payment")
				}
			}
			if duration[1] >= duration[0] || distance[1] >= distance[0] {
				t.Fatal("longer walk after early call")
			}
		})
	}
}

func TestWireCrewRecall(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, false)
	f := p.f
	d := &f.secondToll.coal.Sounding
	pitch, coil := d.Jobs[0].Quest, d.Jobs[1].Quest
	delete(f.Marks, "done:"+sowFinish)
	f.questItem("accepted:"+pitch.ID, 1)
	f.questItem(pitch.Event, 2)
	ear := d.Jobs[0].Steps[2].Site
	f.warp(f.place(ear).point)
	k := d.Whistle.Trails[1].Correct + 1
	pierChoice(p.campaign, ear, fmt.Sprintf(":2:%d", 3-k))
	if f.Marks[coilReserve] != 0 || f.progress(pitch) != 2 || f.Marks["retry:"+ear] == 0 {
		p.fail("wrong wire accepted")
	}
	replyPier(p.campaign, ear, fmt.Sprintf(":2:%d", k))
	if f.Marks[coilReserve] != 1 || f.progress(pitch) != 3 {
		p.fail("correct wire rejected")
	}
	f.questItem("done:"+pitch.ID, 1)
	f.questItem("accepted:"+coil.ID, 1)
	trialCheckpoint(p, dir)
	box := d.Whistle.Reserve.Collect.Site
	p.f.warp(p.f.place(box).point)
	pierChoice(p.campaign, box, ":0:1")
	p.tick("reply:toll:" + box + ":0:0")
	trialCheckpoint(p, dir)
	normal := d.Jobs[1].Steps[0].Site
	if p.f.Marks[coilReserve] != 0 || p.f.Marks[coilTrail] != 0 || p.f.progress(coil) != 0 || p.f.sowStep(&d.Jobs[1], 0).Site != normal {
		p.fail("lost original tool route")
	}
	p.f.warp(p.f.place(normal).point)
	pierChoice(p.campaign, normal, ":0:0")
	if p.f.progress(coil) != 1 || len(p.f.sowStep(&d.Jobs[1], 2).Choices) != 2 {
		p.fail("no choice after recall")
	}
}
