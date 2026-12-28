package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLanternBell(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "bell.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("shelf_keeper").point)
			f.questItem("done:"+diveFinal, 1)
			for _, j := range f.secondToll.shelf.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shelfNight, 1+side)
			f.questItem(shelfRope, 1+side)
			c.turn("")
			pilotShelfBell(p, dir, side)
		})
	}
}

func pilotShelfBell(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	out := ""
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("bell-%d-", side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Bell export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	for i := 3; i <= 7; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		p.visit("shelf_hut")
		if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("shelf_hut").point {
			c.fail("wrong bell grave")
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			if guard := c.f.secondToll.shelf.Bell.Guards[s.Site]; guard != "" && c.f.foe(guard) != nil {
				card := c.f.pierCard(c.f.place(s.Site))
				if card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "toll:"+s.Site+":leave" {
					c.fail("living guard ignored " + guard)
				}
			}
			if i == 5 && n == 2 {
				p.visit("shelf_hut")
			}
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == 5 && n == 0:
				press(side)
			case i == 6 && n == 0:
				press(1 - s.Correct)
				if c.f.Marks[shelfFlash] != 0 || c.f.progress(q) != 0 {
					c.fail("broken echo")
				}
				call := c.f.shelfCall()
				for a := range call {
					press(call[len(call)-1-a])
					if a == 1 {
						trialCheckpoint(p, dir)
						save("answer")
						c.visit(s.Site)
						c.turn("reply:toll:" + s.Site + ":6:0:1:0")
						if c.f.Marks[shelfFlash] != 2 {
							c.fail("lost count on replay")
						}
					}
				}
			case i == 7 && n == 1:
				save("key")
				press(side)
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 || c.wipes > wipes {
				c.fail("lost " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if q.ID == shelfBell {
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("no pendant")
			}
			c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[side].ID)
			uid := c.f.PaidQuests[q.ID].GearID
			if uid == "" {
				c.fail("missing pendant")
			}
			c.turn("equip:" + uid)
		} else {
			c.claim(q.ID)
		}
		trialCheckpoint(p, dir)
		c.t.Logf("Bell %s %.1fs XP %d kills %d low%d", q.ID, c.f.Elapsed-start, c.f.Progress.XP, c.kills-kills, c.low)
	}
	save("service")
	if c.f.Marks[shelfKey] != side+1 || c.f.Marks[shelfNight] != side+1 || c.kills-kills < 4 {
		c.fail("lost key")
	}
	if side == 0 {
		g := c.f.secondToll.shelf.Bell.Stock[0]
		before, stock := c.f.Gold, c.f.count(g.ID)
		pierChoice(c, shelfPrefix+"cargo", fmt.Sprintf(":buy:%s:%d:%d", g.ID, g.Price, before))
		if c.f.Gold != before-g.Price || c.f.count(g.ID) != stock+1 || c.f.shelfPass(shelfBoard, "lift") != "" {
			c.fail("closed counter")
		}
	} else {
		pierChoice(c, shelfBoard, ":lift")
		if !c.f.near(c.f.place(shelfTable)) {
			c.fail("no lift north")
		}
		pierChoice(c, shelfTable, ":lift")
		if !c.f.near(c.f.place(shelfBoard)) {
			c.fail("no lift south")
		}
	}
	c.t.Logf("Bell route %d %.1fs XP %d to %d kills %d downs %d min %d%%", side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}
