package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShelfNets(t *testing.T) {
	dir := trialBandDir(t)
	for homes := range 2 {
		for bait, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
			t.Run(fmt.Sprintf("night%d/bait%d", homes, bait), func(t *testing.T) {
				f := mk(t)
				f.openSchool()
				if bait == 1 {
					f.practice("Fishing", 5)
					f.give("brook", 1)
				}
				f.Seed = int64(1000 + bait)
				f.awardXP(f.rules.Levels[14] - f.Progress.XP)
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "nets.json")}
				trialCheckpoint(p, dir)
				f = c.f
				f.awardXP(f.rules.Levels[19] - f.Progress.XP)
				f.rest(&f.Progress)
				f.warpInFormation(f.place("shelf_keeper").point)
				f.questItem("done:"+diveFinal, 1)
				for _, j := range f.secondToll.shelf.Jobs[:3] {
					f.questItem("done:"+j.Quest.ID, 1)
				}
				f.questItem(shelfNight, 1+homes)
				f.questItem(shelfRope, 1)
				c.turn("")
				pilotShelfNets(p, dir, bait, homes^bait)
			})
		}
	}
}

func pilotShelfNets(p *pilgrimage, dir string, bait, buyer int) {
	pilotNetShares(p, dir, bait, buyer, true)
}

func pilotNetShares(p *pilgrimage, dir string, bait, buyer int, barter bool) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	out := ""
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("nets-%d-%d-", bait, buyer))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Nets export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	cord := c.f.secondToll.shelf.Nets.Cord
	startCord := c.f.count(cord)
	for i := netBowls; i <= netShares; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		if i == netBowls && q.After != shelfWatch {
			c.fail("blocked by other chains")
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == netBowls && n == 2 || i == netCreel && n == 1:
				press(1 - s.Correct)
				if c.f.progress(q) != n || c.f.Marks["retry:"+s.Site] == 0 {
					c.fail("wrong reading accepted")
				}
				trialCheckpoint(p, dir)
				press(s.Correct)
			case i == netCreel && n == 0:
				c.visit(s.Site)
				save("bait")
				before := c.f.count("brook")
				if bait == 1 {
					action := fmt.Sprintf(":bait:%d", c.f.mereSpare())
					pierChoice(c, s.Site, action)
					c.turn("reply:toll:" + s.Site + action)
					if c.f.count("brook") != before-1 {
						c.fail("wrong bait payment")
					}
				} else {
					c.turn("reply:toll:" + s.Site + ":bait:1")
					if c.f.Marks[netBait] != 0 {
						c.fail("invalid diversion")
					}
					press(0)
				}
				trialCheckpoint(p, dir)
				if c.f.Marks[netBait] != bait+1 {
					c.fail("lost trap")
				}
			case i == netCreel && n == 2:
				save("flat")
				if bait == 0 {
					card := c.f.pierCard(c.f.place(s.Site))
					if card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "toll:"+s.Site+":leave" {
						c.fail("unguarded net")
					}
				}
				press(0)
				c.turn("reply:toll:" + s.Site + ":" + c.f.shelfToken(i, n) + "0")
				if c.f.count(cord) != startCord+1 {
					c.fail("lost or doubled flax")
				}
			case i == netShares && n == 0:
				c.visit(s.Site)
				save("wax")
				press(buyer)
				trialCheckpoint(p, dir)
				if c.v.ShelfShares != 0 {
					c.fail("stocked before the deal")
				}
			default:
				press(0)
			}
			if c.f.progress(q) != n+1 || c.wipes > wipes {
				c.fail("lost " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
	}
	site := shelfPrefix + "stall"
	offer, rate, _ := c.f.shelfOffer(site)
	if c.v.ShelfShares != buyer+1 || c.f.Marks[netTrade] != buyer+1 || rate != 1 || c.kills-kills != 1-bait {
		c.fail("lost shares")
	}
	save("stall")
	if !barter {
		return
	}
	spare := c.f.count(cord) - c.f.ingredientClaims().needed(cord)
	gift := c.f.count(offer.Gift)
	verb := fmt.Sprintf(":barter:%s:%d", cord, spare)
	pierChoice(c, site, verb)
	trialCheckpoint(p, dir)
	c.visit(site)
	c.turn("reply:toll:" + site + verb)
	if c.f.count(cord) != startCord || c.f.count(offer.Gift) != gift+1 {
		c.fail("stale barter")
	}
	c.t.Logf("Net row bait %d buyer %d %.1fs XP %d kills %d low %d%%", bait, buyer, c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, c.low)
}
