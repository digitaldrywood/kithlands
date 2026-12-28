package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLanternShelf(t *testing.T) {
	live := fresh(t)
	if len(live.rules.Levels) < 20 && (live.place(shelfSail).ID != "" || len(live.secondToll.shelf.Jobs) != 0) {
		t.Fatal("early shelf")
	}
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio, fresh, marchingTrio} {
		side := i % 2
		route := side ^ (i / 2)
		t.Run(fmt.Sprintf("crew%d-route%d", side, route), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.warpInFormation(f.place("salt_back").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "shelf.json")}
			trialCheckpoint(p, dir)
			if c.f.place(shelfSail).dist(c.f.place("shoal_imri").point) < 5 {
				t.Fatal("crowded dock")
			}
			pierChoice(c, shelfSail, ":leave")
			c.f.awardXP(c.f.rules.Levels[19] - c.f.Progress.XP)
			c.f.rest(&c.f.Progress)
			pierChoice(c, shelfSail, ":leave")
			c.f.questItem("done:"+diveFinal, 1)
			c.f.questItem(diveRuling, 1+side)
			c.turn("")
			pilotShelf(p, dir, route)
		})
	}
}

func pilotShelf(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	out := ""
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("lantern-%d-%d-", c.f.Progress.Size, side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Lantern export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("quay")
	mintGuide(p, "shelf_parallax", shelfSail, false)
	pierChoice(c, shelfSail, ":cross")
	trialCheckpoint(p, dir)
	save("arrival")
	if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("shelf_inn").point {
		c.fail("missing keeper recovery")
	}
	for i, j := range c.f.secondToll.shelf.Jobs[:3] {
		q := j.Quest
		p.visit("shelf_inn")
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k)) }
			choice := s.Correct
			switch {
			case i == 0 && n == 2 || i == 2 && n == 0:
				press(1 - choice)
				if c.f.progress(q) != n {
					c.fail("wrong bearing accepted")
				}
				trialCheckpoint(p, dir)
				save(fmt.Sprintf("bearing-%d", i))
			case i == 1 && n == 0:
				press(1 - side)
				pierChoice(c, shelfFire, ":reset")
				if c.f.progress(q) != 0 {
					c.fail("rescue plan stuck")
				}
				choice = side
			case i == 1 && n == 1:
				save("rescue")
			case i == 2 && n == 1:
				save("fire")
				choice = side
			}
			press(choice)
			if c.f.progress(q) != n+1 || c.wipes > wipes {
				c.fail("shelf step " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
	}
	save("result")
	if c.f.Marks[shelfNight] != side+1 || c.f.Marks[shelfRope] != side+1 || side == 0 && c.kills != kills || side == 1 && c.kills == kills {
		c.fail("lost rescue or wrong guard")
	}
	if side == 0 {
		if c.f.shelfPass(shelfPrefix+"line", "line") != "" {
			c.fail("both passages")
		}
		pierChoice(c, shelfBack, ":freight")
		if !c.f.near(c.f.place("salt_out")) {
			c.fail("missed grain boat")
		}
		c.visit("salt_out")
	} else {
		if c.f.shelfPass(shelfBack, "freight") != "" {
			c.fail("grain boat on dark night")
		}
		pierChoice(c, shelfPrefix+"line", ":line")
		if !c.f.near(c.f.place(shelfPrefix + "ladder")) {
			c.fail("no ladder")
		}
		pierChoice(c, shelfPrefix+"ladder", ":line")
		if !c.f.near(c.f.place(shelfPrefix + "line")) {
			c.fail("no sling")
		}
		pierChoice(c, shelfBack, ":cross")
	}
	if !c.f.wild.Reach.inside(c.f.anchor()) {
		c.fail("no route back")
	}
	c.t.Logf("Lantern route %d %.1fs XP %d to %d kills %d downs %d min %d%%", side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}
