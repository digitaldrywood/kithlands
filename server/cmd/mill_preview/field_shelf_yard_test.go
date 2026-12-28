package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTallowYard(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, fresh, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			if side == 1 {
				f.changeClass("alden:" + f.rules.Tracking.Hunter)
			}
			f.openSchool()
			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tallow.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("shelf_keeper").point)
			f.questItem("done:"+diveFinal, 1)
			for _, j := range f.secondToll.shelf.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shelfNight, min(2, 1+side))
			f.questItem(shelfRope, 1)
			c.turn("")
			if f.tallowHunter() != (side == 1) {
				c.fail("wrong class")
			}
			c.acceptQuest("shelf_trace")
			pilotYardSignal(p, dir, side%2)
			a := &c.f.secondToll.shelf.Yard
			offer := a.Offers[side%2]
			site := shelfPrefix + "tray"
			before, item := c.f.count(offer.Gift), c.f.count(offer.Item)
			if item == 0 {
				pierChoice(c, site, ":leave")
			}
			c.f.give(offer.Item, a.Rate)
			needed := c.f.ingredientClaims().needed(offer.Item)
			if needed > item {
				c.fail("unexpected reservation")
			}
			action := fmt.Sprintf(":barter:%s:%d", offer.Item, item+a.Rate-needed)
			pierChoice(c, site, action)
			trialCheckpoint(p, dir)
			c.visit(site)
			c.turn("reply:toll:" + site + action)
			if c.f.count(offer.Gift) != before+1 || c.f.count(offer.Item) != item {
				c.fail("barter failed or replayed")
			}
		})
	}
}

func pilotYardSignal(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	out := ""
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("yard-%d-%d-", c.f.Progress.Size, side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Tallow export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	for i := yardFirst; i <= yardStall; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		p.visit("shelf_tallow")
		if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("shelf_tallow").point {
			c.fail("missing tallow recovery")
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			if c.f.progress(q) > n {
				continue
			}
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == yardPrint && n == 0:
				save("print")
				if c.f.tallowHunter() {
					pierChoice(c, s.Site, ":trail")
					if c.f.progress(q) != 3 {
						c.fail("failed hunter shortcut")
					}
					continue
				}
				c.visit(s.Site)
				c.turn("reply:toll:" + s.Site + ":trail")
				if c.f.progress(q) != 0 {
					c.fail("non-hunter skipped tracking")
				}
				press(s.Correct)
			case i == yardScreen && n == 0:
				action := "reply:toll:" + s.Site + ":" + c.f.shelfToken(i, n) + "0"
				press(0)
				state := c.f.yardPanes()
				trialCheckpoint(p, dir)
				save("shade")
				c.visit(s.Site)
				c.turn(action)
				if state != c.f.yardPanes() {
					c.fail("stale toggle")
				}
				if c.f.Marks[shelfNight] == 2 {
					press(1)
				}
				press(2)
			case (i == yardTar || i == yardStall) && n == 0:
				save(q.ID)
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
		c.claim(q.ID)
		trialCheckpoint(p, dir)
		if i == yardTar && c.f.PaidQuests[q.ID].Gold != q.Gold-side*c.f.secondToll.shelf.Yard.Loss {
			c.fail("wrong fishing compensation")
		}
		c.t.Logf("Tallow %s %.1fs XP %d kills %d low%d", q.ID, c.f.Elapsed-start, c.f.Progress.XP, c.kills-kills, c.low)
	}
	save("barter")
	if c.f.Marks[tallowTrade] != side+1 || c.f.Marks[tallowNets] != side+1 || c.kills-kills != 2-side || c.f.done("shelf_trace") {
		c.fail("settlement not independent")
	}
	c.t.Logf("Tallow route %d %.1fs XP %d to %d kills %d downs %d min %d%%", side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}
