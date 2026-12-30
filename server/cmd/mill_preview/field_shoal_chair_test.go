package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestChairRecovery(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	job := f.secondToll.shoals.Jobs[7]
	q := job.Quest
	site := job.Steps[2].Site
	f.warpInFormation(f.place(site).point)
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 2)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.frame(false), low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "chair.json"), trialDir: dir}
	pierChoice(p.campaign, site, ":2:1:0")
	pierChoice(p.campaign, site, ":chair:1:6:1")
	trialCheckpoint(p, dir)
	pierChoice(p.campaign, site, ":chair:1:2:0")
	pierChoice(p.campaign, site, ":chair:2:6:1")
	p.turn("reply:toll:" + site + ":chair:2:6:1")
	if p.f.chairDistance() != 4 || p.f.progress(q) != 3 {
		t.Fatal("stale pull")
	}
	pierChoice(p.campaign, site, ":chair:2:4:1")
	pierChoice(p.campaign, site, ":chair:2:1:1")
	trialCheckpoint(p, dir)
	if p.f.Marks[chairStop] != 1 || p.f.Marks[chairSpan] != 2 || p.f.chairDistance() != 6 {
		t.Fatal("jam lost first stretch")
	}
	pierChoice(p.campaign, site, ":chair:2:6:2")
	trialCheckpoint(p, dir)
	if p.f.chairActive() || p.f.progress(q) != 3 || p.f.shoalStep(7, 3).Site != job.Steps[3].Site {
		t.Fatal("could not return to wreck")
	}
	for n := 3; n < 5; n++ {
		pierChoice(p.campaign, job.Steps[n].Site, fmt.Sprintf(":%d:0:0", n))
	}
	if p.f.progress(q) != 5 {
		t.Fatal("old rescue route blocked")
	}
	f = p.f
	f.unlock("rook")
	f.warpInFormation(f.place(site).point)
	if f.chairCrew() == "" {
		t.Fatal("missing crew member")
	}
	member := 1 - f.Leader
	hp := f.Progress.HP[member]
	f.Progress.HP[member] = 0
	if f.chairCrew() != "" {
		t.Fatal("downed crew caught a rope")
	}
	f.Progress.HP[member] = hp
	f.Members[member] = f.place(job.Steps[3].Site).point
	if f.chairCrew() != "" {
		t.Fatal("absent crew caught a rope")
	}
}

func TestEarnedChair(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned Mint saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous = true
			pilotShoalRoute(p, dir, side, nil, "", "shoal_tow")
			proof := func(stage string) {
				if out := os.Getenv("KITHLANDS_CHAIR_PROOF"); out != "" {
					if err := p.f.save(filepath.Join(out, name+"-"+stage+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			proof("start")
			start, kills := p.f.Elapsed, p.kills
			q := p.f.secondToll.shoals.Jobs[7].Quest
			for n, reply := range []int{0, 0, 1} {
				s := p.f.shoalStep(7, n)
				mintGuide(p, q.ID, s.Site, true)
				if n == 2 {
					p.visit(s.Site)
					proof("choice")
				}
				pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d:0", n, reply))
			}
			site := p.f.shoalStep(7, 3).Site
			if (p.f.chairCrew() != "") != (side == 1) {
				t.Fatal("wrong crew")
			}
			proof("brake")
			pierChoice(p.campaign, site, ":chair:1:6:1")
			pierChoice(p.campaign, site, ":chair:1:2:1")
			if side == 0 {
				if p.f.Marks[chairStop] != 1 {
					t.Fatal("solo brake caught overrun")
				}
				pierChoice(p.campaign, site, ":chair:1:6:0")
				pierChoice(p.campaign, site, ":chair:1:3:1")
			} else if p.f.Marks[chairStop] != 2 {
				t.Fatal("companion did not catch overrun")
			}
			proof("second")
			pierChoice(p.campaign, site, ":chair:2:6:1")
			pierChoice(p.campaign, site, ":chair:2:4:0")
			pierChoice(p.campaign, site, ":chair:2:2:0")
			pierChoice(p.campaign, site, ":4:0:0")
			p.visit(q.NPC)
			p.claim(q.ID)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.chairActive() || p.wipes > 0 || !p.f.yewAvailable(site) || p.f.PaidQuests[q.ID].XP+p.f.roadCredit(q.ID) != q.XP {
				t.Fatal("lost rescue or yew")
			}
			t.Logf("Chair %.1fs %d kills", p.f.Elapsed-start, p.kills-kills)
		})
	}
}
