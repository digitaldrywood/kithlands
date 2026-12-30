package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPoleReach(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.warpInFormation(f.place("basin_vaska").point)
	f.questItem("done:wood_sills", 1)
	f.questItem("done:basin_relief", 1)
	f.questItem(basinFirst, 1)
	f.questItem(basinRescued, 3)
	pilotTow(t, f, dir, 0)
}

func TestEarnedPoleReach(t *testing.T) {
	root := os.Getenv("KITHLANDS_BASIN_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_BASIN_SAVES to the two final passenger landings from TestEarnedBasin")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"basin01ashore2.json", "basin10ashore1.json"} {
		t.Run(name, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			if f.Marks[basinRescued] != 3 || f.Marks[basinFirst] != i+1 || f.done("basin_relief") {
				t.Fatal("wrong landing")
			}
			pilotTow(t, f, dir, i+1)
		})
	}
}

func pilotTow(t *testing.T, f *fieldSession, dir string, mode int) *campaign {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tow.json"), trialDir: dir}
	if mode > 0 && !f.done("basin_relief") {
		c.visit("basin_vaska")
		c.claim("basin_relief")
		trialCheckpoint(p, dir)
	}
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("tow%d%s.json", mode, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	pilotTowRun(p, dir, mode, save)
	return c
}

func pilotTowRun(p *pilgrimage, dir string, mode int, save func(string)) {
	c := p.campaign
	t := c.t
	start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
	kills, wipes := c.kills, c.wipes
	j := c.f.secondToll.basin.Jobs[basinTow]
	q := j.Quest
	c.acceptQuest(q.ID)
	if c.v.Basin.Tow == nil || c.v.Basin.Tow.Family != c.f.Marks[basinFirst] || c.v.Basin.Tow.Target != 4 {
		c.fail("missing family tow")
	}
	trips := [][]int{{2, 2, 1}, {2, 2}, {1, 2, 1}}[mode]
	delivered := 0
	for trip, load := range trips {
		store := j.Steps[0].Site
		mintGuide(p, q.ID, store, true)
		boatTravel(c, c.f.place(store).point)
		if trip == 0 {
			save("store")
		}
		pierChoice(c, store, []string{"", ":one", ":two"}[load])
		if c.v.Basin.Tow.Load != load || c.v.Basin.Tow.Wet != 0 {
			c.fail("tow missing")
		}
		if trip == 0 {
			save("loaded")
		}
		spill := mode == 0 && trip == 1
		if !spill {
			for n := 1; n < towDock; n++ {
				site := j.Steps[n].Site
				boatTravel(c, c.f.place(site).point)
				v := *c.v.Basin.Tow
				t.Logf("trip %d %s %d aboard %d%%", trip, site, v.Load, v.Wet)
				if v.Load != load || v.Wet == 0 || v.Delivered != delivered {
					c.fail("unexpected loss")
				}
				if trip == 0 && n == 1 && !p.continuous {
					trialCheckpoint(p, dir)
					if *c.v.Basin.Tow != v {
						c.fail("lost tow on reload")
					}
					save("wet")
					c.visit(site)
					for range 35 {
						c.tick("")
					}
					if *c.v.Basin.Tow != v {
						c.fail("took water while reading")
					}
				}
				if load == 2 {
					pierChoice(c, site, ":bail")
					if c.v.Basin.Tow.Wet != 0 {
						c.fail("bucket failed")
					}
					c.turn("reply:toll:" + site + ":bail")
					if c.f.Marks[towBuckets]&(1<<n) == 0 {
						c.fail("bucket unused")
					}
				}
			}
		}
		boatTravel(c, c.f.place(basinLaunch).point)
		if spill {
			if c.f.Marks[towLost] == 0 || c.v.Basin.Tow.Delivered != delivered || c.v.Basin.Tow.Load != 1 {
				c.fail("spill failed to preserve cargo")
			}
			load = 1
			save("spill")
		}
		pierChoice(c, basinLaunch, ":land")
		delivered += load
		trialCheckpoint(p, dir)
		c.turn("reply:toll:" + basinLaunch + ":land")
		if c.v.Basin.Tow.Load != 0 || c.v.Basin.Tow.Delivered != delivered || c.v.Basin.Tow.Remaining != q.Goal-delivered {
			c.fail("double landing")
		}
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.v.Basin.Tow != nil || c.f.Progress.XP-xp != q.XP || c.f.Gold-gold != q.Gold || c.kills != kills || c.wipes != wipes {
		c.fail("bad receipt")
	}
	t.Logf("tow %d %.1fs %d XP %d gold walked %.0f m", mode, c.f.Elapsed-start, c.f.Progress.XP-xp, c.f.Gold-gold, c.walked)
	save("result")
}
