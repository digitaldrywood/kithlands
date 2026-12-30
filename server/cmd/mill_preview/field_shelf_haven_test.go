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
	pilotHavenRoute(p, dir, side, side, true)
}

func pilotHavenRoute(p *pilgrimage, dir string, side, wire int, ride bool) {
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
			if c.f.progress(q) > n {
				continue
			}
			s := c.f.havenStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == havenList && n == 1:
				press(side)
			case i == havenRun && n == 0:
				c.visit(s.Site)
				save("lamp")
				replyPier(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(wire))
				save("wire")
				if wire > 0 && c.f.progress(q) == 2 {
					continue
				}
			case i == havenSound && n == 2 || i == havenRun && n == 2:
				if i == havenRun && wire == 0 {
					c.visit(s.Site)
					save("pause")
					if m := c.v.Party[0]; len(c.v.Party) == 1 && m.HP*4 < m.MaxHP*3 {
						replyPier(c, s.Site, ":leave")
						if c.f.count("ration") > 0 {
							(&homelandPilot{c: c}).recover()
						} else {
							c.visit("shelf_hut")
						}
						c.visit(s.Site)
					}
					replyPier(c, s.Site, ":draw")
				}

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
		if i == havenSound || i == havenRun || i == havenFinal {
			site := c.f.havenStep(i, q.Goal-1).Site
			if i == havenRun {
				save("skiff")
			}
			if ride {
				replyPier(c, site, ":skiff")
				if !c.f.near(c.f.place(havenBerth)) {
					c.fail("missed short ride")
				}
			} else {
				replyPier(c, site, ":leave")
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

func TestReserveHaven(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the trio183.json directory")
	}
	dir := trialBandDir(t)
	base, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
	if base.f.Progress.Size != 3 || !base.f.done("salt_wages") || base.f.done("shoal_writ") {
		t.Fatal("expected post-Mint trio")
	}
	pilotShoals(base, dir, 1)
	pilotLightship(base, dir, 1)
	trialCheckpoint(base, dir)
	reserveGear(base, hold)
	if base.v.Level != 20 || base.wipes != 0 {
		base.fail("lost pilot before the Shelf")
	}
	ledger, err := os.ReadFile(filepath.Join(filepath.Dir(base.path), "reserve.json"))
	if err != nil {
		t.Fatal(err)
	}
	for side, name := range []string{"harbor", "cove"} {
		t.Run(name, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, base.path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "ferry.json"), trialDir: dir}
			start, xp := f.Elapsed, f.Progress.XP
			mintGuide(p, "shelf_parallax", "salt_out", false)
			p.route("salt_out")
			pilotShelf(p, dir, side)
			pierChoice(c, shelfSail, ":cross")
			trialCheckpoint(p, dir)
			pilotShelfBell(p, dir, side)
			pilotShelfHaven(p, dir, side)
			trialCheckpoint(p, dir)
			reserveGear(p, hold)
			if c.wipes != 0 || c.f.done(kiteQuest) || !c.f.done(shelfHaven) || c.f.Marks[shelfKey] != side+1 || c.f.Marks[shelfNight] != side+1 {
				c.fail("lost earned ferry")
			}
			balance, err := c.f.trialXPBalance(ledger)
			if err != nil || balance.Company.Held != hold.Company || balance.Company.Earned != c.f.Progress.XP+hold.Company {
				c.fail("lost earned reserve")
			}
			t.Logf("Earned %s %.1fs XP %d to %d lifetime %d kills %d downs %d", name, c.f.Elapsed-start, xp, c.f.Progress.XP, balance.Company.Earned, c.kills, c.downs)
			measureHaven(p, dir, shelfPrefix+name)
		})
	}
}

func measureHaven(p *pilgrimage, dir, end string) {
	c := p.campaign
	c.t.Helper()
	if !c.f.near(c.f.place(havenBerth)) {
		c.fail("not at berth")
	}
	xp, gold, paid := c.f.Progress.XP, c.f.Gold, c.f.PaidQuests[shelfHaven]
	start := c.f.Elapsed
	c.visit(end)
	walk := c.f.Elapsed - start
	if !c.f.near(c.f.place(end)) {
		c.fail("missed foot crossing")
	}
	pierChoice(c, end, ":ferry")
	trialCheckpoint(p, dir)
	start = c.f.Elapsed
	pierChoice(c, havenBerth, ":ferry")
	sail := c.f.Elapsed - start
	trialCheckpoint(p, dir)
	if !c.f.near(c.f.place(end)) || walk <= sail {
		c.fail("missed ferry shortcut")
	}
	pierChoice(c, end, ":ferry")
	c.visit("shelf_ena")
	c.turn("reply:complete:" + shelfHaven)
	trialCheckpoint(p, dir)
	if c.f.Progress.XP != xp || c.f.Gold != gold || c.f.PaidQuests[shelfHaven] != paid || c.f.Marks["done:"+shelfHaven] != 1 {
		c.fail("repeat fare")
	}
	c.t.Logf("%s walk %.1fs sail %.1fs saved %.1fs", end, walk, sail, walk-sail)
}
