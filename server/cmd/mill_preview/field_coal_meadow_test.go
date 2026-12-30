package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func pilotMeadow(p *pilgrimage, hunt bool) {
	pilotFlock(p, hunt, "")
}

func pilotFlock(p *pilgrimage, hunt bool, cuffs string) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	d := c.f.secondToll.coal.Meadow
	coalGuide(p, d.Jobs[0].Quest, coalTram, false)
	pierChoice(c, coalTram, ":out")
	p.bunk("coal_camp")
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if c.v.Level < q.Level {
			c.fail("cannot reach " + q.ID)
		}
		p.bunk("coal_fold")
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.flockStep(j, n, "")
			coalGuide(p, q, s.Site, true)
			if i == 0 {
				s = j.Steps[[]int{2, 1, 0}[n]]
				pierChoice(c, s.Site, fmt.Sprintf(":%d:0", n))
				if !p.continuous {
					c.turn(fmt.Sprintf("reply:toll:%s:%d:0", s.Site, n))
				}
			} else if i == 2 && n == 1 {
				if !p.continuous {
					pierChoice(c, s.Site, fmt.Sprintf(":1:%d", 1-s.Correct))
					if c.f.Marks[flockCall] != 0 {
						c.fail("accepted wrong whistle")
					}
				}
				for k, tone := range d.Calls[int(c.f.Seed&1)] {
					pierChoice(c, s.Site, fmt.Sprintf(":1:%d", tone))
					if k == 0 {
						p.checkpoint("Whistle")
					}
				}
			} else if i == 4 && n == 1 && hunt {
				if c.f.Marks[braidSerial] != 0 {
					p.saveMintGuide("teeth")
				}
				e := c.f.foe(flockWolf)
				if e == nil {
					c.fail("no Ragtooth")
				}
				old := c.f.count(d.Prize)
				pickup := c.collectNearby
				c.collectNearby = false
				c.input(fieldCommand{Go: true, point: c.f.place(s.Site).point})
				for k := 0; k < 120 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
					c.turn("")
				}
				c.turn("engage:" + flockWolf)
				for k := 0; k < 420 && c.wipes == wipes && c.f.progress(q) < q.Goal; k++ {
					c.fight()
				}
				if c.wipes != wipes || c.f.progress(q) != 2 || c.f.count(d.Prize) != old || e.LootID == "" {
					c.fail("missing hunt prize")
				}
				c.turn("approach-loot:" + e.LootID)
				for k := 0; k < 75 && c.f.lootWalk != nil; k++ {
					c.turn("")
				}
				c.turn("loot:" + e.LootID + ":all")
				c.collectNearby = pickup
				if c.f.count(d.Prize) <= old {
					c.fail("prize still on corpse")
				}
			} else {
				choice := s.Correct
				if i == 4 && n == 0 && (hunt || !p.continuous) {
					choice = 1
				}
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
				if i == 4 && n == 0 && !hunt && !p.continuous {
					pierChoice(c, s.Site, ":1:0")
				}
			}
			if c.wipes != wipes || c.f.progress(q) != n+1 {
				c.fail("stuck at " + s.Site)
			}
		}
		coalGuide(p, q, q.NPC, true)
		c.visit(q.NPC)
		if hero := os.Getenv("KITHLANDS_WOOL"); hero != "" && q.ID == woolQuest && c.roles != nil && c.roles.matched != nil {
			pilotWool(c, q, hero)
		} else {
			c.claim(q.ID)
		}
		p.checkpoint(q.Name)
		if hero := os.Getenv("KITHLANDS_BRAID_EARLY"); i == 0 && hero != "" && c.roles != nil && c.roles.matched != nil {
			p.saveMintGuide("cords")
			pilotBraid(p, hero)
			if !c.f.braidGuards(flockWolf, hero) {
				c.fail("cuffs not fitted")
			}
			c.t.Logf("Cuffs worn at %.1fs by %s", c.f.Elapsed, hero)
			p.saveMintGuide("cuffs")
		}
	}
	if cuffs != "" {
		pilotBraid(p, cuffs)
	}
	if c.f.Marks[flockKid] != 2 || (c.f.Marks[flockHunt] == 2) != hunt {
		c.fail("lost meadow outcome")
	}
	pierChoice(c, coalHome, ":back")
	c.t.Logf("Slate Meadow hunt %t %.1fs XP %d to %d kills %d min HP %d%% downs %d", hunt, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func TestMeadowProgression(t *testing.T) {
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(3920 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			f.questItem("done:"+diveFinal, 1)
			f.questItem(diveRuling, i+1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "flock.json")}
			pilotCoal(p, i == 1, i+1, 2)
			pilotMeadow(p, i == 1)
			pilotCoal(p, i == 1, i+1, 3)
			pilotSpill(p, i+1, 2-i)
			if c.v.Level != 15 || c.f.level() != 15 || len(c.f.rules.Levels) != 15 {
				c.fail("wrong live cap")
			}
			shadow := *c.f
			shadow.rules.Levels = append(slices.Clone(c.f.rules.Levels), 6300)
			if shadow.level() != 16 || c.f.level() != 15 {
				c.fail("missing threshold")
			}
			lead := c.f.Lineup[c.f.Leader]
			if i == 0 && shadow.heroLevel(lead) != 16 {
				c.fail("solo training gap")
			}
			t.Logf("Threshold live %d trial %d XP %d leader %s training %d", c.f.level(), shadow.level(), c.f.Progress.XP, lead, c.f.Masteries[lead].Training)
		})
	}
}

func TestMeadowTracking(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(3920 - f.Progress.XP)
	for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_foldcount"} {
		f.questItem("done:"+id, 1)
	}
	j := f.secondToll.coal.Meadow.Jobs[1]
	f.questItem("accepted:"+j.Quest.ID, 1)
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	action := "reply:toll:" + site + ":track"
	f.reply(action)
	if f.progress(j.Quest) != 0 {
		t.Fatal("non-hunter skipped the print")
	}
	f.ClassChoices = map[string]string{"alden": f.rules.Tracking.Hunter}
	f.reply(action)
	if f.progress(j.Quest) != 2 {
		t.Fatal("hunter did not read the print")
	}
}
