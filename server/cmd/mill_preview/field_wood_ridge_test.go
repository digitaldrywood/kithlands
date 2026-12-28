package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWakeBudCost(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.warpInFormation(f.place("wood_cot").point)
	f.changeClass("mira:bloom")
	f.handoff(healer)
	f.Mana[healer] = 19
	if len(f.woodStep(9, 0).Choices) != 1 || f.wakeBud() || f.Mana[healer] != 19 || f.ridgeState().Awake {
		t.Fatal("overspent mana")
	}
	f.Mana[healer] = 20
	if len(f.woodStep(9, 0).Choices) != 2 || !f.wakeBud() || f.Mana[healer] != 0 || !f.ridgeState().Awake {
		t.Fatalf("wrong price or blocked bud for %s: %s", f.hero(f.Lineup[f.Leader]).ClassID, f.Progress.Message)
	}
}

func TestWrenhook(t *testing.T) { woodBranchRuns(t, "outlet", pilotWrenhook) }

func woodBranchRuns(t *testing.T, label string, pilot func(*pilgrimage, string, int, int)) {
	dir := trialBandDir(t)
	for homes := range 2 {
		for branch := range 2 {
			t.Run(fmt.Sprintf("homes%d/%s%d", homes, label, branch), func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				var f *fieldSession
				if root := os.Getenv("KITHLANDS_WOOD_YARD_FROM"); root != "" {
					var err error
					f, err = g.newField(dir, filepath.Join(root, fmt.Sprintf("after%d.json", homes)))
					if err != nil {
						t.Fatal(err)
					}
					if !f.done("wood_sills") || f.done("wood_stile") || f.Marks[woodRoute] != homes+1 {
						t.Fatal("expected Swallow Row arrival")
					}
				} else {
					var err error
					f, err = testGame(t).newField(dir, "")
					if err != nil {
						t.Fatal(err)
					}
					if homes == 1 {
						f.unlock("rook")
						f.unlock("mira")
					}
					f.openSchool()
					f.awardXP(f.rules.Levels[19])
					f.rest(&f.Progress)
					f.warpInFormation(f.place(woodHome).point)
					for _, q := range f.secondToll.wood.Jobs[:2] {
						f.questItem(q.Quest.Event, q.Quest.Goal)
						f.questItem("done:"+q.Quest.ID, 1)
					}
					f.questItem(woodRoute, homes+1)
				}
				c := &campaign{f: f, t: t, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "branch.json")}
				pilot(p, dir, homes, branch)
			})
		}
	}
}

func pilotWrenhook(p *pilgrimage, dir string, homes, outlet int) {
	c := p.campaign
	start, xp, travel := c.f.Elapsed, c.f.Progress.XP, c.travel
	druid := homes == 1 && outlet == 1
	if druid {
		c.visit("wood_cot")
		c.turn("class:mira:bloom")
		if c.f.hero("mira").ClassID != "bloom" {
			c.fail("no druid")
		}
	}
	pierChoice(c, westSpan, ":leave")
	for i := 8; i < 13; i++ {
		q := c.f.secondToll.wood.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			pick := 0
			switch {
			case i == 8 && n == 2:
				pick = homes
			case i == 9 && n == 0:
				if len(s.Choices) != 1 {
					c.fail("class action offered to Warden")
				}
				if druid {
					actor := healer
					c.input(fieldCommand{Leader: &actor})
					if c.f.Leader != actor || len(c.f.woodStep(i, n).Choices) != 2 {
						c.fail("missing waking choice")
					}
					pick = 1
				}
			case i == 9 && n == 3:
				pick = 1
			case i == 10 && n == 1 || i == 11 && n == 1 || i == 12 && n == 0:
				pick = outlet
			}
			if i == 9 && n == 3 || i == 11 && n == 1 || i == 12 && n == 0 {
				pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, 1-pick))
				if c.f.progress(q) != n || c.v.Council == nil {
					c.fail("bad answer or closed choices")
				}
			}
			action := c.f.woodToken(i, n, pick)
			if i == 9 && n == 0 {
				c.visit(s.Site)
				if c.v.Council == nil || len(c.v.Council.Replies) != 1+pick {
					c.fail("incorrect class offers")
				}
				before := c.f.Mana[c.f.Leader]
				if !druid {
					c.turn("reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 1))
					if c.f.progress(q) != 0 || c.f.Mana[c.f.Leader] != before {
						c.fail("unearned shortcut")
					}
				}
				c.turn("reply:toll:" + s.Site + ":" + action)
				if druid {
					n += 2
					if !c.v.Wood.Awake || c.f.Mana[c.f.Leader] >= before {
						c.fail("unpaid or unavailable spell")
					}
					trialCheckpoint(p, dir)
					actor := tank
					c.input(fieldCommand{Leader: &actor})
				}
			} else {
				pierChoice(c, s.Site, ":"+action)
			}
			if c.f.progress(q) != n+1 {
				c.fail("lost step " + s.Site)
			}
			if i == 10 && n == 1 {
				c.turn("reply:toll:" + s.Site + ":" + c.f.woodToken(i, n, 1-pick))
				trialCheckpoint(p, dir)
				if c.v.Wood.Water != outlet+1 {
					c.fail("outlet changed on reload")
				}
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	trialCheckpoint(p, dir)
	if !c.v.Wood.Footbridge || c.v.Wood.Awake != druid || c.v.Wood.Water != outlet+1 {
		c.fail("lost ridge decision")
	}
	pierChoice(c, westSpan, ":cross")
	if !c.f.near(c.f.place(eastSpan)) {
		c.fail("east span")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, eastSpan, ":cross")
	if !c.f.near(c.f.place(westSpan)) {
		c.fail("west span")
	}
	id := fmt.Sprintf("%d%d", homes, outlet)
	yardFixture(c, "school"+id, point{-33, 1724})
	yardFixture(c, "ward"+id, point{33, 1724})
	yardFixture(c, "span"+id, point{0, 1725})
	c.t.Logf("Wrenhook homes=%d outlet=%d druid=%t elapsed=%.1f travel=%.1f xp=%d", homes, outlet, druid, c.f.Elapsed-start, float64(c.travel-travel)/10, c.f.Progress.XP-xp)
}
