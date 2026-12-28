package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShelfFish(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			if side == 1 {
				f.practice("Fishing", 5)
			}
			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "mere.json")}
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
			f.questItem(shelfRope, 1)
			c.turn("")
			pilotShelfFish(p, dir, side)
		})
	}
}

func pilotShelfFish(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	var out string
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("mere-%d-", side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Mere export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	catch := func() {
		skill, before := c.f.tradeXP("Fishing"), c.f.count("brook")
		c.visit(merePool)
		for range 60 {
			if c.f.gathering == "" {
				break
			}
			c.tick("")
		}
		if c.f.count("brook") <= before || c.f.tradeXP("Fishing") <= skill {
			c.fail("no brook trout")
		}
		trialCheckpoint(p, dir)
		save("line")
		first := c.f.count("brook")
		for range 8 {
			cmd := troutPull(c.v, merePool)
			if cmd == "" {
				break
			}
			c.turn(cmd)
		}
		if c.f.count("brook") <= first {
			c.fail("no second bite")
		}
	}
	for i := mereFirst; i <= mereRace; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		c.visit("shelf_lodge")
		if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("shelf_lodge").point {
			c.fail("missing lodge")
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			if c.f.progress(q) > n {
				continue
			}
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == mereSort && n == 0:
				if side == 1 {
					catch()
					spare, before := c.f.mereSpare(), c.f.count("brook")
					action := fmt.Sprintf(":fish:%d", spare)
					pierChoice(c, s.Site, action)
					c.turn("reply:toll:" + s.Site + action)
					if c.f.count("brook") != before-1 || c.f.progress(q) != q.Goal {
						c.fail("failed spare fish handoff")
					}
					continue
				}
				c.visit(s.Site)
				c.turn("reply:toll:" + s.Site + ":fish:1")
				if c.f.progress(q) != 0 {
					c.fail("forged fish accepted")
				}
				press(0)
			case i == mereSort && n == 2:
				press(1)
				trialCheckpoint(p, dir)
				save("sort")
				if c.f.progress(q) != n {
					c.fail("kept fish with eggs")
				}
				press(0)
			case i == mereRace && n == 0:
				save("race")
				press(0)
				if side == 0 {
					trialCheckpoint(p, dir)
					for range 100 {
						if c.f.Elapsed >= float64(c.f.Marks[mereStart])/1000+11 {
							break
						}
						c.turn("")
					}
				}
			case i == mereRace && n == 2:
				save("choice")
				press(side)
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 || c.wipes > 0 {
				c.fail("lost " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
		if i == mereRace && c.f.PaidQuests[q.ID].Gold != q.Gold+side*c.f.secondToll.shelf.Mere.Prize {
			c.fail("wrong race pay")
		}
		c.t.Logf("Mere %s %.1fs XP %d kills %d low%d", q.ID, c.f.Elapsed-start, c.f.Progress.XP, c.kills-kills, c.low)
	}
	if side == 0 {
		catch()
	}
	save("exchange")
	offer := c.f.secondToll.shelf.Mere.Offers[side]
	before, stock := c.f.count(offer.Item), c.f.count(offer.Gift)
	spare := before - c.f.ingredientClaims().needed(offer.Item)
	site := shelfPrefix + "board"
	action := fmt.Sprintf(":barter:%s:%d", offer.Item, spare)
	pierChoice(c, site, action)
	trialCheckpoint(p, dir)
	c.visit(site)
	c.turn("reply:toll:" + site + action)
	if c.f.count(offer.Item) != before-1 || c.f.count(offer.Gift) != stock+1 || c.f.Marks[mereTrade] != side+1 || c.f.Marks[mereWinner] != side || c.f.Marks[mereStart] != 0 || c.kills-kills < 1 {
		c.fail("lost fish counter terms")
	}
	c.t.Logf("Mere route %d %.1fs XP %d to %d kills %d downs %d min %d%%", side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}

func TestShelfFishClaims(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.practice("Fishing", 5)
	f.questItem("accepted:bond_alden_3", 1)
	f.questItem("memory:bond_alden_3", 1)
	f.questItem("done:"+mereFinish, 1)
	f.questItem(mereTrade, 1)
	f.setCount("brook", 1)
	if f.ingredientClaims().needed("brook") != 1 || f.mereSpare() != 0 {
		t.Fatal("angler can donate the last fish from Alden’s supper")
	}
	before := f.count("mint")
	f.shelfBarter(shelfPrefix + "board")
	if f.count("brook") != 1 || f.count("mint") != before {
		t.Fatal("bartered a reserved fish")
	}
	f.give("brook", 1)
	if f.mereSpare() != 1 {
		t.Fatal("missing spare fish")
	}
	f.shelfBarter(shelfPrefix + "board")
	if f.count("brook") != 1 || f.count("mint") != before+1 {
		t.Fatal("wrong exchange")
	}
}
