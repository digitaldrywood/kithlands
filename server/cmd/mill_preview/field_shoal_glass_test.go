package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReserveCask(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires an earned post-Mint trio183.json")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
	c := p.campaign
	if c.f.unlocked("fenn") || !c.f.done("salt_wages") || c.f.done("shoal_writ") {
		c.fail("expected post-Mint company")
	}
	c.visit("camp")
	p.recruit("fenn")
	c.visit("camp")
	c.turn("swap:fenn")
	lead := c.f.roleIndex(healer)
	c.input(fieldCommand{Leader: &lead})
	c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: "fenn", Switch: "auto"}})
	if c.f.Lineup[c.f.Leader] != "fenn" || !c.f.completedOrigin("fenn") || c.f.heroLevel("fenn") < 10 {
		c.fail("cannot study")
	}
	pilotGlasscase(c)
	trialCheckpoint(p, dir)
	lead = c.f.roleIndex(tank)
	c.input(fieldCommand{Leader: &lead})
	pilotShoalRoute(p, dir, 1, nil, "", "shoal_salt")
	trialCheckpoint(p, dir)
	if c.f.level() != 16 || c.wipes != 0 {
		c.fail("failed to reach Den at sixteen")
	}
	t.Logf("L%d Fenn trained at %d XP and %.1fs, minimum HP %d", c.f.heroLevel("fenn"), c.f.Progress.XP, c.f.Elapsed, c.low)
	checkCask(t, dir, p.path)
}

func TestEarnedCask(t *testing.T) {
	src := os.Getenv("KITHLANDS_DEN_CASK")
	if src == "" {
		t.Skip("requires an earned Shale Bank save with Nell’s tester")
	}
	checkCask(t, trialBandDir(t), src)
}

func checkCask(t *testing.T, dir, src string) {
	t.Helper()
	for _, variant := range []string{"tester", "ordinary", "handoff"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, "cask-"+variant)
			c := p.campaign
			q := c.f.secondToll.shoals.Jobs[3].Quest
			if !c.f.done("singing_glass_fenn") || c.f.Marks["accepted:"+q.ID] == 0 || c.f.progress(q) != 0 || !c.f.done(q.After) {
				c.fail("need trained arrival")
			}
			start := c.f.Elapsed
			before := c.f.count("potion")
			g := c.f.secondToll.shoals.Glass
			lead := func(i int) {
				c.input(fieldCommand{Leader: &i})
				if c.f.Leader != i {
					c.fail("lead unavailable")
				}
			}
			ordinary := variant == "ordinary"
			if !ordinary {
				lead(c.f.roleIndex(healer))
			}
			if row := c.utilityRow(q.ID); !strings.Contains(row.Description, "glass tester") {
				c.fail("missing Den lead")
			}
			for n, base := range c.f.secondToll.shoals.Jobs[3].Steps {
				if n == 1 && c.f.nextBoard() != nil {
					pilotQuietBoards(c)
				}
				mintGuide(p, q.ID, base.Site, true)
				c.visit(base.Site)
				card := c.v.Council
				if card == nil {
					c.fail("no station " + base.Site)
				}
				save([]string{"shed", "scale", "bay"}[n])
				if ordinary {
					want := len(base.Choices)
					if n == 0 {
						want++
					}
					if len(card.Replies) != want || n == 0 && card.Replies[1].Label != c.f.secondToll.shoals.Crossing.Alarm {
						c.fail("ordinary freight changed")
					}
					c.turn("reply:" + card.Replies[base.Correct].ID)
				} else if n == 0 {
					if len(card.Replies) != 3 || card.Replies[1].Label != g.Test {
						c.fail("no glass option")
					}
					c.turn("reply:" + card.Replies[1].ID)
				} else {
					if len(card.Replies) != 3 {
						c.fail("missing seal choice")
					}
					answer := -1
					for k, r := range card.Replies {
						if strings.Contains(card.Clue, r.Label+" "+[]string{"sings", "stays silent"}[n-1]) {
							answer = k
						}
					}
					if answer < 0 {
						c.fail("unclear clue " + card.Clue)
					}
					wrong := "reply:" + card.Replies[(answer+1)%3].ID
					c.turn(wrong)
					if c.f.progress(q) != n || c.f.count("potion") != before {
						c.fail("wrong seal paid")
					}
					trialCheckpoint(p, dir)
					c.visit(base.Site)
					if c.v.Council == nil || c.v.Council.Question != g.Retry[n-1] {
						c.fail("missing recovery")
					}
					right := "reply:" + card.Replies[answer].ID
					c.tick(right)
					if n == 2 && (c.f.count("potion") != before+1 || len(c.v.LootReceipt) == 0) {
						c.fail("missing potion receipt")
					}
					c.turn(right)
				}
				if c.f.progress(q) != n+1 {
					c.fail("lost stage " + base.Site)
				}
				trialCheckpoint(p, dir)
				if variant == "handoff" && n == 0 {
					lead(c.f.roleIndex(tank))
					ordinary = true
				}
			}
			want := before
			if !ordinary {
				want++
			}
			salvaged := false
			for _, job := range c.f.shoalBook(nil) {
				if job.ID == q.ID && strings.Contains(job.ReadyLine, g.Saved) {
					salvaged = true
				}
			}
			if c.f.count("potion") != want || salvaged == ordinary {
				c.fail("lost salvage")
			}
			c.visit(q.NPC)
			save("report")
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if c.wipes != 0 || c.f.PaidQuests[q.ID].XP <= 0 || c.f.count("potion") != want || (c.f.Marks[caskSaved] == 1) == ordinary {
				c.fail("wrong payout")
			}
			save("done")
			t.Logf("%s %.1fs low %d kills %d potions %d to %d XP %d", variant, c.f.Elapsed-start, c.low, c.kills, before, want, c.f.PaidQuests[q.ID].XP)
		})
	}
}

func TestShaleSeals(t *testing.T) {
	f, _, _ := trialMaster(t, "vara", "barrier", healer)
	job := f.secondToll.shoals.Jobs[3]
	f.questItem("done:"+job.Quest.After, 1)
	f.questItem("accepted:"+job.Quest.ID, 1)
	f.questItem("done:singing_glass_fenn", 1)
	take := func(n, k int) {
		s := f.shoalStep(3, n)
		f.shoalReply(s.Site, f.shoalAnswer(3, n, k, s))
	}
	take(0, 1)
	if len(f.shoalStep(3, 0).Choices) != 1 || f.progress(job.Quest) != 0 {
		t.Fatal("shared another hero’s lesson")
	}
	f.questItem("done:singing_glass_vara", 1)
	take(0, 1)
	for n := 1; n <= 2; n++ {
		s := f.shoalStep(3, n)
		if len(s.Choices) != 3 {
			t.Fatal("missing tester at", n)
		}
		verb := f.shoalAnswer(3, n, s.Correct, s)
		f.handoff(tank)
		f.shoalReply(s.Site, verb)
		if f.progress(job.Quest) != n {
			t.Fatal("stale tester reply accepted")
		}
		f.handoff(healer)
		f.shoalReply(s.Site, verb)
	}
	if f.Marks[caskSaved] != 1 || f.progress(job.Quest) != 3 {
		t.Fatal("missing salvage")
	}
	before := f.count("potion")
	f.shoalReply(job.Steps[2].Site, "seal:2:0")
	if f.count("potion") != before || f.Marks[caskSaved] != 1 {
		t.Fatal("duplicated salvage")
	}
}
