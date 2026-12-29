package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWritEvidence(t *testing.T) {
	dir := trialBandDir(t)
	for ruling := 1; ruling <= 2; ruling++ {
		f := fresh(t)
		f.openSchool()
		f.awardXP(4919 - f.Progress.XP)
		f.rest(&f.Progress)
		f.warpInFormation(f.place("salt_clerk").point)
		f.questItem("done:"+diveFinal, 1)
		f.questItem(diveRuling, ruling)
		p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "legacy.json")}
		trialCheckpoint(p, dir)
		pilotShoalRoute(p, dir, 0, nil, "", shoalPass)
		pierChoice(p.campaign, shoalFerry, ":cross")
		job := p.f.secondToll.shoals.Jobs[0]
		p.f.questItem(job.Quest.Event, 1)
		for n := 1; n < 3; n++ {
			trialCheckpoint(p, dir)
			step := job.Steps[n]
			if ruling == 2 {
				step = job.Reverse[n-1]
			}
			if p.f.shoalStep(0, n).Site != step.Site {
				t.Fatal("lost partial warrant")
			}
			pierChoice(p.campaign, step.Site, fmt.Sprintf(":%d:0:0", n))
			if p.f.progress(job.Quest) != n+1 || p.f.warrantPath() != nil {
				t.Fatal("lost legacy evidence")
			}
		}
		pierChoice(p.campaign, shoalReturn, ":cross")
		p.visit(job.Quest.NPC)
		p.claim(shoalPass)
	}
}

func TestEarnedWritEvidence(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned Mint saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		for path := range 2 {
			t.Run(fmt.Sprintf("%s-%d", name, path), func(t *testing.T) {
				p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
				proof := func(stage string) {
					if out := os.Getenv("KITHLANDS_WRIT_PROOF"); out != "" {
						if err := p.f.save(filepath.Join(out, fmt.Sprintf("%s-%d-%s.json", name, path, stage))); err != nil {
							t.Fatal(err)
						}
					}
				}
				pilotShoalRoute(p, dir, side, nil, "", shoalPass)
				start := p.f.Elapsed
				pierChoice(p.campaign, shoalFerry, ":cross")
				q := p.f.secondToll.shoals.Jobs[0].Quest
				for n := range 3 {
					s := p.f.shoalStep(0, n)
					mintGuide(p, q.ID, s.Site, true)
					p.visit(s.Site)
					proof(fmt.Sprint(n))
					k := s.Correct
					if n == 0 {
						k = path
					} else {
						pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d:0", n, 1-k))
						trialCheckpoint(p, dir)
						p.visit(s.Site)
						if p.f.progress(q) != n || p.v.Council == nil || p.v.Council.Question != s.Retry {
							t.Fatal("lost retry", s.Site)
						}
					}
					pierChoice(p.campaign, s.Site, fmt.Sprintf(":%d:%d:0", n, k))
					trialCheckpoint(p, dir)
					if p.f.progress(q) != n+1 || p.f.Marks[warrantRoute] != path+1 || p.wipes != 0 {
						t.Fatal("lost evidence", s.Site)
					}
				}
				pierChoice(p.campaign, shoalReturn, ":cross")
				p.visit(q.NPC)
				proof("ready")
				p.tick("talk:" + q.ID)
				r := p.f.warrantPath()
				if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, r.Coda[p.f.shoalIndex(diveRuling)]) {
					t.Fatalf("missing testimony %+v", p.v.Council)
				}
				gold, xp := p.f.Gold, p.f.Progress.XP
				p.claim(q.ID)
				p.tick("reply:complete:" + q.ID)
				if p.f.Gold != gold+q.Gold || p.f.Progress.XP != xp+q.XP {
					t.Fatalf("payout %d gold %d XP", p.f.Gold-gold, p.f.Progress.XP-xp)
				}
				t.Logf("%.1fs with retries, %d kills", p.f.Elapsed-start, p.kills)
			})
		}
	}
}
