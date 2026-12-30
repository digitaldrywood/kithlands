package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBasinSieve(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"release", "cook", "fight"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:basin_tide", 1)
			f.questItem(basinDrive, 2)
			if mode == "cook" {
				f.saveTraining("Cooking", tradeTraining{Skill: 25, Cap: 75})
			}
			f.warpInFormation(f.place("basin_orven").point)
			f.give("brook", 2)
			f.give("redcap", 2)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: t.TempDir() + "/sieve.json", trialDir: dir}
			pilotSieve(p, dir, mode, func(string) {})
			offer := c.f.secondToll.basin.Sieve.Offers[c.f.shoalIndex(sieveMethod)]
			if c.v.Council.Clue != c.f.secondToll.basin.Sieve.Welcome {
				t.Fatal("kitchen asks for payment before serving supper")
			}
			before := c.f.count(offer.Gift)
			for i := 0; i < 100 && !c.f.bagFull(companyBag); i++ {
				c.f.rollGear("", 1)
			}
			gear := len(c.f.Equipment)
			pierChoice(c, sieveKiln, ":supper")
			trialCheckpoint(p, dir)
			c.visit(sieveKiln)
			c.turn("reply:toll:" + sieveKiln + ":supper")
			count := c.f.count(offer.Gift)
			if !c.f.bagFull(companyBag) || len(c.f.Equipment) != gear || c.f.Marks[sieveSupper] != 1 || count != before+1 || c.f.count(offer.Item) != 2 {
				c.fail("first supper was lost or duplicated")
			}
			reply := ":barter:" + offer.Item + ":2"
			pierChoice(c, sieveKiln, reply)
			c.turn("reply:toll:" + sieveKiln + reply)
			trialCheckpoint(p, dir)
			if c.f.count(offer.Item) != 1 || c.f.count(offer.Gift) != count+1 {
				c.fail("invalid repeat of a kitchen order")
			}
			hero := c.f.Leader
			c.f.Progress.HP[hero], c.f.Mana[hero] = 1, 0
			c.tick("consume:" + offer.Gift)
			for range 100 {
				if c.f.supply.id == "" {
					break
				}
				c.tick("")
			}
			maxHP := c.f.member(c.f.Progress, hero).MaxHP
			if c.f.count(offer.Gift) != count || c.f.Progress.HP[hero] < 3*maxHP/4 || mode == "fight" && c.f.Progress.HP[hero] < 85*maxHP/100 || mode != "fight" && c.f.Mana[hero] < 19 {
				c.fail("supper did not deliver its recovery")
			}
			t.Logf("after %s %d/%d HP, %.1f mana", offer.Gift, c.f.Progress.HP[hero], maxHP, c.f.Mana[hero])
		})
	}
}

func TestEarnedSieve(t *testing.T) {
	src := os.Getenv("KITHLANDS_SIEVE_REPLAY")
	if src == "" {
		t.Skip("set KITHLANDS_SIEVE_REPLAY to a Shelf return with the watch complete")
	}
	dir := trialBandDir(t)
	for drive, mode := range []string{"fight", "release"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, "mill-"+mode)
			if p.f.done("basin_fry") || !p.f.done(shelfWatch) {
				t.Fatal("expected the Shelf before the Basin")
			}
			pierChoice(p.campaign, shelfBack, ":punt")
			trialCheckpoint(p, dir)
			pilotBasinUntil(p, dir, mode, drive, 0, false, basinBounty)
			save("tide")
			pilotSieve(p, dir, mode, save)
		})
	}
}

func pilotSieve(p *pilgrimage, dir, mode string, save func(string)) {
	c := p.campaign
	q := c.f.secondToll.basin.Jobs[basinSieve].Quest
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	if c.f.foe(sifterID) != nil || q.After != "basin_tide" {
		c.fail("early Sifter")
	}
	c.acceptQuest(q.ID)
	for n := 0; n < q.Goal; n = c.f.progress(q) {
		s := c.f.basinStep(basinSieve, n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", basinSieve, n, k)) }
		switch {
		case n == 1:
			save("marks")
			if mode == "cook" {
				pierChoice(c, s.Site, ":knead")
			} else if mode == "fight" {
				c.input(fieldCommand{Formation: "spread"})
				c.visit(s.Site)
				save("decision")
				c.tick(fmt.Sprintf("reply:toll:%s:%d:1:1", s.Site, basinSieve))
				pilotShellWheel(c, save)
			} else {
				press(0)
			}
			trialCheckpoint(p, dir)
		case mode == "release" && n == 2 && !p.continuous:
			press(1 - s.Correct)
			if c.f.progress(q) != n {
				c.fail("took wrong bait")
			}
			press(s.Correct)
		case mode != "fight" && n == 3:
			c.visit(s.Site)
			save("stream")
			k := c.f.sieveStep(n).Correct
			c.tick(fmt.Sprintf("reply:toll:%s:%d:%d:%d", s.Site, basinSieve, n, k))
			if c.f.progress(q) == n {
				press(c.f.sieveStep(n).Correct)
			}
		default:
			press(s.Correct)
		}
		if c.f.progress(q) <= n || c.wipes > wipes {
			c.fail(fmt.Sprintf("stalled at %s step %d", s.Site, n))
		}
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	c.visit(sieveKiln)
	save("kitchen")
	want := 0
	if mode == "fight" {
		want = 1
	}
	if c.v.Council == nil || c.kills-kills != want || c.f.Marks[sieveMethod] != want+1 || c.f.foe(sifterID) != nil {
		c.fail("incorrect kitchen or kill count")
	}
	c.t.Logf("sieve %s %.1fs kills %d low %d%%", mode, c.f.Elapsed-start, c.kills-kills, c.low)
}

func pilotShellWheel(c *campaign, save func(string)) {
	start := c.f.Elapsed
	e := c.f.foe(sifterID)
	if e == nil {
		c.fail("missing Sifter")
	}
	left, clear := false, false
	for k := 0; k < 600 && c.f.Marks[sieveCleared] == 0; k++ {
		if e.Remaining > 0 {
			if !left {
				if dest := c.v.Party[c.f.Leader].DodgeExit; dest != nil {
					warned := false
					for _, foe := range c.v.Enemies {
						if foe.ID == sifterID && foe.CastWarning != "" && foe.Radius > 0 {
							warned = true
						}
					}
					if !warned {
						c.fail("shell wheel has no player-visible warning")
					}
					save("wheel")
					c.t.Logf("shell wheel at %v exit %v remaining %.2fs", c.f.anchor(), *dest, e.Remaining)
					c.input(fieldCommand{Go: true, point: *dest})
					left = true
					continue
				}
			} else if c.v.Party[c.f.Leader].Impact == 0 && c.f.anchor().dist(point{e.AOEX, e.AOEZ}) > e.Radius {
				clear = true
			}
			c.tick("")
		} else if c.v.Combat {
			c.fight()
		} else {
			c.turn("engage:" + sifterID)
		}
	}
	c.t.Logf("wheel %.1fs party %v dodged %t", c.f.Elapsed-start, c.f.Progress.HP, clear)
	if !left || !clear || c.f.Marks[sieveCleared] == 0 {
		c.fail("unable to dodge the shell wheel")
	}
}
