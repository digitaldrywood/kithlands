package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedWoodWatch(t *testing.T) {
	root := os.Getenv("KITHLANDS_LAMP_SAVES")
	if root == "" {
		t.Skip("requires solo and active Lightship returns")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), name)
			if !p.f.done(diveFinal) || p.f.done("wood_rings") || p.v.Level != 20 || p.f.Progress.Size != 1+side*2 {
				p.fail("expected Lightship return")
			}
			p.continuous = true
			p.route("salt_out")
			pilotWood(p, dir, side, p.f.woodIndex())
			pierChoice(p.campaign, woodCart, ":cross")
			pilotWoodWatch(p, dir, side, save)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.v.Wood.Shelter == "" {
				p.fail("lost shelter on reload")
			}
		})
	}
}

func TestWoodWatch(t *testing.T) {
	if f := fresh(t); f.woodWatchStand() != "" || f.place(woodPrefix+"rack").Kind != "" {
		t.Fatal("night watch opened before trial")
	}
	woodBranchRuns(t, "post", func(p *pilgrimage, dir string, homes, post int) {
		pilotWoodWatch(p, dir, post, func(string) {})
	})
}

func pilotWoodWatch(p *pilgrimage, dir string, post int, save func(string)) {
	c := p.campaign
	c.visit("wood_cot")
	if post == 0 && !c.f.hasProfession("Logging") {
		c.turn("trade:learn:Logging")
		if !c.f.hasProfession("Logging") {
			c.fail("logging enrollment")
		}
	}
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for i := woodTokens; i <= woodLamp; i++ {
		j := c.f.secondToll.wood.Jobs[i]
		q := j.Quest
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.woodStep(i, n)
			if i != woodLamp || n != 2 || post != 0 {
				mintGuide(p, q.ID, s.Site, true)
			} else {
				mintGuide(p, q.ID, c.f.woodCradle(true), true)
			}
			k := s.Correct
			if i == woodSkids && n == 0 {
				if !c.f.hasProfession("Logging") && len(s.Choices) != 1 {
					c.fail("untrained logger")
				}
				k = 1 - post
			}
			if i == woodLamp && n == 1 {
				k = post
			}
			if i == woodSkids && n == 1 && post == 1 && (!c.f.watchGuarded(i, n) || c.f.woodWatchWork(i, n, 0, s)) {
				c.fail("unguarded sled")
			}
			if i == woodTokens && n == 2 || i == woodSkids && n == 1 && post == 0 {
				pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, 1-k))
				if c.f.progress(q) != n {
					c.fail("wrong reading")
				}
			}
			c.visit(s.Site)
			if i == woodSkids && n == 0 {
				save("brake")
			}
			if i == woodLamp && n == 0 {
				if !c.v.Wood.Family {
					c.fail("missing family")
				}
				save("family")
			}
			if i == woodLamp && n == 1 {
				save("choice")
			}
			replyPier(c, s.Site, ":"+c.f.woodToken(i, n, k))
			if c.f.progress(q) != n+1 {
				c.fail("missed " + s.Site)
			}
			if n == 0 {
				trialCheckpoint(p, dir)
			}
		}
		c.visit(q.NPC)
		if i == woodLamp {
			if c.f.woodWatchStand() != "" {
				c.fail("early post")
			}
			save("chain")
			c.tick("talk:" + q.ID)
			if c.v.Council == nil || c.v.Council.Errand == nil || len(c.v.Council.Errand.Choices) != 2 {
				c.fail("chain choice")
			}
			c.turn("reply:complete:" + q.ID + ":" + c.v.Council.Errand.Choices[post].ID)
		} else {
			c.claim(q.ID)
		}
		if !c.f.done(q.ID) {
			c.fail("unpaid " + q.ID)
		}
	}
	if c.kills-kills != post || c.wipes != 0 || c.f.Progress.XP-xp < 700 {
		c.fail("night watch cost")
	}
	id := c.f.PaidQuests["wood_lamp"].GearID
	c.turn("equip:" + id)
	trialCheckpoint(p, dir)
	g := c.f.Equipment[len(c.f.Equipment)-1]
	stand := c.f.woodWatchStand()
	if g.ID != id || !g.Equipped || g.Slot != "neck" || stand == "" || c.v.Wood.Family || c.v.Wood.Shelter != stand || c.f.Marks[woodWatchPost] != post+1 {
		c.fail("lost watch or chain")
	}
	if post == 0 && (g.Ward == 0 || g.Haste != 0) || post == 1 && (g.Haste == 0 || g.Ward != 0) {
		c.fail("wrong chain finish")
	}
	c.visit(stand)
	save("post")
	replyPier(c, stand, ":watch")
	if c.f.Progress.Message != "Party restored." {
		c.fail("closed shelter")
	}
	c.t.Logf("Night watch %.1fs XP %d kills %d reward %s at %s", c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, g.Name, stand)
}
