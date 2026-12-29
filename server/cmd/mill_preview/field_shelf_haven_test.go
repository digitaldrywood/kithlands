package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLanternHaven(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "haven.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("shelf_keeper").point)
			f.questItem("done:"+diveFinal, 1)
			for _, j := range f.secondToll.shelf.Jobs[:8] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shelfNight, 1+side)
			f.questItem(shelfKey, 2-side)
			c.turn("")
			pilotShelfHaven(p, dir, side)
		})
	}
}

func pilotShelfHaven(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp := c.f.Elapsed, c.f.Progress.XP
	out := ""
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("haven-%d-", side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Haven export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	for i := havenList; i <= havenFinal; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		if i == havenList && q.After != shelfBell {
			c.fail("missing bell link")
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.havenStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == havenList && n == 1:
				press(side)
			case i == havenSound && n == 2 || i == havenRun && n == 2:
				press(1 - s.Correct)
				if c.f.progress(q) != n || c.f.Marks["retry:"+s.Site] == 0 {
					c.fail("lost reef")
				}
				press(s.Correct)
			case i == havenTrim && n == 0:
				stale := c.f.shelfToken(i, n) + "0"
				press(1)
				trialCheckpoint(p, dir)
				save("trim")
				c.visit(s.Site)
				if c.f.launchTrim() != 4*side {
					c.fail("lost ballast")
				}
				c.turn("reply:toll:" + s.Site + ":" + stale)
				if c.f.launchTrim() != 4*side || c.f.progress(q) != 0 {
					c.fail("replayed ballast")
				}
				if side == 0 {
					press(0)
					press(0)
				}
				press(1)
			case i == havenFinal && n == 0:
				c.visit(s.Site)
				save("choice")
				press(side)
				trialCheckpoint(p, dir)
				if c.f.havenFerry(havenBerth) != "" {
					c.fail("early ferry")
				}
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 {
				c.fail("lost " + q.ID)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
	}
	save("landing")
	dest, other := shelfPrefix+"harbor", shelfPrefix+"cove"
	if side == 1 {
		dest, other = other, dest
	}
	if c.f.havenFerry(other) != "" || c.f.Marks[havenPort] != side+1 || c.f.Marks[havenLoad] != side+1 || c.f.Marks[havenScale] != 0 {
		c.fail("incorrect ferry")
	}
	pierChoice(c, havenBerth, ":ferry")
	if !c.f.near(c.f.place(dest)) {
		c.fail("missed landing")
	}
	pierChoice(c, dest, ":ferry")
	if !c.f.near(c.f.place(havenBerth)) {
		c.fail("missed return")
	}
	c.t.Logf("Haven %d %.1fs XP %d", side, c.f.Elapsed-start, c.f.Progress.XP-xp)
}
