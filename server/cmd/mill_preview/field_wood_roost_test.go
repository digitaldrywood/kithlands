package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestWestBell(t *testing.T) { woodBranchRuns(t, "lure", pilotWestBell) }

func TestWestBellRejoin(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.Unlocked["rook"], f.Unlocked["mira"] = true, true
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.warpInFormation(f.place("wood_marit").point)
	for _, i := range []int{0, 1, 17, 18, 19} {
		q := f.secondToll.wood.Jobs[i].Quest
		f.questItem(q.Event, q.Goal)
		f.questItem("done:"+q.ID, 1)
	}
	f.questItem(woodRoute, 1)
	f.questItem(woodLure, 1)
	f.questItem(woodBaffle, 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "bell.json")}
	q := f.secondToll.wood.Jobs[20].Quest
	c.acceptQuest(q.ID)
	gong := f.woodStep(20, 0).Site
	pierChoice(c, gong, ":"+f.woodToken(20, 0, 1))
	c.visit("wood_cot")
	trialCheckpoint(p, dir)
	if c.f.Progress.Size != 1 || c.v.Wood.Alarm {
		c.fail("unexpected alarm")
	}
	c.turn("swap:rook")
	c.turn("swap:mira")
	if c.f.Progress.Size != 3 {
		c.fail("could not bring company")
	}
	c.input(fieldCommand{Formation: "spread"})
	pierChoice(c, gong, ":"+f.woodToken(20, 0, 0))
	fightPeal(c, q, 0, 0)
	trialCheckpoint(p, dir)
	if !c.v.Wood.Hush || c.v.Wood.Alarm {
		c.fail("hunt lost after rejoining")
	}
}

func pilotWestBell(p *pilgrimage, dir string, homes, lure int) {
	c := p.campaign
	start, xp, kills, travel := c.f.Elapsed, c.f.Progress.XP, c.kills, c.travel
	baffle := lure ^ homes
	id := fmt.Sprintf("%d%d", homes, lure)
	for i := 17; i < 21; i++ {
		q := c.f.secondToll.wood.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			pick := 0
			switch {
			case i == 17 && n == 1:
				pick = c.f.woodIndex()
				pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, 1-pick))
				if c.v.Council == nil || c.f.progress(q) != n {
					c.fail("wrong noon mark")
				}
			case i == 18 && n == 0:
				pick = lure
				if c.f.foe(bellPip) != nil {
					c.fail("early bat")
				}
			case i == 18 && n == 1 && lure == 1:
				fightPip(c, q)
				continue
			case i == 19 && n > 0:
				pick = baffle
			case i == 20 && n == 0:
				if c.f.foe(brassRoarer) != nil {
					c.fail("early bell")
				}
				pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, 1))
				if c.f.foe(brassRoarer) != nil || c.f.progress(q) != 0 {
					c.fail("bell rang early")
				}
				c.visit(q.NPC)
				trialCheckpoint(p, dir)
				if c.v.Wood.Baffle != baffle+1 || c.v.Wood.Lure != lure+1 {
					c.fail("lost kit")
				}
				yardFixture(c, "ready"+id, point{-71, 1751})
				if homes == 0 {
					n = q.Goal
					continue
				}
				c.input(fieldCommand{Formation: "spread"})
			case i == 20 && n == 1:
				if homes == 0 {
					c.fail("solo hunt")
				}
				trialCheckpoint(p, dir)
				fightPeal(c, q, lure, baffle)
				continue
			}
			pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, pick))
			if c.f.progress(q) != n+1 {
				c.fail("lost bell step " + s.Site)
			}
		}
		if i == 20 && homes == 0 {
			break
		}
		c.visit(q.NPC)
		if i < 20 {
			c.claim(q.ID)
			continue
		}
		c.tick("talk:" + q.ID)
		card := c.v.Council
		if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
			c.fail("no charm choice")
		}
		c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[lure].ID)
		if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
			c.fail("no charm receipt")
		}
	}
	trialCheckpoint(p, dir)
	if c.v.Wood.Hush != (homes == 1) || c.v.Wood.Alarm || c.f.foe(brassRoarer) != nil {
		c.fail("wrong alarm state")
	}
	yardFixture(c, "bell"+id, point{-71, 1751})
	c.t.Logf("West Bell homes=%d lure=%d elapsed=%.1f travel=%.1f xp=%d kills=%d low=%d%%", homes, lure, c.f.Elapsed-start, float64(c.travel-travel)/10, c.f.Progress.XP-xp, c.kills-kills, c.low)
}

func fightPip(c *campaign, q questDef) {
	e := c.f.foe(bellPip)
	if e == nil {
		c.fail("no Glasswing")
	}
	item := c.f.secondToll.wood.Roost.Prize
	before := c.f.count(item)
	c.turn("engage:" + bellPip)
	for n := 0; n < 380 && c.wipes == 0 && e.HP > 0; n++ {
		if c.v.Combat {
			c.fight()
		} else {
			c.turn("")
		}
	}
	if e.HP != 0 || e.LootID == "" || c.f.progress(q) != 2 || c.f.count(item) != before {
		c.fail("Glasswing survived or autolooted")
	}
	c.turn("approach-loot:" + e.LootID)
	for n := 0; n < 80 && c.f.lootWalk != nil; n++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(item) < before+1 {
		c.fail("missing amber")
	}
}

func fightPeal(c *campaign, q questDef, lure, baffle int) {
	boss := c.f.foe(brassRoarer)
	if boss == nil || c.f.foe(clapperHound) == nil || (c.f.foe(rimHound) != nil) != (lure == 1) {
		c.fail("wrong hunt pack")
	}
	phases := c.f.combatSpec(boss.fieldEnemy).Phases
	if len(phases) != 2 || phases[1].WoundOnHit != (baffle == 1) {
		c.fail("wrong lining")
	}
	if lure == 1 {
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: c.f.Lineup[c.f.Leader], Switch: "auto"}})
	}
	start, kills := c.f.Elapsed, c.kills
	c.turn("engage:" + clapperHound)
	for n := 0; n < 660 && c.wipes == 0 && c.f.Marks[woodAlarm] > 0; n++ {
		if c.v.Combat {
			if c.v.Party[c.f.Leader].DodgeExit != nil && boss.Remaining > 0 && len(c.f.path) == 0 {
				z := boss.AOEZ + boss.Radius + .45
				if boss.AOEZ > c.f.place(woodPrefix+"gong").Z {
					z = boss.AOEZ - boss.Radius - .45
				}
				c.input(fieldCommand{Go: true, point: point{c.f.anchor().X, z}})
				continue
			}
			if c.v.Target == brassRoarer && c.f.foe(clapperHound) == nil && c.f.foe(rimHound) != nil && boss.Remaining <= 0 {
				c.turn("engage:" + rimHound)
				continue
			}
			c.fight()
			continue
		}
		if c.f.foe(brassRoarer) == nil && c.f.foe(clapperHound) == nil && c.f.foe(rimHound) == nil {
			c.tick("")
			continue
		}
		for _, id := range []string{clapperHound, rimHound, brassRoarer} {
			if c.f.foe(id) != nil {
				c.turn("engage:" + id)
				break
			}
		}
	}
	c.t.Logf("Brassmouth party %d lining %d %.1fs kills %d low %d%% downs %d", c.f.Progress.Size, baffle, c.f.Elapsed-start, c.kills-kills, c.low, c.downs)
	if c.f.progress(q) != 2 || c.f.Marks[woodAlarm] != 0 || c.kills-kills != 2+lure {
		c.fail("hunt unfinished")
	}
}
