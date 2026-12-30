package main

import (
	"os"
	"path/filepath"
	"testing"
)

func pilotLamp(p *pilgrimage, site string) {
	c, f := p.campaign, p.f
	c.visit(site)
	capture := func(stage string) {
		if out := os.Getenv("KITHLANDS_LAMP_PROOF"); out != "" {
			if err := f.writeSave(filepath.Join(out, filepath.Base(c.t.Name())+"-"+stage+".json"), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	capture("offer")
	if os.Getenv("KITHLANDS_LAMP") != "flash" {
		return
	}
	xp, gold, kills, wipes := f.Progress.XP, f.Gold, c.kills, c.wipes
	replyPier(c, site, ":flashlamp")
	if f.Marks[wickWatch] != 3 || !c.v.Combat {
		c.fail("no lamp ambush")
	}
	capture("flash")
	counterLamp(c, false)
	if c.wipes != wipes || f.Marks[lampRoad] != lampSaved || f.Marks[wickWatch] != 0 || f.Gold != gold || f.Progress.XP != xp || c.kills != kills {
		c.fail("lost Cilla or awarded duplicate loot")
	}
	capture("clear")
}

func TestLampPursuit(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"flash", "retreat", "lost", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "reef.json")}
			trialCheckpoint(p, dir)
			f = p.f
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			q := d.Jobs[8].Quest
			next := d.Jobs[9].Quest
			f.questItem("done:"+diveFinal, 1)
			for _, x := range d.Jobs[:8] {
				f.questItem("done:"+x.Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			site := d.Jobs[8].Steps[1].Site
			mast := d.Jobs[9].Steps[0].Site
			f.shoalReply(site, "flashlamp")
			if f.Marks[wickWatch] != 0 {
				t.Fatal("remote flash")
			}
			f.warpInFormation(f.place(site).point)
			card := f.shoalCard(f.place(site), &councilCard{}, func(string, string) {})
			if card == nil || card.Clue != d.Runners.Offer || card.Question != "" {
				t.Fatal("stale approach at lamp", card)
			}
			if mode != "legacy" {
				f.shoalReply(site, "flashlamp")
				if f.Marks[wickWatch] != 3 || f.foe(lampRunner) == nil || f.foe(lampKeeper) == nil {
					t.Fatal("no ambush")
				}
				f.shoalReply(site, "1:1:0")
				if f.progress(q) != 1 {
					t.Fatal("skipped the watch")
				}
				if mode == "flash" {
					f.hit(f.foe(lampKeeper), tank, 9999, "attack")
					trialCheckpoint(p, dir)
					f = p.f
					if f.Marks[wickWatch] != 1 || f.foe(lampRunner) == nil || f.foe(lampKeeper) != nil {
						t.Fatal("lost partial ambush")
					}
					f.hit(f.foe(lampRunner), tank, 9999, "attack")
					f.prepareLightship()
					f.shoalReply(site, "flashlamp")
					if f.Marks[lampRoad] != lampSaved || f.Marks[wickWatch] != 0 {
						t.Fatal("repeat rescue")
					}
				} else {
					if mode == "retreat" {
						f.foe(lampRunner).disengage()
					} else {
						f.Progress.HP = [3]int{}
						f.foe(lampKeeper).disengage()
					}
					f.checkLampWatch()
					if f.Marks[wickWatch] != 0 || f.foe(lampRunner) != nil || f.foe(lampKeeper) != nil {
						t.Fatal("stranded runners")
					}
					f.rest(&f.Progress)
				}
				f.shoalReply(site, "1:1:0")
				if f.progress(q) != 2 {
					t.Fatal("stuck at lamp")
				}
			}
			f.questItem("done:"+q.ID, 1)
			f.questItem("accepted:"+next.ID, 1)
			f.warpInFormation(f.place(mast).point)
			f.checkLampWatch()
			trialCheckpoint(p, dir)
			f = p.f
			f.setCount(d.Canvas.Item, 0)
			if mode == "retreat" || mode == "lost" {
				f.shoalReply(mast, "0:0:0")
				if f.progress(next) != 0 || f.foe(lampFugitive) == nil {
					t.Fatal("lost pursuer on reload")
				}
				f.hit(f.foe(lampFugitive), tank, 9999, "attack")
				f.lampDown(4)
				f.checkLampWatch()
				if f.Marks[lampRoad] != lampCleared || f.Marks[wickWatch] != 0 {
					t.Fatal("duplicate pursuit")
				}
			}
			if mode == "flash" {
				f.shoalReply(mast, "0:1:0")
				if f.Marks[canvasBait] != 1 || f.count(d.Canvas.Item) != 0 {
					t.Fatal("lost bait")
				}
				delete(f.Marks, canvasBait)
				f.shoalReply(mast, "0:1:0")
				if f.Marks[canvasBait] != 0 {
					t.Fatal("replayed bait")
				}
			} else {
				f.shoalReply(mast, "0:0:0")
			}
			if f.progress(next) != 1 || f.foe(lampFugitive) != nil {
				t.Fatal("flag did not advance")
			}
		})
	}
}

func counterLamp(c *campaign, idle bool) {
	if !idle {
		c.turn("engage:" + lampRunner)
	}
	for k := 0; k < 600 && c.v.Combat && c.wipes == 0; k++ {
		if idle {
			c.tick("")
		} else {
			c.haulTurn()
		}
	}
}

func TestEarnedLampWatch(t *testing.T) {
	path := os.Getenv("KITHLANDS_LAMP_REPLAY")
	if path == "" {
		t.Skip("requires earned trio at Lobster ledge before lowering the lamp")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"close", "idle"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, path, "wick")
			f, c := p.f, p.campaign
			site := f.secondToll.shoals.Jobs[8].Steps[1].Site
			c.pressure = &partyPressure{}
			c.visit(site)
			xp, gold, serial, start := f.Progress.XP, f.Gold, f.LootSerial, f.Elapsed
			replyPier(c, site, ":flashlamp")
			if f.Marks[wickWatch] != 3 || !c.v.Combat {
				t.Fatal("missing lamp challenge")
			}
			counterLamp(c, mode == "idle")
			t.Logf("Lamp %s elapsed %.1f low HP %d%% downs %d wipes %d rescued %t", mode, f.Elapsed-start, c.low, c.downs, c.wipes, f.Marks[lampRoad] == lampSaved)
			if mode == "close" && (c.downs != 0 || f.Marks[lampRoad] != lampSaved) || mode == "idle" && f.Marks[lampRoad] == lampSaved {
				c.fail("lost counterplay")
			}
			if f.Progress.XP != xp || f.Gold != gold || f.LootSerial != serial || f.Marks[wickWatch] != 0 {
				c.fail("repeated loot or lingering lamp fight")
			}
		})
	}
}
