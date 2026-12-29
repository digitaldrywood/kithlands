package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnloadAid(t *testing.T) {
	dir := trialBandDir(t)
	for i, id := range []string{"shoal_rat", "shoal_bloom"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cargo.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			q := f.secondToll.shoals.Jobs[11].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(shoalFirst, i+1)
			f.questItem(q.Event, 2)
			yard := f.shoalStep(11, 2)
			if len(yard.Choices) != 1 || f.deckhand() != nil {
				t.Fatal("older crew diverted")
			}
			f.questItem(unloadStage, 1)
			first := f.shoalStep(11, 2)
			answer := f.shoalAnswer(11, 2, first.Correct, first)
			f.shoalReply(first.Site, answer)
			f.shoalReply(first.Site, answer)
			second := f.shoalStep(11, 2)
			if f.Marks[unloadStage] != 2 || f.deckhand() != nil || first.Site == second.Site {
				t.Fatal("duplicate unload")
			}
			f.shoalReply(second.Site, f.shoalAnswer(11, 2, 2, second))
			if f.shoalStep(11, 2).Site != yard.Site || f.deckhand() != nil || f.progress(q) != 2 {
				t.Fatal("unable to leave shift")
			}
			f.questItem(unloadStage, 2)
			f.shoalReply(second.Site, f.shoalAnswer(11, 2, second.Correct, second))
			if f.guardHelper(id) != nil {
				t.Fatal("premature aid")
			}
			f.shoalReply(yard.Site, f.shoalAnswer(11, 2, 0, yard))
			f.questItem("done:"+q.ID, 1)
			f.questItem(belayFirst, 2-i)
			h := f.guardHelper(id)
			if h == nil || f.guardHelper(f.secondToll.shoals.Lightship.Belay.Lines[1-i].Guard) != nil {
				t.Fatal("wrong helper")
			}
			slot, e := f.liveFoe(id)
			b := f.rigFeed(id)
			f.warp(e.point)
			e.Chasing = true
			e.Hits = 2
			e.HP = e.MaxHP / 2
			e.Threat[0] = 1
			f.advanceFoe(slot, .1)
			if !e.BraceSpent || e.Cast != "" || e.Stun <= 0 || f.Progress.Message != h.Stopped {
				t.Fatal("missing dockhand", e.Cast, e.Stun, f.Progress.Message)
			}
			cue := false
			for _, v := range f.events {
				if v.Target == id && v.Label == h.Credit && v.StoppedCast == b.Name {
					cue = true
				}
			}
			if !cue {
				t.Fatal("missing stopped-cast cue")
			}
			trialCheckpoint(p, dir)
			f = c.f
			slot, e = f.liveFoe(id)
			f.advanceFoe(slot, b.Windup)
			if f.guardHelper(id) == nil || !e.BraceSpent || e.Cast == b.Name || e.HP > e.MaxHP/2 {
				t.Fatal("feed returned on reload")
			}
		})
	}
}

func TestEarnedUnload(t *testing.T) {
	root := os.Getenv("KITHLANDS_UNLOAD_REPLAY")
	if root == "" {
		t.Skip("requires earned split approaches from TestReefWatch")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-wreck-split-approach.json"), name)
			c := p.campaign
			answer := func(i, n, k int) { s := c.f.shoalStep(i, n); pierChoice(c, s.Site, ":"+c.f.shoalAnswer(i, n, k, s)) }
			for i := 8; i <= 9; i++ {
				q := c.f.secondToll.shoals.Jobs[i].Quest
				if i == 9 {
					c.acceptQuest(q.ID)
				}
				for n := c.f.progress(q); n < q.Goal; n++ {
					if i == 9 && n == 2 {
						pilotLaunch(p, save)
						continue
					}
					k := c.f.shoalStep(i, n).Correct
					if i == 9 && n == 1 {
						k = side
					}
					answer(i, n, k)
				}
				c.visit(q.NPC)
				if i == 8 {
					p.turnInFitting(q, side)
					c.equipFitting(q)
				} else {
					c.claim(q.ID)
				}
			}
			pierChoice(c, shoalCoast, ":cross")
			pierChoice(c, lightFerry, ":cross")
			p.visit("shoal_bunk")
			q := c.f.secondToll.shoals.Jobs[11].Quest
			start := c.f.Elapsed
			c.acceptQuest(q.ID)
			h := c.f.dockShift()
			c.visit(c.f.shoalStep(11, 0).Site)
			save("offer")
			answer(11, 0, 1)
			answer(11, 1, c.f.shoalStep(11, 1).Correct)
			if c.f.Marks[unloadStage] != 2 {
				c.fail("missing launch shortcut")
			}
			s := c.f.shoalStep(11, 2)
			if s.Site != h.Stations[1].Site {
				t.Fatal("wrong landing", s.Site)
			}
			mintGuide(p, q.ID, s.Site, true)
			c.visit(s.Site)
			answer(11, 2, 1-s.Correct)
			if c.f.Marks["retry:"+s.Site] != 1 {
				t.Fatal("missing correction")
			}
			save("cleat")
			answer(11, 2, s.Correct)
			trialCheckpoint(p, dir)
			if c.f.Marks[unloadAid] != side+1 || c.f.progress(q) != 2 {
				t.Fatal("missing shift credit")
			}
			answer(11, 2, 0)
			c.visit(q.NPC)
			c.claim(q.ID)
			if !strings.Contains(c.f.shoalStep(12, 2).Line, h.Winch) {
				t.Fatal("lost winch advice")
			}
			t.Logf("unload %.1fs %s", c.f.Elapsed-start, h.Credit)
			p.continuous = true
			pilotLightship(p, dir, side)
			if c.wipes != 0 || c.f.Marks[unloadAid] != side+1 {
				t.Fatal("failed aided crossing")
			}
		})
	}
}
