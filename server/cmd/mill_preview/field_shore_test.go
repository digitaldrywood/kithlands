package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestIslandShoreLedger(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"partial", "finished"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(4919 - f.Progress.XP)
			f.rest(&f.Progress)
			for _, id := range []string{diveFinal, "salt_cove", mintStart} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(diveRuling, 2)
			jobs := f.secondToll.mint.Jobs
			other := jobs[1].Quest
			if mode == "partial" {
				f.questItem("accepted:"+other.ID, 1)
				f.questItem(other.Event, 1)
				f.questItem(mintValve, 1)
			} else {
				for _, j := range jobs[1:] {
					f.questItem("done:"+j.Quest.ID, 1)
				}
			}
			f.warpInFormation(f.place(mintReturn).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "shore.json")}
			trialCheckpoint(p, dir)
			mintGuide(p, "shoal_paper", mintReturn, false)
			pierChoice(c, mintReturn, ":ascend")
			for _, i := range []int{10, 17, 18, 19} {
				j := c.f.secondToll.shoals.Jobs[i]
				q := j.Quest
				p.visit("reach_camp")
				c.acceptQuest(q.ID)
				for n := range j.Steps {
					s := c.f.shoalStep(i, n)
					mintGuide(p, q.ID, s.Site, true)
					k := s.Correct
					if i == 19 && n == 0 {
						k = 1
					}
					suffix := fmt.Sprintf(":%d:%d:0", n, k)
					before := c.f.count("water")
					pierChoice(c, s.Site, suffix)
					if i == 19 && n == 2 {
						c.turn("reply:toll:" + s.Site + suffix)
						if c.f.count("water") != before+1 {
							c.fail("water claim changed")
						}
					}
					if c.f.progress(q) != n+1 || c.wipes != 0 {
						c.fail("shore stalled at " + s.Site)
					}
					if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP {
						p.visit("reach_camp")
					}
				}
				c.visit(q.NPC)
				c.claim(q.ID)
				trialCheckpoint(p, dir)
			}
			if c.v.Level < 15 || !c.f.done("shoal_change") || mode == "partial" && (c.f.progress(other) != 1 || c.f.done(other.ID)) || mode == "finished" && !c.f.done("salt_wages") {
				c.fail("Mint reset or bad handoff")
			}
			c.acceptQuest(shoalPass)
			mintGuide(p, shoalPass, shoalFerry, false)
			pierChoice(c, shoalFerry, ":cross")
			if c.f.shoalIsland(c.f.anchor()) != 1 {
				c.fail("blocked ferry")
			}
			c.t.Logf("Shore %s XP %d %.1fs kills %d low HP %d%%", mode, c.f.Progress.XP, c.f.Elapsed, c.kills, c.low)
		})
	}
}

func TestIslandChart(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(trialBandDir(t), filepath.Join(t.TempDir(), "chart.json"))
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Wilderness struct {
			Charts []struct {
				South, Z float64
				Anchor   string
			}
		}
	}
	if err := json.Unmarshal(f.raw, &data); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for i, s := range data.Wilderness.Charts {
		if i > 0 && data.Wilderness.Charts[i-1].South >= s.South {
			t.Fatal("out-of-order map sheet", s.Anchor)
		}
		if i > 0 && s.Z <= data.Wilderness.Charts[i-1].South || s.Z > s.South {
			t.Fatal("district center opens a different sheet", s.Anchor)
		}
		if s.Anchor == shoalReturn {
			seen++
		}
	}
	if seen != 1 || !f.wild.Wilderness.inside(f.place("shoal_carpenter").point) {
		t.Fatal("missing island chart")
	}
	for source, exit := range map[string]string{coalHome: coalHome, mintReturn: mintReturn, "toll_pier_choir_return": "toll_pier_choir_return"} {
		if f.place(source).ID == "" {
			continue
		}
		q := journalEntry{ID: shoalPass, Action: "use:" + shoalPrefix + "case"}
		if !f.shoalDirection(&q, f.place(source).point) || q.Action != "use:"+exit || q.Local {
			t.Fatal("island route", source, q.Action)
		}
	}
}
