package main

import (
	"os"
	"path/filepath"
	"testing"
)

func pilotCanvas(p *pilgrimage, site string) {
	c := p.campaign
	f := p.f
	d := f.secondToll.shoals.Canvas
	save := func(stage string) {
		if dest := os.Getenv("KITHLANDS_CANVAS_PROOF"); dest != "" {
			file := filepath.Join(dest, filepath.Base(c.t.Name())+"-"+stage+".json")
			if _, err := os.Lstat(file); !os.IsNotExist(err) {
				c.t.Fatal(file)
			}
			if err := c.f.save(file); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("flag")
	stock := f.count(d.Item)
	replyPier(c, site, ":"+f.shoalAnswer(9, 0, 1, f.shoalStep(9, 0)))
	if f.Marks[lampRoad] != lampSaved {
		stock--
	}
	if stock != f.count(d.Item) || f.Marks[canvasBait] != 1 {
		c.fail("no bait")
	}
	xp, gold, kills, wipes := f.Progress.XP, f.Gold, c.kills, c.wipes
	c.input(fieldCommand{Go: true, point: f.place(shoalCoast).point})
	for k := 0; k < 220 && !c.v.Combat && len(f.path) > 0; k++ {
		c.tick("")
	}
	if !c.v.Combat || f.Marks[canvasWatch] != 3 {
		c.fail("missing pursuit")
	}
	save("fight")
	for k := 0; k < 520 && c.v.Combat && c.wipes == wipes; k++ {
		c.fight()
	}
	if c.wipes != wipes || f.Marks[canvasWon] != 1 || f.Marks[canvasWatch] != 0 || f.Gold != gold || f.Progress.XP != xp || c.kills != kills {
		c.fail("lost canvas or awarded duplicate loot")
	}
	save("won")
}

func TestPursuitCover(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"safe", "promised", "retreat", "edge", "wipe", "flour", "stretcher"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "watch.json")}
			trialCheckpoint(p, dir)
			f = p.f
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			j := d.Jobs[9]
			q := j.Quest
			f.questItem("done:"+diveFinal, 1)
			for _, x := range d.Jobs[:9] {
				f.questItem("done:"+x.Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			id := j.Steps[0].Site
			f.warpInFormation(f.place(id).point)
			if f.foe(canvasTorch) != nil || f.foe(canvasDog) != nil {
				t.Fatal("pursuit active without a signal")
			}
			f.setCount(d.Canvas.Item, 1)
			if mode == "promised" {
				f.memories = append(f.memories, questDef{ID: "pending_ration", Item: d.Canvas.Item, Goal: 1})
				f.questItem("accepted:pending_ration", 1)
				f.shoalReply(id, "0:1:0")
				if f.count(d.Canvas.Item) != 1 || f.progress(q) != 0 || f.Marks[canvasBait] != 0 {
					t.Fatal("lost promised bait")
				}
				return
			}
			if mode == "safe" {
				f.shoalReply(id, "0:0:0")
				f.warpInFormation(f.place(shoalCoast).point)
				p.tick("")
				if f.count(d.Canvas.Item) != 1 || f.progress(q) != 1 || p.v.Combat || f.foe(canvasDog) != nil {
					t.Fatal("lost safe route")
				}
				return
			}
			f.shoalReply(id, "0:1:0")
			f.shoalReply(id, "0:1:0")
			if f.count(d.Canvas.Item) != 0 || f.progress(q) != 1 || f.Marks[canvasBait] != 1 {
				t.Fatal("lost bait")
			}
			f.warpInFormation(f.place(shoalCoast).point)
			p.tick("")
			if !p.v.Combat || f.Marks[canvasWatch] != 3 {
				t.Fatal("no pursuit")
			}
			trialCheckpoint(p, dir)
			f = p.f
			if f.Marks[canvasWatch] != 3 || !p.v.Combat {
				t.Fatal("interrupted on reload")
			}
			if mode == "edge" {
				start := point{X: 2.06339, Z: 1542.52227}
				f.warpInFormation(start)
				e := f.foe(canvasTorch)
				f.markCast(e, "Flare", 3.3, 3.4, start)
				exit := f.dodgeExit(3.3)
				if exit == nil || exit.dist(f.place(shoalCoast).point) > musterRadius || exit.dist(start) <= e.Radius {
					t.Fatalf("bad suggested escape %v", exit)
				}
				return
			}
			if mode == "retreat" || mode == "wipe" {
				if mode == "wipe" {
					f.graveyards = true
					e := f.foe(canvasTorch)
					for range f.Progress.Size {
						f.hurt(e, f.Leader, 5000, true)
					}
					if !f.departed() || f.Marks[canvasWatch] != 0 {
						t.Fatal("pursuit not cleared on wipe")
					}
					p.tick("recovery:release")
					p.tick("recovery:revive")
					if f.departed() {
						t.Fatal("stuck at graveyard")
					}
				} else {
					for k := 0; k < 48 && f.anchor().dist(f.place(shoalCoast).point) < 12; k++ {
						p.input(fieldCommand{DZ: -1})
					}
				}
				p.tick("")
				if f.Marks[canvasWatch] != 0 || f.Marks[canvasWon] != 0 || f.foe(canvasDog) != nil || f.foe(canvasTorch) != nil || p.v.Combat {
					t.Fatal("pursuit never ended")
				}
				pierChoice(p.campaign, shoalCoast, ":1:0:0")
				if f.Marks[provingRun] != provingOut {
					t.Fatal("stranded without canvas")
				}
				return
			}
			for k := 0; k < 550 && p.v.Combat; k++ {
				p.fight()
			}
			if f.Marks[canvasWon] != 1 || p.wipes > 0 {
				t.Fatal("no victory")
			}
			trialCheckpoint(p, dir)
			f = p.f
			side := 0
			if mode == "stretcher" {
				side = 1
			}
			f.warpInFormation(f.place(shoalCoast).point)
			f.shoalReply(shoalCoast, f.shoalAnswer(9, 1, side, f.shoalStep(9, 1)))
			run := func() {
				f.Marks[provingRisk] = 9999
				a := d.Launch.Spray[0].point
				f.Marks[provingHeading] = 1
				f.launchMotion(a, a.add(point{X: 1}))
			}
			run()
			if f.Marks[canvasSpent] != 1 || f.Marks[provingRisk] != 0 {
				t.Fatal("first overflow not caught")
			}
			trialCheckpoint(p, dir)
			f = p.f
			run()
			if f.Marks[provingRisk] != 10000 {
				t.Fatal("unlimited protection")
			}
			f.questItem("done:"+q.ID, 1)
			hold := d.Jobs[11].Quest
			f.questItem("accepted:"+hold.ID, 1)
			unload := f.shoalStep(11, 0)
			f.warpInFormation(f.place(unload.Site).point)
			f.shoalReply(unload.Site, f.shoalAnswer(11, 0, unload.Correct, unload))
			if f.Marks[unloadAid] != side+1 || f.progress(hold) != 1 {
				t.Fatal("did not free deckhand")
			}
		})
	}
}

func TestEarnedPursuit(t *testing.T) {
	source := os.Getenv("KITHLANDS_CANVAS_REPLAY")
	if source == "" {
		t.Skip("requires an earned save when the thieves first give chase")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"ready", "companions"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, source, mode)
			c := p.campaign
			if !c.v.Combat || c.f.Marks[canvasWatch] != 3 || len(c.v.Party) != 3 {
				t.Fatal("expected a pursuit at the ferry")
			}
			c.companionsOnly = mode == "companions"
			c.pressure = &partyPressure{}
			start := c.f.Elapsed
			for k := 0; k < 680 && c.v.Combat && c.wipes == 0; k++ {
				c.fight()
			}
			t.Logf("Canvas %s %.1fs damage %d min HP %d%% mana %.1f downs %d wipes %d", mode, c.f.Elapsed-start, c.pressure.damage, c.pressure.low, c.pressure.mana, c.downs, c.wipes)
			if c.v.Combat || c.f.Marks[canvasWatch] != 0 {
				c.fail("pursuit failed to end")
			}
			if mode == "ready" && (c.f.Marks[canvasWon] == 0 || c.wipes != 0) {
				c.fail("lost canvas")
			}
		})
	}
}
