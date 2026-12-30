package main

import (
	"os"
	"path/filepath"
	"testing"
)

func pilotYoke(p *pilgrimage, dir string) int {
	c := p.campaign
	f := c.f
	d := &f.secondToll.wood
	q := d.Jobs[1].Quest
	site := d.Jobs[1].Steps[0].Site
	mintGuide(p, q.ID, site, true)
	if f.Marks[yokeGuard] != yokeOffer || f.woodSeconds() != 0 || f.foe(yokeWolf) != nil || f.foe(yokeBat) != nil {
		c.fail("ambush before decision")
	}
	start, stock, kills := f.Elapsed, f.count(d.Yoke.Food), c.kills
	k := 0
	if f.Progress.Size == 1 && f.spareYokeFood() {
		k = 1
	}
	folder := ""
	if root := os.Getenv("KITHLANDS_YOKE_SAVES"); root != "" {
		var err error
		folder, err = os.MkdirTemp(root, "cart-")
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Yoke saves %s", folder)
	}
	save := func(label string) {
		if folder != "" {
			if err := f.save(filepath.Join(folder, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("decision")
	token := f.woodToken(1, 1, k)
	pierChoice(c, site, ":"+token)
	if !c.v.Combat || f.Marks[yokeGuard] != 3-k || f.count(d.Yoke.Food) != stock-k || f.woodSeconds() != 0 {
		c.fail("wrong yoke defense")
	}
	save("threat")
	for ticks := 0; ticks < 640 && c.v.Combat && c.wipes == 0; ticks++ {
		c.fight()
	}
	if c.wipes != 0 || f.Marks[yokeGuard] != 0 || c.kills != kills+2-k || f.woodSeconds() != 0 || f.progress(q) != 1 {
		c.fail("lost the axle")
	}
	trialCheckpoint(p, dir)
	if c.f.woodStep(1, 1).Site == site || c.f.count(d.Yoke.Food) != stock-k {
		c.fail("repeated defense")
	}
	c.t.Logf("Yoke %d heroes %.1fs %d kills %d ration low HP %d%%", f.Progress.Size, f.Elapsed-start, c.kills-kills, k, c.low)
	return 2 - k
}

func TestYokeWatch(t *testing.T) {
	if f := fresh(t); f.foe(yokeBat) != nil || f.foe(yokeWolf) != nil {
		t.Fatal("trial enemies in ordinary game")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"legacy", "promised", "stand", "lure"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "yoke.json")}
			trialCheckpoint(p, dir)
			f = p.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.wood
			q := d.Jobs[1].Quest
			site := f.place(d.Jobs[1].Steps[0].Site)
			f.warpInFormation(site.point)
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.setCount(d.Yoke.Food, 1)
			if mode == "legacy" {
				f.questItem(woodRoute, 1)
				f.questItem(q.Event, 1)
				trialCheckpoint(p, dir)
				if p.f.woodStep(1, 1).Site == site.ID || p.f.Marks[yokeGuard] != 0 {
					t.Fatal("legacy move interrupted")
				}
				return
			}
			f.woodReply(site.ID, "1:0:0")
			if mode == "promised" {
				f.memories = append(f.memories, questDef{ID: "claimed_supper", Item: d.Yoke.Food, Goal: 1})
				f.questItem("accepted:claimed_supper", 1)
				f.woodReply(site.ID, "yoke:4:1")
				if len(f.yokeStep().Choices) != 1 || f.count(d.Yoke.Food) != 1 || f.Marks[yokeGuard] != yokeOffer {
					t.Fatal("promised ration spent")
				}
				return
			}
			bait := 0
			if mode == "lure" {
				bait = 1
			}
			token := f.woodToken(1, 1, bait)
			f.woodReply(site.ID, token)
			f.woodReply(site.ID, token)
			trialCheckpoint(p, dir)
			f = p.f
			if !p.v.Combat || f.foe(yokeBat) == nil || (f.foe(yokeWolf) != nil) != (bait == 0) || f.Marks[yokeGuard] != 3-bait || f.count(d.Yoke.Food) != 1-bait || f.woodSeconds() != 0 {
				t.Fatal("incorrect loaded guard", p.v.Combat, f.Marks[yokeGuard])
			}
			if bait == 0 {
				f.hit(f.foe(yokeWolf), 0, 1<<18, "attack")
				trialCheckpoint(p, dir)
				f = p.f
				if f.foe(yokeWolf) != nil || f.foe(yokeBat) == nil || f.Marks[yokeGuard] != 2 {
					t.Fatal("wolf returned on reload")
				}
			}
			f.hit(f.foe(yokeBat), 0, 1<<18, "attack")
			f.woodReply(site.ID, token)
			if f.Marks[yokeGuard] != 0 || f.progress(q) != 1 || f.woodStep(1, 1).Site == site.ID || f.count(d.Yoke.Food) != 1-bait {
				t.Fatal("second defense")
			}
		})
	}
}
