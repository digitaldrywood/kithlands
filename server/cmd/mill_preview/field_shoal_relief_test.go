package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedReefRelief(t *testing.T) {
	root := os.Getenv("KITHLANDS_REEF_REPLAY")
	if root == "" {
		t.Skip("requires earned TestEarnedChair start saves")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-start.json"), "aid-"+name)
			d := p.f.secondToll.shoals
			q, next := d.Jobs[7].Quest, d.Jobs[8].Quest
			item := d.bolts.wrap.Output
			stock := p.f.count(item)
			if stock < 1 || p.f.progress(q) != 0 || p.f.Marks["accepted:"+q.ID] == 0 {
				p.fail("need the first rescue step and a dressing")
			}
			dress := func(site string) {
				p.visit(site)
				save("offer")
				use := "reply:toll:" + site + ":bandage"
				p.tick(use)
				if !p.f.supply.patient {
					p.fail("missing dressing")
				}
				p.input(fieldCommand{DX: 1})
				p.input(fieldCommand{})
				if p.f.supply.patient || p.f.count(item) != stock || p.f.Marks[reefDressed] != 0 {
					p.fail("movement spent a bandage")
				}
				pierChoice(p.campaign, site, ":bandage")
				for range 12 {
					p.tick("")
				}
				trialCheckpoint(p, dir)
				if !p.f.supply.patient || p.f.supply.Cast != d.Relief.Cast {
					p.fail("lost dressing")
				}
				for range 70 {
					if !p.f.supply.patient {
						break
					}
					p.tick("")
				}
				p.tick(use)
				if p.f.count(item) != stock-1 || p.f.Marks[reefDressed] != 1 || p.f.supply.patient {
					p.fail("bad payment")
				}
				save("bound")
			}
			for n := range q.Goal {
				step := p.f.shoalStep(7, n)
				if name == "solo" && n == 4 {
					dress(step.Site)
				}
				pierChoice(p.campaign, step.Site, ":"+p.f.shoalAnswer(7, n, step.Correct, step))
			}
			p.claim(q.ID)
			p.acceptQuest(next.ID)
			bell := p.f.shoalStep(8, 0)
			if name == "trio" {
				dress(bell.Site)
			}
			p.visit(bell.Site)
			rock := p.f.place(p.f.shoalStep(8, 1).Site).point
			for range 420 {
				if e := p.f.foe("shoal_crab"); e != nil && e.dist(rock) >= 13 && e.dist(rock) < 13.5 && !e.Reverse {
					break
				}
				p.tick("")
			}
			if e := p.f.foe("shoal_crab"); e == nil || e.dist(rock) < 13 || e.dist(rock) >= 13.5 || e.Reverse {
				p.fail("no near pass")
			}
			save("signal")
			trialCheckpoint(p, dir)
			for _, mode := range []string{"signal", "quiet"} {
				t.Run(mode, func(t *testing.T) {
					r, proof := earnedDrillFrom(t, dir, p.path, "bell-"+name+"-"+mode)
					f := r.f
					start := f.Elapsed
					action := ":" + f.shoalAnswer(8, 0, bell.Correct, bell)
					if mode == "signal" {
						action = ":bell"
					}
					pierChoice(r.campaign, bell.Site, action)
					r.tick("reply:toll:" + bell.Site + ":bell")
					if f.progress(next) != 1 || (f.reefTime() > 0) != (mode == "signal") {
						r.fail("wrong signal")
					}
					trialCheckpoint(r, dir)
					f = r.f
					walkShore(r.campaign, []point{rock.add(point{X: 11})})
					r.input(fieldCommand{Target: "scout:shoal_raider"})
					e := f.foe("shoal_crab")
					if e == nil || r.v.Focus == nil {
						r.fail("missing reef enemy")
					}
					proof("approach")
					if mode == "signal" && (r.v.Focus.CampCue != d.Relief.Opening || e.Status != d.Relief.Away || len(r.v.Focus.AssistIDs) > 0 || e.dist(rock) < 16 || !strings.Contains(f.shoalStep(8, 1).Task, fmt.Sprint(f.reefTime()))) {
						r.fail("bell failed to split")
					}
					if mode == "quiet" && (len(r.v.Focus.AssistIDs) != 1 || r.v.Focus.AssistIDs[0] != e.ID) {
						r.fail("quiet approach missed the linked patrol")
					}
					t.Logf("BELL %s %s gap %.1fm time left %d assists %v", name, mode, e.dist(rock), f.reefTime(), r.v.Focus.AssistIDs)
					reefRun(r.campaign, "direct", proof)
					if mode == "signal" && (r.kills != 1 || f.foe("shoal_crab") == nil) {
						r.fail("unexpected linked fight")
					}
					s := f.shoalStep(8, 1)
					pierChoice(r.campaign, s.Site, ":"+f.shoalAnswer(8, 1, s.Correct, s))
					trialCheckpoint(r, dir)
					if r.f.progress(next) != 2 || r.f.count(item) != stock-1 || r.f.Marks[reefDressed] != 1 || r.downs > 0 {
						r.fail("lost relief")
					}
					t.Logf("DOCK %s %s %.1fs fight=%.1fs kills=%d low=%d%%", name, mode, f.Elapsed-start, float64(r.combat)/10, r.kills, r.low)
				})
			}
		})
	}
}

func TestReefDressing(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	d := f.secondToll.shoals
	job := d.Jobs[8]
	q := job.Quest
	site := f.place(job.Steps[0].Site)
	aid := d.bolts.wrap
	f.awardXP(f.rules.Levels[q.Level-1])
	f.rest(&f.Progress)
	f.warpInFormation(site.point)
	f.questItem("done:shoal_pitch", 1)
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.shoalReply(site.ID, "bell")
	if f.progress(q) != 0 || f.reefTime() != 0 {
		t.Fatal("signal without aid")
	}
	if c := f.pierCard(site); c == nil || !strings.Contains(c.Clue, d.Relief.Learn) {
		t.Fatal("no trainer lead", c)
	}
	f.saveTraining(aid.Profession, tradeTraining{Skill: 1, Cap: 75})
	if c := f.pierCard(site); c == nil || !strings.Contains(c.Clue, d.Relief.Short) {
		t.Fatal("no linen lead", c)
	}
	f.give(aid.Output, 1)
	f.shoalReply(site.ID, "bandage")
	if !f.supply.patient {
		t.Fatal("cannot start aid")
	}
	f.advanceSupply(f.supply.Duration)
	if f.count(aid.Output) != 0 || f.Marks[reefDressed] != 1 {
		t.Fatal("payment")
	}
	i, guard := f.liveFoe("shoal_crab")
	p := f.currentPatrol(i)
	guard.point = point{p.ToX, p.ToZ}
	start := guard.point
	f.shoalReply(site.ID, "bell")
	if f.reefTime() != d.Relief.Seconds || f.progress(q) != 1 || guard.point != start {
		t.Fatal("no bell or instantaneous move")
	}
	f.patrol(i, .1)
	if guard.dist(start) > .1*d.Relief.Speed+.001 || guard.dist(start) == 0 {
		t.Fatal("invalid return speed")
	}
	f.Elapsed += float64(d.Relief.Seconds)
	f.shoalReply(site.ID, "bell")
	f.patrol(i, .1)
	if f.reefTime() != 0 || f.progress(q) != 1 || guard.Status == d.Relief.Away || !strings.Contains(f.shoalStep(8, 1).Line, d.Relief.Passed) {
		t.Fatal("replayed or extended signal")
	}
}

func TestReefWindow(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.shoals
	job := d.Jobs[8]
	f.openSchool()
	f.awardXP(f.rules.Levels[job.Quest.Level-1])
	f.rest(&f.Progress)
	f.questItem("done:shoal_pitch", 1)
	f.questItem("done:"+job.Quest.After, 1)
	f.questItem("accepted:"+job.Quest.ID, 1)
	f.questItem(job.Quest.Event, 1)
	ledge := f.place(job.Steps[1].Site).point
	f.warpInFormation(ledge.add(point{X: 11}))
	f.selectTarget("scout:shoal_raider")
	i, guard := f.liveFoe("shoal_crab")
	guard.point = f.currentPatrol(i).point
	start := f.anchor()
	seen := map[string]int{}
	for range 390 {
		v := f.focusReadout()
		if v == nil || v.Distance <= v.Detection || v.CampCue == "" {
			t.Fatal("no safe lookout", v)
		}
		seen[v.CampCue]++
		if v.CampCue == d.Relief.Opening && (v.ApproachRisk || len(v.AssistIDs) > 0 || !guard.Reverse || guard.dist(ledge) < 16) {
			t.Fatal("early all-clear", v)
		}
		f.patrol(i, .1)
		f.Elapsed += .1
	}
	if f.anchor() != start || seen[d.Relief.Approach] == 0 || seen[d.Relief.Withdraw] == 0 || seen[d.Relief.Opening] < 30 {
		t.Fatal("patrol window", seen)
	}
	f.questItem(job.Quest.Event, 1)
	if f.focusReadout().CampCue != "" {
		t.Fatal("stale lookout")
	}
}
