package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedTowProof(t *testing.T) {
	root := os.Getenv("KITHLANDS_REEF_REPLAY")
	if root == "" {
		t.Skip("requires TestEarnedChair start saves")
	}
	dir := trialBandDir(t)
	for _, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			times, walks := [2]float64{}, [2]float64{}
			for branch, label := range []string{"later", "aboard"} {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, team+"-start.json"), team+"-"+label)
				d := p.f.secondToll.shoals
				q, reef := d.Jobs[7].Quest, d.Jobs[8].Quest
				if p.f.progress(q) != 0 || p.f.Marks["accepted:"+q.ID] != 1 || p.f.done(q.ID) || p.f.towWitness() == nil {
					p.fail("expected rescue")
				}
				start := p.f.Elapsed
				for n := range q.Goal {
					s := p.f.shoalStep(7, n)
					k := s.Correct
					if branch == 1 && n == 3 {
						k = p.f.towWitness().Right + 1
					}
					p.visit(s.Site)
					if n >= 2 {
						save([]string{"walk", "bag", "check"}[n-2])
					}
					replyPier(p.campaign, s.Site, ":"+p.f.shoalAnswer(7, n, k, s))
					if p.f.progress(q) != n+1 {
						p.fail("stalled rescue")
					}
					if n >= 3 {
						trialCheckpoint(p, dir)
					}
				}
				if p.f.towFiled() != (branch == 1) {
					p.fail("bad record")
				}
				p.claim(q.ID)
				if p.f.PaidQuests[q.ID].XP+p.f.roadCredit(q.ID) != q.XP {
					p.fail("extra credit")
				}
				p.acceptQuest(reef.ID)
				for n := range 2 {
					s := p.f.shoalStep(8, n)
					if n == 1 && team == "solo" {
						scoutShoal(p.campaign, s.Site, "shoal_raider", "shoal_crab", point{X: 11})
					}
					pierChoice(p.campaign, s.Site, ":"+p.f.shoalAnswer(8, n, s.Correct, s))
				}
				p.visit(shoalCoast)
				save("file")
				mark, walk := p.f.Elapsed, p.walked
				replyPier(p.campaign, shoalCoast, ":2:1:0")
				if branch == 0 {
					e := d.Inquiry.Evidence[p.f.shoalIndex(shoalEvidence)]
					if p.f.Marks[shoalInquiryStage] != 1 {
						p.fail("ordinary inquiry skipped")
					}
					pierChoice(p.campaign, e.Site, ":"+p.f.shoalAnswer(8, 2, e.Correct, e))
				}
				if p.f.Marks[shoalInquiryStage] != 2 || p.f.Marks[shoalWatch] != 0 || p.f.progress(reef) != 2 {
					p.fail("hire skipped")
				}
				p.visit(shoalCoast)
				save("hire")
				if p.v.Council == nil || !p.v.Council.Pilots {
					p.fail("no crew")
				}
				times[branch], walks[branch] = p.f.Elapsed-mark, p.walked-walk
				t.Logf("%s %.1fs %.1fm to hire, %.1fs from rescue, %d kills, %d downs", label, times[branch], walks[branch], p.f.Elapsed-start, p.kills, p.downs)
				p.tick("reply:toll:" + shoalCoast + ":2:1:0")
				if p.f.Marks[shoalWatch] != 0 {
					p.fail("duplicate proof hired worker")
				}
				watch := p.f.shoalIndex(shoalEvidence)
				pierChoice(p.campaign, shoalCoast, ":"+p.f.shoalAnswer(8, 2, watch, d.Inquiry.Hire))
				if p.f.Marks[shoalWatch] != watch+1 || p.f.Marks[shoalInquiryStage] != 3 || p.wipes != 0 {
					p.fail("lost guide")
				}
				if branch == 1 {
					for _, s := range d.Inquiry.Watches[watch].Guide {
						pierChoice(p.campaign, s.Site, ":"+p.f.shoalAnswer(8, 2, s.Correct, s))
					}
					pierChoice(p.campaign, shoalCoast, ":2:0:6")
					p.visit(reef.NPC)
					p.tick("talk:" + reef.ID)
					p.turn("reply:complete:" + reef.ID + ":" + p.v.Council.Errand.Choices[watch].ID)
					trialCheckpoint(p, dir)
					if !p.f.done(reef.ID) || p.f.Marks[shoalWatch] != watch+1 || p.f.PaidQuests[reef.ID].XP+p.f.roadCredit(reef.ID) != reef.XP || p.wipes != 0 {
						p.fail("light not safe")
					}
					save("paid")
				}
			}
			if times[1] >= times[0] || walks[1] >= walks[0] {
				t.Fatal("no travel saved")
			}
		})
	}
}

func TestTowAlternatives(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"wrong bag", "wrong testimony", "walk without proof", "old passage", "signed"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[16] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.shoals
			q := d.Jobs[7].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 3)
			if mode != "old passage" {
				f.questItem(shoalEvidence, 1)
			}
			step := f.shoalStep(7, 3)
			choose := 1 + d.Brake.Witnesses[0].Right
			f.shoalReply(step.Site, f.shoalAnswer(7, 3, choose, step))
			if f.Marks[towTaken] != 0 || f.progress(q) != 3 {
				t.Fatal("remote exhibit")
			}
			f.warpInFormation(f.place(step.Site).point)
			switch mode {
			case "old passage", "walk without proof":
				choose = 0
			case "wrong bag":
				choose = 3 - choose
			}
			action := f.shoalAnswer(7, 3, choose, step)
			f.shoalReply(step.Site, action)
			f.shoalReply(step.Site, action)
			if f.progress(q) != 4 {
				t.Fatal("duplicate buckle")
			}
			step = f.shoalStep(7, 4)
			f.warpInFormation(f.place(step.Site).point)
			k := step.Correct
			if mode == "wrong testimony" {
				k = 1 - k
			}
			action = f.shoalAnswer(7, 4, k, step)
			f.shoalReply(step.Site, action)
			f.shoalReply(step.Site, action)
			if f.towFiled() != (mode == "signed") || f.progress(q) != q.Goal {
				t.Fatal("lost crew or accepted bad proof")
			}
			f.questItem("done:"+q.ID, 1)
			next := d.Jobs[8].Quest
			f.questItem("accepted:"+next.ID, 1)
			f.questItem(next.Event, 2)
			f.warpInFormation(f.place(shoalCoast).point)
			f.shoalReply(shoalCoast, "2:1:0")
			want := 1
			if mode == "old passage" {
				want = 0
			}
			if mode == "signed" {
				want = 2
			}
			if f.Marks[shoalInquiryStage] != want || f.Marks[shoalWatch] != 0 {
				t.Fatal("bad inquiry stage", f.Marks[shoalInquiryStage])
			}
			if want == 0 || want == 2 {
				if want == 2 {
					delete(f.Marks, shoalInquiryStage)
				}
				f.shoalReply(shoalCoast, "2:0:0")
				if f.progress(next) != next.Goal || f.Marks[shoalWatch] != 0 {
					t.Fatal("ordinary light blocked")
				}
			}
		})
	}
}
